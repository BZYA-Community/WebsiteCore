<script setup lang="ts">
import { computed, watch, ref, onMounted, onBeforeUnmount } from 'vue';
import { prefersReducedMotion } from '../store';
import { t } from '../locales';
const props = defineProps<{ active: number; paused: boolean }>();
// Each illustration has an independent click state. Pointer input is optional, so the
// same controls work as discrete switches with a keyboard or reduced motion.
const opened = ref([false, false, false]);
const over = ref(false);
const pinned = computed(() => opened.value[props.active]);
const label = computed(
  () =>
    [
      t('landing.turnThePage'),
      t('landing.explodeOrAssembleTheBlocks'),
      t('landing.rotateTheGlobe'),
    ][props.active],
);
// Keep high-frequency pointer input out of Vue's render cycle. Cache the SVG
// elements, read geometry once per entry, then write only the active scene.
const root = ref<HTMLButtonElement>();
let observer: IntersectionObserver | undefined;
let visible = true;
function syncVisibility() {
  if (!root.value) return;
  const idle = !visible || document.hidden;
  root.value.classList.toggle('offstage', idle);
  if (idle) {
    cancelAnimationFrame(frame);
    frame = last = 0;
    over.value = false;
    targetX = targetY = 0;
    resetBounds();
  } else schedule();
}
let rect: DOMRect | undefined;
let px = 0,
  py = 0,
  targetX = 0,
  targetY = 0,
  mix = 0,
  progress = 0;
let frame = 0,
  last = 0;
let turningPage: SVGGElement | null,
  book: SVGGElement | null,
  routes: SVGGElement | null;
let meridians: SVGGElement | null, satellite: SVGGElement | null;
let cells: SVGGElement[] = [];
const bound = (value: number) => Math.max(-1, Math.min(1, value));
function aim(event: PointerEvent) {
  if (
    props.paused ||
    event.pointerType === 'touch' ||
    prefersReducedMotion() ||
    !root.value
  )
    return;
  rect ??= root.value.getBoundingClientRect();
  if (!rect.width || !rect.height) return;
  targetX = bound(((event.clientX - rect.left) / rect.width - 0.5) * 2.45);
  targetY = bound(((event.clientY - rect.top) / rect.height - 0.5) * 2.25);
  over.value = true;
  schedule();
}
function resetBounds() {
  rect = undefined;
}
function leave() {
  resetBounds();
  over.value = false;
  targetX = targetY = 0;
  schedule();
}
function schedule() {
  if (!frame && root.value && visible && !document.hidden)
    frame = requestAnimationFrame(draw);
}
function draw(now: number) {
  frame = 0;
  const still = props.paused || prefersReducedMotion();
  const dt = last ? Math.min(65, now - last) : 16;
  last = now;
  const damp = still ? 1 : 1 - Math.exp(-dt / (over.value ? 55 : 96));
  const goal = over.value ? 1 : 0;
  const pinnedGoal = pinned.value ? 1 : 0;
  px += (targetX - px) * damp;
  py += (targetY - py) * damp;
  mix += (goal - mix) * damp;
  progress += (pinnedGoal - progress) * (still ? 1 : 1 - Math.exp(-dt / 107));
  if (props.active === 0 && turningPage && book) {
    // A page hinges at the spine. The other leaves move as one layer.
    const fraction = Math.max(
      0.006,
      Math.min(0.994, 0.006 + mix * 0.41 - px * 0.38),
    );
    const turn = Math.cos(Math.PI * (fraction + (1 - fraction * 2) * progress));
    turningPage.style.transform =
      'scaleX(' + turn + ') skewY(' + (1 - turn * turn) * 19 + 'deg)';
    turningPage.style.opacity = String(
      Math.min(1, Math.max(progress, mix) * 2),
    );
    book.style.transform =
      'rotate(' + px * 3 + 'deg) translateY(' + py * 7 + 'px)';
  } else if (props.active === 1) {
    const spread = 0.4 * mix + progress * (1 - 0.4 * mix);
    cells.forEach((cell, i) => {
      const b = blocks[i],
        dx = b.i - b.j,
        dy = b.i + b.j - 2,
        dz = b.k - 1;
      const x = dx * 26 * spread + px * dz * 28;
      const y = (dy * 9 - dz * 30) * spread + py * dx * 12;
      cell.style.transform =
        'translate(' + x.toFixed(2) + 'px,' + y.toFixed(2) + 'px)';
    });
  } else if (props.active === 2 && satellite && meridians && routes) {
    const angle = progress * Math.PI + 0.31 + px * 2.4;
    satellite.style.transform =
      'translate(' +
      (310 + 251 * Math.cos(angle)) +
      'px,' +
      (205 + 68 * Math.sin(angle)) +
      'px)';
    meridians.style.transform =
      'rotate(' +
      (19 + progress * 48 + px * 32) +
      'deg) scaleY(' +
      (1 - py * py * 0.09) +
      ')';
    routes.style.transform =
      'rotate(' +
      (-px * 28 + progress * 36) +
      'deg) translateY(' +
      py * 13 +
      'px)';
  }
  const delta =
    Math.abs(targetX - px) +
    Math.abs(targetY - py) +
    Math.abs(mix - goal) +
    Math.abs(pinnedGoal - progress);
  if (delta > 0.001) schedule();
  else last = 0;
}
watch(
  () => props.active,
  () => {
    px = py = mix = 0;
    progress = pinned.value ? 1 : 0;
    leave();
  },
  { flush: 'post' },
);
watch(() => props.paused, leave);
watch(pinned, schedule);
onMounted(() => {
  const el = root.value!;
  turningPage = el.querySelector('.turning-page');
  book = el.querySelector('.book');
  meridians = el.querySelector('.meridians');
  satellite = el.querySelector('.satellite');
  routes = el.querySelector('.flight-routes');
  cells = Array.from(el.querySelectorAll('.cell'));
  observer = new IntersectionObserver(
    ([entry]) => {
      visible = entry.isIntersecting;
      syncVisibility();
    },
    { rootMargin: '80px' },
  );
  observer.observe(el);
  document.addEventListener('visibilitychange', syncVisibility);
  window.addEventListener('resize', resetBounds, { passive: true });
  window.addEventListener('scroll', resetBounds, { passive: true });
  schedule();
});
onBeforeUnmount(() => {
  cancelAnimationFrame(frame);
  observer?.disconnect();
  document.removeEventListener('visibilitychange', syncVisibility);
  window.removeEventListener('resize', resetBounds);
  window.removeEventListener('scroll', resetBounds);
});

// The two halves share a spine, so every sheet fans out from the binding.
function page(level: number) {
  const n = level / 13;
  const x = 66 + 64 * n,
    y = 278 - 129 * n,
    top = 142 - 87 * n,
    far = x + 43 - 13 * n;
  const nearEdge =
    'M310 ' +
    (330 - 27 * n) +
    ' C ' +
    (241 + 30 * n) +
    ' ' +
    (268 - 51 * n) +
    ' ' +
    (169 + 30 * n) +
    ' ' +
    (269 - 98 * n) +
    ' ' +
    x +
    ' ' +
    y;
  const farEdge =
    'L ' +
    far +
    ' ' +
    top +
    ' C ' +
    (175 + 46 * n) +
    ' ' +
    (129 - 59 * n) +
    ' 265 ' +
    (145 - 40 * n) +
    ' 310 ' +
    (185 - 17 * n);
  return { shape: nearEdge + ' ' + farEdge + ' Z', rim: nearEdge, level };
}
const pages = Array.from({ length: 14 }, (_, n) => page(n));
const lines = Array.from({ length: 9 }, (_, i) => {
  const n = i / 9;
  return (
    'M' +
    (178 - n * 21) +
    ' ' +
    (84 + n * 89) +
    ' Q ' +
    (229 - n * 12) +
    ' ' +
    (100 + n * 99) +
    ' 283 ' +
    (157 + n * 115)
  );
});
// A back-to-front ordering makes the solid faces occlude the edges behind them.
const blocks = Array.from({ length: 27 }, (_, n) => {
  const i = n % 3,
    j = Math.floor(n / 3) % 3,
    k = Math.floor(n / 9);
  return {
    i,
    j,
    k,
    x: 310 + (i - j) * 58,
    y: 186 + (i + j) * 28 - k * 65,
    accent: i === 2 && j === 1 && k === 2,
  };
}).sort((a, b) => a.k - b.k || a.i + a.j - b.i - b.j);
const parallels = Array.from({ length: 11 }, (_, i) => {
  const angle = ((i - 5) * Math.PI) / 12,
    dy = Math.sin(angle) * 144,
    dx = Math.cos(angle) * 144;
  return (
    'M' +
    (310 - dx) +
    ' ' +
    (205 + dy) +
    ' q' +
    dx +
    ' ' +
    dx * 0.27 +
    ' ' +
    2 * dx +
    ' 0'
  );
});
const stars = [
  [69, 110],
  [137, 328],
  [211, 49],
  [511, 282],
  [493, 104],
  [60, 262],
  [427, 355],
  [104, 203],
  [225, 370],
  [390, 53],
  [515, 341],
  [581, 150],
  [546, 237],
  [354, 22],
  [477, 57],
  [37, 230],
  [173, 81],
  [209, 116],
  [433, 81],
  [374, 353],
];
const glints = [
  [125, 79],
  [518, 141],
  [463, 346],
  [83, 302],
];
const paths = [
  { d: 'M193 227 Q 228 71 346 153', end: [346, 153] },
  { d: 'M346 153 Q 290 158 283 300', end: [283, 300] },
  { d: 'M283 300 Q 412 143 437 199', end: [437, 199] },
  { d: 'M437 199 Q 335 95 193 227', end: [193, 227] },
];
</script>
<template>
  <button
    class="explore-figure"
    type="button"
    :class="{ still: paused, tracking: over, opened: pinned }"
    :aria-label="label"
    :aria-pressed="pinned"
    ref="root"
    @pointerenter="aim"
    @pointermove="aim"
    @pointerleave="leave"
    @pointercancel="leave"
    @blur="leave"
    @click="opened[active] = !opened[active]"
  >
    <svg
      aria-hidden="true"
      viewBox="0 0 620 410"
      fill="none"
      focusable="false"
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      <defs>
        <linearGradient id="explore-sheet" x1=".14" y1=".9" x2=".95" y2=".02">
          <stop stop-color="#142842" />
          <stop offset=".43" stop-color="#2a4768" />
          <stop offset=".88" stop-color="#13293f" />
          <stop offset="1" stop-color="#425d7b" />
        </linearGradient>
        <linearGradient id="explore-rim">
          <stop stop-color="#6594bf" />
          <stop offset=".5" stop-color="#bad6e8" />
          <stop offset="1" stop-color="#ffd296" />
        </linearGradient>
        <linearGradient id="explore-top" x1="0" y1="0" x2="1" y2="1">
          <stop stop-color="#446588" />
          <stop offset=".8" stop-color="#223d5c" />
          <stop offset="1" stop-color="#233953" />
        </linearGradient>
        <linearGradient id="explore-amber" x1=".4" y1="0" x2=".8" y2="1">
          <stop stop-color="#ffe2aa" />
          <stop offset="1" stop-color="#9d6d46" />
        </linearGradient>
        <radialGradient id="explore-orb" cx=".26" cy=".14" r=".83">
          <stop stop-color="#405b7a" />
          <stop offset=".58" stop-color="#1b3451" />
          <stop offset=".95" stop-color="#0c1a2c" />
          <stop offset="1" stop-color="#345677" />
        </radialGradient>
        <radialGradient id="explore-light">
          <stop stop-color="#ffcb89" stop-opacity=".65" />
          <stop offset=".23" stop-color="#ffc17d" stop-opacity=".23" />
          <stop offset="1" stop-color="#ffcf8d" stop-opacity="0" />
        </radialGradient>
        <path id="explore-star" d="M0 -15 Q1 -1 11 0Q1 1 0 15Q-1 1 -11 0Q-1 -1 0 -15" fill="currentColor" />
      </defs>
      <g class="starfield">
        <circle
          v-for="([x, y], i) in stars"
          :key="i"
          :cx="x"
          :cy="y"
          :r="i % 3 === 0 ? 1.5 : 1"
          fill="#d4e6ff"
          :opacity="0.3 + (i % 4) * 0.14"
        />
        <g
          v-for="([x, y], i) in glints"
          :key="'g' + i"
          :transform="'translate(' + x + ' ' + y + ') scale(' + (i % 2 ? 0.48 : 0.75) + ')'"
        >
          <use href="#explore-star" :class="'glint glint-' + i" :style="{ '--i': i }" />
        </g>
      </g>
      <g class="drawing" :class="{ selected: active === 0 }" data-shape="book">
        <g class="book">
          <g
            v-for="side in [-1, 1]"
            :key="side"
            :style="{ '--side': side }"
            :transform="side === 1 ? 'translate(620 0) scale(-1 1)' : undefined"
          >
            <g v-for="sheet in pages" :key="sheet.level" class="leaf" :style="{ '--i': sheet.level }">
              <path
                :d="sheet.shape"
                fill="url(#explore-sheet)"
                :stroke="sheet.level === 13 ? 'url(#explore-rim)' : '#86a8c9'"
                :stroke-width="sheet.level === 13 ? 1.6 : 0.95"
              />
              <path
                :d="sheet.rim"
                stroke="url(#explore-rim)"
                stroke-width="1.25"
                :opacity="0.35 + sheet.level * 0.04"
              />
              <path
                v-if="sheet.level === 12 || sheet.level === 3"
                :d="sheet.rim"
                class="tracer"
                pathLength="1"
                stroke="#ffdcac"
                stroke-width="2.2"
              />
            </g>
            <g class="leaf" style="--i: 13">
              <path
                v-for="(d, i) in lines"
                :key="i"
                :d="d"
                pathLength="1"
                :stroke="i === 1 ? '#f5d3a8' : '#acc9e7'"
                :stroke-width="i === 1 ? 2.1 : 1.05"
                :opacity="i === 1 ? 0.9 : 0.52"
                :stroke-dasharray="i % 4 === 1 ? '.61 1' : '.95 1'"
              />
            </g>
          </g>
          <g class="turning-page">
            <path
              :d="pages[13].shape"
              fill="url(#explore-sheet)"
              stroke="url(#explore-rim)"
              stroke-width="1.8"
            />
            <path
              v-for="(d, i) in lines"
              :d="d"
              :key="i"
              pathLength="1"
              :stroke="i === 1 ? '#ffdaa3' : '#a3c0de'"
              :stroke-width="i === 1 ? 2.2 : 1"
              :stroke-dasharray="i % 4 === 1 ? '.61 1' : '.95 1'"
              opacity=".78"
            />
          </g>
          <path d="M310 168V303" stroke="#ffd6a0" stroke-width="1.8" />
          <ellipse cx="310" cy="161" rx="82" ry="80" fill="url(#explore-light)" opacity=".55" />
          <g class="book-star">
            <path d="M310 142V97" stroke="#f0c893" stroke-dasharray="2 7" />
            <use href="#explore-star" x="310" y="78" color="#ffe5bb" />
            <circle cx="310" cy="78" r="37" fill="url(#explore-light)" />
            <circle cx="310" cy="78" r="24" stroke="#f1cc96" stroke-opacity=".52" stroke-dasharray="1 5" />
          </g>
        </g>
      </g>
      <g class="drawing" :class="{ selected: active === 1 }" data-shape="blocks">
        <path
          d="M117 276L310 369L503 276M163 303L107 276L163 249M457 303L513 276L457 249M310 364V388"
          stroke="#9bbde1"
          stroke-opacity=".48"
          stroke-dasharray="2 6"
        />
        <g v-for="(block, n) in blocks" :key="n" :transform="'translate(' + block.x + ' ' + block.y + ')'">
          <g
            class="cell"
            :class="{ distinct: block.accent }"
            :style="{ '--x': block.i - block.j, '--y': block.i + block.j - 2, '--z': block.k - 1, '--i': n }"
            :stroke="block.accent ? '#ffe1b8' : '#9ebbd5'"
            stroke-width="1.08"
          >
            <path
              d="M0 0L53 26L0 52L-53 26Z"
              :fill="block.accent ? 'url(#explore-amber)' : 'url(#explore-top)'"
            />
            <path d="M-53 26L0 52V110L-53 84Z" :fill="block.accent ? '#755335' : '#142941'" />
            <path d="M53 26L0 52V110L53 84Z" :fill="block.accent ? '#a77b50' : '#203d5a'" />
            <path v-if="block.accent" d="M-53 26L0 52L53 26" stroke="#ffe7c4" stroke-width="2" />
            <circle
              v-if="block.accent"
              cy="30"
              r="78"
              fill="url(#explore-light)"
              stroke="none"
              opacity=".72"
            />
          </g>
        </g>
      </g>
      <g class="drawing" :class="{ selected: active === 2 }" data-shape="world">
        <ellipse
          cx="310"
          cy="205"
          rx="251"
          ry="68"
          transform="rotate(-22 310 205)"
          stroke="#8aacc9"
          stroke-opacity=".64"
        />
        <circle cx="310" cy="205" r="144" fill="url(#explore-orb)" stroke="#bcd2ea" stroke-width="1.5" />
        <g
          class="meridians"
          style="transform: rotate(19deg)"
          stroke="#a4c3df"
          stroke-width="1"
          stroke-opacity=".59"
        >
          <ellipse
            v-for="i of 5"
            :key="i"
            cx="310"
            cy="205"
            :rx="144 * Math.sin((i * Math.PI) / 12)"
            ry="144"
          />
          <path d="M310 61V349" />
          <path v-for="(d, i) in parallels" :key="'l' + i" :d="d" />
        </g>
        <g class="flight-routes">
          <g v-for="({ d, end }, i) of paths" :key="i" :style="{ '--i': i }">
            <path :d="d" stroke="#f3ce98" stroke-width="1.45" />
            <path :d="d" stroke="#fff0d3" stroke-width="2.55" pathLength="1" class="tracer" />
            <circle :cx="end[0]" :cy="end[1]" fill="url(#explore-light)" r="31" />
            <circle :cx="end[0]" :cy="end[1]" stroke="#ffdfa8" r="8" class="pulse-dot" />
            <circle :cx="end[0]" :cy="end[1]" fill="#fff0cc" r="4" />
          </g>
        </g>
        <g transform="rotate(-22 310 205)">
          <path d="M59 205a251 68 0 0 0 502 0" stroke="#d1e6fe" />
          <path
            class="tracer"
            pathLength="1"
            d="M59 205a251 68 0 0 0 502 0"
            stroke-width="2.1"
            stroke="#fff9f0"
          />
          <g class="satellite" style="transform: translate(549px, 226px)">
            <circle r="5" fill="#ffe9ba" />
            <circle r="33" fill="url(#explore-light)" />
          </g>
        </g>
      </g>
    </svg>
  </button>
</template>
<style scoped>
.explore-figure {
  position: relative;
  width: 100%;
  cursor: pointer;
  background: none;
  font: inherit;
  border: none;
  border-radius: 18px;
  padding: 0;
  display: block;
  touch-action: pan-y pinch-zoom;
  isolation: isolate;
}
.explore-figure::before {
  pointer-events: none;
  content: '';
  position: absolute;
  inset: -14% -3%;
  background: radial-gradient(ellipse, #45618b52 0%, #324f791f 43%, transparent 69%);
  z-index: -1;
}
.book,
.meridians,
.flight-routes {
  transform-origin: 310px 205px;
}
.turning-page {
  transform-origin: 310px 231px;
  opacity: 0;
}
.explore-figure svg {
  pointer-events: none;
}
.explore-figure > svg {
  display: block;
  width: 100%;
  overflow: visible;
}
.starfield {
  transform: translateY(calc(var(--travel, 0) * -31px));
}
.glint {
  color: #efce9c;
  animation: twinkle 4s ease-in-out infinite alternate;
  animation-delay: calc(var(--i) * -1.1s);
}
.glint-1,
.glint-3 {
  color: #b2daf4;
}
.drawing {
  transform-origin: 310px 205px;
  opacity: 0;
  visibility: hidden;
  transform: scale(0.92) translateY(9px);
  transition:
    visibility 0s 0.24s,
    opacity 0.22s,
    transform 0.28s var(--ease-out);
}
.drawing.selected {
  visibility: visible;
  opacity: 1;
  transform: none;
  transition:
    opacity 0.52s 0.12s,
    transform 0.64s var(--ease-out) 0.12s;
}
.opened .drawing.selected[data-shape='blocks'] {
  transform: translateY(-12px) scale(0.8);
}
.tracking:not(.opened) .drawing.selected[data-shape='blocks'] {
  transform: translateY(-7px) scale(0.9);
}
.leaf {
  transform-origin: 310px 224px;
}
.drawing:not(.selected) .leaf {
  transform: skewY(calc(var(--i) * 0.42deg));
}
.book-star {
  animation: book-spark 4.8s ease-in-out infinite alternate;
}
.selected .cell.distinct {
  animation: lift 4s ease-in-out infinite alternate;
}
.tracer {
  stroke-dasharray: 0.09 1;
  animation: trace 3.9s linear infinite;
  animation-delay: calc(var(--i, 0) * -0.35s);
}
.pulse-dot {
  animation: twinkle 1.65s ease-in-out infinite alternate;
  animation-delay: calc(var(--i) * -0.4s);
}
.explore-figure.offstage *,
.drawing:not(.selected) * {
  animation-play-state: paused;
}
@keyframes lift {
  from {
    translate: 0 -17px;
  }
  to {
    translate: 0 -36px;
  }
}
@keyframes twinkle {
  from {
    opacity: 0.35;
  }
  to {
    opacity: 1;
  }
}
@keyframes book-spark {
  to {
    translate: 0 -9px;
  }
}
@keyframes trace {
  from {
    stroke-dashoffset: 1.09;
  }
  to {
    stroke-dashoffset: 0;
  }
}
.still * {
  transition: none !important;
  animation: none !important;
}
@media (prefers-reduced-motion: reduce) {
  .explore-figure * {
    transition: none !important;
    animation: none !important;
  }
}
</style>
