import { connected } from '../service/env';
import { canManageCourses } from '../service/library';
import { computed } from 'vue';
import { state, account, type Role, type Profile, localize } from '../store';
import { t } from '../locales';
import { localRoles, localPerson } from './people';
import { stream, excerpt } from './feed';

export const defaultHandle = (r: Role) =>
  connected
    ? ''
    : { student: 'xinghe', admin: 'kiana', member: 'star-member' }[r];
export const handleFor = (r: Role) =>
  state[r].profile.handle || defaultHandle(r);
export const localRoleFor = (id: number) =>
  localRoles.value.find((r) => localPerson(r).id === id);
export const memberPath = (id: number) =>
  Number.isSafeInteger(id) && (id > 0 || (id === -1 && localRoleFor(id)))
    ? '/members/' + id
    : '';
export function portfolio(r: Role) {
  return portfolioFor(localPerson(r).id);
}
export function portfolioFor(id: number) {
  return stream.value
    .filter(
      (item) =>
        item.person.id === id &&
        (item.kind === 'work' || item.kind === 'story') &&
        item.url,
    )
    .map((item) => ({
      title: item.title,
      label: item.label,
      path: item.url!,
      item,
    }));
}
type DraftRow = {
  title: string;
  label: string;
  path: string;
  icon: string;
  updated?: number;
  attachments?: number;
};
export const drafts = computed(() => {
  if (!state.role) return [];
  const rows: DraftRow[] = [];
  const {
    articleDraft: article,
    workDraft: work,
    postDraft: post,
  } = account.value;
  if (article)
    rows.push({
      title:
        article.title.trim() ||
        excerpt(article.body).slice(0, 80) ||
        t('user.untitledStory'),
      label: t('common.story'),
      path: '/write',
      icon: 'note-pencil',
      updated: article.updated,
      attachments: article.assets?.length,
    });
  if (work)
    rows.push({
      title:
        work.title.trim() ||
        work.summary?.trim() ||
        excerpt(work.body).slice(0, 80) ||
        work.github ||
        work.url ||
        t('user.untitledWork'),
      label: work.type === 'paper' ? t('common.paper') : t('common.project'),
      path: '/projects/new',
      icon: work.type === 'paper' ? 'file-text' : 'cube',
      updated: work.updated,
      attachments: work.assets?.length,
    });
  if (post && (post.body.trim() || post.topic.trim() || post.attachment))
    rows.push({
      title:
        post.body.trim().slice(0, 80) ||
        post.topic ||
        t('user.unpublishedPost'),
      label: t('common.post'),
      path: '/home?new=1',
      icon: 'chat-circle-text',
      updated: post.updated,
    });
  if (connected ? canManageCourses.value : state.role === 'admin')
    for (const { course } of Object.values(state.drafts))
      rows.push({
        title: localize(course.title) || t('user.untitledCourse'),
        label: t('common.course'),
        path: course.id === -1 ? '/studio/new' : '/studio/' + course.id,
        icon: 'graduation-cap',
      });
  return rows.sort((a, b) => (b.updated || 0) - (a.updated || 0));
});
export function profileLink(value?: string) {
  if (!value) return;
  try {
    const u = new URL(value);
    if (
      u.protocol === 'https:' &&
      !u.username &&
      !u.password &&
      u.hostname.includes('.') &&
      !/^(localhost\.|127\.|10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/i.test(
        u.hostname,
      )
    )
      return u;
  } catch {
    return;
  }
}
export function linksFor(p: Profile) {
  return [
    p.github ? 'https://github.com/' + encodeURIComponent(p.github) : '',
    p.website,
    p.other,
  ]
    .map((x, i) => {
      const u = profileLink(x);
      return u
        ? {
            url: u.href,
            label:
              i === 0
                ? 'GitHub · ' + p.github
                : u.hostname.replace(/^www\./, ''),
            icon: i === 0 ? 'github-logo' : 'link-simple',
          }
        : undefined;
    })
    .filter((link) => !!link);
}
export const tags = (s: string) => [
  ...new Set(
    s
      .split(/[,，、\n]/)
      .map((x) => x.trim())
      .filter(Boolean),
  ),
];
export function profileProblem(p: Profile, role: Role) {
  if (
    !connected &&
    (!p.handle || !/^[a-z0-9](?:[a-z0-9_-]{1,22}[a-z0-9])$/i.test(p.handle))
  )
    return t('user.use324LettersNumbersDashesOr');
  if (
    !connected &&
    (['student', 'admin', 'member'] as Role[]).some(
      (r) =>
        r !== role &&
        [handleFor(r), defaultHandle(r)].includes(p.handle!.toLowerCase()),
    )
  )
    return t('user.anotherProfileUsesThisUsername');
  if (
    p.github &&
    !/^(?!.*--)[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/i.test(p.github)
  )
    return t('user.useGithubUsernameWithoutUrl');
  if ([p.website, p.other].some((url) => url && !profileLink(url)))
    return t('user.useCompletePublicHttpsUrls');
  if (
    [p.interests, p.skills].some(
      (a) => a && (a.length > 8 || a.some((x) => Array.from(x).length > 24)),
    )
  )
    return t('user.enterUp8TagsPerGroupAnd');
  return '';
}
