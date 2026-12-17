<!-- Segmented control / scope bar. The thumb is one element that slides between options. -->
<template>
  <div ref="root" class="s-seg" :class="[`is-${variant}`, { 'is-block': block }]" role="tablist" :aria-label="label || undefined" @keydown="onKey">
    <span class="s-seg-thumb" :style="thumb" aria-hidden="true" />
    <button v-for="(option, index) in options" :key="option.value" :ref="(el) => { items[index] = el as HTMLElement }" type="button" role="tab" :aria-selected="option.value === value" :tabindex="option.value === value || (!hasValue && index === 0) ? 0 : -1" :disabled="disabled || option.disabled" @click="pick(option.value)">
      <component :is="option.icon" v-if="option.icon" aria-hidden="true" /><span>{{ option.label }}</span><small v-if="option.count !== undefined" class="num">{{ option.count }}</small>
    </button>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { TabOption } from './types';
const props = withDefaults(defineProps<{
  value?: string | number; options: TabOption[];
  /** segmented: filled track; pills: free-standing chips that scroll; line: underlined tabs */
  variant?: 'segmented' | 'pills' | 'line'; block?: boolean; disabled?: boolean; label?: string;
}>(), { value: undefined, variant: 'segmented', label: '' });
const emit = defineEmits<{ 'update:value': [value: string | number]; change: [value: string | number] }>();
const root = ref<HTMLElement | null>(null);
const items: (HTMLElement | null)[] = [];
const thumb = ref<Record<string, string>>({ opacity: '0' });
const hasValue = computed(() => props.options.some((option) => option.value === props.value));
let sized: ResizeObserver | undefined;
let first = true;
function place(scroll = false) {
  const el = items[props.options.findIndex((option) => option.value === props.value)];
  if (!el) { thumb.value = { opacity: '0' }; return; }
  thumb.value = { width: `${el.offsetWidth}px`, height: `${el.offsetHeight}px`, transform: `translate(${el.offsetLeft}px, ${el.offsetTop}px)`, ...(first ? { transition: 'none' } : {}) };
  if (el.offsetWidth) first = false;
  const track = root.value;
  if (scroll && track && track.scrollWidth > track.clientWidth) track.scrollTo({ left: el.offsetLeft - (track.clientWidth - el.offsetWidth) / 2, behavior: 'smooth' });
}
function pick(value: string | number) { if (value !== props.value) { emit('update:value', value); emit('change', value); } }
function onKey(event: KeyboardEvent) {
  const direction = { ArrowRight: 1, ArrowLeft: -1 }[event.key];
  if (!direction) return;
  event.preventDefault();
  const enabled = props.options.map((option, index) => ({ option, index })).filter(({ option }) => !option.disabled);
  const at = enabled.findIndex(({ option }) => option.value === props.value);
  const next = enabled[(at + direction + enabled.length) % enabled.length];
  if (next) { pick(next.option.value); items[next.index]?.focus(); }
}
watch(() => [props.value, props.options], () => nextTick(() => place(true)), { deep: true });
onMounted(() => { place(); sized = new ResizeObserver(() => place()); if (root.value) sized.observe(root.value); void document.fonts?.ready.then(() => place()); });
onBeforeUnmount(() => sized?.disconnect());
</script>
<style>
/* Text and one line. The line travels. */
.s-seg { position: relative; display: inline-flex; gap: 28px; max-width: 100%; overflow-x: auto; scrollbar-width: none; isolation: isolate; } .s-seg::-webkit-scrollbar { display: none; } .s-seg.is-block { display: flex; }
.s-seg button { display: inline-flex; align-items: center; justify-content: center; gap: 7px; flex: none; min-height: 46px; padding: 0; color: var(--label-3); font: 600 1rem / 1.2 var(--font); white-space: nowrap; transition: color 200ms ease; } .s-seg button[aria-selected='true'], .s-seg button:hover:not(:disabled) { color: var(--label); } .s-seg button:disabled { opacity: 0.4; } .s-seg button:focus-visible { outline-offset: -2px; } .s-seg small { align-self: flex-start; margin: 9px 0 0 -3px; font: 600 0.6875rem / 1 var(--font); }
.s-seg-thumb { position: absolute; z-index: -1; top: 0; left: 0; pointer-events: none; transition: transform 520ms var(--tide), width 520ms var(--tide), opacity 160ms ease; } .s-seg-thumb::after { content: ''; position: absolute; right: 0; bottom: 0; left: 0; height: 3px; background: var(--label); }
/* pills: the same idea as a filled waterline, for filters inside a page */
.s-seg.is-pills { gap: 22px; } .s-seg.is-pills button { min-height: 40px; font-size: 0.9375rem; } .s-seg.is-pills .s-seg-thumb::after { bottom: 9px; height: 0.6em; background: var(--accent); }
@media (pointer: coarse) { .s-seg button { min-height: 48px; } }
</style>
