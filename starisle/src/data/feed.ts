import { computed } from 'vue';
import {
  account,
  state,
  includes,
  type Message,
  type Comment,
  localize,
} from '../store';
import { t } from '../locales';
import { catalog, type Person } from './catalog';
import { viewer, localRoles, localPerson } from './people';
import { entries, labelFor, subjects } from './projects';
import { reading } from './stories';
import { courses, classroom, units } from './courses';
import { programs, calendarDate } from './programs';

import type { Card } from '../service/client';
export type FeedItem = {
  remote?: Card;
  key: string;
  kind: 'work' | 'story' | 'post' | 'course' | 'program';
  workType?: 'project' | 'paper';
  label: string;
  title: string;
  body: string;
  url?: string;
  date: string;
  created: number;
  person: Person;
  images: string[];
  tags: string[];
  local?: boolean;
  postId?: number;
  courseId?: number;
  attachment?: string;
  likes: number;
  comments: number;
  activity?: Comment;
  ownerCopy?: import('../service/useDashboard').OwnPost;
  response?: import('../service/useDashboard').Activity;
  linked?: Pick<FeedItem, 'title' | 'images' | 'url'>;
};

export function cleanText(s: string) {
  return s
    .replace(/^#{1,6}\s+/gm, '')
    .replace(/\*\*|__|\x60/g, '')
    .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
    .replace(/\s*#[^\s#，。！？]+(?=\s|$)/gu, ' ')
    .trim();
}
export const excerpt = (s: string) => cleanText(s).replace(/\n+/g, ' ');
export const hashtag = (s: string) =>
  s
    .trim()
    .replace(/^[#＃\s]+/, '')
    .trim()
    .slice(0, 28);
function tagsIn(body: string) {
  return Array.from(
    body.matchAll(/(?:^|\s)[#＃]([^\s，。！？、#＃,!.?;；]{1,28})/gu),
    (match) => match[1],
  );
}
export const uniqueTags = (xs: string[]) => [
  ...new Set(xs.map(hashtag).filter(Boolean)),
];
const postLabels = () => t('common.post');
function localPost(msg: Message, person: Person): FeedItem {
  return {
    kind: 'post',
    label: postLabels(),
    key: 'post/' + msg.id,
    title: '',
    date: '',
    created: msg.created,
    body: msg.body,
    tags: uniqueTags([msg.topic, ...tagsIn(msg.body)]),
    person,
    images: [],
    attachment: msg.attachment,
    local: true,
    likes: 0,
    comments: 0,
  };
}

export const stream = computed<FeedItem[]>(() => {
  const posts = new Map(catalog.value.posts.map((x) => [x.id, x]));
  const paired = new Set(entries.value.map((e) => e.postId).filter(Boolean));
  function stats(id?: number) {
    const post = id && posts.get(id);
    return {
      postId: id,
      likes: post ? post.upvote_count || 0 : 0,
      comments: post ? post.comment_count || 0 : 0,
    };
  }
  const work = entries.value.map(
    (e): FeedItem => ({
      key: 'work/' + e.id,
      kind: 'work',
      workType: e.type === 'paper' ? 'paper' : 'project',
      label: labelFor(e),
      title: localize(e.title),
      body: localize(e.summary),
      date: e.date,
      created: e.created,
      url: '/projects/' + e.id,
      person: e.person,
      local: e.local,
      images: e.images,
      tags: uniqueTags([
        ...e.tags,
        e.subject ? subjects[e.subject]?.[0] || '' : '',
        e.type === 'project' ? '项目' : '论文',
      ]),
      courseId: e.courseId,
      ...stats(e.postId),
    }),
  );
  const stories = reading.value
    .filter((s) => !s.postId || !paired.has(s.postId))
    .map((s): FeedItem => {
      const isPost = s.kind === 'post';
      return {
        key: 'story/' + s.id,
        kind: isPost ? 'post' : 'story',
        label: isPost ? postLabels() : t('common.story'),
        title: isPost ? '' : localize(s.title),
        url: isPost ? undefined : '/columns/' + s.id,
        body: isPost ? s.body : localize(s.intro),
        date: s.date,
        created: s.created,
        person: s.person,
        images: s.images,
        local: s.local,
        attachment: s.link?.startsWith('/projects/')
          ? 'work/' + s.link.split('/')[2]
          : undefined,
        tags: uniqueTags([...s.tags, ...tagsIn(s.body)]),
        ...stats(s.postId),
      };
    });
  const messages = localRoles.value.flatMap((role) =>
    state[role].posts.map((p) => localPost(p, localPerson(role))),
  );
  return [...messages, ...work, ...stories].sort(
    (a, b) => b.created - a.created,
  );
});
export const classroomThreads = computed<FeedItem[]>(() =>
  courses.flatMap((c) =>
    units(c).map(
      (unit): FeedItem => ({
        kind: 'course',
        key: 'unit/' + c.id + '/' + unit.id,
        label: t('home.lessonDiscussion'),
        url: '/learn/' + c.id + '/' + unit.id,
        title: localize(c.title) + ' · ' + localize(unit.title),
        body: '',
        person: {
          name: localize(c.teacher),
          avatar: c.face,
          id: c.teacherId,
          badge: c.teacherBadge,
        },
        date: '',
        created: 0,
        images: [],
        tags: [],
        likes: 0,
        comments: 0,
        courseId: c.id,
      }),
    ),
  ),
);
export const itemMap = computed(
  () =>
    new Map(
      [...stream.value, ...classroomThreads.value].map((row) => [row.key, row]),
    ),
);
// Personal history references the original conversation. Comments do not create public posts.
export const myActivity = computed<FeedItem[]>(() => {
  const comments = account.value.replies.map((entry): FeedItem => {
    const target = itemMap.value.get(entry.key);
    return {
      key: 'comment/' + entry.id,
      kind: 'post',
      label: entry.replyTo ? t('common.reply') : t('common.comment'),
      title:
        target?.title ||
        (target
          ? excerpt(target.body).slice(0, 80)
          : t('home.originalUnavailable')),
      body: entry.body,
      activity: entry,
      date: '',
      created: entry.created,
      person: viewer.value,
      images: [],
      tags: [],
      local: true,
      likes: 0,
      comments: 0,
    };
  });
  return [...comments.reverse(), ...stream.value.filter(isMine)].sort(
    (a, b) => b.created - a.created,
  );
});
export const resources = computed<FeedItem[]>(() => [
  ...courses.map(
    (c): FeedItem => ({
      key: 'course/' + c.id,
      kind: 'course',
      label: t('common.course'),
      url: classroom(c),
      title: localize(c.title),
      body: localize(c.lead),
      person: {
        id: c.teacherId,
        name: localize(c.teacher),
        avatar: c.face,
        badge:
          catalog.value.courses.find((a) => a.id === c.id)?.teacher.badge || '',
      },
      tags: [localize(c.topic)],
      images: c.cover ? [c.cover] : [],
      date: '',
      created: 0,
      likes: 0,
      comments: 0,
    }),
  ),
  ...programs.map(
    (p): FeedItem => ({
      key: 'program/' + p.id,
      kind: 'program',
      label: t('home.program'),
      url: '/programs/' + p.id,
      title: localize(p.title),
      body: localize(p.summary),
      person: p.person || {
        id: 0,
        name: localize(p.location),
        avatar: '',
        badge: '',
      },
      tags: [localize(p.format)],
      images: [],
      date: calendarDate(p.starts),
      created: 0,
      likes: 0,
      comments: 0,
    }),
  ),
]);
export const topics = computed(() => {
  const map = new Map<string, number>();
  for (const item of stream.value)
    for (const tag of item.tags) map.set(tag, (map.get(tag) || 0) + 1);
  return [...map.keys()].sort((a, b) => map.get(b)! - map.get(a)!);
});
export const reactions = computed(() => {
  const result = new Map<string, number>();
  for (const r of localRoles.value) {
    for (const v of state[r].replies)
      result.set(v.key, (result.get(v.key) || 0) + 1);
  }
  return result;
});
export function countLikes(item: FeedItem) {
  return (
    item.remote?.likes ??
    item.likes +
      localRoles.value.filter((r) => state[r].liked.includes(item.key)).length
  );
}
export function countReplies(item: FeedItem) {
  return (
    item.remote?.comments ??
    item.comments + (reactions.value.get(item.key) || 0)
  );
}
export function countShares(item: FeedItem) {
  return (
    item.remote?.shares ??
    localRoles.value.filter((r) => state[r].shares.includes(item.key)).length
  );
}
export function recordShare(item: FeedItem) {
  if (
    !state.role ||
    !item.url ||
    (item.kind !== 'story' && item.kind !== 'work')
  )
    return;
  if (!account.value.shares.includes(item.key))
    account.value.shares.push(item.key);
}
export const matches = (item: FeedItem, q: string) =>
  includes(
    [item.title, item.body, item.person.name, item.label, ...item.tags].join(
      ' ',
    ),
    q.replace(/^[#＃]/, ''),
  );
export const isMine = (item: FeedItem) => item.person.id === viewer.value.id;
export const isFollowed = (item: FeedItem) =>
  account.value.follows.includes(item.key) ||
  (!!item.attachment && account.value.follows.includes(item.attachment));

export function recommendations(rows: FeedItem[], today: number) {
  const { recentCourse, liked, saved, follows } = account.value;
  const personal = account.value.profile.personalized !== false;
  const signals = new Set(personal ? [...liked, ...saved, ...follows] : []);
  const weights = new Map<string, number>();
  for (const row of rows) {
    if (!signals.has(row.key)) continue;
    for (const tag of row.tags)
      weights.set(tag, Math.min(3, (weights.get(tag) || 0) + 1));
  }
  const score = (item: FeedItem) => {
    const age = Math.max(0, (today - item.created) / 86400000);
    const interest = Math.min(
      4,
      item.tags.reduce((n, x) => n + (weights.get(x) || 0), 0),
    );
    const course =
      personal && recentCourse && item.courseId === recentCourse ? 5 : 0;
    const active = item.likes + item.comments * 1.5;
    return (
      9 * Math.exp(-age / 15) +
      4.5 * Math.log1p(active) +
      interest * 1.8 +
      course +
      (personal && isFollowed(item) ? 7 : 0) +
      (item.images.length ? 4 : 0) +
      (item.kind !== 'post' ? 1.5 : 0)
    );
  };
  const newPosts = rows.filter((x) => x.local && today - x.created < 86400000);
  const fresh = new Set(newPosts.map((x) => x.key));
  const ranked = rows
    .filter((row) => !fresh.has(row.key))
    .map((item) => ({ item, score: score(item) }))
    .sort((a, b) => b.score - a.score);
  const output = [...newPosts];
  // Vary the author, topic and form, and avoid showing two copies of one image together.
  const rhythm = [
    'work',
    'post',
    'media',
    'daily',
    'media',
    'work',
    'story',
    'media',
    'work',
    'post',
    'media',
    'story',
  ];
  for (let i = 0; ranked.length && i < 40; i++) {
    const recent = output.slice(-6);
    const media = output
      .slice(-14)
      .map((r) => r.images[0])
      .filter(Boolean);
    const preference = rhythm[i % rhythm.length];
    let best = -Infinity,
      at = 0;
    for (const [n, { item: x, score: s }] of ranked.entries()) {
      const match =
        preference === 'daily'
          ? x.tags.includes('日常') && !x.images.length
          : preference === 'media'
            ? x.images.length > 0
            : preference === x.kind &&
              (preference === 'work' ? x.images.length > 0 : !x.images.length);
      const value =
        s +
        (match ? 9 : 0) -
        (recent.some((r) => r.person.id === x.person.id) ? 8 : 0) -
        (media.includes(x.images[0]) ? 20 : 0) -
        (recent.slice(-2).some((r) => x.tags[0] && x.tags[0] === r.tags[0])
          ? 6
          : 0);
      if (value > best) {
        best = value;
        at = n;
      }
    }
    output.push(ranked.splice(at, 1)[0].item);
  }
  return [...output, ...ranked.map((x) => x.item)];
}
