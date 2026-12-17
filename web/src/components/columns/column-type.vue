<!--
  A title set as large as its space allows. With `fill` it uses the height of its
  box as well; otherwise only the width decides. Lines surface one after another.
-->
<template>
  <span ref="root" class="set" :class="{ 'is-fill': fill, 'is-in': seen }" :style="{ fontSize: `${setting.size}px`, minHeight: fill && whole ? `${Math.ceil(setting.lines.length * setting.size * LEADING)}px` : undefined }"><span v-for="(line, i) in setting.lines" :key="i" class="set-line" :style="{ '--i': i }"><span>{{ line }}</span></span></span>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue';
import { prefersReducedMotion } from '@/ui';
import { typeset, type Setting } from './typeset';
const props = withDefaults(defineProps<{
  text: string; min?: number; max?: number; maxLines?: number; fill?: boolean; whole?: boolean;
}>(), { min: 30, max: 80, maxLines: 7 });
const LEADING = 1.12;
const root = ref<HTMLElement | null>(null);
const setting = shallowRef<Setting>({ size: props.min, lines: [props.text] });
const seen = ref(prefersReducedMotion());
let last = '';
function fit(force = false) {
  const el = root.value;
  if (!el?.clientWidth) return;
  const key = `${el.clientWidth}:${props.fill ? el.clientHeight : 0}`;
  if (!force && key === last) return;
  last = key;
  // The height of the box without what the text itself added to it.
  if (props.whole) el.style.minHeight = '';
  setting.value = typeset(props.text, { width: el.clientWidth, height: props.fill ? el.clientHeight : Infinity, min: props.min, max: props.max, maxLines: props.maxLines, leading: LEADING, tracking: -0.035, font: getComputedStyle(el).fontFamily, whole: props.whole });
}
let sized: ResizeObserver | undefined;
let watcher: IntersectionObserver | undefined;
watch(() => [props.text, props.min, props.max, props.maxLines], () => fit(true));
onMounted(() => {
  fit();
  if (!root.value) return;
  sized = new ResizeObserver(() => fit());
  sized.observe(root.value);
  void document.fonts.ready.then(() => fit(true));
  watcher = new IntersectionObserver((entries) => { if (entries.some((entry) => entry.isIntersecting)) { seen.value = true; watcher?.disconnect(); } }, { rootMargin: '0px 0px -6% 0px' });
  watcher.observe(root.value);
});
onBeforeUnmount(() => { sized?.disconnect(); watcher?.disconnect(); });
</script>
<style>
.set { display: block; min-width: 0; font-family: var(--font-display); font-weight: 750; line-height: 1.12; letter-spacing: -0.035em; } .set.is-fill { display: flex; flex: 1 1 0; flex-direction: column; justify-content: flex-end; min-height: 0; }
.set-line { display: block; flex: none; overflow: hidden; margin-bottom: -0.12em; padding-bottom: 0.12em; white-space: nowrap; } .set-line > span { display: inline-block; transform: translateY(118%); transition: transform 1000ms var(--ease-out) calc(var(--i) * 80ms); } .set.is-in > .set-line > span { transform: none; }
</style>
