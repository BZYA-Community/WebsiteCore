import { request } from '@/utils/request';
import type { LoginResult } from '@/utils/account-security';

export type GitHubAuthIntent = 'signin' | 'signup';
export type GitHubAuthResult = LoginResult & { mode: GitHubAuthIntent | 'bind' };
export type GitHubProof = { password: string; code?: string };
export type GitHubLink = {
  available: boolean;
  linked: boolean;
  login?: string;
  has_password: boolean;
  can_unlink: boolean;
  totp_enabled: boolean;
  avatar_sync: boolean;
};
export type GitHubPublicRepository = {
  name: string;
  url: string;
  description?: string;
  language?: string;
  stars?: number;
};
export type GitHubPublicProfile = {
  login: string;
  url: string;
  readme?: string;
  readme_base?: string;
  repositories?: GitHubPublicRepository[];
};

const authPath = '/v1/auth/github';
const linkPath = '/v1/user/github';

export function openGitHubAuthorization(value: string): boolean {
  let url: URL;
  try { url = new URL(value); }
  catch { return false; }
  if (url.origin !== 'https://github.com' || url.pathname !== '/login/oauth/authorize'
      || url.username || url.password || url.hash) {
    return false;
  }
  window.location.assign(url.href);
  return true;
}

export function startGitHubAuth(intent: GitHubAuthIntent, proof?: string): Promise<{ url: string }> {
  return request({ method: 'post', url: `${authPath}/start`, data: { intent, captcha_verify_param: proof } });
}

export function finishGitHubAuth(): Promise<GitHubAuthResult> {
  return request({ method: 'post', url: `${authPath}/finish`, data: {} });
}

export function getGitHubLink(): Promise<GitHubLink> {
  return request({ url: linkPath });
}

export function startGitHubLink(proof: GitHubProof): Promise<{ url: string }> {
  return request({ method: 'post', url: `${linkPath}/start`, data: proof });
}

export function unlinkGitHub(proof: GitHubProof): Promise<unknown> {
  return request({ method: 'post', url: `${linkPath}/unlink`, data: proof });
}

export function setGitHubAvatarSync(enabled: boolean): Promise<{ avatar_sync: boolean; avatar: string }> {
  return request({ method: 'post', url: `${linkPath}/avatar`, data: { enabled } });
}

export function getGitHubPublicProfile(username: string): Promise<GitHubPublicProfile> {
  return request({ url: `${linkPath}-profile`, params: { username }, timeout: 35000 });
}
