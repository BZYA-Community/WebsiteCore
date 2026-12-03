import axios, { AxiosRequestConfig, InternalAxiosRequestConfig } from 'axios';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { translateErrMsg } from '@/locales/errorCodes';

const TRAFFIC_HEADER = 'X-WebsiteCore-Traffic-Clearance';
let clearance: { value: string; until: number } | undefined;
let trafficVerification: Promise<void> | undefined;

function isAPIRequest(config: AxiosRequestConfig) {
  if (!config.url || /^(?:[a-z][a-z0-9+.-]*:|\/\/)/i.test(config.url)) return false;
  return config.url.replace(/^\//, '').startsWith('v1/');
}

function handleTrafficChallenge(error: { config?: InternalAxiosRequestConfig; response?: { data?: unknown } }) {
  const original = error.config;
  if (!original || !isAPIRequest(original) || original.url?.replace(/^\//, '') === 'v1/write-captcha/traffic') {
    return Promise.reject(error.response?.data);
  }
  // Never automatically replay a write. Its caller can retain inputs and retry,
  // including writes from a separate post/login CAPTCHA callback.
  const originalToken = localStorage.getItem(TOKEN_KEY);
  const route = window.location.href;
  const safe = /^(get|head)$/i.test(original.method || 'get');
  return import('@/utils/write-captcha').then(({ verifyTrafficCaptcha }) => {
    const retry = safe && !(original as TrafficRetry)._trafficRetried;
    if (!trafficVerification && !(original as TrafficRetry)._trafficRetried) {
      // A late 429 from an earlier request must not invalidate a newer clearance.
      const old = original.headers.get(TRAFFIC_HEADER);
      if (!clearance || clearance.until <= Date.now() || clearance.value === old) {
        clearance = undefined;
        trafficVerification = verifyTrafficCaptcha().then((grant) => {
          if (!grant.clearance || grant.expires_in <= 0) throw new Error('Missing traffic clearance');
          clearance = { value: grant.clearance, until: Date.now() + Math.min(60, grant.expires_in) * 1000 };
          if (!retry) window.$message?.info(translateErrMsg(23105));
        }).finally(() => { trafficVerification = undefined; });
        // The mutation response rejects immediately so its own popup can close.
        void trafficVerification.catch(() => {});
      }
    }
    if (!retry) return Promise.reject(error.response?.data);
    return Promise.resolve(trafficVerification).catch((reason) => {
      if (Number(reason?.code) !== 23104) throw reason;
    }).then(() => {
      if (route !== window.location.href || originalToken !== localStorage.getItem(TOKEN_KEY)) {
        return Promise.reject(error.response?.data);
      }
      const next: TrafficRetry = { ...original, _trafficRetried: true };
      return service(next);
    });
  });
}

type TrafficRetry = AxiosRequestConfig & { _trafficRetried?: boolean };

const service = axios.create({
	baseURL: import.meta.env.VITE_HOST,
	timeout: 30000,
});

service.interceptors.request.use(
	(config) => {
		// 鉴权Header
		if (localStorage.getItem(TOKEN_KEY)) {
			config.headers.set('Authorization', 'Bearer ' + localStorage.getItem(TOKEN_KEY));
		}

		if (isAPIRequest(config)) {
            if (clearance && clearance.until > Date.now()) config.headers.set(TRAFFIC_HEADER, clearance.value);
            else config.headers.delete(TRAFFIC_HEADER);
        }

		return config;
	},
	(error) => {
		return Promise.reject(error);
	},
);

service.interceptors.response.use(
	(response) => {
		const { data = {}, code = 0 } = response?.data || {};
		if (+code === 0) {
			return data || {};
		} else {
			window.$message?.error(translateErrMsg(response?.data?.code, response?.data?.msg));
			return Promise.reject(response?.data || {});
		}
	},
	(error = {}) => {
		const { response = {} } = error || {};
		if (+response?.status === 429 && +response?.data?.code === 23103) {
            return handleTrafficChallenge(error);
        }
		// 重定向
		if (+response?.status === 401) {
			const currentToken = localStorage.getItem(TOKEN_KEY);
			const requestToken = error.config?.headers?.get?.('Authorization') ?? error.config?.headers?.Authorization;
			if ((currentToken || requestToken) && requestToken !== `Bearer ${currentToken}`) return Promise.reject(response?.data || {});
			useStoreUser().userLogout();

			if (response?.data.code !== 10005) {
				window.$message?.warning(
					translateErrMsg(response?.data?.code, response?.data?.msg, 'errors.authFailed'),
				);
			} else {
				// 打开登录弹窗
				useStoreMain().triggerAuth(true);
			}
		} else {
			window.$message?.error(translateErrMsg(response?.data?.code, response?.data?.msg));
		}
		return Promise.reject(response?.data || {});
	},
);

export default service;

export function request<T, R>(config: AxiosRequestConfig<T>): Promise<R> {
	return service(config) as unknown as Promise<R>;
}

/**
 * 创建一个API对象，支持链式调用
 */
export function createApi<T>(): Readonly<T> {
	const createProxy = (...names: string[]) => {
		const exec = (...args: unknown[]) => {
			const _path: string[] = [];
			let method: 'get' | 'post' | '' = '';
			const methods = ['get', 'post'];

			for (const name of names) {
				const lowerName = name.toLowerCase();
				if (methods.includes(lowerName) && !method) {
					method = lowerName as 'get' | 'post';
				} else {
					_path.push(name);
				}
			}
			if (!method) method = 'get';

			// 如果最后一条路径是 _self 则代表不需要它，直接去掉它
			if (_path[_path.length - 1] === "_self") _path.pop();

			return request({
				method,
				url: _path.join('/'),
				...(method === 'get' ? { params: args[0] } : { data: args[0] }),
			});
		};
		return new Proxy(exec, {
			get(target, p: string) {
				if (p === 'then') return undefined;
				const t = target as unknown as Record<string, unknown>;
				if (!t[p]) t[p] = createProxy(...names, p);
				return t[p];
			},
		});
	};
	return createProxy() as unknown as Readonly<T>;
}

export const Api = createApi<Api>();
