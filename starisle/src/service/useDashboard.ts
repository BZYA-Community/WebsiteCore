import { submissionChange } from './updates';
import {
  ref,
  onBeforeUnmount,
  computed,
  watch,
  type ComputedRef,
  type Ref,
} from 'vue';
import { api, problem, me, identity, routeFor } from './client';
import { useFeed } from './useFeed';
import { feedItem } from './publications';
import { type FeedItem, matches } from '../data/feed';
import { t } from '../locales';

export type Activity = {
  kind: string;
  id: number;
  comment_id: number;
  reply: boolean;
  title: string;
  content: string;
  created_on: number;
};
export type Resume = {
  id: number;
  title: string;
  passed: number;
  lessons: number;
  has_final: boolean;
  next_id: number;
  next_title: string;
  certificate: string;
  awarded_on: number;
};
export type OwnPost = {
  id: number;
  created_on: number;
  audit_status: number;
  title: string;
  reason?: string;
};
type OldPost = {
  id: number;
  user_id: number;
  created_on: number;
  audit_status: number;
  contents?: { type: number; content: string }[];
};
// Older WebsiteCore builds already let the author view their own unpublished posts.
// Limit the fallback to this account, never mix these rows into a public feed.
async function ownPosts(signal: AbortSignal) {
  const name = identity.value.user?.username;
  if (!name) return [];
  const data = await api<{ list?: OldPost[] }>(
    'user/posts?username=' +
      encodeURIComponent(name) +
      '&style=post&page=1&page_size=50',
    undefined,
    signal,
  );
  return (data.list || [])
    .filter(
      (p) =>
        p.user_id === me.value.id &&
        [0, 2].includes(p.audit_status) &&
        !p.contents?.some(
          (c) => c.type === 6 && c.content.startsWith('project:'),
        ),
    )
    .map((p) => ({
      id: p.id,
      created_on: p.created_on,
      audit_status: p.audit_status,
      title: (p.contents || [])
        .filter((c) => [1, 2, 9].includes(c.type))
        .map((c) => c.content)
        .join(' ')
        .slice(0, 400),
    }));
}
export type Dashboard = {
  own_posts?: OwnPost[];
  own_total?: number;
  projects: number;
  articles: number;
  published: number;
  saved: number;
  following: number;
  comments: number;
  activity: Activity[] | null;
  courses: Resume[] | null;
};

export function useDashboard() {
  const dashboard = ref<Dashboard>(),
    notes = ref<Activity[]>([]),
    dashboardError = ref(''),
    checking = ref(false);
  let controller: AbortController | undefined;
  let cursor = 0;
  async function refresh(append = false) {
    controller?.abort();
    const { signal } = (controller = new AbortController());
    checking.value = true;
    dashboardError.value = '';
    try {
      const next = await api<Dashboard>(
        'community/dashboard?offset=' + (append ? cursor : 0),
        undefined,
        signal,
      );
      if (signal.aborted) return;
      if (!append) {
        if (!next.own_posts && me.value.id)
          next.own_posts = await ownPosts(signal);
        if (signal.aborted) return;
        dashboard.value = next;
        cursor = 0;
        notes.value = [];
      } else if (dashboard.value) {
        const existing = dashboard.value.own_posts || [];
        const seen = new Set(existing.map((p) => p.id));
        dashboard.value.own_posts = [
          ...existing,
          ...(next.own_posts || []).filter((p) => !seen.has(p.id)),
        ];
        if (next.own_total) dashboard.value.own_total = next.own_total;
        if (next.comments) dashboard.value.comments = next.comments;
      }
      const seenNotes = new Set(notes.value.map((n) => activityItem(n).key));
      notes.value.push(
        ...(next.activity || []).filter(
          (n) => !seenNotes.has(activityItem(n).key),
        ),
      );
      const count = next.activity?.length || 0;
      cursor += count || next.own_posts?.length || 0;
      if (!count && dashboard.value)
        dashboard.value.comments = notes.value.length;
      if (!next.own_posts?.length && dashboard.value)
        dashboard.value.own_total = dashboard.value.own_posts?.length || 0;
    } catch (e) {
      if (!signal.aborted) dashboardError.value = problem(e);
    } finally {
      if (!signal.aborted) checking.value = false;
    }
  }
  onBeforeUnmount(() => controller?.abort());
  void refresh();
  return { dashboard, notes, checking, dashboardError, refresh };
}
function activityItem(a: Activity): FeedItem {
  const id = [a.kind, a.reply, a.comment_id].join('-');
  return {
    key: 'response/' + id,
    kind: 'post',
    response: a,
    body: a.content || t('home.viewComment'),
    title: a.title || t('home.viewPost'),
    url: a.kind === 'course' ? '/learn/' + a.id : routeFor(a.kind, a.id),
    person: me.value,
    label: a.reply ? t('home.myReply') : t('home.myComment'),
    likes: 0,
    comments: 0,
    tags: [],
    images: [],
    date: '',
    created: a.created_on * 1000,
  };
}
/** Supply the shared masonry and status panel with the authenticated reader's rows. */
export function useCommunity(
  tab: ComputedRef<string>,
  tag: ComputedRef<string>,
  query: Ref<string>,
  filter: Ref<string>,
) {
  const feed = useFeed(
    computed(() => (tab.value === 'recommend' ? '' : tab.value)),
    'home',
  );
  const { dashboard, notes, checking, dashboardError, refresh } =
    useDashboard();
  const activity = computed(() => tab.value === 'mine');
  const loadPosts = computed(
    () => feed.more.value && !(activity.value && filter.value === 'comments'),
  );
  const loadNotes = computed(
    () =>
      activity.value &&
      filter.value !== 'published' &&
      notes.value.length < (dashboard.value?.comments || 0),
  );
  const loadOwn = computed(
    () =>
      activity.value &&
      filter.value !== 'comments' &&
      (dashboard.value?.own_posts?.length || 0) <
        (dashboard.value?.own_total || 0),
  );
  const busy = computed(
    () => feed.loading.value || (activity.value && checking.value),
  );
  const more = computed(
    () => loadPosts.value || loadNotes.value || loadOwn.value,
  );
  const rows = computed(() => {
    const cards =
      activity.value && filter.value === 'comments'
        ? []
        : feed.items.value.map(feedItem);
    if (activity.value && filter.value !== 'comments') {
      for (const post of dashboard.value?.own_posts || []) {
        if (
          cards.some(
            (c) => c.remote?.kind === 'post' && c.remote.id === post.id,
          )
        )
          continue;
        cards.push({
          key: 'unpublished/' + post.id,
          kind: 'post',
          ownerCopy: post,
          body: post.title,
          title: '',
          date: '',
          label:
            post.audit_status === 0 ? t('common.inReview') : t('home.returned'),
          created: post.created_on * 1000,
          likes: 0,
          comments: 0,
          person: me.value,
          tags: [],
          images: [],
        });
      }
    }
    if (activity.value && filter.value !== 'published') {
      cards.push(...notes.value.map(activityItem));
    }
    if (activity.value) cards.sort((a, b) => b.created - a.created);
    const q = query.value.trim();
    return cards.filter(
      (i) =>
        (!tag.value || i.tags.includes(tag.value)) &&
        (!q ||
          matches(i, q) ||
          (i.remote?.author.username || '')
            .toLowerCase()
            .includes(q.toLowerCase())),
    );
  });
  // Reactions use the same card object in previews and on the list. Remove
  // unsaved/hidden entries immediately without re-ranking the current page.
  watch(
    () =>
      feed.items.value.map((c) => ({
        key: c.kind + '/' + c.id,
        saved: c.saved,
        pref: c.preference,
      })),
    (state, before) => {
      const old = new Map(before.map((x) => [x.key, x]));
      const changed = feed.items.value.filter((c, i) => {
        const prev = old.get(state[i].key);
        if (!prev) return false;
        if (prev.saved !== c.saved && dashboard.value)
          dashboard.value.saved += c.saved ? 1 : -1;
        return prev.saved !== c.saved || prev.pref !== c.preference;
      });
      changed.forEach(feed.update);
    },
  );
  function moreItems() {
    if (busy.value) return;
    if (loadPosts.value) void feed.load(true);
    if ((loadNotes.value || loadOwn.value) && !checking.value)
      void refresh(true);
  }
  function reload() {
    void feed.load();
    void refresh();
  }
  watch(tab, (v) => {
    if (['mywork', 'articles', 'saved', 'following', 'mine'].includes(v))
      void refresh();
  });
  watch(submissionChange, () => void refresh());
  function refocus() {
    if (
      document.visibilityState === 'visible' &&
      activity.value &&
      !document.querySelector('dialog[open]') &&
      dashboard.value?.own_posts?.some((p) => p.audit_status === 0)
    )
      reload();
  }
  document.addEventListener('visibilitychange', refocus);
  onBeforeUnmount(() =>
    document.removeEventListener('visibilitychange', refocus),
  );
  return {
    dashboard,
    checking,
    refresh,
    rows,
    feed,
    more,
    busy,
    moreItems,
    reload,
    error: computed(() => feed.error.value || dashboardError.value),
  };
}
