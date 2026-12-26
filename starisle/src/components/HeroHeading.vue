<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue';
import { en, reduced, prefersReducedMotion } from '../store';
import { t } from '../locales';
const props = defineProps<{ paused: boolean }>();
const title = ref<HTMLElement>();
const first = computed(() => t('landing.learnAiTogether'));
const parts = computed(() =>
  en.value ? first.value.split(' ') : Array.from(first.value),
);
const actions = computed(() => [
  t('landing.makeIdea'),
  t('landing.experiment'),
  t('landing.shareDiscovery'),
  t('landing.showWork'),
]);
const current = ref(0);
const inView = ref(false);
const enabled = ref(false);
let timer = 0;
function schedule() {
  clearInterval(timer);
  enabled.value = !prefersReducedMotion() && !props.paused;
  if (!enabled.value || !inView.value || document.hidden) return;
  timer = window.setInterval(() => {
    current.value = (current.value + 1) % actions.value.length;
  }, 4800);
}
const observer = new IntersectionObserver(
  ([entry]) => {
    inView.value = entry.isIntersecting;
    schedule();
  },
  { threshold: 0.25 },
);
onMounted(() => {
  if (title.value) observer.observe(title.value);
  document.addEventListener('visibilitychange', schedule);
  reduced.addEventListener('change', schedule);
  schedule();
});
watch(() => props.paused, schedule);
onBeforeUnmount(() => {
  observer.disconnect();
  document.removeEventListener('visibilitychange', schedule);
  reduced.removeEventListener('change', schedule);
  window.clearInterval(timer);
});
</script>
<template>
  <h1 ref="title" class="kinetic-title" :aria-label="first + ' ' + actions[0]">
    <span class="first-line" aria-hidden="true" :key="first"
      ><span v-for="(part, i) in parts" :key="i" :style="{ '--n': i }">{{
        part + (en && i + 1 !== parts.length ? ' ' : '')
      }}</span></span
    >
    <span class="changing-line" aria-hidden="true">
      <Transition name="phrase" type="transition">
        <em :key="current">{{ actions[current] }}</em>
      </Transition>
    </span>
  </h1>
</template>
<style scoped>
.first-line {
  display: block;
  perspective: 800px;
}
.first-line span {
  display: inline-block;
  white-space: pre;
  transform-origin: 50% 90%;
  animation: unfold 0.82s var(--ease-out) both;
  animation-delay: calc(0.08s + var(--n) * 41ms);
}
.changing-line {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  perspective: 940px;
  overflow: clip;
  overflow-clip-margin: 0.1em;
}
.changing-line em {
  grid-area: 1/1;
  justify-self: center;
  max-width: 100%;
  width: fit-content;
  transform-origin: 50% 50%;
  line-height: inherit;
  white-space: nowrap;
}
.phrase-enter-active {
  transition:
    opacity 0.49s 0.1s,
    transform 0.7s var(--ease-out) 0.075s,
    filter 0.6s 0.1s;
}
.phrase-leave-active {
  transition:
    opacity 0.34s,
    transform 0.44s cubic-bezier(0.4, 0, 0.75, 1),
    filter 0.41s;
}
.phrase-enter-from {
  opacity: 0;
  transform: translateY(0.45em) rotateX(-35deg);
  filter: blur(6px);
}
.phrase-leave-to {
  opacity: 0;
  transform: translateY(-0.38em) rotateX(32deg);
  filter: blur(5px);
}
@keyframes unfold {
  from {
    opacity: 0;
    transform: translateY(0.55em) rotateX(-68deg);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
</style>
