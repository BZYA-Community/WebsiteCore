<script lang="ts">
const readyLists = new Set<string>();
</script>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { account, prefersReducedMotion } from '../store';
import { t } from '../locales';
import { syncState } from '../data/catalog';

const props = defineProps<{
  kind: 'projects' | 'courses' | 'columns' | 'programs' | 'home';
  count: number;
  loading?: boolean;
}>();
const route = useRoute();
const content = ref<HTMLElement>();
const pending = ref(
  !!props.count &&
    !readyLists.has(props.kind) &&
    !prefersReducedMotion() &&
    !route.query.new &&
    !route.query.open &&
    account.value.guideStep === undefined,
);
let active = true;
let minimum = 0,
  timeout = 0,
  frame = 0;
let stopSync: (() => void) | undefined;
function reveal() {
  if (!active || !pending.value) return;
  readyLists.add(props.kind);
  pending.value = false;
  window.clearTimeout(timeout);
  window.clearTimeout(minimum);
  stopSync?.();
}
// Mount real cards beneath the placeholder, so the first paint matches the list geometry
// and the covers that actually appear above the fold get decoded immediately.
onMounted(() => {
  if (!pending.value) return;
  const beat = new Promise<void>((resolve) => {
    minimum = window.setTimeout(resolve, 370);
  });
  timeout = window.setTimeout(reveal, 1100);
  frame = requestAnimationFrame(() => {
    const images = Array.from(
      content.value?.querySelectorAll('img') || [],
    ).slice(0, 12);
    const covers = Promise.allSettled(images.map((image) => image.decode()));
    const source =
      syncState.value === 'loading'
        ? new Promise<void>((resolve) => {
            stopSync = watch(syncState, (value) => {
              if (value !== 'loading') resolve();
            });
          })
        : Promise.resolve();
    void Promise.all([beat, covers, source, document.fonts.ready]).then(reveal);
  });
});
watch([() => route.fullPath, () => props.count], reveal);
onBeforeUnmount(() => {
  active = false;
  stopSync?.();
  cancelAnimationFrame(frame);
  window.clearTimeout(timeout);
  window.clearTimeout(minimum);
});
</script>
<template>
  <div class="collection" :aria-busy="pending || !!loading">
    <div class="loaded-list" ref="content" :inert="pending || !!loading"><slot /></div>
    <Transition name="ready-list">
      <div
        v-if="pending || loading"
        class="preview-loading"
        :class="'waiting-' + kind"
        role="status"
        :aria-label="t('common.loading')"
      >
        <div v-if="kind === 'columns'" aria-hidden="true">
          <div class="skeleton-story" v-for="n in Math.min(count || 6, 6)" :key="n">
            <div class="skeleton-text">
              <div class="mock-author"><i /><i /></div>
              <i class="mock-title" /><i /><i /><i class="mock-label" />
            </div>
            <i v-if="n !== 1" class="mock-thumb" />
          </div>
        </div>
        <div v-else-if="kind === 'programs'" aria-hidden="true">
          <div class="skeleton-event" v-for="n in Math.min(count || 6, 8)" :key="n">
            <i />
            <div><i class="mock-title" /><i /></div>
            <i />
          </div>
        </div>
        <div
          v-else
          class="skeleton-grid"
          :class="kind === 'home' ? 'mock-feed' : 'list-grid'"
          aria-hidden="true"
        >
          <div class="mock-tile" v-for="n in Math.min(count || 6, kind === 'home' ? 12 : 8)" :key="n">
            <i class="mock-art" v-if="kind !== 'home' || n % 3 !== 2" />
            <div class="skeleton-text">
              <i class="mock-label" />
              <i class="mock-title" />
              <template v-if="kind !== 'courses'"><i /><i /></template>
              <div class="mock-author"><i /><i /></div>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>
<style scoped>
.collection {
  position: relative;
  isolation: isolate;
  min-width: 0;
}
.loaded-list {
  display: contents;
}
.preview-loading {
  position: absolute;
  inset: 0;
  z-index: 1;
  overflow: hidden;
  background: #fff;
  pointer-events: none;
  --paper: #edf0f3;
  --light: #f4f5f7;
}
.preview-loading i {
  display: block;
  border-radius: 5px;
  background: var(--paper);
  height: 12px;
  position: relative;
  overflow: hidden;
  max-width: 100%;
}
.preview-loading i::before {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(100deg, transparent 10%, #ffffffa8 50%, transparent 88%);
  animation: sweep 1.3s ease-in-out infinite;
  animation-delay: var(--offset, -0.35s);
}
.preview-loading .mock-label {
  height: 12px;
  width: 32%;
}
.preview-loading .mock-title {
  height: 19px;
  width: 74%;
  margin: 8px 0 5px;
}
.skeleton-text {
  display: grid;
  gap: 12px;
  align-content: start;
  min-width: 0;
}
.skeleton-text > i:nth-last-of-type(2) {
  width: 93%;
}
.skeleton-text > i:last-of-type:not(.mock-title, .mock-label) {
  width: 58%;
}
.skeleton-grid .mock-tile,
.skeleton-story,
.skeleton-event {
  animation: pale 0.86s ease-in-out infinite alternate;
}
.skeleton-grid .mock-tile:nth-child(2n),
.skeleton-story:nth-child(2n),
.skeleton-event:nth-child(2n) {
  --offset: -0.15s;
  animation-delay: -0.24s;
}
.skeleton-grid .mock-tile:nth-child(3n) {
  --offset: 0s;
  animation-delay: -0.4s;
}
.mock-tile {
  border: 1px solid #eceff2;
  border-radius: 17px;
  overflow: hidden;
}
.mock-tile .mock-art {
  aspect-ratio: 1.88;
  height: auto;
  border-radius: 0;
  width: 100%;
}
.mock-tile .skeleton-text {
  padding: 20px 18px;
}
.mock-tile .mock-author {
  margin-top: 7px;
}
.mock-author {
  display: flex;
  gap: 10px;
  align-items: center;
}
.mock-author i:first-child {
  width: 26px;
  height: 26px;
  border-radius: 50%;
}
.mock-author i:nth-child(2) {
  height: 11px;
  width: 72px;
}
.waiting-courses .mock-tile {
  border: none;
  border-radius: 0;
}
.waiting-courses .mock-art {
  aspect-ratio: 16/9;
  border-radius: 14px;
}
.waiting-courses .skeleton-text {
  padding: 20px 3px;
}
.waiting-courses .mock-label {
  width: 39%;
}
.waiting-courses .mock-title {
  width: 85%;
}
.skeleton-story {
  display: flex;
  align-items: center;
  gap: 3%;
  padding: 24px 7% 24px 0;
  border-top: 1px solid var(--edge);
  min-height: 207px;
}
.skeleton-story .skeleton-text {
  flex: 1;
}
.skeleton-story .mock-label {
  width: 23%;
  margin-top: 8px;
}
.skeleton-story .mock-title {
  width: 66%;
}
.skeleton-story i:nth-of-type(3) {
  width: 74%;
}
.skeleton-story i:nth-of-type(2) {
  width: 96%;
}
.skeleton-story .mock-thumb {
  width: 22%;
  min-width: 156px;
  height: auto;
  aspect-ratio: 1.7;
  border-radius: 9px;
}
.skeleton-story .mock-author i:nth-child(2) {
  width: 123px;
}
.skeleton-event {
  display: flex;
  align-items: center;
  gap: 26px;
  min-height: 114px;
  padding: 16px 18px 16px 5px;
  border-top: 1px solid var(--edge);
}
.skeleton-event > i:first-child {
  width: 54px;
  height: 54px;
  border-radius: 13px;
}
.skeleton-event > i:last-child {
  width: 19%;
}
.skeleton-event > div {
  flex: 1;
  display: grid;
  gap: 10px;
}
.skeleton-event .mock-title {
  margin: 0;
  width: 68%;
}
.skeleton-event div i:last-child {
  width: 42%;
}
.mock-feed {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  align-items: start;
  gap: 18px;
}
.mock-feed .mock-art {
  aspect-ratio: 1.6;
}
.mock-feed .mock-tile:nth-child(3n) .mock-art {
  aspect-ratio: 1.1;
}
@container feed (max-width:1070px) {
  .mock-feed {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@container feed (max-width:738px) {
  .mock-feed {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}
@container feed (max-width:323px) {
  .mock-feed {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 720px) {
  .skeleton-story {
    padding-right: 0;
  }
  .skeleton-story .mock-thumb,
  .skeleton-event > i:last-child {
    display: none;
  }
  .skeleton-event {
    gap: 14px;
  }
  .skeleton-event > i:first-child {
    width: 40px;
    height: 40px;
  }
  .skeleton-event .mock-title {
    width: 90%;
  }
  .skeleton-event div i:last-child {
    width: 72%;
  }
  .mock-feed .skeleton-text {
    padding: 12px;
  }
}
@keyframes sweep {
  from {
    transform: translateX(-100%);
  }
  to {
    transform: translateX(100%);
  }
}
@keyframes pale {
  from {
    opacity: 0.96;
  }
  to {
    opacity: 0.64;
  }
}
.ready-list-leave-active {
  transition: opacity 0.21s ease;
}
.ready-list-leave-to {
  opacity: 0;
}
</style>
