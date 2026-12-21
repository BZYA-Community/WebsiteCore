import { defineStore } from 'pinia';
import { shallowRef, computed, ref } from 'vue';
import { user, type Person } from '../data/catalog';
import { workspaceId } from '../service/env';
import { useWorkspaceStore } from './workspace';

export type PublicUser = NonNullable<Parameters<typeof user>[0]>;
export type Identity = {
  identity_owner?: boolean;
  can_manage_badges?: boolean;
  operations?: boolean;
  needs_contact_verification?: boolean;
  oauth_phone_pending?: boolean;
  user?: PublicUser;
  permissions: string[];
};
export type Points = {
  balance: number;
  earned: number;
  level: number;
  thresholds: number[];
  record: number;
  checked: boolean;
  streak: number;
  freezes: number;
  longest: number;
  total_checkins?: number;
  personalized: boolean;
  activity: { day_no: number; frozen: boolean; streak: number }[];
  entries: {
    kind: string;
    reason: string;
    source_id: number;
    title: string;
    amount: number;
    created_on: number;
  }[];
};
export type Shelf = {
  lessons: number;
  started: boolean;
  saved: boolean;
  last_lesson_id: number;
  passed: number;
  has_final: boolean;
  completed: boolean;
  certificate: boolean;
};
export type Course = {
  has_course_video?: boolean;
  shelf?: Shelf;
  id: number;
  title: string;
  teacher: PublicUser;
  teacher_id: number;
  intro: string;
  teacher_intro: string;
  group_id: number;
  group_name: string;
  cover: string;
};

// Server-owned data is never serialized with drafts. Authorization is still
// checked by the server on every request; the selectors drive the UI only.
export const useUserStore = defineStore('user', () => {
  const workspace = useWorkspaceStore();
  const identity = shallowRef<Identity>({ permissions: [] });
  const me = computed<Person>(() => user(identity.value.user));
  const can = (...grants: string[]) =>
    grants.every((g) => identity.value.permissions.includes(g));
  const signed = computed(() => !!me.value.id && me.value.id === workspaceId);
  const offline = ref(false);
  const canReview = computed(
    () =>
      can('audit.view_all') || can('content.review') || can('content.manage'),
  );
  const canCreateWork = computed(() => can('post.create', 'content.upload'));

  const wallet = shallowRef<Points>();
  const paying = ref(false);
  const courses = shallowRef<Course[]>([]);

  function setIdentity(info: Identity, unavailable = false) {
    identity.value = info;
    offline.value = unavailable;
    workspace.state.role = signed.value ? 'member' : null;
    if (workspace.state.role)
      workspace.state.member.profile.display = me.value.name;
  }

  return {
    identity,
    me,
    can,
    signed,
    offline,
    canReview,
    canCreateWork,
    wallet,
    paying,
    courses,
    setIdentity,
  };
});
