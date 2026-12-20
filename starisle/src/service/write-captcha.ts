// Adapted from WebsiteCore web/src/utils/write-captcha.ts. Keep provider proof, challenge
// expiry and navigation checks in sync with the upstream client. No credential in source.
import { api } from './client';
import { stored, tokenKey } from './env';
import { notify, en } from '../store';
import { t } from '../locales';
import './write-captcha.css';
interface WriteCaptcha {
  region: 'cn' | 'sgp';
  prefix: string;
  post_scene_id?: string;
  comment_scene_id?: string;
  sms_scene_id?: string;
  login_scene_id?: string;
  register_scene_id?: string;
  login_enabled?: boolean;
  register_enabled?: boolean;
  encrypted?: boolean;
}
export const getSite = () =>
  api<{
    write_captcha?: WriteCaptcha;
    allow_user_register: boolean;
    passkey_available?: boolean;
    github_oauth_available?: boolean;
    account_verify_mode?: 'email' | 'phone';
    contact_verification_available?: boolean;
    phone_verification_available?: boolean;
    password_recovery_available?: boolean;
    sms_login_available?: boolean;
    contact_cooldown_seconds?: number;
  }>('site/profile');

type Action =
  | 'post'
  | 'comment'
  | 'sms'
  | 'login'
  | 'register'
  | 'recovery'
  | 'sms-login';
type Scene = { scene_id: string; encrypted_scene_id?: string };
type VerifyResult = { captchaResult: boolean; bizResult?: boolean };
type Widget = { destroyCaptcha(): void };
type Options = {
  SceneId: string;
  EncryptedSceneId?: string;
  mode: 'popup';
  element: string;
  button: string;
  language: 'cn' | 'en';
  autoRefresh: boolean;
  rem: number;
  getInstance(widget: Widget): void;
  captchaVerifyCallback?(proof: string): Promise<VerifyResult>;
  onBizResultCallback?(): void;
  success?(proof: string): void;
  fail?(): void;
  onError(): void;
  onClose?(reason: string): void;
};

type Init = (options: Options) => void | Promise<unknown>;
const sdk = window as Window & {
  AliyunCaptchaConfig?: { region: string; prefix: string };
  initAliyunCaptcha?: Init;
};
const SDK_URL =
  'https://o.alicdn.com/captcha-frontend/aliyunCaptcha/AliyunCaptcha.js';
const PROOF_REJECTED = 23101;
const SDK_TIMEOUT = 12000;
const CHALLENGE_TIMEOUT = 120000;
const FIRST_ACTIVATION_DELAY = 2100;
let sdkRequest: Promise<Init> | undefined;
let active: Promise<void> | undefined;

function loadSDK(region: string, prefix: string): Promise<Init> {
  if (sdk.initAliyunCaptcha) return Promise.resolve(sdk.initAliyunCaptcha);
  if (sdkRequest) return sdkRequest;
  sdk.AliyunCaptchaConfig = { region, prefix };
  sdkRequest = new Promise<Init>((resolve, reject) => {
    const script = document.createElement('script');
    const fail = () => {
      window.clearTimeout(timer);
      script.remove();
      reject(new Error('CAPTCHA script unavailable'));
    };
    const timer = window.setTimeout(fail, SDK_TIMEOUT);
    script.src = SDK_URL;
    script.async = true;
    script.onload = () => {
      if (!sdk.initAliyunCaptcha) {
        fail();
        return;
      }
      window.clearTimeout(timer);
      resolve(sdk.initAliyunCaptcha);
    };
    script.onerror = fail;
    document.head.append(script);
  }).catch((err) => {
    sdkRequest = undefined;
    throw err;
  });
  return sdkRequest;
}

const unavailable = () => notify(t('auth.verificationIsUnavailable'));

// The provider appends its popup to body. A native modal makes every other
// body child inert, regardless of z-index. Keep Vue and the draft mounted,
// and restore only dialogs that still belong to this page on cleanup.
function suspendDialogs() {
  const dialogs = Array.from(
    document.querySelectorAll<HTMLDialogElement>(
      'dialog[data-app-dialog][open]',
    ),
  );
  const app = document.getElementById('app');
  const wasInert = app?.inert;
  if (app) app.inert = true;
  for (const dialog of [...dialogs].reverse()) dialog.close();
  return () => {
    if (app) app.inert = !!wasInert;
    for (const dialog of dialogs) {
      if (dialog.isConnected && !dialog.open) dialog.showModal();
    }
  };
}

const cancelled = () => new Error('CAPTCHA cancelled');

function openPopup<T>(
  init: Init,
  scene: string,
  encrypted: string | undefined,
  submit: (proof: string) => Promise<T>,
  token: string | null,
  route: string,
): Promise<T> {
  return new Promise<T>((resolve, reject) => {
    const host = document.createElement('div');
    const target = document.createElement('div');
    const trigger = document.createElement('button');
    const cancelButton = document.createElement('button');
    const focused = document.activeElement;
    target.id = 'write-captcha-element';
    trigger.id = 'write-captcha-trigger';
    trigger.type = 'button';
    trigger.hidden = true;
    cancelButton.type = 'button';
    cancelButton.className = 'write-captcha-cancel';
    cancelButton.textContent = t('auth.cancel');
    const loading = document.createElement('div');
    loading.className = 'write-captcha-loading';
    loading.setAttribute('role', 'status');
    loading.textContent = t('auth.loadingVerification');
    const restore = suspendDialogs();
    host.append(target, trigger, loading, cancelButton);
    document.body.append(host);
    cancelButton.focus({ preventScroll: true });

    let settled = false;
    let verifying = false;
    let armed = false;
    let activationTimer: number | undefined;
    let widget: Widget | undefined;
    let timer: number;
    const cleanup = () => {
      window.clearTimeout(timer);
      window.clearTimeout(activationTimer);
      document.removeEventListener('keydown', escape);
      window.removeEventListener('hashchange', cancel);
      window.removeEventListener('popstate', cancel);
      host.remove();
      try {
        widget?.destroyCaptcha();
      } catch {
        /* SDK cleanup cannot block form recovery. */
      }
      restore();
      if (focused instanceof HTMLElement && focused.isConnected)
        focused.focus({ preventScroll: true });
    };
    const finish = (complete: () => void) => {
      if (settled) return;
      settled = true;
      // Let the provider consume its callback result before destroying the widget.
      window.setTimeout(() => {
        cleanup();
        complete();
      }, 0);
    };
    const cancel = () => {
      if (!verifying) finish(() => reject(cancelled()));
    };
    const escape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') cancel();
    };
    const fail = () => {
      if (!verifying)
        finish(() => {
          unavailable();
          reject(new Error('CAPTCHA unavailable'));
        });
    };
    cancelButton.onclick = cancel;
    document.addEventListener('keydown', escape);
    window.addEventListener('hashchange', cancel);
    window.addEventListener('popstate', cancel);
    timer = window.setTimeout(fail, SDK_TIMEOUT);

    const options: Options = {
      SceneId: scene,
      mode: 'popup',
      element: '#' + target.id,
      button: '#' + trigger.id,
      language: !en.value ? 'cn' : 'en',
      autoRefresh: false,
      rem: Math.min(1, (window.innerWidth - 16) / 360),
      onError: fail,
      onClose: (reason) => {
        if (reason === 'userDismiss') cancel();
      },
      getInstance(instance) {
        if (settled) {
          try {
            instance.destroyCaptcha();
          } catch {
            /* Widget may already have closed. */
          }
          return;
        }
        widget = instance;
        window.clearTimeout(timer);
        window.clearTimeout(activationTimer);
        timer = window.setTimeout(fail, CHALLENGE_TIMEOUT);
        // Alibaba's integration guide calls for >2s between initialization and verification.
        // Wait before the first trigger, including scenes that validate without a gesture.
        activationTimer = window.setTimeout(() => {
          if (settled) return;
          if (stored(tokenKey) !== token || window.location.href !== route) {
            cancel();
            return;
          }
          loading.remove();
          armed = true;
          trigger.click();
        }, FIRST_ACTIVATION_DELAY);
      },
    };
    const verify = async (proof: string): Promise<VerifyResult> => {
      if (settled || verifying || !armed)
        return { captchaResult: false, bizResult: false };
      if (stored(tokenKey) !== token || window.location.href !== route) {
        cancel();
        return { captchaResult: false, bizResult: false };
      }
      if (typeof proof !== 'string' || !proof) {
        fail();
        return { captchaResult: false, bizResult: false };
      }
      verifying = true;
      cancelButton.disabled = true;
      window.clearTimeout(timer);
      try {
        const result = await submit(proof);
        finish(() => resolve(result));
        return { captchaResult: true, bizResult: true };
      } catch (err) {
        const code = Number((err as { code?: number } | undefined)?.code);
        if (!encrypted && code === PROOF_REJECTED) {
          // Keep the draft and let the provider present a new challenge.
          verifying = false;
          cancelButton.disabled = false;
          timer = window.setTimeout(fail, CHALLENGE_TIMEOUT);
          return { captchaResult: false, bizResult: false };
        }
        finish(() => reject(err));
        return { captchaResult: false, bizResult: false };
      }
    };
    if (encrypted) {
      options.EncryptedSceneId = encrypted;
      options.success = (proof) => {
        void verify(proof);
      };
      options.fail = () => {
        if (!armed || settled || verifying) return;
        finish(() => {
          notify(t('auth.verificationFailedTryAgain'));
          reject(new Error('CAPTCHA rejected'));
        });
      };
    } else {
      options.captchaVerifyCallback = verify;
      options.onBizResultCallback = () => undefined;
    }

    try {
      void Promise.resolve(init(options)).catch(fail);
    } catch {
      fail();
    }
  });
}

async function runPopup<T>(
  getWidget: () => Promise<{ init: Init; scene: string; encrypted?: string }>,
  submit: (proof: string) => Promise<T>,
): Promise<T> {
  if (active) throw new Error('CAPTCHA is already open');
  let release!: () => void;
  active = new Promise<void>((resolve) => {
    release = resolve;
  });
  const token = stored(tokenKey);
  const route = window.location.href;
  try {
    const { init, scene, encrypted } = await getWidget();
    if (!scene) {
      unavailable();
      throw new Error('Missing CAPTCHA scene');
    }
    if (stored(tokenKey) !== token || window.location.href !== route) {
      throw new Error('CAPTCHA cancelled');
    }
    return await openPopup(init, scene, encrypted, submit, token, route);
  } finally {
    active = undefined;
    release();
  }
}

async function initialize(region: string, prefix: string) {
  try {
    return await loadSDK(region, prefix);
  } catch (err) {
    unavailable();
    throw err;
  }
}

/** A protected write submits with the provider proof; only HTTP success clears the draft. */
export async function withWriteCaptcha<T>(
  action: Action,
  submit: (proof?: string) => Promise<T>,
): Promise<T> {
  const dialog = document.activeElement?.closest<HTMLDialogElement>(
    'dialog[data-app-dialog]',
  );
  const config = (await getSite()).write_captcha;
  if (dialog && (!dialog.isConnected || !dialog.open)) throw cancelled();
  if (
    !config ||
    (action === 'login' && !config.login_enabled) ||
    (action === 'register' && !config.register_enabled)
  )
    return submit();
  return runPopup(async () => {
    const init = await initialize(config.region, config.prefix);
    let scene = {
      post: config.post_scene_id,
      comment: config.comment_scene_id,
      sms: config.sms_scene_id,
      login: config.login_scene_id,
      register: config.register_scene_id,
      recovery: config.sms_scene_id,
      'sms-login': config.sms_scene_id,
    }[action];
    let encrypted: string | undefined;
    if (config.encrypted) {
      const widget = await api<Scene>('write-captcha/' + action);
      scene = widget?.scene_id;
      encrypted = widget?.encrypted_scene_id;
      if (!encrypted) {
        unavailable();
        throw new Error('Missing encrypted CAPTCHA scene');
      }
    }
    if (dialog && (!dialog.isConnected || !dialog.open)) throw cancelled();
    return { init, scene: scene || '', encrypted };
  }, submit);
}
