import { avatarSource, connected, sameOriginMedia } from '../service/env';
import { ref, shallowRef, shallowReactive, watch } from 'vue';
import snapshot from './library.json';
import files from './assets.json';

// Shared by the offline preview and WebsiteCore. The service build has no
// fixture records, so its types must not depend on the first example row.
export type BadgeStyle = {
  label: string;
  color: string;
  priority: number;
  hidden?: boolean;
};
export type Person = {
  contactRole?: 'admin' | 'teacher' | 'contact';
  id: number;
  badge: string;
  name: string;
  avatar: string;
};
export type CourseRecord = {
  id: number;
  title: string;
  intro: string;
  teacher_intro: string;
  group_id: number;
  group_name: string;
  teacher: Person;
  cover: string;
  lessons: { title: string; intro: string }[];
};
export type ProjectRecord = {
  id: number;
  title: string;
  intro: string;
  tags: string[];
  url: string;
  created_on: number;
  follow_count: number;
  post_id: number;
  images: string[];
  creator: Person;
  members: Person[];
};
export type ColumnRecord = {
  id: number;
  title: string;
  body: string;
  summary: string;
  official: boolean;
  published_on: number;
  author: Person;
  images: string[];
};
export type EventRecord = {
  id: number;
  title: string;
  kind: string;
  summary: string;
  location: string;
  body: string;
  starts_on: number;
  ends_on: number;
  cover: string;
};
export type PostRecord = {
  id: number;
  created_on: number;
  comment_count: number;
  upvote_count: number;
  body: string;
  author: Person;
  images: string[];
  tags: string[];
};
export type Catalog = {
  courses: CourseRecord[];
  projects: ProjectRecord[];
  columns: ColumnRecord[];
  events: EventRecord[];
  posts: PostRecord[];
};
const initial: Catalog = snapshot;
export const catalog = shallowRef<Catalog>(initial);
export const syncState = ref<'snapshot' | 'loading' | 'live' | 'unavailable'>(
  'snapshot',
);
export const localPreview =
  location.protocol === 'file:' &&
  !!document.querySelector('meta[name="starisle-source"][content="local"]');
export const day = (seconds: number) =>
  new Date(seconds * 1000 + 28800000).toISOString().slice(0, 10);
export function derive<T>(make: (data: Catalog) => T[]) {
  const rows = shallowReactive(make(catalog.value));
  watch(
    catalog,
    (data) => {
      rows.splice(0, rows.length, ...make(data));
    },
    { flush: 'sync' },
  );
  return rows;
}

// Only media with a verified local original can appear. Remote illustrations and
// unknown uploads are never loaded, even if somebody edits a post after export.
const paths: Record<string, string> = files.paths;
function image(raw: unknown): string {
  if (connected) return sameOriginMedia(raw);
  if (typeof raw !== 'string' || !raw) return '';
  try {
    const url = new URL(raw, 'http://127.0.0.1:8008');
    return ['127.0.0.1', 'localhost'].includes(url.hostname) &&
      Object.hasOwn(paths, url.pathname)
      ? paths[url.pathname]
      : '';
  } catch {
    return '';
  }
}
type RawPerson = {
  id?: number;
  nickname?: string;
  username?: string;
  avatar?: string;
  roles?: string[] | string;
  role?: string;
  badge?: string;
  badge_style?: BadgeStyle;
  identity?: string;
  community_role?: 'admin' | 'teacher' | 'contact';
  is_admin?: boolean;
  is_operator?: boolean;
  is_teacher?: boolean;
  is_verified?: boolean;
  is_verified_creator?: boolean;
};
// One seal per account. The ordering of roles in the API must not change the displayed identity.
const seals = [
  ['admin', ['admin', 'administrator', 'operator', '管理员', '课程管理员']],
  ['teacher', ['teacher', 'instructor', '老师', '教师']],
  [
    'verified',
    [
      'verified',
      'verified_creator',
      'excellent_author',
      'verified_author',
      'author',
      '优秀作者',
      '认证作者',
      '认证创作者',
    ],
  ],
] as const;
// Keep the existing one-string badge interface of course cards and profiles.
// CSS receives only a validated 6-digit color. The name is rendered as text.
const customSeal = /^#[0-9A-Fa-f]{6}:(.{1,24})$/u;
export function badgeToken(style?: BadgeStyle) {
  if (!style || style.hidden) return '';
  const token = style.color + ':' + style.label;
  return customSeal.test(token) ? token : '';
}
export function primaryBadge(...values: unknown[]) {
  const custom = values.find(
    (v): v is string => typeof v === 'string' && customSeal.test(v),
  );
  if (custom) return custom;
  const names = new Set(
    values.flatMap((name) =>
      typeof name === 'string' ? name.toLowerCase().split(/[\s,，、|/]+/u) : [],
    ),
  );
  return (
    seals.find(([, types]) => types.some((type) => names.has(type)))?.[0] || ''
  );
}
export const user = (value?: RawPerson): Person => {
  const badge = connected
    ? value?.badge_style
      ? badgeToken(value.badge_style)
      : primaryBadge(
          value?.badge,
          value?.community_role,
          (value?.is_admin || value?.is_operator) && 'admin',
        )
    : primaryBadge(
        ...(Array.isArray(value?.roles) ? value.roles : [value?.roles]),
        value?.community_role,
        value?.role,
        value?.identity,
        value?.badge,
        (value?.is_admin || value?.is_operator) && 'admin',
        value?.is_teacher && 'teacher',
        (value?.is_verified || value?.is_verified_creator) && 'verified',
      );
  return {
    id: value?.id || 0,
    contactRole: value?.community_role,
    name: value?.nickname || value?.username || '',
    avatar: connected ? avatarSource(value?.avatar) : image(value?.avatar),
    badge,
  };
};
type RecordWithImages = {
  images?: string[];
  cover?: string;
  attachments?: { type: number; content: string }[];
};
type WebCourse = Omit<CourseRecord, 'teacher' | 'lessons'> & {
  teacher?: RawPerson;
};
type WebProject = Omit<ProjectRecord, 'creator' | 'members'> & {
  creator: RawPerson;
  members?: { user: RawPerson }[];
};
type WebColumn = Omit<ColumnRecord, 'author' | 'images'> &
  RecordWithImages & { blocked?: boolean; kind: string; user: RawPerson };
type WebPost = Omit<PostRecord, 'body' | 'author' | 'images' | 'tags'> & {
  tags: Record<string, number>;
  visibility: number;
  audit_status: number;
  user: RawPerson;
  contents: { type: number; content: string }[];
};

export async function refreshCatalog() {
  if (!localPreview || syncState.value === 'loading' || !navigator.onLine)
    return;
  syncState.value = 'loading';
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 4500);
  async function read<T>(route: string): Promise<T> {
    const response = await fetch('http://127.0.0.1:8008/v1/' + route, {
      method: 'GET',
      credentials: 'omit',
      redirect: 'error',
      referrerPolicy: 'no-referrer',
      signal: controller.signal,
    });
    if (!response.ok) throw new Error('Local preview unavailable');
    const result = await response.json();
    if (result.code !== 0 || !result.data)
      throw new Error('Local response unavailable');
    return result.data as T;
  }
  async function list<T>(route: string) {
    const rows: T[] = [];
    for (let page = 1; page <= 20; page++) {
      const data = await read<{
        list?: T[];
        items?: T[];
        total?: number;
        pager?: { total_rows: number };
      }>(
        route +
          (route.includes('?') ? '&' : '?') +
          'page=' +
          page +
          '&page_size=50',
      );
      const items = data.list || data.items || [];
      rows.push(...items);
      if (
        !items.length ||
        rows.length >= (data.total ?? data.pager?.total_rows ?? rows.length)
      )
        return rows;
    }
    throw new Error('Catalog is larger than the local preview limit');
  }
  try {
    const [courses, projects, articles, upcoming, past, posts] =
      await Promise.all([
        list<WebCourse>('course/list'),
        list<WebProject>('projects'),
        list<WebColumn>('columns'),
        list<EventRecord & { cancelled: boolean }>('events?past=false'),
        list<EventRecord & { cancelled: boolean }>('events?past=true'),
        list<WebPost>('posts?style=newest'),
      ]);
    const columns = await Promise.all(
      articles
        .filter((a) => a.kind === 'article' && !a.blocked)
        .map(async (a) => {
          const { item: x } = await read<{ item: WebColumn }>(
            'column?id=' + Number(a.id),
          );
          const images = [
            x.cover,
            ...(x.attachments || [])
              .filter((m) => m.type === 3)
              .map((m) => m.content),
          ]
            .map(image)
            .filter(Boolean);
          return {
            id: x.id,
            title: x.title,
            summary: x.summary || '',
            body: x.body || '',
            published_on: x.published_on,
            official: !!x.official,
            images,
            author: user(x.user || a.user),
          };
        }),
    );
    const events = await Promise.all(
      [...upcoming, ...past]
        .filter((x) => !x.cancelled)
        .map(async (e) => {
          const { item: x } = await read<{ item: EventRecord }>(
            'event?id=' + Number(e.id),
          );
          return {
            id: x.id,
            title: x.title,
            summary: x.summary || '',
            body: x.body || '',
            kind: x.kind,
            location: x.location,
            starts_on: x.starts_on,
            ends_on: x.ends_on,
            cover: image(x.cover),
          };
        }),
    );
    const result: Catalog = {
      events,
      columns,
      courses: courses.map((c) => ({
        id: c.id,
        title: c.title,
        intro: c.intro,
        teacher_intro: c.teacher_intro,
        group_id: c.group_id,
        group_name: c.group_name,
        teacher: user(c.teacher),
        cover: image(c.cover),
        lessons:
          initial.courses.find((l) => l.id === c.id && l.title === c.title)
            ?.lessons || [],
      })),
      projects: projects.map((p) => ({
        id: p.id,
        title: p.title,
        intro: p.intro || '',
        tags: p.tags || [],
        url: p.url || '',
        created_on: p.created_on,
        follow_count: p.follow_count,
        post_id: p.post_id,
        creator: user(p.creator),
        images: (p.images || []).map(image).filter(Boolean),
        members: (p.members || []).map((m) => user(m.user)),
      })),
      posts: posts
        .filter((p) => p.visibility === 0 && p.audit_status === 1)
        .map((p) => ({
          id: p.id,
          created_on: p.created_on,
          author: user(p.user),
          tags: Object.keys(p.tags || {}).filter(Boolean),
          comment_count: p.comment_count,
          upvote_count: p.upvote_count,
          body: (p.contents || [])
            .filter((c) => [1, 2, 9].includes(c.type))
            .map((c) => c.content)
            .join('\n')
            .trim(),
          images: (p.contents || [])
            .filter((c) => c.type === 3)
            .map((c) => image(c.content))
            .filter(Boolean),
        }))
        .filter(
          (p) => p.body.length > 0 && (p.body.length >= 12 || p.tags.length),
        ),
    };
    catalog.value = result;
    syncState.value = 'live';
  } catch {
    syncState.value = 'unavailable';
  } finally {
    clearTimeout(timer);
  }
}
