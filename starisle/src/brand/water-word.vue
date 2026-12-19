<!--
  A word standing in water, built like the mark: the upright half ends at the
  waterline, its reflection is cut into ripples that thin out with depth.
  `level` is how far the water has come up the word (0 to 1). Typing stirs it.
  Purely visual: the parent names whatever this spells.
-->
<template>
  <span ref="root" class="water" :class="{ 'is-fitted': size, 'is-pale': pale }" :style="vars" aria-hidden="true">
    <span class="water-air"><span ref="copy" class="water-copy"><slot>{{ text }}</slot><i ref="foot" /></span></span>
    <span class="water-sea">
      <span v-for="(band, i) in bands" :key="i" :ref="(el: unknown) => { strips[i] = el as HTMLElement }" class="water-band" :style="{ '--top': band[0], '--tall': band[1] }"><span class="water-copy"><slot>{{ text }}</slot></span></span>
    </span>
  </span>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from 'vue';
import { prefersReducedMotion } from '../store';

const props = withDefaults(
  defineProps<{
    text?: string;
    level?: number /** Draw the letters taller, within reason, until they fill the space. */;
    fill?: boolean /** White ripples, for words too dense to read against their own reflection. */;
    pale?: boolean;
  }>(),
  { text: '', level: 0 },
);
// Top and height of every ripple, in heights of the word.
const BANDS = [
  [0.035, 0.13],
  [0.2, 0.1],
  [0.34, 0.075],
  [0.455, 0.053],
  [0.555, 0.035],
  [0.64, 0.024],
  [0.715, 0.016],
  // Only drawn where there is room left underneath.
  [0.79, 0.013],
  [0.87, 0.011],
  [0.955, 0.009],
];
const DEPTH = 0.73;

const root = ref<HTMLElement | null>(null);
const copy = ref<HTMLElement | null>(null);
const foot = ref<HTMLElement | null>(null);
const strips: (HTMLElement | null)[] = [];
const size = ref(0);
const stretch = ref(1);
const room = ref(DEPTH);
const inset = ref(0); // Centres the word and its reflection in the space given.
const bands = computed(() =>
  BANDS.filter(([y, height]) => y + height <= room.value + 0.01),
);
const metrics = ref({ base: 0.95, tall: 0.92 });
const risen = ref(true); // Under water until the first frame is laid out.

// Everything is measured in ems, so one pass at any font size is enough.
function fit() {
  const box = root.value;
  const word = copy.value;
  if (!box || !word || !foot.value || !box.clientWidth || !box.clientHeight)
    return;
  const em = Number.parseFloat(getComputedStyle(word).fontSize);
  if (props.text) {
    // Descenders stand above the water too, or a "g" would read as an "a".
    const drop = /[gjpqy]/.test(props.text) ? 0.2 : 0;
    metrics.value = {
      base: (foot.value.offsetTop + foot.value.offsetHeight) / em + drop,
      tall: 0.735 + drop,
    };
  } else metrics.value = { base: 0.95, tall: 0.92 };
  const wide = box.clientWidth / (word.offsetWidth / em);
  const high = box.clientHeight / (metrics.value.tall * (1 + DEPTH));
  stretch.value = props.fill ? Math.min(1.5, Math.max(1, high / wide)) : 1;
  size.value = Math.min(wide, high / stretch.value);
  const tall = size.value * stretch.value * metrics.value.tall;
  room.value = props.fill
    ? DEPTH
    : Math.max(DEPTH, Math.min(1, box.clientHeight / tall - 1));
  inset.value = Math.max(0, (box.clientHeight - tall * (1 + room.value)) / 2);
}
const vars = computed(() => {
  const tall = size.value * metrics.value.tall * stretch.value;
  return {
    '--size': `${size.value || 100}px`,
    '--inset': `${inset.value}px`,
    '--tall-px': `${tall}px`,
    '--base': `${size.value * metrics.value.base}px`,
    '--stretch': stretch.value,
    '--rise': `${risen.value ? tall : tall * Math.min(1, Math.max(0, props.level))}px`,
  };
});

/* ---------- the surface: always breathing a little, stirred by input ---------- */
const CALM = 0.3;
let energy = CALM;
let frame = 0;
let phase = 0;
let last = 0;
function stir(force = 1) {
  energy = Math.min(2.4, energy + force * 0.6);
}
function ripple(now: number) {
  frame = requestAnimationFrame(ripple);
  const step = Math.min(0.05, (now - last) / 1000);
  last = now;
  energy += (CALM - energy) * step * 1.5;
  phase += step * (1.5 + energy * 1.6);
  const unit = size.value * 0.022;
  strips.forEach((strip, i) => {
    if (strip)
      strip.style.transform = `translateX(${Math.sin(phase + i * 1.05) * energy * unit * (0.5 + i * 0.34)}px) scaleX(${1 - i * 0.014 + Math.cos(phase * 0.8 + i) * energy * 0.012})`;
  });
}

let sized: ResizeObserver | undefined;
onMounted(() => {
  sized = new ResizeObserver(fit);
  if (root.value) sized.observe(root.value);
  void document.fonts?.ready.then(fit);
  fit();
  // Two frames: the submerged state has to be painted once before it can surface.
  requestAnimationFrame(() =>
    requestAnimationFrame(() => {
      risen.value = false;
      stir(2);
    }),
  );
  if (!prefersReducedMotion()) frame = requestAnimationFrame(ripple);
});
onBeforeUnmount(() => {
  sized?.disconnect();
  cancelAnimationFrame(frame);
});
watch(
  () => [props.text, props.fill],
  () => nextTick(fit),
);
watch(
  () => props.level,
  () => stir(),
);
defineExpose({ stir });
</script>

<style>
.water { --word: 800 var(--size) / 1 var(--font-display); position: relative; display: block; width: 100%; height: 100%; color: var(--label); visibility: hidden; user-select: none; -webkit-user-select: none; pointer-events: none; } .water.is-fitted { visibility: visible; }
.water-air, .water-sea { position: absolute; left: 0; width: 100%; transform: translateY(calc(var(--rise) * -1)); transition: transform 1500ms var(--ease-out); }
/* Ink above, white below: the line is where one becomes the other. */
.water.is-pale .water-sea { color: #fff; }
/* The word itself never moves; the cut across it does. */
.water-air { top: var(--inset); height: var(--tall-px); clip-path: inset(-100vh -100vw 0 -100vw); } .water-sea { top: calc(var(--inset) + var(--tall-px)); height: 0; }
.water-copy { position: absolute; left: 0; display: block; width: max-content; font: var(--word); letter-spacing: -0.05em; white-space: pre; transform-origin: 0 var(--base); transition: transform 1500ms var(--ease-out); } .water-copy > i { display: inline-block; width: 0; height: 0; } .water-copy > svg { height: 1em; max-width: none; }
.water-air > .water-copy { top: calc(var(--tall-px) - var(--base)); transform: translateY(var(--rise)) scaleY(var(--stretch)); }
.water-band { position: absolute; top: calc(var(--tall-px) * var(--top)); left: 0; width: 100%; height: calc(var(--tall-px) * var(--tall)); overflow: clip; transform-origin: 42% 0; will-change: transform; }
.water-band > .water-copy { top: calc(var(--tall-px) * var(--top) * -1 - var(--base)); transform: translateY(calc(var(--rise) * -1)) scaleY(calc(var(--stretch) * -1)); }
</style>
