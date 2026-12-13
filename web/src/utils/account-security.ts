import { request } from '@/utils/request';

export type LoginResult = { token?: string; two_factor_ticket?: string };
export type Passkey = { id: string; label: string; created_at: string; last_used_at?: string };
export type SecurityStatus = {
  passkey_available: boolean;
  totp_available: boolean;
  totp_enabled: boolean;
  passkeys: Passkey[];
};
type Proof = { password: string; code: string };
type Ticket<T> = { ticket: string; options: T };

export function supportsPasskeys() {
  return window.isSecureContext && typeof PublicKeyCredential !== 'undefined'
    && typeof PublicKeyCredential.parseCreationOptionsFromJSON === 'function'
    && typeof PublicKeyCredential.parseRequestOptionsFromJSON === 'function'
    && typeof PublicKeyCredential.prototype.toJSON === 'function';
}

export async function loginWithPasskey(proof?: string): Promise<LoginResult> {
  const { ticket, options } = await request<{ captcha_verify_param?: string }, Ticket<PublicKeyCredentialRequestOptionsJSON>>({
    url: '/v1/auth/passkey/start', method: 'POST', data: { captcha_verify_param: proof },
  });
  const credential = await navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options) });
  if (!(credential instanceof PublicKeyCredential)) throw new DOMException('No credential', 'NotAllowedError');
  return request({ url: '/v1/auth/passkey/finish', method: 'POST', data: { ticket, credential: credential.toJSON() } });
}

export function finishTwoFactor(ticket: string, code: string): Promise<LoginResult> {
  return request({ url: '/v1/auth/totp', method: 'POST', data: { ticket, code } });
}

const base = '/v1/user/security';
export function securityStatus(): Promise<SecurityStatus> { return request({ url: base }); }

export async function addPasskey(label: string, proof: Proof) {
  const { ticket, options } = await request<Proof & { label: string }, Ticket<PublicKeyCredentialCreationOptionsJSON>>({
    url: `${base}/passkey/start`, method: 'POST', data: { ...proof, label },
  });
  const credential = await navigator.credentials.create({ publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options) });
  if (!(credential instanceof PublicKeyCredential)) throw new DOMException('No credential', 'NotAllowedError');
  await request({ url: `${base}/passkey/finish`, method: 'POST', data: { ticket, credential: credential.toJSON() } });
}

export function removePasskey(id: string, proof: Proof) {
  return request({ url: `${base}/passkey/remove`, method: 'POST', data: { ...proof, id } });
}

export type TOTPSetup = { ticket: string; secret: string; setup_uri: string };
export function startTOTP(password: string): Promise<TOTPSetup> {
  return request({ url: `${base}/totp/start`, method: 'POST', data: { password } });
}

export function finishTOTP(ticket: string, code: string): Promise<{ recovery_codes: string[] }> {
  return request({ url: `${base}/totp/finish`, method: 'POST', data: { ticket, code } });
}

export function disableTOTP(proof: Proof) {
  return request({ url: `${base}/totp/disable`, method: 'POST', data: proof });
}
