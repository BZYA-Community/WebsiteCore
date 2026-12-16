<!-- Growing textarea that offers completions after @ or #. -->
<template>
  <div class="s-mention"><textarea ref="el" :value="value" :placeholder="placeholder" :disabled="disabled" :rows="minRows" :maxlength="maxlength" v-bind="$attrs" role="combobox" aria-autocomplete="list" :aria-expanded="shown" :aria-controls="id" @input="onInput" @keydown="onKey" @click="detect" @blur="close" @focus="emit('focus')" />
    <Transition name="pop"><div v-if="shown" :id="id" class="s-menu glass s-mention-pop" role="listbox" :style="spot"><div v-for="(option, index) in options" :key="option.value" role="option" class="s-menu-item" :aria-selected="index === active" :data-highlighted="index === active ? '' : undefined" @pointermove="active = index" @mousedown.prevent="choose(option)"><SAvatar v-if="option.avatar" :src="option.avatar" :size="24" /><span class="s-menu-label truncate">{{ trigger }}{{ option.label }}</span></div></div></Transition>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId, watch } from 'vue';
import SAvatar from './SAvatar.vue';
import type { MentionOption } from './types';
defineOptions({ inheritAttrs: false });
const props = withDefaults(defineProps<{ value: string; options?: MentionOption[]; prefix?: string[]; placeholder?: string; disabled?: boolean; loading?: boolean; minRows?: number; maxRows?: number; maxlength?: number }>(), { options: () => [], prefix: () => ['@', '#'], placeholder: '', minRows: 1, maxRows: 16, maxlength: undefined });
const emit = defineEmits<{ 'update:value': [value: string]; search: [query: string, prefix: string]; focus: [] }>();
const el = ref<HTMLTextAreaElement | null>(null); const id = useId();
const trigger = ref(''); const from = ref(-1); const active = ref(0); const spot = ref({ top: '0px', left: '0px' });
const shown = computed(() => from.value >= 0 && props.options.length > 0);
function fit() { const node = el.value; if (!node) return; node.style.height = 'auto'; if (!node.scrollHeight) return; /* hidden tab: keep the natural height */ const line = Number.parseFloat(getComputedStyle(node).lineHeight) || 24; node.style.height = `${Math.min(node.scrollHeight, line * props.maxRows)}px`; }
function detect() {
  const node = el.value; if (!node) return;
  const before = node.value.slice(0, node.selectionStart); const at = Math.max(...props.prefix.map((mark) => before.lastIndexOf(mark))); const query = before.slice(at + 1);
  if (at < 0 || /\s/.test(query) || query.length > 30) { close(); return; }
  from.value = at; trigger.value = before[at]; active.value = 0; locate(node, before.slice(0, at)); emit('search', query, trigger.value);
}
// Mirror the text to find where the caret sits.
function locate(node: HTMLTextAreaElement, text: string) {
  const mirror = document.createElement('div'); const style = getComputedStyle(node);
  for (const key of ['font', 'lineHeight', 'letterSpacing', 'padding', 'border', 'boxSizing', 'wordBreak', 'overflowWrap'] as const) mirror.style[key] = style[key];
  Object.assign(mirror.style, { position: 'absolute', visibility: 'hidden', whiteSpace: 'pre-wrap', width: `${node.clientWidth}px` }); mirror.textContent = text; const mark = document.createElement('span'); mark.textContent = '​'; mirror.append(mark); document.body.append(mirror);
  spot.value = { top: `${mark.offsetTop - node.scrollTop + Number.parseFloat(style.lineHeight) + 6}px`, left: `${Math.max(0, Math.min(mark.offsetLeft, node.clientWidth - 220))}px` }; mirror.remove();
}
const close = () => { from.value = -1; };
async function onInput(event: Event) { const node = event.target as HTMLTextAreaElement; emit('update:value', node.value); detect(); await nextTick(); if (node.value !== props.value) node.value = props.value; fit(); }
async function choose(option: MentionOption) { const node = el.value; if (!node) return; const start = from.value; const head = `${props.value.slice(0, start)}${trigger.value}${option.value} `; emit('update:value', head + props.value.slice(node.selectionStart)); close(); await nextTick(); node.focus(); node.setSelectionRange(head.length, head.length); fit(); }
function onKey(event: KeyboardEvent) { if (!shown.value || event.isComposing) return; const step = { ArrowDown: 1, ArrowUp: -1 }[event.key]; if (step) { event.preventDefault(); active.value = (active.value + step + props.options.length) % props.options.length; } else if (event.key === 'Enter' || event.key === 'Tab') { event.preventDefault(); event.stopPropagation(); void choose(props.options[active.value]); } else if (event.key === 'Escape') { event.stopPropagation(); close(); } }
watch(() => props.value, () => nextTick(fit)); onMounted(fit);
defineExpose({ focus: () => el.value?.focus(), el });
</script>
<style>.s-mention { position: relative; width: 100%; min-width: 0; } .s-mention textarea { display: block; width: 100%; padding: 0; border: 0; outline: 0; background: none; resize: none; font: var(--text-body); } .s-mention-pop { position: absolute; width: 220px; max-height: 240px; animation: none; transform-origin: 0 0; }</style>
