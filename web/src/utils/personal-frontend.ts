import { PostItemTypeEnum } from '@/utils/IEnum';

const browseRoutes = {
  posts: { path: '/v1/posts', kind: 'posts', list: true, key: 'list' },
  projects: { path: '/v1/projects', kind: 'projects', list: true, key: 'list' },
  courses: { path: '/v1/course/list', kind: 'courses', list: true, key: 'list' },
  columns: { path: '/v1/columns', kind: 'columns', list: true, key: 'items' },
  post: { path: '/v1/post', kind: 'posts', list: false, key: '' },
  project: { path: '/v1/project', kind: 'projects', list: false, key: 'project' },
  course: { path: '/v1/course', kind: 'courses', list: false, key: 'course' },
  column: { path: '/v1/column', kind: 'columns', list: false, key: 'item' },
} as const;

type Section = typeof browseRoutes[keyof typeof browseRoutes]['kind'];
export type FrontendSections = Record<Section, boolean>;
type DataRow = Record<string, unknown>;

export function frontendRecord(value: unknown): DataRow {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as DataRow : {};
}

export function frontendID(value: unknown) {
  return typeof value === 'number' && Number.isSafeInteger(value) && value > 0 ? value : undefined;
}

function text(value: unknown, limit: number) {
  return typeof value === 'string' ? value.trim().slice(0, limit) : '';
}

function publicItem(value: unknown, kind: Section, detail = false) {
  const row = frontendRecord(value);
  const id = frontendID(row.id);
  if (!id) return undefined;
  const maxSummary = detail ? 12000 : 420;
  const parts = Array.isArray(row.contents) ? row.contents.map(frontendRecord) : [];
  const postTitle = kind === 'posts' ? parts.find((part) => part.type === PostItemTypeEnum.TITLE)?.content : undefined;
  const postText = kind === 'posts' ? parts
    .filter((part) => part.type === PostItemTypeEnum.TEXT || part.type === PostItemTypeEnum.MARKDOWN)
    .map((part) => text(part.content, maxSummary))
    .join('\n') : '';
  const author = frontendRecord(row.user ?? row.teacher ?? row.creator);
  const summary = text(postText || (detail ? row.body : undefined) || row.summary || row.intro, maxSummary);
  // Repository descriptions are escaped for the native Markdown renderer.
  const displaySummary = kind === 'projects'
    ? summary.replace(/\\([^\r\n])/g, (escaped, char: string) =>
      '\\`*_{}[]<>()#+-.!|:$~'.includes(char) ? char : escaped)
    : summary;
  return {
    id,
    title: text(postTitle ?? row.title, 180),
    summary: displaySummary,
    author: text(author.nickname, 80) || text(author.username, 80),
    created_on: frontendID(row.created_on ?? row.published_on) ?? 0,
    likes: typeof row.upvote_count === 'number' ? row.upvote_count : undefined,
    comments: typeof row.comment_count === 'number' ? row.comment_count : undefined,
  };
}

export async function readPublicFrontend(
  action: string,
  params: DataRow,
  sections: FrontendSections,
  signal: AbortSignal,
) {
  if (!Object.hasOwn(browseRoutes, action)) throw new Error('unsupported');
  const route = browseRoutes[action as keyof typeof browseRoutes];
  if (!sections[route.kind]) throw new Error('unavailable');

  const base = (import.meta.env.VITE_HOST || '').replace(/\/+$/, '');
  const url = new URL(base + route.path, window.location.href);
  const page = Math.min(frontendID(params.page) ?? 1, 1000);
  const limit = Math.min(frontendID(params.limit) ?? 12, 24);
  if (route.list) {
    url.searchParams.set('page', String(page));
    url.searchParams.set('page_size', String(limit));
    const keyword = text(params.keyword, 80);
    if (route.kind === 'posts') {
      url.searchParams.set('type', 'search');
      url.searchParams.set('style', keyword ? 'search' : 'newest');
      if (keyword) url.searchParams.set('query', keyword);
    } else if (keyword) {
      url.searchParams.set('keyword', keyword);
    }
  } else {
    const id = frontendID(params.id);
    if (!id) throw new Error('invalid');
    url.searchParams.set('id', String(id));
  }

  // Fetch with guest semantics even when the parent has a signed-in user.
  const response = await fetch(url, {
    credentials: 'omit',
    redirect: 'error',
    signal,
    headers: { Accept: 'application/json' },
  });
  if (!response.ok) throw new Error('unavailable');
  const envelope = frontendRecord(await response.json());
  if (envelope.code !== 0) throw new Error('unavailable');
  const data = frontendRecord(envelope.data);
  if (!route.list) {
    const item = publicItem(route.key ? data[route.key] : data, route.kind, true);
    if (!item) throw new Error('unavailable');
    return item;
  }
  const rows = data[route.key];
  const items = Array.isArray(rows)
    ? rows.slice(0, limit).map((row) => publicItem(row, route.kind)).filter((row) => row !== undefined)
    : [];
  const total = frontendRecord(data.pager).total_rows ?? data.total;
  return { items, page, total: frontendID(total) ?? items.length };
}
