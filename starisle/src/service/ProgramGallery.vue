<script setup lang="ts">
import { computed, ref } from 'vue';
import type { GalleryPhoto } from '../data/markdown';
import type { Program } from './client';
import { t } from '../locales';
import { sameOriginMedia } from './env';

const props = defineProps<{
  photos: GalleryPhoto[];
  images: Program['images'];
}>();
const slides = computed(() => {
  const lookup = new Map(
    props.images.map(({ slot, url }) => [slot, sameOriginMedia(url)]),
  );
  return props.photos
    .map(({ slot, alt }) => ({ slot, alt, src: lookup.get(slot) }))
    .filter((slide) => slide.src);
});
const strip = ref<HTMLDivElement>();
const current = ref(0);
const portrait = ref(false);
function measureSlide(event: Event) {
  const image = event.currentTarget as HTMLImageElement;
  portrait.value = image.naturalHeight > image.naturalWidth * 1.5;
}
function update() {
  const el = strip.value;
  if (el?.clientWidth)
    current.value = Math.round(el.scrollLeft / el.clientWidth);
}
function go(offset: number) {
  const el = strip.value;
  if (el) el.scrollTo({ left: (current.value + offset) * el.clientWidth });
}
</script>

<template>
  <section
    v-if="slides.length"
    class="program-gallery"
    :aria-label="t('program.programPhotos')"
    @keydown.left.prevent="go(-1)"
    @keydown.right.prevent="go(1)"
  >
    <div ref="strip" class="slide-strip" :class="{ portrait }" @scroll.passive="update">
      <a
        v-for="(slide, index) in slides"
        :key="index + '-' + slide.slot"
        :href="slide.src"
        :tabindex="current === index ? 0 : -1"
        target="_blank"
        rel="noopener noreferrer"
      >
        <img
          :src="slide.src"
          :alt="slide.alt || t('program.programPhoto') + ' ' + (index + 1)"
          loading="lazy"
          decoding="async"
          @load="index === 0 && measureSlide($event)"
        />
      </a>
    </div>
    <div class="slide-actions">
      <button
        type="button"
        class="icon-btn"
        :disabled="!current"
        :aria-label="t('program.previousPhoto')"
        @click="go(-1)"
      >
        <Icon name="arrow-left" />
      </button>
      <span aria-live="polite">{{ current + 1 }} / {{ slides.length }}</span>
      <button
        type="button"
        class="icon-btn"
        :disabled="current >= slides.length - 1"
        :aria-label="t('program.nextPhoto')"
        @click="go(1)"
      >
        <Icon name="arrow-right" />
      </button>
    </div>
  </section>
</template>

<style scoped>
.program-gallery {
  min-width: 0;
  margin: 1.5rem 0;
}
.slide-strip {
  display: flex;
  background: var(--wash);
  border-radius: 12px;
  overflow-x: auto;
  overscroll-behavior-x: contain;
  scroll-snap-type: x mandatory;
  scrollbar-width: none;
}
.slide-strip::-webkit-scrollbar {
  display: none;
}
.slide-strip a {
  flex: none;
  width: 100%;
  aspect-ratio: 3/2;
  position: relative;
  scroll-snap-align: start;
  scroll-snap-stop: always;
  cursor: zoom-in;
}
.slide-strip.portrait a {
  /* Give tall posters room to read while keeping the controls on screen. */
  aspect-ratio: 2/5;
  max-height: min(72svh, 760px);
}
.slide-strip a:focus-visible {
  outline-offset: -3px;
}
.slide-strip img {
  display: block;
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.slide-actions {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-top: 6px;
}
.slide-actions span {
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  color: var(--muted);
  text-align: center;
  min-width: 60px;
}
.slide-actions button {
  width: 38px;
  height: 38px;
  border: 1px solid var(--edge);
  border-radius: 50%;
}
.slide-actions button:disabled {
  opacity: 0.4;
}
</style>
