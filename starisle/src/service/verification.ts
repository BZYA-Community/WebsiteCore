import { onBeforeUnmount, ref } from 'vue';
import { t } from '../locales';
import { ApiError, problem } from './client';
import { storagePrefix, stored, workspaceId } from './env';

// The initial-password and contact endpoints share the same per-account
// cooldown. Only persist the expiry, never the address, proof or code.
export function useCodeCooldown(scope = `contactUntil.` + workspaceId) {
  const key = storagePrefix + scope;
  const seconds = ref(0);
  let duration = 60;
  let closed = false;
  let timer: number | undefined;
  function count(until: number) {
    window.clearInterval(timer);
    const tick = () => {
      seconds.value = Math.max(0, Math.ceil((until - Date.now()) / 1000));
      if (!seconds.value) {
        window.clearInterval(timer);
        sessionStorage.removeItem(key);
      }
    };
    tick();
    if (seconds.value && !closed) timer = window.setInterval(tick, 1000);
  }
  function configure(value?: number) {
    if (value && value >= 30 && value <= 3600) duration = value;
    const until = Number(stored(key));
    if (until > Date.now() && until <= Date.now() + duration * 1000)
      count(until);
  }
  function sentCode() {
    const until = Date.now() + duration * 1000;
    sessionStorage.setItem(key, String(until));
    count(until);
  }
  onBeforeUnmount(() => {
    closed = true;
    window.clearInterval(timer);
  });
  return { seconds, configure, sentCode };
}

export function secondFactorError(e: unknown) {
  if (e instanceof ApiError) {
    if (e.code === 23204) return t('auth.factorLimit');
    if (e.code === 23202) return t('auth.authenticatorUnavailable');
  }
  return t('auth.retrySecondFactor');
}

export function verificationError(e: unknown) {
  if (e instanceof ApiError) {
    switch (e.code) {
      case 23001:
        return t('auth.contactUnavailable');
      case 23002:
      case 23204:
        return t('auth.contactLimited');
      case 23003:
        return t('auth.contactInvalidCode');
      case 23004:
        return t('auth.contactTaken');
      case 23008:
      case 23201:
        return t('auth.contactCredentials');
    }
  }
  return problem(e);
}
