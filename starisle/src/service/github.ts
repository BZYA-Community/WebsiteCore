import {
  openGitHubAuthorization,
  type GitHubProfileDraft,
} from '@websitecore/github-oauth';
import { t } from '../locales';
import { ApiError, problem } from './client';
import { githubDraftKey, githubIntentKey, stored, workspaceId } from './env';

export const localGitHub =
  location.hostname === 'localhost' && location.port === '4174';
type Intent = 'signup' | 'signin' | 'bind';
type Pending = {
  mode: Intent;
  next: string;
  at: number;
  user: number;
  remember: boolean;
};

export function authorize(
  url: string,
  mode: Intent,
  next: string,
  remember = false,
) {
  const pending: Pending = {
    mode,
    next,
    at: Date.now(),
    user: workspaceId,
    remember,
  };
  sessionStorage.setItem(githubIntentKey, JSON.stringify(pending));
  if (!openGitHubAuthorization(url)) {
    sessionStorage.removeItem(githubIntentKey);
    throw new ApiError(t('auth.githubUnavailable'), 23302, 503);
  }
}

// The server verifies the browser cookie, PKCE and one-time state. Keep the
// UI destination and consent flow in this tab, never in the redirect URL.
export function takeIntent(): Pending | undefined {
  const raw = stored(githubIntentKey);
  sessionStorage.removeItem(githubIntentKey);
  if (!raw) return;
  try {
    const value: Pending = JSON.parse(raw);
    if (
      ['signin', 'signup', 'bind'].includes(value.mode) &&
      typeof value.next === 'string' &&
      value.user === workspaceId &&
      (value.mode === 'bind') === !!workspaceId &&
      Date.now() - value.at < 15 * 60 * 1000
    )
      return value;
  } catch {
    return;
  }
}

export type Prefill = {
  user: number;
  profile: GitHubProfileDraft;
  next: string;
  signup: boolean;
  at: number;
};
export function prefill(): Prefill | undefined {
  const raw = stored(githubDraftKey);
  if (!raw) return;
  try {
    const value: Prefill = JSON.parse(raw);
    if (
      value.user === workspaceId &&
      workspaceId &&
      value.profile &&
      typeof value.profile.github === 'string' &&
      Date.now() - value.at < 60 * 60 * 1000
    )
      return value;
  } catch {
    // A malformed draft must not block profile editing.
  }
  sessionStorage.removeItem(githubDraftKey);
}

export function githubError(e: unknown) {
  if (e instanceof ApiError) {
    switch (e.code) {
      case 23301:
        return t('auth.githubExpired');
      case 23302:
        return t('auth.githubUnavailable');
      case 23303:
        return t('auth.githubConflict');
      case 23304:
        return t('auth.githubUnlinked');
      case 23305:
        return t('auth.githubNeedsPassword');
    }
  }
  return problem(e);
}
