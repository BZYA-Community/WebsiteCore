<!-- A row of large pictures that runs off the page: drag it, swipe it, use the arrows or the arrow keys. -->
<template>
  <section class="course-shelf">
    <header class="course-shelf-head">
      <slot name="heading" />
      <div v-if="!atStart || !atEnd" class="course-shelf-arrows"><SButton icon size="lg" variant="plain" tone="neutral" :disabled="atStart" :aria-label="t('courseCatalog.scrollPrevious')" @click="turn(-1)"><i-ph-arrow-left /></SButton><SButton icon size="lg" variant="plain" tone="neutral" :disabled="atEnd" :aria-label="t('courseCatalog.scrollNext')" @click="turn(1)"><i-ph-arrow-right /></SButton></div>
    </header>
    <slot name="actions" />
    <ul ref="track" class="course-shelf-track" :class="{ 'is-loose': loose, 'can-drag': !atStart || !atEnd }" @scroll.passive="measure" @scrollend="loose = false" @pointerdown="grab" @click.capture="swallow" @dragstart.prevent><slot /></ul>
    <span v-show="!atStart || !atEnd" class="course-shelf-line" aria-hidden="true"><i :style="{ width: `${seen * 100}%`, transform: `translateX(${at * 100}%)` }" /></span>
  </section>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, onUpdated, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { prefersReducedMotion } from '@/ui';
const { t } = useI18n();
const track = ref<HTMLElement | null>(null);
const atStart = ref(true);
const atEnd = ref(true);
const seen = ref(1); const at = ref(0);
function measure() {
  const el = track.value;
  if (!el) return;
  const left = Math.abs(el.scrollLeft);
  atStart.value = left < 8;
  atEnd.value = left > el.scrollWidth - el.clientWidth - 8;
  seen.value = el.clientWidth / el.scrollWidth; at.value = left / el.clientWidth;
}
function turn(direction: number) {
  const el = track.value;
  el?.scrollBy({ left: direction * el.clientWidth * 0.8, behavior: prefersReducedMotion() ? 'auto' : 'smooth' });
}
/* ---------- mouse dragging; touch already scrolls by itself ---------- */
const loose = ref(false);
let moved = false; let release: (() => void) | undefined;
function grab(event: PointerEvent) {
  const el = track.value;
  moved = false;
  if (!el || event.pointerType !== 'mouse' || event.button || el.scrollWidth <= el.clientWidth + 8 || (event.target as Element).closest('button')) return;
  const from = event.clientX; const start = el.scrollLeft; let last = from; let time = event.timeStamp; let speed = 0;
  const move = (next: PointerEvent) => {
    if (!moved && Math.abs(next.clientX - from) < 6) return;
    moved = true; loose.value = true;
    speed = speed * 0.6 + ((last - next.clientX) / Math.max(1, next.timeStamp - time)) * 0.4; last = next.clientX; time = next.timeStamp;
    el.scrollLeft = start + from - next.clientX;
  };
  const end = (next: PointerEvent) => {
    release?.();
    if (!moved) return;
    // Let go: glide on to the picture the throw was heading for.
    const aim = el.scrollLeft + (next.timeStamp - time < 80 ? speed * 320 : 0);
    const pad = Number.parseFloat(getComputedStyle(el).paddingLeft);
    const stops = Array.from(el.children as HTMLCollectionOf<HTMLElement>, (item) => Math.min(item.offsetLeft - el.offsetLeft - pad, el.scrollWidth - el.clientWidth));
    const left = stops.reduce((best, stop) => (Math.abs(stop - aim) < Math.abs(best - aim) ? stop : best), 0);
    if (Math.abs(left - el.scrollLeft) < 1) loose.value = false; else el.scrollTo({ left, behavior: prefersReducedMotion() ? 'auto' : 'smooth' });
  };
  release = () => { window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', end); window.removeEventListener('pointercancel', end); release = undefined; };
  window.addEventListener('pointermove', move); window.addEventListener('pointerup', end); window.addEventListener('pointercancel', end);
}
function swallow(event: MouseEvent) { if (moved) { event.preventDefault(); event.stopPropagation(); moved = false; } }
const sized = new ResizeObserver(measure);
onMounted(() => { if (track.value) sized.observe(track.value); measure(); });
onUpdated(measure);
onBeforeUnmount(() => { sized.disconnect(); release?.(); });
</script>
<style>
.course-shelf { padding-top: clamp(40px, 4.6vw, 72px); } .course-shelf-head { display: flex; align-items: center; min-height: 48px; gap: 24px; } .course-shelf-arrows { display: flex; margin: 0 -12px 0 auto; }
ul.course-shelf-track { --shelf-h: clamp(250px, 30vw, 480px); --edge: max(var(--gutter), calc(50vw - var(--appearance-max-width, var(--content-max)) / 2)); position: relative; display: flex; align-items: flex-start; gap: clamp(12px, 1.5vw, 22px); margin: 0 calc(var(--edge) * -1); padding: clamp(12px, 1.2vw, 18px) var(--edge) 22px; overflow-x: auto; overscroll-behavior-x: contain; scroll-snap-type: x mandatory; scroll-padding-inline: var(--edge); scrollbar-width: none; } .course-shelf-track::-webkit-scrollbar { display: none; } .course-shelf-track.can-drag { cursor: grab; } .course-shelf-track.is-loose { scroll-snap-type: none; cursor: grabbing; user-select: none; } .course-shelf-track.is-loose a { cursor: grabbing; }
/* One height, different widths: landscape, portrait, square. Short rows grow to fill the line. */
.course-shelf-track > li { flex: 1 0 calc(var(--shelf-h) * 1.5); min-width: 0; max-width: 100%; scroll-snap-align: start; } .course-shelf-track > li:nth-child(4n + 2) { flex: 0.52 0 calc(var(--shelf-h) * 0.78); } .course-shelf-track > li:nth-child(4n + 3) { flex: 0.8 0 calc(var(--shelf-h) * 1.2); } .course-shelf-track > li:nth-child(4n) { flex: 0.52 0 calc(var(--shelf-h) * 0.78); }
.major-section:nth-of-type(odd) .course-shelf-track > li:nth-child(4n + 1) { flex: 0.52 0 calc(var(--shelf-h) * 0.78); } .major-section:nth-of-type(odd) .course-shelf-track > li:nth-child(4n + 2) { flex: 1 0 calc(var(--shelf-h) * 1.5); }
.course-shelf-line { display: block; height: 3px; background: linear-gradient(var(--line), var(--line)) 0 50% / 100% 1px no-repeat; overflow: hidden; } .course-shelf-line i { display: block; height: 100%; background: var(--label); }
@media (max-width: 600px) { ul.course-shelf-track { --shelf-h: min(88vw, 52svh); } .course-shelf-track > li:nth-child(n), .major-section:nth-of-type(odd) .course-shelf-track > li:nth-child(n) { flex: 1 0 78vw; } } @media (pointer: coarse) { .course-shelf-arrows { display: none; } }
</style>
