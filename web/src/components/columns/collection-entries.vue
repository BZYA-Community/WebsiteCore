<template>
  <SPage class="columns-page" back :back-to="backTo" :back-label="t('columns.back')" :title="collection ? `${t('columns.organize')} · ${collection.title || collection.submission?.title}` : ''" :subtitle="t('columns.orderHint')">
    <template v-if="collection && !error" #toolbar><STag v-if="dirty" class="entries-dirty" tone="orange" large>{{ t('columns.unsavedOrder') }}</STag><SButton size="lg" variant="prominent" :loading="saving" :disabled="!allowed" @click="save">{{ t('columns.saveOrder') }}</SButton></template>
    <div v-if="loading" class="entries-grid" aria-busy="true"><div v-for="n in 2" :key="n" class="col-wait"><SSkeleton width="40%" :height="22" /><SSkeleton v-for="k in 4" :key="k" :height="44" /></div></div>
    <SEmpty v-else-if="error" :title="t('columns.listFailedTitle')" :description="t('columns.loadFailed')"><template #action><SButton variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SEmpty>
    <div v-else-if="collection" class="entries-grid">
      <section class="entries-order">
        <div class="entries-head"><h2>{{ t('columns.entriesTitle') }}</h2><span class="num">{{ t('columns.entryCount', { n: entries.length }) }}</span></div>
        <TransitionGroup v-if="entries.length" tag="ol" name="list" class="ordered-entries">
          <li v-for="(item, index) in entries" :key="item.id" :class="{ 'is-held': held === index }" :draggable="!saving" @dragstart="lift(index, $event)" @dragenter.prevent="hover(index)" @dragover.prevent @dragend="held = -1" @drop.prevent="held = -1">
            <i-ph-dots-six-vertical-bold class="entry-grip" :aria-label="t('columns.dragHint')" /><b class="num">{{ index + 1 }}</b><span class="entry-title">{{ item.title }}</span>
            <div class="entry-acts"><SButton icon variant="plain" tone="neutral" :disabled="!index || saving" :aria-label="t('columns.moveUp')" @click="move(index, -1)"><i-ph-arrow-up-bold /></SButton>
              <SButton icon variant="plain" tone="neutral" :disabled="index === entries.length - 1 || saving" :aria-label="t('columns.moveDown')" @click="move(index, 1)"><i-ph-arrow-down-bold /></SButton>
              <SButton icon variant="plain" tone="danger" :disabled="saving" :aria-label="t('columns.remove')" @click="entries.splice(index, 1)"><i-ph-x-bold /></SButton></div>
          </li>
        </TransitionGroup>
        <SEmpty v-else compact :title="t('columns.emptyEntries')" :description="t('columns.entriesEmptyHint')" />
      </section>
      <section class="entries-pick">
        <div class="entries-head"><h2>{{ t('columns.candidatesTitle') }}</h2></div>
        <SSearch v-model:value="keyword" :placeholder="t('columns.search')" @search="search" />
        <SNotice v-if="candidatesFailed" class="candidates-note" tone="red">{{ t('columns.loadFailed') }}<template #action><SButton size="sm" variant="gray" @click="loadCandidates">{{ t('columns.retry') }}</SButton></template></SNotice>
        <SEmpty v-else-if="!searching && !candidates.length" compact :title="t('columns.candidatesEmpty')" :description="t('columns.candidatesEmptyText')" />
        <ul v-else class="candidates" :class="{ 'is-busy': searching }" :aria-busy="searching"><li v-for="item in candidates" :key="item.id"><p><span>{{ item.title }}</span><small>{{ item.user?.nickname || item.user?.username }}</small></p><SButton variant="tinted" :disabled="!allowed || saving || entries.some(entry => entry.id === item.id)" @click="entries.push(item)">{{ entries.some(entry => entry.id === item.id) ? t('columns.added') : t('columns.add') }}</SButton></li></ul>
        <SPagination v-if="total > 20" v-model:page="page" :page-size="20" :item-count="total" @update:page="loadCandidates" />
      </section>
    </div>
  </SPage>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import type { RouteLocationRaw } from 'vue-router';
import { useStoreUser } from '@/store/user';
import {
  getColumn,
  columnEntries,
  setColumnEntries,
  listColumns,
  type ColumnItem,
} from '@/api/columns';
const props = defineProps<{ id: number; backTo?: RouteLocationRaw }>();
const { t } = useI18n();
const user = useStoreUser();
const collection = ref<ColumnItem>(),
  entries = ref<ColumnItem[]>([]),
  candidates = ref<ColumnItem[]>([]);
const loading = ref(true),
  error = ref(false),
  saving = ref(false),
  searching = ref(false),
  candidatesFailed = ref(false),
  keyword = ref(''),
  page = ref(1),
  total = ref(0);
const allowed = computed(
  () =>
    !collection.value?.blocked &&
    (!collection.value?.curated || user.hasPermission('content.manage')) &&
    (user.hasPermission('content.manage') ||
      (collection.value?.user_id === user.userInfo.id &&
        user.hasPermission('column.publish'))),
);
const orderOf = (items: ColumnItem[]) => items.map((item) => item.id).join();
const savedOrder = ref('');
const dirty = computed(() => orderOf(entries.value) !== savedOrder.value);
const held = ref(-1);
function lift(index: number, event: DragEvent) {
  held.value = index;
  if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
  // Firefox starts a drag only when it carries data.
  event.dataTransfer?.setData('text/plain', entries.value[index].title);
}
function hover(index: number) {
  if (held.value < 0 || held.value === index || saving.value) return;
  entries.value.splice(index, 0, ...entries.value.splice(held.value, 1));
  held.value = index;
}
async function load() {
  loading.value = true;
  error.value = false;
  try {
    collection.value = (await getColumn(props.id, true)).item;
    entries.value = (await columnEntries(props.id, true)).items;
    savedOrder.value = orderOf(entries.value);
    await loadCandidates();
  } catch {
    error.value = true;
  } finally {
    loading.value = false;
  }
}
let searchId = 0;
async function loadCandidates() {
  const current = ++searchId;
  searching.value = true;
  candidatesFailed.value = false;
  try {
    const result = await listColumns({
      kind: 'article',
      author_id: collection.value?.curated
        ? undefined
        : collection.value?.user_id,
      keyword: keyword.value,
      page: page.value,
      page_size: 20,
    });
    if (current !== searchId) return;
    candidates.value = result.items;
    total.value = result.total;
  } catch {
    // Only the search failed; the order being arranged stays on screen.
    if (current === searchId) candidatesFailed.value = true;
  } finally {
    if (current === searchId) searching.value = false;
  }
}
function search() {
  page.value = 1;
  return loadCandidates();
}
function move(index: number, delta: number) {
  const target = index + delta;
  [entries.value[index], entries.value[target]] = [
    entries.value[target],
    entries.value[index],
  ];
}
async function save() {
  if (!allowed.value || saving.value) return;
  saving.value = true;
  const order = orderOf(entries.value);
  try {
    await setColumnEntries(
      props.id,
      entries.value.map((item) => item.id),
    );
    savedOrder.value = order;
    window.$message.success(t('columns.saved'));
  } catch {
    // Keep the current selection and order for retry.
  } finally {
    saving.value = false;
  }
}
onMounted(load);
</script>
<style>
.entries-grid { display: grid; align-items: start; gap: 48px clamp(32px, 5vw, 80px); grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); } .entries-head { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; padding-bottom: 14px; border-bottom: 1px solid var(--label); } .entries-head h2 { font: var(--text-title-2); }
.ordered-entries { position: relative; } .ordered-entries li { display: flex; align-items: center; gap: clamp(12px, 1.6vw, 24px); min-width: 0; min-height: 84px; padding: 14px 0; border-bottom: 1px solid var(--line); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat var(--surface); cursor: grab; transition: background-size 420ms var(--ease-out), opacity 240ms ease, transform 560ms var(--ease-out); } .ordered-entries li.is-held { background-size: 100% 100%; cursor: grabbing; } .entry-grip { flex: none; order: 1; color: var(--label-3); font-size: 22px; } .ordered-entries b { flex: none; min-width: 1.3em; font: 600 1.375rem / 1 var(--font-display); letter-spacing: -0.04em; } .entry-title { flex: 1; min-width: 0; font: 600 1.1875rem / 1.4 var(--font-display); letter-spacing: -0.02em; overflow-wrap: anywhere; } .entry-acts { display: flex; flex: none; gap: 2px; }
@media (hover: hover) { .ordered-entries li:hover { background-size: 100% 100%; } .entry-acts { opacity: 0.45; transition: opacity 200ms ease; } .ordered-entries li:is(:hover, :focus-within) .entry-acts { opacity: 1; } }
.entries-pick { position: sticky; top: calc(var(--nav-h) + 84px); } .entries-pick .s-search { margin-top: 8px; } .entries-pick .s-input input { align-self: center; } .candidates li { display: flex; align-items: center; justify-content: space-between; gap: 16px; min-height: 72px; padding: 12px 0; border-bottom: 1px solid var(--line); } .candidates p { min-width: 0; font: 600 1.0625rem / 1.45 var(--font); overflow-wrap: anywhere; } .candidates small { display: block; color: var(--label-3); font: var(--text-subhead); } .candidates .s-btn { flex: none; } .candidates-note { margin-top: 14px; }
@media (max-width: 1000px) { .entries-grid { grid-template-columns: minmax(0, 1fr); } .entries-pick { position: static; } }
@media (max-width: 821px) { .entries-dirty, .entry-grip { display: none; } .ordered-entries li { flex-wrap: wrap; gap: 4px 12px; } .ordered-entries b { font-size: 1.25rem; } .entry-title { flex: 1 1 60%; } .entry-acts { gap: 8px; width: 100%; justify-content: flex-end; } }
</style>
