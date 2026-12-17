<!-- A row of words with one line that travels to the current one. Links go places; buttons jump within the page. -->
<template>
  <nav ref="root" class="course-tabs" @keydown="onKey">
    <template v-for="item in items" :key="item.key"><router-link v-if="item.to" :class="itemClass" :to="item.to" :aria-current="item.key === current ? 'page' : undefined">{{ item.label }}<sup v-if="item.count" class="num">{{ item.count }}</sup></router-link><button v-else type="button" :class="itemClass" :aria-current="item.key === current ? 'true' : undefined" @click="emit('select', item.key)">{{ item.label }}</button></template>
    <span class="course-tabs-line" :style="line" aria-hidden="true" />
  </nav>
</template>
<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { RouteLocationRaw } from 'vue-router';
const props = withDefaults(defineProps<{ items: { key: string | number; label: string; count?: number; to?: RouteLocationRaw }[]; current?: string | number; itemClass?: string }>(), { current: undefined, itemClass: '' });
const emit = defineEmits<{ select: [key: string | number] }>();
const root = ref<HTMLElement | null>(null);
const line = ref<Record<string, string>>({ opacity: '0' });
let placed = false;
function place(follow = false) {
  const track = root.value; const el = track?.querySelector<HTMLElement>('[aria-current]');
  if (!track || !el) { line.value = { ...line.value, opacity: '0' }; return; }
  line.value = { width: `${el.offsetWidth}px`, transform: `translateX(${el.offsetLeft}px)`, ...(placed ? {} : { transition: 'none' }) };
  if (el.offsetWidth) placed = true;
  if (follow && track.scrollWidth > track.clientWidth) track.scrollTo({ left: el.offsetLeft - (track.clientWidth - el.offsetWidth) / 2, behavior: 'smooth' });
}
function onKey(event: KeyboardEvent) {
  const all = Array.from(root.value?.querySelectorAll<HTMLElement>('a, button') ?? []);
  const index = all.indexOf(document.activeElement as HTMLElement);
  const next = { ArrowRight: (index + 1) % all.length, ArrowLeft: (index + all.length - 1) % all.length, Home: 0, End: all.length - 1 }[event.key];
  if (index < 0 || next === undefined) return;
  event.preventDefault();
  all[next].focus();
  if (!props.items[next].to) emit('select', props.items[next].key);
}
const sized = new ResizeObserver(() => place());
watch(() => [props.current, props.items], () => nextTick(() => place(true)));
onMounted(() => { place(true); if (root.value) for (const el of [root.value, ...root.value.children]) sized.observe(el); });
onBeforeUnmount(() => sized.disconnect());
</script>
<style>
.course-tabs { position: relative; display: flex; gap: clamp(20px, 2.4vw, 36px); min-width: 0; overflow: auto hidden; scrollbar-width: none; } .course-tabs::-webkit-scrollbar { display: none; } .course-tabs > :is(a, button) { display: flex; flex: none; align-items: center; min-height: 52px; color: var(--label-3); font: 650 1.125rem / 1.2 var(--font-display); letter-spacing: -0.015em; white-space: nowrap; transition: color 200ms ease; } .course-tabs > :is(a, button):hover, .course-tabs > [aria-current] { color: var(--label); } .course-tabs > :focus-visible { outline-offset: -3px; } .course-tabs sup { align-self: flex-start; margin: 12px 0 0 4px; font-size: 0.6875rem; letter-spacing: 0; }
.course-tabs-line { position: absolute; bottom: 0; left: 0; height: 3px; background: var(--label); transition: transform 620ms var(--tide), width 620ms var(--tide), opacity 160ms ease; pointer-events: none; }
</style>
