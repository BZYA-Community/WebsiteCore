<template>
  <column-editor v-if="view === 'edit' && user.userLogined" :id="id" :key="screenKey" :kind="kind" :draft-id="draftId" :source-id="sourceId" :back-to="backTo" />
  <column-returned v-else-if="view === 'returned' && user.userLogined" :id="id" :key="screenKey" :back-to="backTo" />
  <collection-entries v-else-if="view === 'entries' && user.userLogined" :id="id" :key="screenKey" :back-to="backTo" />
  <column-detail v-else-if="view === 'read'" :id="id" :key="screenKey" :back-to="backTo" />
  <SPage v-else class="columns-page col-home" :class="{ 'is-desk': desk }" :large="false" :title="t('nav.columns')">
    <section class="col-front" :class="{ 'is-plane': plane, 'is-cover': cover }" :data-plane="cover || shelf ? '' : undefined">
      <div class="col-bar">
        <SSegmented class="col-tabs" :value="tab" :options="tabs" :label="t('nav.columns')" @update:value="(value) => changeTab(String(value))" />
        <SButton v-if="user.hasPermission('column.publish')" class="col-new" size="lg" variant="prominent" :aria-label="newLabel" @click="create"><i-ph-pencil-simple-line-bold /><span>{{ newLabel }}</span></SButton>
        <div class="col-find">
          <SSearch v-model:value="keyword" :placeholder="kind === 'article' ? t('columns.search') : t('columns.collectionSearchPlaceholder')" @search="search" />
          <SMenu v-if="kind === 'article' && !returned" :options="sources" @select="(key) => changeOfficial(key === 'official')">
            <SButton icon size="lg" variant="plain" :aria-label="t('columns.filter')"><i-ph-funnel-simple-fill v-if="official" /><i-ph-funnel-simple-bold v-else /></SButton>
          </SMenu>
        </div>
      </div>
      <p v-if="official" class="col-scope"><button type="button" :aria-label="t('columns.clearOfficial')" @click="changeOfficial(false)"><i-ph-seal-check-fill aria-hidden="true" />{{ t('columns.officialOnly') }}<i-ph-x-bold aria-hidden="true" /></button></p>
      <SSegmented v-if="desk" class="col-kinds" :value="returned ? 'returned' : kind" :options="shelves" :label="t('columns.contentType')" @update:value="(value) => changeShelf(String(value))" />
      <column-story v-if="cover && stories[0]" :key="stories[0].item.id" :item="stories[0].item" layout="lead" :class="{ 'is-busy': loading }" />
      <collection-shelf v-else-if="shelf && items.length" :items="items" :class="{ 'is-busy': loading }" :aria-busy="loading" />
      <div v-else-if="plane" class="col-front-wait" aria-busy="true"><i /></div>
    </section>

    <div class="col-sheet" :data-plane-cover="cover ? '' : undefined">
      <section v-if="tab === 'mine' && drafts.length" class="columns-drafts">
        <h2>{{ t('columns.localDrafts') }}</h2>
        <ul class="draft-slips"><li v-for="draft in drafts" :key="draft.key" class="draft-slip">
          <button type="button" class="draft-open" @click="openDraft(draft)">{{ draft.title || t('columns.untitled') }}</button>
          <SConfirm :positive-text="t('columns.delete')" @positive-click="deleteDraft(draft.key)"><template #trigger><SButton icon variant="plain" tone="neutral" :aria-label="`${t('columns.delete')} ${draft.title || t('columns.untitled')}`"><i-ph-trash /></SButton></template>{{ t('columns.confirmDraftDelete') }}</SConfirm>
        </li></ul>
      </section>

      <SNotice v-if="error && !stale && items.length" tone="red">{{ t('columns.loadFailed') }}<template #action><SButton size="sm" variant="gray" @click="load">{{ t('columns.retry') }}</SButton></template></SNotice>
      <div v-if="loading && (stale || !items.length)" class="columns-wait" aria-busy="true"><div v-for="n in plane ? 0 : 5" :key="n"><SSkeleton :width="`${72 - n % 3 * 14}%`" :height="28" /><SSkeleton :width="160" /></div></div>
      <SEmpty v-else-if="error && (stale || !items.length)" :title="t('columns.listFailedTitle')" :description="t('columns.loadFailed')"><template #action><SButton variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!items.length" :title="emptyText.title" :description="emptyText.text"><template #action>
        <SButton v-if="searched || official" variant="tinted" @click="clearFilters">{{ t('columns.clearFilters') }}</SButton>
        <SButton v-else-if="!returned && tab !== 'manage' && user.hasPermission('column.publish')" variant="tinted" @click="create">{{ newLabel }}</SButton>
      </template></SEmpty>

      <div v-else-if="desk" class="desk" :class="{ 'is-busy': loading }" :aria-busy="loading">
        <article v-for="item in items" :key="item.id" class="desk-row column-row">
          <p class="desk-state">
            <STag v-if="item.blocked && !returned" tone="red">{{ t('columns.blocked') }}</STag><STag v-if="!returned && item.submission" :tone="statusTone(item.submission.audit_status)">{{ statusText(item.submission.audit_status) }}</STag><STag v-if="item.official && !returned" tone="accent">{{ t('columns.official') }}</STag>
          </p>
          <div class="desk-copy">
            <h2><router-link v-if="returned" :to="{ name: 'columns', query: { view: 'returned', id: item.id } }">{{ item.title }}</router-link><router-link v-else-if="item.published_on && !item.blocked" :to="{ name: 'columns', query: { view: 'read', id: item.id } }" @click="sharedColumn = item">{{ item.title }}</router-link><span v-else>{{ item.submission?.title || item.title }}</span></h2>
            <p v-if="item.summary || item.submission?.summary" class="desk-summary truncate">{{ summaryText(item.summary || item.submission?.summary) }}</p>
            <p class="desk-meta"><span v-if="tab !== 'mine'">{{ item.user?.nickname || item.user?.username }}</span><span v-if="returned">{{ t('columns.deletedAt') }} {{ formatPrettyTime(item.admin_deleted_on || 0) }}</span><span v-else-if="item.published_on">{{ formatPrettyTime(item.published_on) }}</span></p>
            <p v-if="!returned && item.submission?.audit_status === 2 && item.submission.reason" class="desk-reason">{{ t('columns.rejectedBecause') }}{{ item.submission.reason }}</p>
          </div>
          <div class="desk-acts">
            <SButton v-if="returned" variant="tinted" @click="router.push({ name: 'columns', query: { view: 'returned', id: item.id } })">{{ t('columns.viewReturned') }}</SButton>
            <template v-else>
              <SButton v-if="item.blocked && user.hasPermission('content.manage')" size="sm" variant="tinted" @click="act(item, 'restore')">{{ t('columns.restore') }}</SButton>
              <SButton v-if="canOpenSubmission(item)" size="sm" @click="edit(item)">{{ canEdit(item) ? t('columns.edit') : t('columns.viewSubmission') }}</SButton>
              <SButton v-if="item.kind === 'collection' && canOrganize(item)" size="sm" @click="organize(item)">{{ t('columns.organize') }}</SButton>
              <column-delete-button v-if="!item.curated || user.hasPermission('content.manage')" :item="item" @deleted="load" />
            </template>
          </div>
        </article>
      </div>
      <div v-else-if="kind === 'article'" class="magazine" :class="{ 'is-busy': loading }" :aria-busy="loading">
        <column-story v-for="story in cover ? stories.slice(1) : stories" :key="story.item.id" :item="story.item" :layout="story.layout" />
      </div>
      <SPagination v-if="total > 20 && !stale" v-model:page="page" class="columns-pages" :page-size="20" :item-count="total" @update:page="turnPage" />
    </div>
  </SPage>
</template>
<script setup lang="ts">
import { defineAsyncComponent, computed, onBeforeUnmount, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useStoreUser } from '@/store/user';
import { listColumns, columnAction, type ColumnItem } from '@/api/columns';
import { formatPrettyTime } from '@/utils/formatTime';
import ColumnDetail from '@/components/columns/column-detail.vue';
import ColumnDeleteButton from '@/components/columns/column-delete-button.vue';
import CollectionShelf from '@/components/columns/collection-shelf.vue';
import ColumnStory from '@/components/columns/column-story.vue';
import { sharedColumn, type StoryLayout, summaryText } from '@/components/columns/shared';

const ColumnReturned = defineAsyncComponent(() => import('@/components/columns/column-returned.vue'));
const CollectionEntries = defineAsyncComponent(() => import('@/components/columns/collection-entries.vue'));
const ColumnEditor = defineAsyncComponent(() => import('@/components/columns/column-editor.vue'));
const { t } = useI18n();
const user = useStoreUser(),
  route = useRoute(),
  router = useRouter();
const view = computed(() => String(route.query.view || ''));
const id = computed(() => Number(route.query.id || 0));
const tab = computed(() => String(route.query.tab || 'articles'));
const kind = computed<'article' | 'collection'>(() =>
  route.query.kind === 'collection' || tab.value === 'collections'
    ? 'collection'
    : 'article',
);
const draftId = computed(() => String(route.query.draft || 'new'));
const sourceId = computed(() => Number(route.query.source || 0));
const returned = computed(() => tab.value === 'mine' && kind.value === 'article' && route.query.returned === '1');
const screenKey = computed(
  () =>
    `${user.userInfo.id}:${view.value}:${id.value}:${kind.value}:${draftId.value}:${sourceId.value}`,
);
const desk = computed(() => tab.value === 'mine' || tab.value === 'manage');
const tabs = computed(() => [
  { label: t('columns.articles'), value: 'articles' },
  { label: t('columns.collections'), value: 'collections' },
  ...(user.userLogined ? [{ label: t('columns.mine'), value: 'mine' }] : []),
  ...(user.hasPermission('content.manage') ? [{ label: t('columns.manage'), value: 'manage' }] : []),
]);
const kinds = computed(() => [
  { label: t('columns.articles'), value: 'article' },
  { label: t('columns.collections'), value: 'collection' },
]);
const shelves = computed(() => [
  ...kinds.value,
  ...(tab.value === 'mine' ? [{ label: t('columns.returned'), value: 'returned' }] : []),
]);
const sources = computed(() => [
  { key: 'all', label: t('columns.allArticles'), checked: !official.value },
  { key: 'official', label: t('columns.officialOnly'), checked: official.value },
]);
const items = ref<ColumnItem[]>([]),
  total = ref(0),
  page = ref(1),
  keyword = ref(''),
  official = ref(false),
  loading = ref(false),
  error = ref(false),
  searched = ref('');
// What the rows on screen belong to; a different list shows its own skeleton instead of them.
const listKey = computed(() => `${user.userInfo.id}:${tab.value}:${kind.value}:${returned.value}`);
const shownKey = ref('');
const stale = computed(() => shownKey.value !== '' && shownKey.value !== listKey.value);
const emptyText = computed(() => {
  if (searched.value) return { title: t('columns.emptySearchTitle', { keyword: searched.value }), text: t('columns.emptySearchText') };
  if (returned.value) return { title: t('columns.emptyReturnedTitle'), text: t('columns.emptyReturnedText') };
  if (official.value) return { title: t('columns.emptyOfficialTitle'), text: t('columns.emptyOfficialText') };
  if (tab.value === 'mine') return { title: t('columns.emptyMineTitle'), text: t(kind.value === 'article' ? 'columns.emptyMineArticles' : 'columns.emptyMineCollections') };
  return { title: t(kind.value === 'article' ? 'columns.emptyArticlesTitle' : 'columns.emptyCollectionsTitle'), text: t('columns.emptyText') };
});
/**
 * The magazine's rhythm: an opening story, quiet lines of contents, one uneven pair
 * with the page's only ink plane, and now and then a picture given real room.
 */
const stories = computed(() => {
  const queue = [...items.value];
  const out: { item: ColumnItem; layout: StoryLayout }[] = [];
  const take = (layout: StoryLayout, count = 1) => { for (const item of queue.splice(0, count)) out.push({ item, layout }); };
  if (searched.value) { take('row', queue.length); return out; }
  if (page.value === 1 && queue.length) {
    const invited = queue.findIndex((item) => item.official);
    if (invited > 0) queue.unshift(...queue.splice(invited, 1));
    take('lead');
  }
  take('row', queue.length < 4 ? queue.length : Math.min(3, queue.length - 2));
  if (queue.length > 1) { take('feature'); take('brief'); }
  while (queue.length) { take('row', 4); if (queue[0]?.cover) take('band'); }
  return out;
});
const newLabel = computed(() => t(kind.value === 'article' ? 'columns.newArticle' : 'columns.newCollection'));
// The green opening plane: the lead article, or the shelf of collections. It is there before the data is.
const waiting = computed(() => loading.value && (stale.value || !items.value.length));
const cover = computed(() => !desk.value && kind.value === 'article' && !waiting.value && stories.value[0]?.layout === 'lead');
const shelf = computed(() => !desk.value && kind.value === 'collection' && !waiting.value && items.value.length > 0);
const plane = computed(() => cover.value || shelf.value || (!desk.value && !searched.value && page.value === 1 && waiting.value));
interface LocalDraft {
  key: string;
  id: number;
  kind: string;
  draftId: string;
  title: string;
  sourceId: number;
}
const drafts = ref<LocalDraft[]>([]);
let requestId = 0;
function loadDrafts() {
  drafts.value = [];
  try {
    const prefix = `columns:draft:${user.userInfo.id}:${kind.value}:`;
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i);
      if (!key?.startsWith(prefix)) continue;
      try {
        const value = JSON.parse(localStorage.getItem(key) || '{}');
        if (value.draft)
          drafts.value.push({
            key,
            id: value.id,
            kind: value.kind,
            draftId: value.draftId,
            title: value.draft.title,
            sourceId: Number(value.sourceId || 0),
          });
      } catch {
        /* Ignore a damaged local entry without affecting other drafts. */
      }
    }
  } catch {
    /* Browsing remains available when browser storage is disabled. */
  }
}
async function load() {
  if (view.value) return;
  const current = ++requestId;
  loading.value = true;
  error.value = false;
  loadDrafts();
  try {
    const result = await listColumns({
      kind: kind.value,
      keyword: keyword.value,
      official: official.value,
      mine: tab.value === 'mine',
      manage: tab.value === 'manage',
      returned: returned.value,
      page: page.value,
      page_size: 20,
    });
    if (current === requestId) {
      items.value = result.items;
      total.value = result.total;
      searched.value = keyword.value.trim();
      shownKey.value = listKey.value;
    }
  } catch {
    if (current === requestId) error.value = true;
  } finally {
    if (current === requestId) loading.value = false;
  }
}
function search() {
  page.value = 1;
  return load();
}
function changeTab(value: string) {
  keyword.value = '';
  official.value = false;
  return router.push({ name: 'columns', query: { tab: value } });
}
function changeKind(value: string) {
  keyword.value = '';
  official.value = false;
  return router.push({
    name: 'columns',
    query: { tab: tab.value, kind: value },
  });
}
function changeReturned(value: boolean) {
  keyword.value = '';
  official.value = false;
  return router.push({ name: 'columns', query: { tab: 'mine', kind: 'article', returned: value ? '1' : undefined } });
}
function changeShelf(value: string) {
  return value === 'returned' ? changeReturned(true) : changeKind(value);
}
function changeOfficial(value: boolean) {
  if (official.value === value) return;
  official.value = value;
  return search();
}
function clearFilters() {
  keyword.value = '';
  official.value = false;
  return search();
}
function turnPage() {
  window.scrollTo({ top: 0, behavior: 'smooth' });
  return load();
}
// Someone who arrived through a shared link has no list to go back to.
const backTo = computed(() => {
  if (!view.value || window.history.state?.back) return undefined;
  if (view.value === 'read') return { name: 'columns', query: kind.value === 'collection' ? { tab: 'collections' } : {} };
  return {
    name: 'columns',
    query: { tab: user.userLogined ? 'mine' : 'articles', kind: view.value === 'entries' ? 'collection' : kind.value, returned: view.value === 'returned' ? '1' : undefined },
  };
});
function create() {
  return router.push({
    name: 'columns',
    query: { view: 'edit', kind: kind.value, draft: crypto.randomUUID() },
  });
}
function edit(item: ColumnItem) {
  return router.push({
    name: 'columns',
    query: { view: 'edit', kind: item.kind, id: item.id },
  });
}
function organize(item: ColumnItem) {
  return router.push({
    name: 'columns',
    query: { view: 'entries', kind: 'collection', id: item.id },
  });
}
function openDraft(draft: LocalDraft) {
  return router.push({
    name: 'columns',
    query: {
      view: 'edit',
      kind: draft.kind,
      id: draft.id || undefined,
      draft: draft.draftId,
      source: draft.sourceId || undefined,
    },
  });
}
function deleteDraft(key: string) {
  localStorage.removeItem(key);
  loadDrafts();
}
function canOpenSubmission(item: ColumnItem) {
  return item.user_id === user.userInfo.id ||
    (item.kind === 'collection' && user.hasPermission('content.manage'));
}
function canEdit(item: ColumnItem) {
  return (
    !item.blocked &&
    (!item.curated || user.hasPermission('content.manage')) &&
    user.hasPermission('column.publish') &&
    (item.user_id === user.userInfo.id ||
      (item.kind === 'collection' && user.hasPermission('content.manage')))
  );
}
function canOrganize(item: ColumnItem) {
  return (
    !item.blocked &&
    (!item.curated || user.hasPermission('content.manage')) &&
    (user.hasPermission('content.manage') ||
      (item.user_id === user.userInfo.id &&
        user.hasPermission('column.publish')))
  );
}
async function act(item: ColumnItem, action: string) {
  try {
    await columnAction(item.id, action);
    await load();
  } catch {
    /* Keep the list available; the request layer reports the failure. */
  }
}
function statusText(status: number) {
  return status === 0
    ? t('columns.pending')
    : status === 1
      ? t('columns.approved')
      : status === 2
        ? t('columns.rejected')
        : t('columns.withdrawn');
}
function statusTone(status: number) {
  return status === 0 ? 'orange' as const : status === 1 ? 'accent' as const : status === 2 ? 'red' as const : 'neutral' as const;
}
watch(
  () => [route.fullPath, user.userInfo.id],
  () => {
    requestId++;
    page.value = 1;
    void load();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  requestId++;
});
</script>
<style>
.col-home.s-page { padding-bottom: 0; } .is-busy { opacity: 0.5; pointer-events: none; transition: opacity 240ms ease 160ms; }
/* The opening: tabs stay where they are while the plane below them changes. */
.col-front { position: relative; display: flex; flex-direction: column; margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + 18px) calc(50vw - 50%) 0; transition: background-color 420ms ease; } .col-front.is-plane { padding-bottom: clamp(24px, 3vw, 48px); background: var(--accent); } .col-front-wait { min-height: 44svh; }
/* Without a picture the plane is only as tall as its words need; a picture gets most of the window. */
.col-front.is-cover { --out: calc(50% - 50vw); position: sticky; top: 0; min-height: min(62svh, 620px); overflow: clip; } .col-front.is-cover:has(.has-picture) { min-height: max(560px, min(84svh, 820px)); padding-bottom: 0; } .is-cover > .has-picture > .story-by { padding-bottom: clamp(24px, 3vw, 40px); }
.col-bar { display: flex; align-items: center; gap: 12px clamp(16px, 2vw, 32px); } .col-tabs.s-seg { gap: clamp(18px, 2.4vw, 36px); } .col-tabs.s-seg button { min-height: 52px; font: 700 clamp(1.1875rem, 1.05rem + 0.5vw, 1.5rem) / 1.2 var(--font-display); letter-spacing: -0.025em; } .is-plane .col-tabs.s-seg button { color: var(--label); } .col-new { order: 1; flex: none; } .col-find { display: flex; flex: 0 1 340px; align-items: center; gap: 4px; min-width: 0; margin-left: auto; } .is-plane .col-find .s-input { border-color: var(--label); } .is-plane .col-find ::placeholder { color: var(--label); opacity: 0.72; }
.col-find .s-input input { align-self: center; }
.col-scope { margin-top: 10px; } .col-scope button { display: inline-flex; align-items: center; gap: 8px; min-height: 44px; font: 600 1rem / 1.3 var(--font); } .col-scope button:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; }
.col-front > .is-lead { margin-top: clamp(16px, 2vw, 32px); } .col-front > .shelves { margin-top: clamp(28px, 3.4vw, 52px); }
.col-front-wait { display: grid; flex: 1; align-items: end; } .col-front-wait i { height: 3px; background: var(--label); transform-origin: 0 50%; animation: col-fill 1400ms var(--tide) infinite; } @keyframes col-fill { from { transform: scaleX(0); } 60%, to { transform: none; } to { opacity: 0; } }
.col-kinds.s-seg { gap: clamp(22px, 4vw, 64px); margin-top: clamp(28px, 3.4vw, 52px); } .col-kinds.s-seg button { min-height: 0; padding-bottom: 0.14em; font: 700 clamp(1.75rem, 1.3rem + 1.6vw, 2.75rem) / 1.2 var(--font-display); letter-spacing: -0.03em; color: #707b6b; } .col-kinds.s-seg button[aria-selected='true'], .col-kinds.s-seg button:hover { color: var(--label); } 

.col-sheet { position: relative; z-index: 1; margin: 0 calc(50% - 50vw); padding: 0 calc(50vw - 50%); background: var(--surface); } .col-sheet > .s-notice { margin: 24px 0; } .columns-pages { padding: 48px 0 72px; }
.magazine { display: grid; column-gap: clamp(20px, 2.4vw, 40px); padding: 20px 0 clamp(56px, 7vw, 104px); grid-template-columns: repeat(12, minmax(0, 1fr)); } .magazine > * { grid-column: 1 / -1; } .magazine > .is-feature { grid-column: span 7; margin-top: clamp(40px, 4.5vw, 72px); } .magazine > .is-brief { grid-column: span 5; margin-top: clamp(40px, 4.5vw, 72px); } .magazine > .is-band { margin-top: clamp(40px, 4.5vw, 72px); } :is(.is-brief, .is-band) + .is-row { margin-top: clamp(24px, 3vw, 48px); }
.columns-wait { padding-bottom: 40vh; } .columns-wait > div { display: grid; gap: 18px; padding: 36px 0; border-bottom: 1px solid var(--line); }

/* The desk: one ink line per piece, its state first. */
.columns-drafts { padding-top: clamp(32px, 4vw, 56px); } .columns-drafts h2 { padding-bottom: 12px; border-bottom: 1px solid var(--label); font: var(--text-headline); } .draft-slip { display: flex; align-items: center; gap: 8px; min-width: 0; border-bottom: 1px solid var(--line); } .draft-open { flex: 1; min-width: 0; min-height: 60px; overflow: hidden; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; text-align: start; text-overflow: ellipsis; white-space: nowrap; font: 650 1.1875rem / 1.35 var(--font-display); transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out); } .draft-open:hover { padding-left: 16px; background-size: 100% 100%; }
.desk { margin-top: clamp(32px, 4vw, 56px); padding-bottom: 96px; border-top: 1px solid var(--label); } .desk-row { display: grid; align-items: start; gap: 10px clamp(20px, 2.4vw, 40px); padding: 26px 0; border-bottom: 1px solid var(--line); grid-template-columns: minmax(110px, 2fr) minmax(0, 7fr) minmax(0, 3fr); } .desk-state { display: flex; flex-wrap: wrap; gap: 6px; padding-top: 7px; }
.desk-copy { display: grid; gap: 6px; min-width: 0; grid-template-columns: minmax(0, 1fr); } .desk-copy h2 { font: 700 clamp(1.25rem, 1.1rem + 0.5vw, 1.5rem) / 1.35 var(--font-display); letter-spacing: -0.03em; overflow-wrap: anywhere; text-wrap: pretty; } .desk-copy h2 a { color: inherit; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 360ms var(--ease-out); } .desk-copy h2 a:hover { background-size: 100% 100%; } .desk-summary { color: var(--label-2); } .desk-meta { display: flex; flex-wrap: wrap; gap: 4px 16px; color: var(--label-3); font: var(--text-subhead); } .desk-reason { color: var(--red); font: var(--text-callout); white-space: pre-wrap; overflow-wrap: anywhere; }
.desk-acts { display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 8px; }
@media (max-width: 1100px) { .col-new { width: 48px; padding: 0 !important; } .col-new .s-btn-body > span { display: none; } }
@media (max-width: 821px) {
  .col-front { padding-top: calc(12px + var(--safe-t)); } .col-front.is-cover, .col-front.is-cover:has(.has-picture) { position: relative; height: auto; min-height: 0; }
  .col-bar { flex-wrap: wrap; justify-content: space-between; } .col-tabs.s-seg { flex: 1; } .col-find { flex: 1 0 100%; order: 2; }
  .col-kinds.s-seg { display: flex; } .magazine > .story.story { grid-column: 1 / -1; } .magazine > .is-brief { margin-top: 32px; }
  .col-sheet { padding-bottom: var(--tabbar-h); } .desk { padding-bottom: 56px; } .desk-row { grid-template-columns: minmax(0, 1fr); padding: 20px 0; } .desk-state:empty { display: none; } .desk-acts { justify-content: flex-start; gap: 12px; }
}
</style>
