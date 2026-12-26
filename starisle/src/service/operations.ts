import { computed, shallowRef } from 'vue';
import { words as w, type Pair, localize } from '../store';
import { t } from '../locales';
import { api, can, identity } from './client';
import { connected } from './env';
export const labels = computed<Record<string, string>>(() => ({
  'post.view': t('identity.readPosts'),
  'post.create': t('identity.createPosts'),
  'column.publish': t('identity.writeArticles'),
  'comment.create': t('identity.comment'),
  'content.upload': t('identity.upload'),
  'image_host.upload': t('identity.hostImages'),
  'content.review': t('identity.reviewContent'),
  'content.manage': t('identity.manageContentAndPrograms'),
  'content.view_private': t('identity.accessPrivateContent'),
  'content.publish_unreviewed': t('identity.exemptFromRoutineManualReview'),
  'audit.view_all': t('identity.viewAllReviews'),
  'user.manage': t('identity.manageAccounts'),
  'identity.manage': t('identity.manageGroups'),
  'course.catalog': t('identity.courseCatalog'),
  'course.view': t('identity.takeCourses'),
  'teacher.contact': t('identity.trustedContact'),
  'course.manage_own': t('identity.manageOwnCourses'),
  'course.manage': t('identity.manageAllCourses'),
  'course.upload': t('identity.uploadCourseMaterial'),
  'message.initiate': t('identity.startMessages'),
  'message.reply': t('identity.replyToMessages'),
  'community.interact': t('identity.participate'),
  'site.manage': t('identity.manageSite'),
  'rewards.manage': t('identity.rewardsAndOrders'),
  'taxonomy.manage': t('identity.categoriesAndTags'),
  'creator.verified': t('identity.verifiedCreator'),
  'profile.edit': t('identity.editProfile'),
}));

// Keep any unfamiliar grants visible in the final section.
export function permissionSections(keys: string[]) {
  const sections = [
    {
      title: t('identity.communityGrants'),
      keys: [
        'post.view',
        'post.create',
        'comment.create',
        'column.publish',
        'content.upload',
        'image_host.upload',
        'profile.edit',
        'community.interact',
        'creator.verified',
      ],
    },
    {
      title: t('identity.courseGrants'),
      keys: [
        'course.catalog',
        'course.view',
        'course.manage',
        'course.manage_own',
        'course.upload',
      ],
    },
    {
      title: t('identity.messageGrants'),
      keys: ['message.initiate', 'message.reply', 'teacher.contact'],
    },
    {
      title: t('identity.reviewGrants'),
      keys: [
        'content.review',
        'audit.view_all',
        'content.manage',
        'content.view_private',
        'content.publish_unreviewed',
      ],
    },
    { title: t('identity.adminGrants'), keys: [] as string[] },
  ];
  const remaining = new Set(keys);
  return sections
    .map(({ title, keys: group }) => ({
      title,
      keys: group.length
        ? group.filter((key) => remaining.delete(key))
        : [...remaining],
    }))
    .filter((s) => s.keys.length);
}
export const permissionHints = computed<Record<string, string>>(() => ({
  'message.initiate': t('identity.initiateHelp'),
  'message.reply': t('identity.replyHelp'),
  'teacher.contact': t('identity.trustedContactHelp'),
  'content.review': t('identity.reviewHelp'),
  'audit.view_all': t('identity.viewAllHelp'),
}));

export const supportsOps = computed(
  () => connected && identity.value.operations === true,
);
export const scopes = computed(() => ({
  subject: t('identity.projectFields'),
  article: t('identity.articleCategories'),
  program: t('identity.programTypes'),
  project_tag: t('identity.projectTags'),
  article_tag: t('identity.articleTags'),
  topic: t('identity.topics'),
  skill: t('identity.toolsSkills'),
  interest: t('common.interests'),
}));
export type Scope = keyof typeof scopes.value;
export type LabelRow = {
  id: number;
  scope: Scope;
  code: string;
  name: string;
  english: string;
  sort: number;
  active: boolean;
  revision: number;
};
export const registry = shallowRef<LabelRow[]>();
export const curated = (scope: Scope) =>
  registry.value?.filter((r) => r.scope === scope && r.active);
export const suggestions = (scope: Scope) =>
  curated(scope)?.map((x) => x.name) || [];
export const pair = (r: LabelRow) => w(r.name, r.english || r.name);
export function named(scope: Scope, code: string | number, fallback?: Pair) {
  const row = registry.value?.find(
    (x) => x.scope === scope && x.code === String(code),
  );
  return row ? pair(row) : fallback || w(String(code), String(code));
}
let request = 0;
export async function loadLabels() {
  const seq = ++request;
  if (
    !supportsOps.value ||
    !['post.view', 'taxonomy.manage', 'content.manage'].some((p) => can(p))
  ) {
    registry.value = undefined;
    return;
  }
  const page = await api<{ items: LabelRow[] }>('community/labels');
  if (request === seq) registry.value = page.items;
}
export const canOperate = computed(() =>
  [
    'identity.manage',
    'user.manage',
    'course.manage',
    'course.manage_own',
    'content.manage',
    'taxonomy.manage',
    'rewards.manage',
  ].some((p) => can(p)),
);
const standardGroups: Record<string, [string, string, string]> = {
  guest: ['游客', '访客', 'Guest'],
  member: ['道友', '普通成员', 'Member'],
  admin: ['管理身份', '管理员', 'Administrator'],
  reviewer: ['审核员', '审核员', 'Reviewer'],
  smoke_writer: ['Author', '投稿作者', 'Author'],
  smoke_creator: ['Certified creator', '认证创作者', 'Verified creator'],
  smoke_review: ['Review', '人工审核', 'Manual review'],
  smoke_site: ['Site', '站点管理', 'Site management'],
  smoke_group: ['Group', '权限组管理', 'Group management'],
  smoke_teacher: ['Teacher', '授课老师', 'Teacher'],
  smoke_exempt: ['Exempt', '常规人工预审豁免', 'Manual review exemption'],
  smoke_read: ['Member', '社区成员', 'Community member'],
  smoke_observer: ['Observer', '审核观察员', 'Review observer'],
  smoke_manager: ['Account admin', '账号管理', 'Account management'],
};
export function groupName(group: { key: string; name: string }) {
  const entry = standardGroups[group.key];
  return entry && group.name === entry[0]
    ? localize([entry[1], entry[2]])
    : group.name;
}
