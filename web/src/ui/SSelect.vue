<!-- Pop-up button with a listbox; optional filtering, remote search and multiple selection. -->
<template>
  <PopoverRoot v-model:open="open">
    <PopoverTrigger as-child>
      <button type="button" class="s-select" :class="{ 'is-open': open, 'is-multi': multiple && chosen.length }" :disabled="disabled" v-bind="$attrs" aria-haspopup="listbox" @click="emit('focus')">
        <span v-if="multiple && chosen.length" class="s-select-tags"><STag v-for="item in chosen" :key="item.value" tone="accent">{{ item.label }}</STag></span><span v-else class="truncate" :class="{ 'is-placeholder': !chosen.length }">{{ chosen[0]?.label || placeholder || '—' }}</span><i-ph-caret-up-down-bold aria-hidden="true" />
      </button>
    </PopoverTrigger>
    <PopoverPortal>
      <PopoverContent class="s-menu s-select-pop glass" align="start" :side-offset="6" :collision-padding="12" @open-auto-focus="focusInside">
        <div v-if="filterable" class="s-select-find"><SInput ref="finder" v-model:value="query" size="sm" :placeholder="t('common.search')" :aria-label="t('common.search')" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter.prevent="visible[active] && pick(visible[active])" /></div>
        <div ref="listEl" role="listbox" :aria-multiselectable="multiple || undefined" tabindex="-1" class="s-select-list" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter.prevent="visible[active] && pick(visible[active])" @keydown.space.prevent="visible[active] && pick(visible[active])">
          <div v-for="(option, index) in visible" :key="option.value" role="option" class="s-menu-item" :aria-selected="isOn(option)" :aria-disabled="option.disabled || undefined" :data-highlighted="index === active ? '' : undefined" :data-disabled="option.disabled ? '' : undefined" @pointermove="active = index" @click="pick(option)"><span class="s-menu-label">{{ option.label }}<small v-if="option.description">{{ option.description }}</small></span><i-ph-check-bold v-if="isOn(option)" /></div>
          <p v-if="loading" class="s-select-note"><SSpinner :size="18" /></p><p v-else-if="!visible.length" class="s-select-note">{{ t('common.noData') }}</p>
        </div>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui';
import { computed, nextTick, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import SInput from './SInput.vue';
import SSpinner from './SSpinner.vue';
import STag from './STag.vue';
import type { SelectOption } from './types';
defineOptions({ inheritAttrs: false });
type Value = string | number;
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- the caller's own value type flows through v-model
const props = withDefaults(defineProps<{ value?: any; options: SelectOption[]; multiple?: boolean; filterable?: boolean; remote?: boolean; loading?: boolean; disabled?: boolean; placeholder?: string; max?: number }>(), { value: undefined, placeholder: '', max: 0 });
const emit = defineEmits<{ 'update:value': [value: any]; search: [query: string]; focus: [] }>(); // eslint-disable-line @typescript-eslint/no-explicit-any
const { t } = useI18n();
const open = ref(false); const query = ref(''); const active = ref(0);
const finder = ref<InstanceType<typeof SInput> | null>(null); const listEl = ref<HTMLElement | null>(null);
const values = computed<Value[]>(() => props.multiple ? props.value ?? [] : props.value === undefined || props.value === null ? [] : [props.value]);
const known = new Map<Value, SelectOption>();
const chosen = computed(() => { for (const option of props.options) known.set(option.value, option); return values.value.map((value) => known.get(value) ?? { value, label: String(value) }).filter((option) => props.multiple || option.label !== '0'); });
const visible = computed(() => { const text = query.value.trim().toLowerCase(); return !props.filterable || props.remote || !text ? props.options : props.options.filter((option) => option.label.toLowerCase().includes(text)); });
const isOn = (option: SelectOption) => values.value.includes(option.value);
function pick(option: SelectOption) {
  if (option.disabled) return;
  if (!props.multiple) { emit('update:value', option.value); open.value = false; return; }
  if (isOn(option)) emit('update:value', values.value.filter((value) => value !== option.value));
  else if (!props.max || values.value.length < props.max) emit('update:value', [...values.value, option.value]);
}
function move(step: number) { const size = visible.value.length; if (!size) return; active.value = (active.value + step + size) % size; void nextTick(() => listEl.value?.querySelector('[data-highlighted]')?.scrollIntoView({ block: 'nearest' })); }
function focusInside(event: Event) { event.preventDefault(); void nextTick(() => props.filterable ? finder.value?.focus() : listEl.value?.focus()); }
watch(open, (on) => { if (on) { active.value = Math.max(0, visible.value.findIndex(isOn)); } else query.value = ''; });
watch(query, (text) => { active.value = 0; if (open.value) emit('search', text); });
</script>
<style>
.s-select { display: flex; align-items: center; justify-content: space-between; gap: 10px; width: 100%; min-height: var(--control-lg); padding: 6px 0; border-bottom: 1px solid var(--line-strong); text-align: start; font: var(--text-callout); transition: box-shadow var(--t-fast) ease, background-color var(--t-fast) ease; } .s-select:hover:not(:disabled), .s-select.is-open { border-color: var(--label); } .s-select:disabled { opacity: 0.55; } .s-select > svg { flex: none; color: var(--label-2); } .s-select .is-placeholder { color: var(--label-3); } .s-select-tags { display: flex; flex-wrap: wrap; gap: 5px; min-width: 0; }
.s-select-pop { width: max(220px, var(--reka-popover-trigger-width)); max-height: min(360px, var(--reka-popover-content-available-height)); display: flex; flex-direction: column; overflow: hidden; transform-origin: var(--reka-popover-content-transform-origin); } .s-select-list { overflow: auto; outline: 0; } .s-select-find { padding: 0 18px 6px; } .s-select-note { display: grid; place-items: center; padding: 16px; color: var(--label-3); font: var(--text-footnote); } .s-menu-item small { display: block; color: var(--label-3); font: var(--text-footnote); } .s-menu-item[aria-selected='true'] svg { color: var(--accent-ink); }
</style>
