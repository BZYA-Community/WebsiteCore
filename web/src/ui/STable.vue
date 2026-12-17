<!-- Data table; collapses into stacked cards on phones. -->
<template>
  <div class="s-table-wrap"><SLoading :show="loading">
    <table class="s-table" :style="{ minWidth: minWidth ? `${minWidth}px` : undefined }">
      <thead><tr><th v-for="(column, i) in columns" :key="column.key ?? i" scope="col" :style="{ width: column.width ? `${column.width}px` : undefined, minWidth: column.minWidth ? `${column.minWidth}px` : undefined, textAlign: column.align }"><SCheckbox v-if="column.type === 'selection'" :checked="allOn" :indeterminate="someOn && !allOn" :aria-label="t('common.selectAll')" @update:checked="toggleAll" /><template v-else>{{ column.title }}</template></th></tr></thead>
      <tbody><tr v-for="(row, r) in data" :key="keyOf(row, r)" :class="{ 'is-checked': checkedRowKeys?.includes(keyOf(row, r)) }"><td v-for="(column, i) in columns" :key="column.key ?? i" :class="[column.className, { truncate: column.ellipsis }]" :data-label="column.title" :style="{ textAlign: column.align }"><SCheckbox v-if="column.type === 'selection'" :checked="checkedRowKeys?.includes(keyOf(row, r))" :disabled="column.disabled?.(row)" :aria-label="t('common.select')" @update:checked="toggle(row, r)" /><slot v-else-if="column.key && $slots[column.key]" :name="column.key" :row="row" :index="r" /><Cell v-else-if="column.render" :row="row" :index="r" :render="column.render" /><template v-else>{{ column.key ? (row as Record<string, unknown>)[column.key] ?? '—' : '' }}</template></td></tr></tbody>
    </table>
    <SEmpty v-if="!loading && !data.length" compact :description="emptyText || t('common.noData')" />
  </SLoading></div>
</template>
<script setup lang="ts" generic="T extends object">
import { computed, type FunctionalComponent, type VNodeChild } from 'vue';
import { useI18n } from 'vue-i18n';
import SCheckbox from './SCheckbox.vue'; import SEmpty from './SEmpty.vue'; import SLoading from './SLoading.vue';
import type { TableColumn } from './types';
type Key = string | number;
const props = withDefaults(defineProps<{ columns: TableColumn<T>[]; data: T[]; rowKey?: (row: T) => Key; loading?: boolean; checkedRowKeys?: Key[]; minWidth?: number; emptyText?: string }>(), { rowKey: undefined, checkedRowKeys: undefined, minWidth: undefined, emptyText: '' });
const emit = defineEmits<{ 'update:checkedRowKeys': [keys: Key[]] }>();
const { t } = useI18n();
const Cell: FunctionalComponent<{ row: T; index: number; render: (row: T, index: number) => VNodeChild }> = (cell) => cell.render(cell.row, cell.index) as never;
Cell.props = ['row', 'index', 'render'];
const keyOf = (row: T, index: number): Key => props.rowKey?.(row) ?? ((row as { id?: Key }).id ?? index);
const pickable = computed(() => { const column = props.columns.find((item) => item.type === 'selection'); return props.data.filter((row) => !column?.disabled?.(row)).map((row) => keyOf(row, props.data.indexOf(row))); });
const allOn = computed(() => pickable.value.length > 0 && pickable.value.every((key) => props.checkedRowKeys?.includes(key)));
const someOn = computed(() => pickable.value.some((key) => props.checkedRowKeys?.includes(key)));
const toggleAll = (on: boolean) => { const rest = (props.checkedRowKeys ?? []).filter((key) => !pickable.value.includes(key)); emit('update:checkedRowKeys', on ? [...rest, ...pickable.value] : rest); };
const toggle = (row: T, index: number) => { const key = keyOf(row, index); const keys = props.checkedRowKeys ?? []; emit('update:checkedRowKeys', keys.includes(key) ? keys.filter((item) => item !== key) : [...keys, key]); };
</script>
<style>
.s-table-wrap { overflow-x: auto; border-top: 1px solid var(--label); } .s-table { width: 100%; font: var(--text-subhead); } .s-table th { padding: 12px 14px 12px 0; color: var(--label-3); font: 600 0.75rem / 1.4 var(--font); text-align: start; white-space: nowrap; } .s-table td { padding: 13px 14px 13px 0; border-top: 1px solid var(--line); vertical-align: middle; } .s-table td.truncate { max-width: 260px; } .s-table tbody tr { transition: background-color var(--t-fast) ease; } .s-table tbody tr:hover { background: var(--mint-25); } .s-table tr.is-checked { background: var(--mint-50); }
@media (max-width: 700px) { .s-table { min-width: 0 !important; } .s-table thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); } .s-table tbody, .s-table tr, .s-table td { display: block; } .s-table tr { padding: 10px 0; } .s-table tr + tr { border-top: 1px solid var(--line); } .s-table td { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 6px 0; border: 0; text-align: end !important; } .s-table td.truncate { max-width: none; white-space: normal; } .s-table td::before { content: attr(data-label); flex: none; color: var(--label-3); font: var(--text-footnote); } }
</style>
