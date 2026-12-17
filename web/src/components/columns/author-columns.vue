<template>
  <section class="author-columns" :class="`is-${kind}`" :aria-busy="loading || undefined">
    <SNotice v-if="error && items.length" class="author-columns-error" tone="red">{{ t('columns.loadFailed') }}<template #action><SButton size="sm" variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SNotice>
    <SEmpty v-else-if="error" class="author-columns-error" :title="t('user.userPage.loadError')" :description="t('columns.loadFailed')"><template #action><SButton variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SEmpty>
    <div v-if="loading && !items.length"><div v-for="n in 3" :key="n" class="author-column-wait"><span class="stack"><SSkeleton width="70%" :height="44" /><SSkeleton width="46%" /></span><SSkeleton :height="190" /></div></div>
    <SEmpty v-else-if="!error && !items.length" :title="t(`user.empty.${own ? 'own' : 'other'}.${kind === 'article' ? 'columns' : 'collections'}`)"><template #action><SButton variant="prominent" :to="{ name: 'columns' }">{{ t('user.empty.browseColumns') }}</SButton></template></SEmpty>
    <div v-else class="author-columns-list" :class="{ 'is-stale': loading }">
      <article v-for="item in items" :key="item.id" class="author-column-row">
        <div class="author-column-copy">
          <h2><router-link :to="{ name: 'columns', query: { view: 'read', id: item.id } }">{{ item.title }}</router-link></h2>
          <p v-if="item.summary" class="clamp-2 author-column-summary">{{ summaryText(item.summary) }}</p>
          <p class="author-column-meta"><span>{{ formatPrettyTime(item.published_on) }}</span><STag v-if="item.official" tone="orange"><template #icon><i-ph-seal-check-fill /></template>{{ t('columns.official') }}</STag></p>
        </div>
        <div class="author-column-cover" aria-hidden="true"><SImage v-if="item.cover" :src="item.cover" plain /><span v-else>{{ [...item.title.trim()].slice(0, 2).join('') }}</span></div>
      </article>
    </div>
    <SPagination v-if="total > 20" v-model:page="page" :page-size="20" :item-count="total" @update:page="load" />
  </section>
</template>

<script setup lang="ts">
import { summaryText } from '@/components/columns/shared';
import { onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { listColumns, type ColumnItem } from '@/api/columns';
import { formatPrettyTime } from '@/utils/formatTime';

const props = defineProps<{
  authorId: number;
  kind: 'article' | 'collection';
  own?: boolean;
}>();
const { t } = useI18n();
const items = ref<ColumnItem[]>([]),
  total = ref(0),
  page = ref(1),
  loading = ref(false),
  error = ref(false);
let requestId = 0;

async function load() {
  const current = ++requestId;
  if (props.authorId <= 0) {
    items.value = [];
    total.value = 0;
    loading.value = false;
    return;
  }
  loading.value = true;
  error.value = false;
  try {
    const result = await listColumns({
      author_id: props.authorId,
      kind: props.kind,
      page: page.value,
      page_size: 20,
    });
    if (current !== requestId) return;
    items.value = result.items;
    total.value = result.total;
  } catch {
    if (current === requestId) error.value = true;
  } finally {
    if (current === requestId) loading.value = false;
  }
}

watch(
  () => [props.authorId, props.kind],
  () => {
    page.value = 1;
    items.value = [];
    total.value = 0;
    void load();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  requestId++;
});
</script>

<style>
.author-columns { min-width: 0; } .author-columns-error { margin-bottom: 16px; } .author-columns-list { border-top: 1px solid var(--label); transition: opacity 200ms ease; } .author-columns-list.is-stale { opacity: 0.45; }
.author-column-row, .author-column-wait { position: relative; display: grid; grid-template-columns: minmax(0, 1fr) clamp(220px, 25vw, 340px); gap: clamp(24px, 5vw, 80px); padding: 24px 0; border-bottom: 1px solid var(--line); isolation: isolate; } .author-column-wait > span { align-content: center; }
.author-column-row::before { content: ''; position: absolute; z-index: -1; inset: 0 calc(50% - 50vw) -1px; background: var(--accent); transform: scaleY(0); transform-origin: 50% 100%; transition: transform 560ms var(--ease-out); pointer-events: none; }
.author-column-copy { display: flex; flex-direction: column; gap: 14px; min-width: 0; transition: transform 620ms var(--ease-out); } .author-column-copy h2 { font: 700 clamp(1.25rem, 1rem + 1vw, 1.75rem) / 1.28 var(--font-display); letter-spacing: -0.025em; overflow-wrap: anywhere; } .author-column-copy a { color: var(--label); } .author-column-copy a::after { content: ''; position: absolute; z-index: 1; inset: 0; } .author-column-copy a:focus-visible { outline: none; } .author-column-row:has(a:focus-visible) { border-color: var(--label); box-shadow: 0 2px 0 var(--label); }
.author-column-summary { max-width: 38em; color: var(--label-2); font: var(--text-body); } .author-column-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin-top: auto; color: var(--label-2); font: 500 0.9375rem / 1.5 var(--font); }
/* Without a cover the title's own first letters are the picture. */
.author-column-cover { aspect-ratio: 16 / 10; overflow: hidden; background: var(--accent); container-type: inline-size; } .author-column-cover > .s-image { height: 100%; } .author-column-cover > span:not(.s-image) { display: grid; align-items: end; height: 100%; padding-left: 5cqw; font: 750 26cqw / 1.3 var(--font-display); letter-spacing: -0.05em; white-space: nowrap; transition: transform 900ms var(--ease-out), color 300ms ease; } .is-collection .author-column-cover { aspect-ratio: 1; }
@media (hover: hover) { .author-column-row:hover::before { transform: none; } .author-column-row:hover .author-column-copy { transform: translateX(clamp(0px, 1.4vw, 22px)); } .author-column-row:hover .author-column-cover { background: var(--label); } .author-column-row:hover .author-column-cover > span:not(.s-image) { color: var(--accent); transform: translateY(-8%); } .author-column-row:hover :is(.author-column-summary, .author-column-meta) { color: var(--label); } }
@media (min-width: 822px) { .is-collection .author-column-row { grid-template-columns: clamp(160px, 16vw, 220px) minmax(0, 1fr); } .is-collection .author-column-cover { order: -1; } }
@media (max-width: 821px) { .author-column-row, .author-column-wait { grid-template-columns: minmax(0, 1fr) 112px; gap: 16px; padding: 20px 0; } .author-column-cover { aspect-ratio: 1; } .author-column-copy { gap: 10px; } .author-column-summary { font-size: 0.9375rem; } }
</style>
