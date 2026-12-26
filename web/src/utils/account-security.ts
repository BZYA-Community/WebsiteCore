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

export class PasskeyBrowserError extends DOMException {
  constructor(name: string, readonly stage: 'device' | 'response') {
    super('The browser could not complete the passkey request.', name);
  }
}

export function supportsPasskeys() {
  return window.isSecureContext && typeof PublicKeyCredential !== 'undefined'
    && typeof navigator.credentials?.get === 'function' && typeof navigator.credentials?.create === 'function';
}

function fromBase64URL(value: string): ArrayBuffer {
  return Uint8Array.from(atob(value.replace(/-/g, '+').replace(/_/g, '/')), (byte) => byte.charCodeAt(0)).buffer;
}

function toBase64URL(value: ArrayBuffer): string {
  return btoa(Array.from(new Uint8Array(value), (byte) => String.fromCharCode(byte)).join(''))
    .replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function credentialDescriptors(values?: PublicKeyCredentialDescriptorJSON[]): PublicKeyCredentialDescriptor[] | undefined {
  return values?.map(({ id, type, transports }) => ({
    id: fromBase64URL(id), type: type as PublicKeyCredentialType, transports: transports as AuthenticatorTransport[],
  }));
}

// These fallbacks convert the fields currently sent by the server on browsers
// that support WebAuthn without its newer JSON methods.
function requestOptions(options: PublicKeyCredentialRequestOptionsJSON): PublicKeyCredentialRequestOptions {
  if (typeof PublicKeyCredential.parseRequestOptionsFromJSON === 'function') {
    return PublicKeyCredential.parseRequestOptionsFromJSON(options);
  }
  const { allowCredentials, challenge, rpId, timeout, userVerification } = options;
  return { allowCredentials: credentialDescriptors(allowCredentials), challenge: fromBase64URL(challenge),
    rpId, timeout, userVerification: userVerification as UserVerificationRequirement };
}

function creationOptions(options: PublicKeyCredentialCreationOptionsJSON): PublicKeyCredentialCreationOptions {
  if (typeof PublicKeyCredential.parseCreationOptionsFromJSON === 'function') {
    return PublicKeyCredential.parseCreationOptionsFromJSON(options);
  }
  const { excludeCredentials, challenge, user, timeout, rp, pubKeyCredParams, authenticatorSelection, attestation } = options;
  return { excludeCredentials: credentialDescriptors(excludeCredentials), challenge: fromBase64URL(challenge),
    user: { ...user, id: fromBase64URL(user.id) }, timeout, rp, pubKeyCredParams, authenticatorSelection,
    attestation: attestation as AttestationConveyancePreference };
}

function commonCredentialFields(credential: PublicKeyCredential) {
  return { id: credential.id, rawId: toBase64URL(credential.rawId), type: credential.type,
    authenticatorAttachment: credential.authenticatorAttachment ?? undefined,
    clientExtensionResults: credential.getClientExtensionResults?.() ?? {} };
}

function assertionJSON(credential: PublicKeyCredential) {
  if (typeof credential.toJSON === 'function') return credential.toJSON();
  const response = credential.response as AuthenticatorAssertionResponse;
  return { ...commonCredentialFields(credential), response: {
    clientDataJSON: toBase64URL(response.clientDataJSON), authenticatorData: toBase64URL(response.authenticatorData),
    signature: toBase64URL(response.signature), userHandle: response.userHandle ? toBase64URL(response.userHandle) : undefined,
  } };
}

function attestationJSON(credential: PublicKeyCredential) {
  if (typeof credential.toJSON === 'function') return credential.toJSON();
  const response = credential.response as AuthenticatorAttestationResponse;
  return { ...commonCredentialFields(credential), response: {
    clientDataJSON: toBase64URL(response.clientDataJSON), attestationObject: toBase64URL(response.attestationObject),
    transports: response.getTransports?.(),
  } };
}

async function collectPasskey(getCredential: () => Promise<Credential | null>,
  serialize: (credential: PublicKeyCredential) => unknown, responseFields: readonly string[]) {
  let credential: Credential | null;
  try {
    credential = await getCredential();
  } catch (error) {
    const name = typeof error === 'object' && error && 'name' in error && typeof error.name === 'string' ? error.name : 'UnknownError';
    throw new PasskeyBrowserError(name, 'device');
  }
  if (!credential) throw new PasskeyBrowserError('NotAllowedError', 'device');

  try {
    // Some credential providers expose a wrapper instead of a native JS instance.
    if (credential.type !== 'public-key' || !('response' in credential)) throw new TypeError();
    const data = serialize(credential as PublicKeyCredential) as {
      type?: unknown; id?: unknown; rawId?: unknown; response?: Record<string, unknown>;
    };
    if (data?.type !== 'public-key' || typeof data.id !== 'string' || typeof data.rawId !== 'string' ||
      !data.id || !data.rawId || !data.response || responseFields.some(field => !data.response?.[field] ||
        typeof data.response[field] !== 'string')) throw new TypeError();

    // Some providers include base64url padding. The two IDs must encode the same bytes.
    const id = toBase64URL(fromBase64URL(data.rawId));
    if (!id || toBase64URL(fromBase64URL(data.id)) !== id) throw new TypeError();
    return { ...data, id, rawId: id };
  } catch {
    throw new PasskeyBrowserError('DataError', 'response');
  }
}

export function startPasskeyLogin(proof?: string) {
  return request<{ captcha_verify_param?: string }, Ticket<PublicKeyCredentialRequestOptionsJSON>>({
    url: '/v1/auth/passkey/start', method: 'POST', data: { captcha_verify_param: proof },
  });
}

export async function loginWithPasskey({ ticket, options }: Ticket<PublicKeyCredentialRequestOptionsJSON>): Promise<LoginResult> {
  const responseFields = ['clientDataJSON', 'authenticatorData', 'signature'];
  if (!options.allowCredentials?.length) responseFields.push('userHandle');
  const credential = await collectPasskey(() => navigator.credentials.get({ publicKey: requestOptions(options) }),
    assertionJSON, responseFields);
  return request({ url: '/v1/auth/passkey/finish', method: 'POST', data: { ticket, credential } });
}

export function finishTwoFactor(ticket: string, code: string): Promise<LoginResult> {
  return request({ url: '/v1/auth/totp', method: 'POST', data: { ticket, code } });
}

const base = '/v1/user/security';
export function securityStatus(): Promise<SecurityStatus> { return request({ url: base }); }

export async function addPasskey(label: string, proof: Proof, replaceID?: string) {
  const data = replaceID ? { ...proof, label, replace_id: replaceID } : { ...proof, label };
  const { ticket, options } = await request<typeof data, Ticket<PublicKeyCredentialCreationOptionsJSON>>({
    url: `${base}/passkey/start`, method: 'POST', data,
  });
  const credential = await collectPasskey(() => navigator.credentials.create({ publicKey: creationOptions(options) }),
    attestationJSON, ['clientDataJSON', 'attestationObject']);
  await request({ url: `${base}/passkey/finish`, method: 'POST', data: { ticket, credential } });
}

export function renamePasskey(id: string, label: string, proof: Proof) {
  return request({ url: `${base}/passkey/rename`, method: 'POST', data: { ...proof, id, label } });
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
