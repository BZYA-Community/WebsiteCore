<!-- Course artwork: the uploaded picture, or the first words of the name standing in a green plane. -->
<template>
  <span class="course-cover" :class="{ 'is-type': !src || broken }"><SImage v-if="src && !broken" plain :src="src" @error="broken = true" /><span v-else aria-hidden="true" :style="{ '--u': units }">{{ word }}</span></span>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
const props = withDefaults(defineProps<{ src?: string; title?: string }>(), { src: '', title: '' });
const broken = ref(false);
watch(() => props.src, () => { broken.value = false; });
// The first real word of the name; single characters like 给 or 第 say nothing on their own.
const word = computed(() => {
  const name = props.title.trim();
  const words = typeof Intl.Segmenter === 'function' ? Array.from(new Intl.Segmenter(undefined, { granularity: 'word' }).segment(name)).filter((part) => part.isWordLike).map((part) => part.segment) : name.split(/\s+/);
  return (words.find((part) => [...part].length > 1) ?? name).slice(0, 8);
});
const units = computed(() => Math.max(1.2, [...word.value].reduce((sum, char) => sum + (char.charCodeAt(0) > 0x2e7f ? 1 : 0.64), 0)));
</script>
<style>
.course-cover { position: relative; display: block; overflow: hidden; aspect-ratio: 16 / 9; } .course-cover > .s-image { position: absolute; inset: 0; height: 100%; }
/* The word stands in the plane up to its ankles, and surfaces when pointed at. */
.course-cover.is-type { container-type: size; background: var(--accent); } .course-cover.is-type > span { position: absolute; bottom: 0; left: 20px; color: var(--label); font: 750 min(44cqh, calc(64cqw / var(--u)), 6.5rem) / 1 var(--font-display); letter-spacing: -0.06em; white-space: nowrap; transform: translateY(16%); transition: transform 900ms var(--ease-out); } @media (hover: hover) { a:hover .course-cover.is-type > span { transform: translateY(-4%); } }
</style>
