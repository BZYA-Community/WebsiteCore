<!-- Two native date fields bound to a [startMs, endMs] pair (end is inclusive). -->
<template>
  <div class="s-daterange" role="group"><input type="date" :value="day(value?.[0])" :max="day(value?.[1])" :aria-label="startPlaceholder" @change="set(0, $event)"><span aria-hidden="true">–</span><input type="date" :value="day(value?.[1])" :min="day(value?.[0])" :aria-label="endPlaceholder" @change="set(1, $event)"><SButton v-if="value" icon size="sm" variant="plain" tone="neutral" :aria-label="t('common.clear')" @click="emit('update:value', null); part = [undefined, undefined]"><i-ph-x /></SButton></div>
</template>
<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue';
const props = withDefaults(defineProps<{ value?: [number, number] | null; startPlaceholder?: string; endPlaceholder?: string }>(), { value: null, startPlaceholder: '', endPlaceholder: '' });
const emit = defineEmits<{ 'update:value': [value: [number, number] | null] }>();
const { t } = useI18n();
const part = ref<[number | undefined, number | undefined]>([undefined, undefined]);
const day = (ms?: number) => { if (!ms) return undefined; const d = new Date(ms); return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`; };
function set(index: 0 | 1, event: Event) { const raw = (event.target as HTMLInputElement).value; const next: [number | undefined, number | undefined] = [props.value?.[0] ?? part.value[0], props.value?.[1] ?? part.value[1]]; next[index] = raw ? new Date(`${raw}T00:00:00`).getTime() : undefined; part.value = next; emit('update:value', next[0] && next[1] ? [next[0], next[1]] : null); }
</script>
<style>.s-daterange { display: inline-flex; max-width: 100%; align-items: center; gap: 6px; min-height: var(--control-lg); padding: 0; border-bottom: 1px solid var(--line-strong); color: var(--label-3); font: var(--text-callout); } .s-daterange:focus-within { border-color: var(--label); } .s-daterange input { flex: 1 1 0; width: 8.6em; min-width: 0; border: 0; outline: 0; background: none; color: var(--label); accent-color: var(--mint-500); }</style>
