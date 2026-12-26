import { request } from '@/utils/request';
import { openOAuthAuthorization, type OAuthIntent, type OAuthLink, type OAuthProof, type OAuthResult } from '@/api/oauth';

const authPath = '/v1/auth/codeberg';
const linkPath = '/v1/user/codeberg';

export function openCodebergAuthorization(value: string): boolean {
  return openOAuthAuthorization(value, 'https://codeberg.org');
}

export function startCodebergAuth(intent: OAuthIntent, proof?: string): Promise<{ url: string }> {
  return request({ method: 'post', url: `${authPath}/start`, data: { intent, captcha_verify_param: proof } });
}

export function finishCodebergAuth(): Promise<OAuthResult> {
  return request({ method: 'post', url: `${authPath}/finish`, data: {} });
}

export function getCodebergLink(): Promise<OAuthLink> {
  return request({ url: linkPath });
}

export function startCodebergLink(proof: OAuthProof): Promise<{ url: string }> {
  return request({ method: 'post', url: `${linkPath}/start`, data: proof });
}

export function unlinkCodeberg(proof: OAuthProof): Promise<unknown> {
  return request({ method: 'post', url: `${linkPath}/unlink`, data: proof });
}
