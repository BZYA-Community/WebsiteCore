<template>
  <nav v-if="pages > 1 || showAlways" class="s-pages" :aria-label="t('common.pagination')">
    <SButton icon size="sm" variant="plain" tone="neutral" :disabled="page <= 1 || disabled" :aria-label="t('common.previousPage')" @click="go(page - 1)"><i-ph-caret-left-bold /></SButton>
    <template v-for="(item, index) in items" :key="index"><span v-if="item === 0" class="s-pages-gap" aria-hidden="true">…</span><button v-else type="button" class="num" :aria-current="item === page ? 'page' : undefined" :disabled="disabled" @click="go(item)">{{ item }}</button></template>
    <SButton icon size="sm" variant="plain" tone="neutral" :disabled="page >= pages || disabled" :aria-label="t('common.nextPage')" @click="go(page + 1)"><i-ph-caret-right-bold /></SButton>
    <SSelect v-if="pageSizes?.length" class="s-pages-size" :value="pageSize" :options="pageSizes.map((n) => ({ value: n, label: t('common.perPage', { n }) }))" @update:value="emit('update:pageSize', $event)" />
  </nav>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue'; import SSelect from './SSelect.vue';
const props = withDefaults(defineProps<{ page: number; pageSize?: number; itemCount: number; pageSizes?: number[]; disabled?: boolean; showAlways?: boolean }>(), { pageSize: 20, pageSizes: undefined });
const emit = defineEmits<{ 'update:page': [page: number]; 'update:pageSize': [size: number] }>();
const { t } = useI18n();
const pages = computed(() => Math.max(1, Math.ceil(props.itemCount / props.pageSize)));
const items = computed(() => { const n = pages.value; if (n <= 7) return Array.from({ length: n }, (_, i) => i + 1); const p = Math.min(Math.max(props.page, 3), n - 2); return [1, ...(p > 3 ? [0] : []), p - 1, p, p + 1, ...(p < n - 2 ? [0] : []), n].filter((v, i, a) => v === 0 || a.indexOf(v) === i); });
const go = (next: number) => { if (next >= 1 && next <= pages.value && next !== props.page) emit('update:page', next); };
</script>
<style>
.s-pages { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 4px; padding: 16px 0; } .s-pages > button:not(.s-btn) { min-width: 36px; height: 36px; padding: 0 8px; border-radius: var(--r-full); color: var(--label-2); font: 500 0.875rem / 1 var(--font); transition: background-color var(--t-fast) ease; } .s-pages > button:not(.s-btn):hover { background: var(--fill); } .s-pages > button[aria-current] { color: #fff !important; background: var(--label) !important; font-weight: 600; } .s-pages-gap { width: 24px; text-align: center; color: var(--label-3); } .s-pages-size { width: auto; min-height: 36px; margin-left: 8px; font-size: 0.8125rem; }
</style>
