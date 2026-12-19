import { createPinia, storeToRefs } from 'pinia';
import { computed } from 'vue';
import { connected } from '../service/env';
import { t } from '../locales';
import { type Pair, type Role } from './types';
import { useWorkspaceStore } from './workspace';

export * from './types';
export const pinia = createPinia();

// API and route guards also read this store before the first component mounts.
const workspace = useWorkspaceStore(pinia);
export const { account, en, toast, storageConflict, storageError } =
  storeToRefs(workspace);
export const { state, language, notify } = workspace;

// Content pairs come from authors and course metadata. Never compile them as
// message syntax or allow their text to become a translation lookup key.
export function localize(pair: Pair) {
  return pair[en.value ? 1 : 0] || pair[en.value ? 0 : 1] || '';
}
export const profileName = (role: Role) =>
  state[role].profile.display ||
  (connected || role === 'member'
    ? t('nav.member')
    : role === 'admin'
      ? 'kiana'
      : t('nav.xingheShen'));
export const profileAvatar = (role: Role) =>
  state[role].profile.photo
    ? 'upload:' + state[role].profile.photo!.id
    : !connected && role === 'student'
      ? 'avatar_xinghe.png'
      : '';
export const name = computed(() =>
  state.role ? profileName(state.role) : t('common.guest'),
);
export const avatar = computed(() =>
  state.role ? profileAvatar(state.role) : '',
);
export const registered = computed(() => !connected && !!state.member.consent);
export const reduced = window.matchMedia('(prefers-reduced-motion: reduce)');
export const prefersReducedMotion = () => !state.motion || reduced.matches;
export function toggle(list: string[], key: string) {
  const i = list.indexOf(key);
  if (i === -1) list.push(key);
  else list.splice(i, 1);
}
export function download(name: string, text: string) {
  const link = document.createElement('a');
  link.href = URL.createObjectURL(
    new Blob([text], { type: 'text/plain;charset=utf-8' }),
  );
  link.download = name;
  link.click();
  window.setTimeout(() => URL.revokeObjectURL(link.href), 2000);
}
export function includes(value: string, query: string) {
  return value.toLowerCase().includes(query.trim().toLowerCase());
}
export const paths = [
  { path: '/home', titleKey: 'common.home', icon: 'house' },
  {
    path: '/programs',
    titleKey: 'common.programs',
    icon: 'calendar-dots',
  },
  { path: '/columns', titleKey: 'nav.stories', icon: 'newspaper' },
  { path: '/projects', titleKey: 'nav.projects', icon: 'stack' },
  { path: '/courses', titleKey: 'common.courses', icon: 'graduation-cap' },
  { path: '/messages', titleKey: 'nav.messages', icon: 'chats-circle' },
  {
    path: '/profile',
    titleKey: 'common.profile',
    icon: 'user-circle',
  },
  { path: '/points', titleKey: 'nav.points', icon: 'coins' },
  { path: '/settings', titleKey: 'common.settings', icon: 'gear' },
];
