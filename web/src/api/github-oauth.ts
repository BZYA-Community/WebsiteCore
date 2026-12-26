import { request } from '@/utils/request';
import { openOAuthAuthorization } from '@/api/oauth';
import type {
  OAuthIntent,
  OAuthLink,
  OAuthProof,
  OAuthResult,
} from '@/api/oauth';

export type GitHubProfileDraft = {
  github: string;
  display?: string;
  bio?: string;
  website?: string;
};
export type GitHubLink = OAuthLink & { avatar_sync?: boolean };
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
  return openOAuthAuthorization(value, 'https://github.com');
}

export function startGitHubAuth(
  intent: OAuthIntent,
  proof?: string,
): Promise<{ url: string }> {
  return request({
    method: 'post',
    url: `${authPath}/start`,
    data: { intent, captcha_verify_param: proof },
  });
}

export function finishGitHubAuth(): Promise<
  OAuthResult & { profile?: GitHubProfileDraft }
> {
  return request({ method: 'post', url: `${authPath}/finish`, data: {} });
}

export function getGitHubLink(): Promise<GitHubLink> {
  return request({ url: linkPath });
}

export function startGitHubLink(proof: OAuthProof): Promise<{ url: string }> {
  return request({ method: 'post', url: `${linkPath}/start`, data: proof });
}

export function unlinkGitHub(proof: OAuthProof): Promise<unknown> {
  return request({ method: 'post', url: `${linkPath}/unlink`, data: proof });
}

export function setGitHubAvatarSync(
  enabled: boolean,
): Promise<{ avatar_sync: boolean; avatar: string }> {
  return request({
    method: 'post',
    url: `${linkPath}/avatar`,
    data: { enabled },
  });
}

export function getGitHubPublicProfile(
  username: string,
): Promise<GitHubPublicProfile> {
  return request({
    url: `${linkPath}-profile`,
    params: { username },
    timeout: 35000,
  });
}
