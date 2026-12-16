<template>
  <div class="s-number" :class="{ 'is-disabled': disabled }">
    <button type="button" :disabled="disabled || (min !== undefined && (value ?? 0) <= min)" :aria-label="t('common.decrease')" @click="step_(-1)"><i-ph-minus-bold /></button>
    <input class="num" inputmode="decimal" :value="value ?? ''" :disabled="disabled" v-bind="$attrs" :placeholder="placeholder" @change="commit(($event.target as HTMLInputElement).value, $event.target as HTMLInputElement)" @keydown.up.prevent="step_(1)" @keydown.down.prevent="step_(-1)">
    <button type="button" :disabled="disabled || (max !== undefined && (value ?? 0) >= max)" :aria-label="t('common.increase')" @click="step_(1)"><i-ph-plus-bold /></button>
  </div>
</template>
<script setup lang="ts">
import { nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
defineOptions({ inheritAttrs: false });
const props = withDefaults(defineProps<{ value?: number | null; min?: number; max?: number; step?: number; precision?: number; disabled?: boolean; placeholder?: string }>(), { value: null, min: undefined, max: undefined, step: 1, precision: undefined, placeholder: '' });
const emit = defineEmits<{ 'update:value': [value: number | null] }>();
const { t } = useI18n();
const bound = (next: number) => {
  const limited = Math.min(props.max ?? Infinity, Math.max(props.min ?? -Infinity, next));
  return props.precision === undefined ? limited : Number(limited.toFixed(props.precision));
};
const step_ = (direction: number) => { if (!props.disabled) emit('update:value', bound((props.value ?? 0) + props.step * direction)); };
async function commit(raw: string, node: HTMLInputElement) {
  const parsed = Number(raw.trim());
  if (!raw.trim()) emit('update:value', null);
  else if (Number.isFinite(parsed)) emit('update:value', bound(parsed));
  await nextTick();
  node.value = props.value === null || props.value === undefined ? '' : String(props.value);
}
</script>
<style>
.s-number { display: inline-flex; align-items: stretch; height: var(--control-lg); border-bottom: 1px solid var(--line-strong); overflow: hidden; } .s-number:focus-within { border-color: var(--label); }
.s-number input { width: 100%; min-width: 64px; border: 0; outline: 0; background: none; text-align: center; }
.s-number button { width: 44px; flex: none; display: grid; place-items: center; color: var(--accent-ink); font-size: 14px; } .s-number button:hover:not(:disabled) { background: var(--fill); } .s-number button:disabled { color: var(--label-4); } .s-number.is-disabled { opacity: 0.55; }
</style>
