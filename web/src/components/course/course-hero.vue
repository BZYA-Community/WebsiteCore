<!--
  One course across the whole window. The picture leads; a light-green plane in
  its corner carries the name, and scrolling raises the waterline over it.
-->
<template>
  <section class="course-hero" :class="{ 'is-plain': !src || broken, 'is-ready': ready, 'is-tall': tall }">
    <div v-if="src && !broken" class="course-hero-picture"><img ref="img" :src="src" alt="" fetchpriority="high" decoding="async" @load="ready = true" @error="broken = true"></div>
    <span class="course-hero-pane" aria-hidden="true" /><span class="course-hero-tide" aria-hidden="true" />
    <div class="course-hero-plane"><slot name="above" /><course-title :tag="tag" :class="titleClass" :text="course.title" :to="to" /><div class="course-hero-strip"><slot /></div></div>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import type { RouteLocationRaw } from 'vue-router';
import type { CourseItem } from '@/api/course';
const props = withDefaults(defineProps<{ course: CourseItem; to?: RouteLocationRaw; tag?: string; titleClass?: string; tall?: boolean }>(), { to: undefined, tag: 'h2', titleClass: '' });
const src = computed(() => props.course.cover);
const ready = ref(false); const broken = ref(false); const img = ref<HTMLImageElement | null>(null);
watch(src, () => { ready.value = false; broken.value = false; });
onMounted(() => { if (img.value?.complete && img.value.naturalWidth) ready.value = true; });
</script>
<style>
.course-hero { --edge: max(var(--gutter), calc(50vw - var(--appearance-max-width, var(--content-max)) / 2)); position: relative; display: flex; align-items: flex-end; min-height: clamp(420px, calc(var(--view-h-full) * 0.74), 760px); margin: 0 calc(var(--edge) * -1); overflow: clip; background: var(--accent); isolation: isolate; view-timeline: --hero block; } .course-hero.is-tall { min-height: clamp(520px, calc(var(--view-h-full) - 84px), 900px); } .course-hero.is-plain { min-height: 0; padding-top: clamp(48px, 9vw, 140px); }
.course-hero-picture { position: absolute; z-index: -3; inset: 0; overflow: hidden; } .course-hero-picture img { width: 100%; height: 100%; object-fit: cover; transform: scale(1.14); transition: transform 1800ms var(--ease-out); } .is-ready > .course-hero-picture img { transform: none; } @media (hover: hover) { .course-hero:has(a:hover) > .course-hero-picture img { transform: scale(1.035); } }
/* Green until the picture is here, then the water goes down. */
.course-hero-pane { position: absolute; z-index: -2; inset: 0; background: var(--accent); transform-origin: 50% 100%; transition: transform 1100ms var(--tide); } .is-ready > .course-hero-pane { transform: scaleY(0); }
.course-hero-tide { position: absolute; z-index: -2; inset: 0; background: var(--accent); transform: scaleY(0); transform-origin: 50% 100%; }
.course-hero-plane { width: fit-content; min-width: min(560px, 100%); max-width: min(100%, calc(var(--edge) + 720px)); padding: 24px 40px 28px var(--edge); background: var(--accent); } .course-hero-plane > .course-title { width: min(calc(100vw - var(--edge) * 2), 620px); max-width: 100%; }
.course-hero-strip { display: flex; flex-wrap: wrap; align-items: center; gap: 14px 28px; margin-top: 12px; }
@media (max-width: 821px) { .course-hero, .course-hero.is-tall { min-height: 74svh; } .course-hero.is-plain { min-height: 0; } .course-hero-plane { width: 100%; max-width: none; padding: 18px var(--gutter) 20px; } .course-hero-picture { bottom: 150px; } }
@supports (animation-timeline: view()) { @media (prefers-reduced-motion: no-preference) {
  .course-hero-tide { animation: hero-tide linear both; animation-timeline: --hero; animation-range: exit 0% exit 100%; } @keyframes hero-tide { to { transform: scaleY(0.92); } }
  .course-hero-picture { animation: hero-sink linear both; animation-timeline: --hero; animation-range: exit 0% exit 100%; } @keyframes hero-sink { to { transform: translateY(16%); } }
} }
</style>
