<!--
  A name set as large as its column allows, up to `max`. Lines break between words (Chinese
  included) and come out about equally long.
-->
<template>
  <component :is="tag" ref="root" class="course-title" :style="{ fontSize: `${size}px` }">
    <component :is="to ? 'router-link' : 'span'" :to="to"><span v-for="(line, i) in lines" :key="line + i" class="course-title-line"><span class="lift" :style="{ '--i': i }"><span>{{ line }}</span></span></span></component>
  </component>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { RouteLocationRaw } from 'vue-router';
const props = withDefaults(defineProps<{ text: string; tag?: string; to?: RouteLocationRaw; /** largest size in px */ max?: number; /** most lines before the type has to shrink */ rows?: number }>(), { tag: 'h2', to: undefined, max: 80, rows: 2 });
const root = ref<HTMLElement | null>(null);
const size = ref(48);
const lines = ref<string[]>([props.text]);
const WIDE = /[\u2e80-\u9fff\uac00-\ud7af\uf900-\ufaff\uff00-\uffef]|\p{Extended_Pictographic}/u;
const measure = (text: string) => [...text].reduce((sum, char) => sum + (WIDE.test(char) ? 1 : char === ' ' ? 0.26 : 0.6), 0);
const words = computed(() => {
  const parts = typeof Intl.Segmenter === 'function' ? Array.from(new Intl.Segmenter(undefined, { granularity: 'word' }).segment(props.text), (part) => part.segment) : props.text.split(/(?<=\s)/);
  // Spaces, punctuation and the particle 的 stay with the word before them.
  return parts.reduce<string[]>((list, part) => { if (list.length && (/^[\s\p{P}]+$/u.test(part) || part === '的')) list[list.length - 1] += part; else list.push(part); return list; }, []);
});
function fill(width: number) {
  const out = ['']; let used = 0;
  for (const word of words.value) {
    const next = measure(word);
    if (used && used + next > width) { out.push(''); used = 0; }
    out[out.length - 1] += word; used += next;
  }
  return out;
}
let width = 0;
async function fit() {
  const box = root.value?.clientWidth ?? 0;
  if (!box) return;
  width = box;
  const total = measure(props.text);
  const max = box < 600 ? Math.max(Math.min(props.max, 48), props.max * 0.7) : props.max;
  const most = box < 600 ? props.rows + 1 : props.rows;
  let best = { size: 0, lines: [props.text] };
  for (let count = 1; count <= most; count++) {
    let room = Math.max(total / count, ...words.value.map(measure));
    let out = fill(room);
    while (out.length > count) { room += 0.2; out = fill(room); }
    const next = Math.min(max, (box / Math.max(...out.map((line) => measure(line.trimEnd())))) * 0.985);
    // On a phone the name may be tall, but not taller than it is wide.
    if (count > 1 && box < 600 && next * out.length * 1.08 > box * 0.85) continue;
    if (next > best.size * 1.12) best = { size: next, lines: out };
  }
  // Very long names keep a readable size and wrap as ordinary text.
  const floor = Math.min(max, box < 600 ? 32 : 44);
  size.value = Math.max(floor, Math.floor(best.size));
  lines.value = best.size < floor ? fill(box / floor) : best.lines;
  await nextTick();
  const widest = Math.max(...Array.from(root.value?.querySelectorAll<HTMLElement>('.lift > span') ?? [], (node) => node.offsetWidth));
  if (widest > box) size.value = Math.floor((size.value * box) / widest);
}
const sized = new ResizeObserver(() => { if (root.value && root.value.clientWidth !== width) void fit(); });
watch(() => [props.text, props.max, props.rows], () => void fit());
onMounted(() => { void fit(); if (root.value) sized.observe(root.value); });
onBeforeUnmount(() => sized.disconnect());
</script>
<style>
.course-title { font-family: var(--font-display); font-weight: 800; line-height: 1.14; letter-spacing: -0.04em; } .course-title a { color: inherit; } .course-title-line, .course-title .lift { display: block; } .course-title .lift { overflow: clip; overflow-clip-margin: 0.04em; } .course-title .lift > span { white-space: nowrap; }
</style>
