import type { LoginResult } from '@/utils/account-security';

export type OAuthProvider = 'github' | 'codeberg';
export type OAuthIntent = 'signin' | 'signup';
export type OAuthResult = LoginResult & { mode: OAuthIntent | 'bind' };
export type OAuthProof = { password: string; code?: string };
export type OAuthLink = {
  available: boolean;
  linked: boolean;
  login?: string;
  has_password: boolean;
  can_unlink: boolean;
  totp_enabled: boolean;
};

export function openOAuthAuthorization(value: string, origin: string): boolean {
  let url: URL;
  try { url = new URL(value); }
  catch { return false; }
  if (url.origin !== origin || url.pathname !== '/login/oauth/authorize' || url.username || url.password || url.hash) {
    return false;
  }
  window.location.assign(url.href);
  return true;
}
