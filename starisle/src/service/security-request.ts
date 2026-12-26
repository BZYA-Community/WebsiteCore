import { api } from './client';

// Only the shared WebsiteCore account clients use this adapter.
export function request<D extends object = object, T = unknown>({
  url,
  data,
  method,
  params,
}: {
  url: string;
  method?: 'POST' | 'post';
  data?: D;
  params?: { username: string };
  timeout?: number;
}): Promise<T> {
  if (url === '/v1/user/github-profile' && params?.username && !data && !method)
    return api<T>(
      'user/github-profile?username=' + encodeURIComponent(params.username),
    );
  const post = method?.toUpperCase() === 'POST';
  if (params || post !== (data !== undefined))
    throw new Error('Unexpected account request');
  const allowed = post
    ? /^\/v1\/(?:auth\/(?:(?:passkey|github)\/(?:start|finish)|totp)|user\/(?:github\/(?:start|unlink|avatar)|security\/(?:passkey|totp)\/[a-z]+))$/
    : /^\/v1\/user\/(?:github|security)$/;
  if (!allowed.test(url)) throw new Error('Unexpected account route');
  return api<T>(url.slice(4), data);
}
