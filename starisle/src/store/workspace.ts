import { defineStore } from 'pinia';
import { computed, onScopeDispose, reactive, ref, watch } from 'vue';
import type { Edition } from '../data/config';
import { setLocale } from '../locales';
import { connected, workspaceId, storagePrefix } from '../service/env';
import type { Lab, Learner, Role } from './types';

function emptyAccount(): Learner {
  return {
    profile: {},
    watched: {},
    tasks: {},
    downloads: [],
    taskDrafts: {},
    credits: {},
    cards: [],
    scores: {},
    levelRecord: 0,
    streakRecord: 0,
    certificates: {},
    done: [],
    notes: {},
    saved: [],
    joined: [],
    last: {},
    seconds: {},
    follows: [],
    works: [],
    blogs: [],
    posts: [],
    replies: [],
    votes: {},
    liked: [],
    shares: [],
    checkins: {},
    legacyDays: [],
    days: {},
    bio: '',
  };
}
type Workspace = {
  lang: 'zh' | 'en';
  role: Role | null;
  motion: boolean;
  labs: Record<number, Lab[]>;
  editions: Record<number, Edition>;
  rewardsVersion: number;
  eventPoints: Record<string, number>;
  drafts: Record<number, Edition>;
  member: Learner;
  guest: Learner;
  student: Learner;
  admin: Learner;
};

// Preserve the v1 storage schema: drafts, preferences and playback marks belong
// to the current workspace, never to a cross-account Pinia snapshot.
export const useWorkspaceStore = defineStore('workspace', () => {
  const key = connected
    ? storagePrefix + 'workspace.v1.' + workspaceId
    : 'starisle.preview.v1';
  const storageError = ref(false);
  const storageConflict = ref(false);
  let lastStored: string | null = null;
  let readable = true;
  function restoreAccount(saved?: Partial<Learner>): Learner {
    const result = { ...emptyAccount(), ...saved };
    // Only profiles that actually used the previous streak system need a one-time import.
    if (
      saved &&
      !saved.checkins &&
      (saved.streakRecord ||
        saved.cards?.length ||
        Object.keys(saved.days || {}).length)
    ) {
      result.legacyDays = null;
    }
    return result;
  }
  function load(): Workspace {
    const initial: Workspace = {
      lang: 'zh',
      role: null,
      motion: true,
      labs: {},
      editions: {},
      rewardsVersion: 2,
      eventPoints: { 'event-1': 150, 'event-2': 60, 'hackathon-review': 100 },
      member: emptyAccount(),
      drafts: {},
      guest: emptyAccount(),
      student: emptyAccount(),
      admin: emptyAccount(),
    };
    try {
      lastStored = localStorage.getItem(key);
      if (lastStored === null) return initial;
      const saved = JSON.parse(lastStored);
      if (
        saved?.admin &&
        saved.student &&
        saved.labs &&
        [null, 'student', 'admin', 'member'].includes(saved.role)
      )
        return {
          ...initial,
          ...saved,
          eventPoints: Object.fromEntries(
            Object.entries({
              ...initial.eventPoints,
              ...saved.eventPoints,
            }).map(([id, value]) => {
              const prior: Record<string, number> = {
                'event-1': 30,
                'event-2': 10,
                'hackathon-review': 20,
              };
              return [
                id,
                !saved.rewardsVersion && prior[id] === value
                  ? initial.eventPoints[id]
                  : value,
              ];
            }),
          ),
          rewardsVersion: 2,
          member: restoreAccount(saved.member),
          guest: restoreAccount(saved.guest),
          student: restoreAccount(saved.student),
          admin: restoreAccount(saved.admin),
        };
      throw Error('Unknown workspace record');
    } catch {
      // A malformed record may still contain valuable notes. Never replace it with the empty defaults.
      storageError.value = true;
      readable = false;
    }
    return initial;
  }
  const state = reactive(load());
  if (connected) state.role = null;
  watch(state, () => {
    if (!readable || storageConflict.value) return;
    try {
      // Do not silently overwrite another tab's newer work with an older preview session.
      if (localStorage.getItem(key) !== lastStored) {
        storageConflict.value = true;
        storageError.value = true;
        return;
      }
      const next = JSON.stringify(state);
      localStorage.setItem(key, next);
      lastStored = next;
      storageError.value = false;
    } catch {
      storageError.value = true;
    }
  });
  const account = computed(() => state[state.role || 'guest']);

  const en = computed(() => state.lang === 'en');
  watch(
    () => state.lang,
    (lang) => setLocale(lang === 'zh' ? 'zh-CN' : 'en'),
    { immediate: true, flush: 'sync' },
  );
  function language() {
    state.lang = en.value ? 'zh' : 'en';
  }
  const toast = ref('');
  let timer: number;
  function notify(message: string) {
    toast.value = message;
    window.clearTimeout(timer);
    timer = window.setTimeout(() => {
      toast.value = '';
    }, 2700);
  }

  onScopeDispose(() => window.clearTimeout(timer));
  return {
    state,
    account,
    en,
    language,
    toast,
    notify,
    storageConflict,
    storageError,
  };
});
