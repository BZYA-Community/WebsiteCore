import { computed, ref, onBeforeUnmount } from 'vue';
import { user, day } from '../data/catalog';
import { type Entry, safeLink } from '../data/projects';
import { storyCategory, type Story } from '../data/stories';
import { type FeedItem, excerpt } from '../data/feed';
import type { Credit } from '../data/collaboration';
import { words } from '../store';
import { t } from '../locales';
import {
  type Card,
  type Feed,
  type PublicUser,
  api,
  label,
  routeFor,
  problem,
} from './client';
import { sameOriginMedia } from './env';

/** Public cards use the same display models as the file preview. Preserve the
 * actual record so counts, saves and feedback never fall back to local state. */
function workLink(raw?: string): FeedItem['linked'] {
  if (!raw) return;
  try {
    const u = new URL(raw);
    if (
      u.origin !== location.origin ||
      !/^#\/(projects|columns)\/[1-9]\d*$/.test(u.hash)
    )
      return;
    return {
      url: u.hash.slice(1),
      title: u.hash.startsWith('#/projects/')
        ? t('columns.viewLinkedProject')
        : t('columns.viewLinkedStory'),
      images: [],
    };
  } catch {
    return;
  }
}
export function feedItem(card: Card): FeedItem {
  const kind =
    card.kind === 'post' ? 'post' : card.kind === 'article' ? 'story' : 'work';
  const cover = sameOriginMedia(card.cover);
  return {
    remote: card,
    linked: workLink(card.linked_url),
    kind,
    key: kind + '/' + card.id,
    title: card.title || '',
    body: excerpt(card.summary || ''),
    label: label(card.kind),
    workType:
      card.kind === 'paper' || card.kind === 'project' ? card.kind : undefined,
    url: routeFor(card.kind, card.id),
    person: user(card.author),
    tags: card.tags || [],
    created: card.created_on * 1000,
    date: day(card.created_on),
    postId: card.post_id,
    images: cover ? [cover] : [],
    likes: card.likes,
    comments: card.comments,
  };
}
type Detail = {
  articlePhotos?: string[];
  linked?: FeedItem['linked'];
  body: string;
  images: string[];
  url?: string;
  credits?: Credit[];
  followed?: boolean;
};
export function projectEntry(card: Card, detail?: Detail): Entry {
  const f = feedItem(card),
    p = f.person;
  const url = safeLink(detail?.url || card.project_url || '');
  return {
    remote: card,
    id: String(card.id),
    type: card.kind === 'paper' ? 'paper' : 'project',
    subject: card.subject || 0,
    local: false,
    title: words(f.title, f.title),
    summary: words(f.body, f.body),
    body: detail?.body || '',
    autoSummary: !!detail,
    face: p.avatar,
    author: words(p.name, p.name),
    tags: f.tags,
    person: p,
    created: f.created,
    postId: f.postId,
    date: f.date,
    url,
    images: detail?.images || f.images,
    members: detail?.credits?.map((c) => c.person) || [],
  };
}
export function articleEntry(card: Card, detail?: Detail): Story {
  const f = feedItem(card),
    p = f.person;
  return {
    remote: card,
    category: storyCategory(card.category),
    id: String(card.id),
    local: false,
    title: words(f.title, f.title),
    intro: words(f.body, f.body),
    body: detail?.body || '',
    images: detail?.images || f.images,
    author: words(p.name, p.name),
    face: p.avatar,
    date: f.date,
    kind: 'blog',
    created: f.created,
    person: p,
    tags: f.tags,
  };
}
export function usePublication(id: number, kind: 'article' | 'work' | 'post') {
  const record = ref<Card>(),
    detail = ref<Detail>(),
    error = ref(''),
    loading = ref(false);
  const aborter = new AbortController();
  onBeforeUnmount(() => aborter.abort());
  async function load() {
    if (loading.value) return;
    loading.value = true;
    error.value = '';
    const read = <T>(path: string) => api<T>(path, undefined, aborter.signal);
    try {
      if (!Number.isSafeInteger(id) || id < 1) {
        error.value = t('columns.notFound');
        return;
      }
      const card = (
        await read<Feed>('community/feed?view=all&id=' + id + '&kind=' + kind)
      ).items?.[0];
      if (!card) {
        error.value = t('columns.thisItemIsNotPublic');
        return;
      }
      if (kind === 'work') {
        const w = (
          await read<{
            project: {
              intro: string;
              url: string;
              followed: boolean;
              members?: {
                user: PublicUser;
                role: Credit['role'] | 'owner' | 'member';
              }[];
              images: string[];
            };
          }>('project?id=' + id)
        ).project;
        const credits: Credit[] = (w.members || [])
          .filter((m) => m.user)
          .map((m) => ({
            person: user(m.user),
            role:
              m.role === 'owner'
                ? 'first'
                : m.role === 'member'
                  ? 'author'
                  : m.role,
          }));
        detail.value = {
          body: w.intro,
          url: w.url,
          images: (w.images || []).map(sameOriginMedia).filter(Boolean),
          credits,
          followed: w.followed,
        };
      } else if (kind === 'article') {
        const a = (
          await read<{
            item: {
              body: string;
              cover: string;
              attachments?: { content: string; type: number }[];
            };
          }>('column?id=' + id)
        ).item;
        detail.value = {
          body: a.body,
          // Keep positional holes. A missing file must not move every later
          // illustration up by one slot. The legacy cover isn't a body image.
          articlePhotos: (a.attachments || []).map((x) =>
            x.type === 3 ? sameOriginMedia(x.content) : '',
          ),
          images: [
            ...new Set(
              [
                a.cover,
                ...(a.attachments || [])
                  .filter((x) => x.type === 3)
                  .map((x) => x.content),
              ]
                .map(sameOriginMedia)
                .filter(Boolean),
            ),
          ],
        };
      } else {
        const p = await read<{ contents: { content: string; type: number }[] }>(
          'post?id=' + id,
        );
        const linked = workLink(p.contents.find((x) => x.type === 6)?.content);
        detail.value = {
          linked,
          body: p.contents
            .filter((x) => [2, 9].includes(x.type))
            .map((x) => x.content)
            .join('\n'),
          images: p.contents
            .filter((x) => x.type === 3)
            .map((c) => sameOriginMedia(c.content))
            .filter(Boolean),
        };
        if (linked?.url) {
          const [, route, targetId] = linked.url.split('/');
          const kind = route === 'projects' ? 'work' : 'article';
          const attachment = (
            await read<Feed>(
              'community/feed?view=all&id=' + targetId + '&kind=' + kind,
            )
          ).items?.[0];
          if (attachment) {
            const row = feedItem(attachment);
            detail.value.linked = {
              title: row.title,
              url: row.url,
              images: row.images,
            };
          } else detail.value.linked = undefined;
        }
      }
      record.value = card;
    } catch (e) {
      if (!aborter.signal.aborted) error.value = problem(e);
    } finally {
      loading.value = false;
    }
  }
  void load();
  return {
    record,
    detail,
    error,
    loading,
    load,
    item: computed(() => record.value && feedItem(record.value)),
  };
}
