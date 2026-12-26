import { storeToRefs } from 'pinia';
import { state, notify, pinia } from '../store';
import { t } from '../locales';
import {
  useUserStore,
  type PublicUser,
  type Identity,
  type Points,
  type Course,
} from '../store/user';
import type { GitHubProfileDraft } from '@websitecore/github-oauth';
import {
  connected,
  accountKey,
  tokenKey,
  stored,
  workspaceId,
  githubDraftKey,
  githubIntentKey,
} from './env';

export type {
  PublicUser,
  Identity,
  Points,
  Shelf,
  Course,
} from '../store/user';
const session = useUserStore(pinia);
export const {
  identity,
  me,
  signed,
  offline,
  canReview,
  canCreateWork,
  wallet,
  paying,
  courses,
} = storeToRefs(session);
export const { can } = session;

export function label(kind: string) {
  return kind === 'paper'
    ? t('common.paper')
    : kind === 'article'
      ? t('common.column')
      : kind === 'post'
        ? t('common.post')
        : t('common.project');
}
export function routeFor(kind: string, id: number) {
  return (
    (kind === 'article'
      ? '/columns/'
      : kind === 'post'
        ? '/posts/'
        : '/projects/') + id
  );
}
export function day(seconds: number) {
  return new Intl.DateTimeFormat(state.lang === 'zh' ? 'zh-CN' : 'en-GB', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'Asia/Shanghai',
  }).format(new Date(seconds * 1000));
}
export class ApiError extends Error {
  constructor(
    message: string,
    public code: number,
    public status: number,
  ) {
    super(message);
  }
}
export function problem(e: unknown) {
  if (e instanceof ApiError) return e.message;
  if (e instanceof Error && e.message === 'CAPTCHA cancelled')
    return t('auth.verificationCancelled');
  if (e instanceof Error && e.name === 'AbortError')
    return t('common.requestTimedOutTryAgain');
  return t('common.cannotReachCommunityTryAgainLater');
}
export function leaveSession() {
  sessionStorage.removeItem(githubDraftKey);
  sessionStorage.removeItem(githubIntentKey);
  sessionStorage.removeItem(tokenKey);
  sessionStorage.removeItem(accountKey);
  session.setIdentity({ permissions: [] });
}
export function signOut() {
  leaveSession();
  history.replaceState(null, '', location.pathname + '#/login');
  location.reload();
}
export async function api<T>(
  path: string,
  body?: object,
  signal?: AbortSignal,
  token = stored(tokenKey),
  method?: 'DELETE',
): Promise<T> {
  if (
    !connected ||
    !/^https?:$/.test(location.protocol) ||
    !/^[a-z0-9][a-z0-9/-]*(?:\?[^#]*)?$/i.test(path)
  )
    throw new Error('Service URL required');
  const form = body instanceof FormData;
  const headers: Record<string, string> = { Accept: 'application/json' };
  if (token) headers.Authorization = 'Bearer ' + token;
  if (body && !form) headers['Content-Type'] = 'application/json';
  const controller = new AbortController();
  const abort = () => controller.abort();
  if (signal?.aborted) abort();
  signal?.addEventListener('abort', abort, { once: true });
  const timer = window.setTimeout(abort, form ? 90000 : 20000);
  try {
    const res = await fetch('/v1/' + path, {
      method: method || (body ? 'POST' : 'GET'),
      body: form ? body : body ? JSON.stringify(body) : undefined,
      headers,
      credentials: 'same-origin',
      mode: 'same-origin',
      cache: 'no-store',
      redirect: 'error',
      referrerPolicy: 'same-origin',
      signal: controller.signal,
    });
    const payload = await res.json();
    if (!res.ok || payload.code !== 0) {
      if (
        res.status === 401 &&
        token &&
        token === stored(tokenKey) &&
        path !== 'identity' &&
        !path.startsWith('auth/')
      ) {
        signOut();
      }
      const fallback =
        res.status === 403
          ? t('common.permissionDenied')
          : t('common.thisRequestWasNotSuccessful');
      const msg =
        res.status >= 500
          ? fallback
          : String(payload.msg || '')
              .replace(/^错误码.*?错误信息\s*[:：]\s*/, '')
              .trim()
              .slice(0, 180) || fallback;
      throw new ApiError(msg, Number(payload.code), res.status);
    }
    if (
      token &&
      ((body &&
        /^(?:admin\/audit|admin\/community\/report|community\/report|user\/(?:chat|avatar|nickname)|community\/profile|post|column|project|course\/comment)(?:[/?]|$)/.test(
          path,
        )) ||
        path.startsWith('user/chat/history?'))
    )
      window.dispatchEvent(new Event('starisle:change'));
    return payload.data as T;
  } finally {
    window.clearTimeout(timer);
    signal?.removeEventListener('abort', abort);
  }
}
export async function readIdentity() {
  try {
    const info = await api<Identity>('identity');
    if (info.user?.id && info.user.id !== workspaceId) {
      leaveSession();
      return;
    }
    if (!info.user?.id && workspaceId) leaveSession();
    session.setIdentity(info);
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) leaveSession();
    session.setIdentity({ permissions: [] }, true);
  }
}
export function verificationPath(next: string) {
  return '/settings?tab=account&verify=' + encodeURIComponent(next);
}

export async function enter(
  token: string,
  next: string,
  signup = false,
  profile?: GitHubProfileDraft,
) {
  const info = await api<Identity>('identity', undefined, undefined, token);
  if (!info.user?.id || !token)
    throw new ApiError(t('common.couldNotVerifyYourAccount'), 0, 401);
  sessionStorage.setItem(tokenKey, token);
  sessionStorage.setItem(accountKey, String(info.user.id));
  const path =
    /^\/(?:home|messages|posts|courses|studio|learn|projects|write|columns|programs|profile|settings|members|points|review|manage)(?:[/?]|$)/.test(
      next,
    )
      ? next
      : '/home';
  if (profile && signup) {
    sessionStorage.setItem(
      githubDraftKey,
      JSON.stringify({
        user: info.user.id,
        profile,
        next: path,
        at: Date.now(),
        signup: true,
      }),
    );
  }
  // Reload to switch the local draft namespace before mounting an authenticated screen.
  const target =
    info.oauth_phone_pending || (signup && info.needs_contact_verification)
      ? verificationPath(profile ? '/settings' : path)
      : profile
        ? '/settings'
        : path;
  history.replaceState(null, '', location.pathname + '#' + target);
  location.reload();
}

let walletSequence = 0;
export async function getWallet(
  action?: 'checkin' | 'personalize' | 'unpersonalize' | 'freeze',
) {
  if (
    !signed.value ||
    identity.value.oauth_phone_pending ||
    !can('post.view') ||
    paying.value
  )
    return;
  if (action) paying.value = true;
  const sequence = ++walletSequence;
  try {
    const next = await api<Points>(
      'community/wallet',
      action ? { action } : undefined,
    );
    if (sequence === walletSequence) wallet.value = next;
    return next;
  } catch (e) {
    notify(problem(e));
  } finally {
    if (action) paying.value = false;
  }
}
export type Card = {
  id: number;
  post_id: number;
  kind: 'project' | 'paper' | 'article' | 'post';
  subject?: number;
  category?: string;
  linked_url?: string;
  project_url?: string;
  following?: boolean;
  author_id: number;
  author: PublicUser;
  title: string;
  summary: string;
  cover: string;
  created_on: number;
  tags: string[];
  preference: number;
  likes: number;
  shares: number;
  comments: number;
  saved: boolean;
  shared: boolean;
  reason: string;
};
export type Feed = { items: Card[]; has_more: boolean; personalized: boolean };
export type Page<T> = { items: T[]; has_more: boolean };
export type ProgramSlot = {
  time: string;
  title: string;
  speaker: string;
  detail: string;
};
export type ProgramImage = { slot: number; url: string };
export type Program = {
  mode: '' | 'online' | 'onsite' | 'hybrid';
  organizer: string;
  audience: string;
  summary: string;
  cover: string;
  images: ProgramImage[];
  agenda: ProgramSlot[];
  more_url: string;
  capacity: number;
  participants: number;
  opens_on: number;
  closes_on: number;
  id: number;
  title: string;
  description: string;
  location: string;
  category: string;
  starts_on: number;
  ends_on: number;
  points: number;
  attended: boolean;
  joined: boolean;
  revision: number;
};
export async function getCourses() {
  const list: Course[] = [];
  for (let page = 1; ; page++) {
    const data = await api<{ list: Course[]; pager: { total_rows: number } }>(
      'course/list?page_size=30&page=' + page,
    );
    list.push(...(data.list || []));
    if (
      !data.list?.length ||
      list.length >= data.pager.total_rows ||
      page >= 40
    )
      break;
  }
  courses.value = list;
}
