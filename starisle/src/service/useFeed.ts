import { submissionChange } from './updates';
import { computed, watch, ref, onBeforeUnmount, type ComputedRef } from 'vue';
import { api, type Card, type Feed, me, problem } from './client';

export function useFeed(
  selection: ComputedRef<string>,
  section: 'home' | 'columns' | 'projects',
  articleTag?: ComputedRef<string>,
) {
  const home = section === 'home',
    column = section === 'columns';
  const query = ref(''),
    tag = ref(''),
    loading = ref(true),
    error = ref(''),
    items = ref<Card[]>([]),
    more = ref(false),
    personal = ref(false);
  const hidden = computed(() => selection.value === 'hidden');
  const tags = computed(() =>
    Array.from(
      new Set(items.value.flatMap((i) => i.tags || []).filter(Boolean)),
    ).slice(0, 16),
  );
  const shown = computed(() =>
    items.value.filter(
      (i) =>
        (!tag.value || i.tags?.includes(tag.value)) &&
        [
          i.title,
          i.summary,
          i.author.nickname,
          i.author.username,
          ...(i.tags || []),
        ]
          .join(' ')
          .toLowerCase()
          .includes(query.value.trim().toLowerCase()),
    ),
  );
  let controller: AbortController | undefined;
  let offset = 0;
  watch(submissionChange, () => void load(false, true));
  async function load(append = false, background = false) {
    if (!append) {
      if (!background) {
        items.value = [];
        tag.value = '';
      }
      offset = 0;
      more.value = false;
    }
    error.value = '';
    controller?.abort();
    const signal = (controller = new AbortController()).signal;
    loading.value = true;
    const tab = selection.value;
    const params = new URLSearchParams({
      view: home && !tab ? 'recommended' : 'all',
      offset: String(offset),
    });
    if (['saved', 'following', 'hidden'].includes(tab)) params.set('view', tab);
    if (!home)
      params.set(
        'kind',
        column ? 'article' : ['project', 'paper'].includes(tab) ? tab : 'work',
      );
    if (column && articleTag?.value) params.set('tag', articleTag.value);
    if (tab === 'mywork') params.set('view', 'contributed');
    if (tab === 'topics') params.set('kind', 'post');
    if (tab === 'articles') params.set('kind', 'article');
    if (tab === 'mine' || tab === 'articles')
      params.set('author_id', String(me.value.id));
    try {
      const page = await api<Feed>(
        'community/feed?' + params,
        undefined,
        signal,
      );
      if (signal.aborted) return;
      if (background) items.value = [];
      const keys = new Set(items.value.map((i) => i.kind + i.id));
      items.value.push(
        ...(page.items || []).filter((i) => !keys.has(i.kind + i.id)),
      );
      offset += page.items?.length || 0;
      more.value = page.has_more;
      personal.value = page.personalized;
    } catch (e) {
      if (!signal.aborted) error.value = problem(e);
    } finally {
      if (!signal.aborted) loading.value = false;
    }
  }
  watch(
    articleTag ? [selection, articleTag] : selection,
    () => {
      query.value = '';
      void load();
    },
    { immediate: true },
  );
  onBeforeUnmount(() => controller?.abort());
  function update(card: Card) {
    const i = items.value.findIndex(
      (c) => c.id === card.id && c.kind === card.kind,
    );
    if (i < 0) return;
    if (
      (home && !selection.value && card.preference === -1) ||
      (hidden.value && card.preference !== -1) ||
      (selection.value === 'saved' && !card.saved)
    ) {
      items.value.splice(i, 1);
      offset = Math.max(0, offset - 1);
    } else items.value[i] = card;
  }
  function resetList() {
    query.value = '';
    tag.value = '';
    void load();
  }
  return {
    query,
    tag,
    loading,
    error,
    items,
    more,
    personal,
    tags,
    shown,
    load,
    update,
    resetList,
  };
}
