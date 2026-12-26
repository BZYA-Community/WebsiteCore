<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watch } from 'vue';
import { prefersReducedMotion, reduced } from '../store';

// Repeatable coordinates avoid a different sky at every navigation.
const stars = Array.from({ length: 123 }, (_, i) => ({
  left: ((i * 577) % 991) / 9.91 + '%',
  top: ((i * 2371) % 983) / 9.83 + '%',
  // Fade individual dots once instead of masking a full animated layer each frame.
  '--light':
    (((i % 7) + 2) / 11) *
    Math.min(1, Math.max(0, (((i * 2371) % 983) / 983 - 0.24) / 0.18)),
  '--size': (i % 19 === 0 ? 3 : i % 4 === 0 ? 2 : 1) + 'px',
  animationDelay: -(i % 11) * 0.73 + 's',
}));
const sky = ref<HTMLElement>();
const props = defineProps<{ paused: boolean }>();
const constellations = [
  [
    [12, 100],
    [45, 56],
    [82, 73],
    [124, 20],
    [157, 64],
    [204, 56],
    [181, 119],
    [95, 142],
  ],
  [
    [24, 56],
    [64, 24],
    [116, 67],
    [158, 32],
    [199, 98],
    [158, 135],
    [87, 120],
  ],
];
const edges = [
  [
    [0, 1],
    [1, 2],
    [2, 3],
    [2, 7],
    [3, 4],
    [4, 5],
    [4, 6],
    [6, 7],
    [2, 4],
  ],
  [
    [0, 1],
    [1, 2],
    [2, 3],
    [2, 6],
    [3, 4],
    [4, 5],
    [5, 6],
    [2, 4],
  ],
];
let host: HTMLElement | null = null;
let bounds: DOMRect | undefined;
let frame = 0,
  last = 0,
  targetX = 0,
  targetY = 0,
  px = 0,
  py = 0;
const resting = ref(false);
let visible = true;
let layers: Array<{
  el: HTMLElement | SVGElement;
  x: number;
  y: number;
  scroll: number;
}> = [];
let flare: HTMLElement | null = null;
let orbitLayout: ResizeObserver | undefined;
let visibility: IntersectionObserver | undefined;
const orbits = new Map<Element, Animation[]>();

// A moving offset-path makes Chromium run layout on every frame. Only the
// dimensions depend on layout. Sample the ellipse when the track resizes,
// then let the compositor animate small translated, tangent-aligned dots.
function orbitFrames(rx: number, ry: number) {
  const path: Keyframe[] = [];
  const samples = 144;
  for (let j = 0; j <= samples; j++) {
    const angle = (j / samples) * Math.PI * 2;
    const x = rx * Math.cos(angle) - 2,
      y = ry * Math.sin(angle) - 2;
    const tangent =
      Math.atan2(rx * Math.sin(angle), ry * Math.cos(angle)) +
      (j > samples / 2 ? Math.PI * 2 : 0) +
      Math.PI / 2;
    path.push({
      transform:
        'translate3d(' +
        x.toFixed(2) +
        'px,' +
        y.toFixed(2) +
        'px,0) rotate(' +
        tangent.toFixed(5) +
        'rad)',
    });
  }
  return path;
}
function orbitSize(changes: ResizeObserverEntry[]) {
  for (const { target, contentRect } of changes) {
    const orbit = Number(target.getAttribute('data-orbit')) - 1;
    if (orbit < 0) continue;
    const frames = orbitFrames(contentRect.width / 2, contentRect.height / 2);
    const previous = orbits.get(target);
    const animations = Array.from(target.querySelectorAll('i'), (dot, i) => {
      const a = dot.animate(frames, {
        duration: [52000, 65000, 75000, 67000][orbit],
        iterations: Infinity,
        direction: i ? 'reverse' : 'normal',
        delay: i ? -28000 : [-44000, -39000, -48000, -56000][orbit],
      });
      if (previous?.[i].currentTime != null)
        a.currentTime = previous[i].currentTime;
      if (resting.value) a.pause();
      return a;
    });
    previous?.forEach((a) => a.cancel());
    orbits.set(target, animations);
  }
}
function sync() {
  const pause =
    !visible || document.hidden || props.paused || prefersReducedMotion();
  if (pause !== resting.value) {
    resting.value = pause;
    for (const set of orbits.values())
      for (const animation of set) {
        if (pause) animation.pause();
        else animation.play();
      }
  }
  if (pause) {
    cancelAnimationFrame(frame);
    frame = last = 0;
    bounds = undefined;
    targetX = targetY = 0;
    if (prefersReducedMotion()) {
      px = py = 0;
      paint(0);
    }
  } else move();
}
function pointer(e: PointerEvent) {
  if (!host || resting.value || e.pointerType !== 'mouse') return;
  bounds ??= host.getBoundingClientRect();
  if (!bounds.width || !bounds.height) return;
  targetX = ((e.clientX - bounds.left) / bounds.width - 0.5) * 32;
  targetY = ((e.clientY - bounds.top) / bounds.height - 0.5) * 24;
  move();
}
function reset() {
  targetX = targetY = 0;
  bounds = undefined;
  move();
}
function changeBounds() {
  bounds = undefined;
  move();
}
function paint(shift: number) {
  for (const layer of layers) {
    const x = (px * layer.x).toFixed(2),
      y = (py * layer.y + shift * layer.scroll).toFixed(2);
    layer.el.style.transform = 'translate3d(' + x + 'px,' + y + 'px,0)';
  }
  if (flare) flare.style.translate = (-56 + px * 0.8125).toFixed(2) + '% -50%';
}
function position(now: number) {
  frame = 0;
  if (!host || resting.value) return;
  const a = 1 - Math.exp(-Math.min(50, last ? now - last : 16) / 82);
  px += (targetX - px) * a;
  py += (targetY - py) * a;
  last = now;
  paint(Math.min(95, Math.max(0, window.scrollY) * 0.15));
  if (Math.abs(targetX - px) + Math.abs(targetY - py) > 0.025) move();
  else last = 0;
}
function move() {
  if (!frame && !resting.value) frame = requestAnimationFrame(position);
}
watch(() => props.paused, sync);
onMounted(() => {
  const root = sky.value!;
  host = root.parentElement;
  const add = (selector: string, x: number, y: number, scroll: number) => {
    const el = root.querySelector<HTMLElement | SVGElement>(selector);
    if (el) layers.push({ el, x, y, scroll });
  };
  add('.cosmos', -0.52, -0.5, 1);
  add('.orbits', 0.7, 0.65, 0.45);
  add('.dawn', 0, 0, 0.28);
  add('.chart-0', 1, 1, 0.68);
  add('.chart-1', 1.5, 1.4, 0.68);
  flare = root.querySelector('.horizon-flare');
  sync();
  visibility = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    sync();
  });
  visibility.observe(host || root);
  orbitLayout = new ResizeObserver(orbitSize);
  root.querySelectorAll('.orbit').forEach((el) => orbitLayout!.observe(el));
  host?.addEventListener('pointermove', pointer, { passive: true });
  host?.addEventListener('pointerleave', reset);
  window.addEventListener('scroll', changeBounds, { passive: true });
  window.addEventListener('resize', changeBounds, { passive: true });
  document.addEventListener('visibilitychange', sync);
  reduced.addEventListener('change', sync);
});
onBeforeUnmount(() => {
  host?.removeEventListener('pointermove', pointer);
  host?.removeEventListener('pointerleave', reset);
  window.removeEventListener('scroll', changeBounds);
  window.removeEventListener('resize', changeBounds);
  document.removeEventListener('visibilitychange', sync);
  reduced.removeEventListener('change', sync);
  visibility?.disconnect();
  orbitLayout?.disconnect();
  for (const set of orbits.values()) set.forEach((a) => a.cancel());
  orbits.clear();
  cancelAnimationFrame(frame);
  layers = [];
});
</script>
<template>
  <div ref="sky" class="sky" :class="{ resting }" aria-hidden="true">
    <div class="cosmos">
      <i v-for="(s, i) in stars" :key="i" :style="s" />
      <div class="shoot one"></div>
      <div class="shoot two"></div>
    </div>
    <div class="dawn" />
    <svg
      v-for="(nodes, idx) of constellations"
      :key="idx"
      class="chart"
      :class="'chart-' + idx"
      viewBox="0 0 222 165"
    >
      <g v-for="([from, to], i) in edges[idx]" :key="i" :style="{ '--node': i }">
        <line
          v-for="n in 2"
          :key="n"
          :x1="nodes[from][0]"
          :y1="nodes[from][1]"
          :x2="nodes[to][0]"
          :y2="nodes[to][1]"
          pathLength="1"
          :class="{ gleam: n === 2 }"
        />
      </g>
      <circle
        v-for="([x, y], i) in nodes"
        :style="{ '--node': i }"
        :key="'star-' + i"
        :cx="x"
        :cy="y"
        :r="i % 3 === 2 ? 2.4 : i % 2 === 1 ? 1.9 : 1.35"
      />
    </svg>
    <div class="orbits">
      <div class="orbit" :data-orbit="n" v-for="n in 4" :key="n" :class="'track-' + n"><i /><i /></div>
    </div>
    <div class="earth" />
    <div class="horizon-flare" />
  </div>
</template>
<style scoped>
.sky {
  overflow: hidden;
  position: absolute;
  pointer-events: none;
  inset: 0 0 -380px;
  --level: calc(100% - 404px);
  background: linear-gradient(180deg, #0a1422, #0f2036 53%, #112846 73%, #0a1422);
}
.cosmos {
  position: absolute;
  inset: -30% -3% 22%;
  contain: paint;
}
.cosmos i {
  position: absolute;
  background: #cce6ff;
  width: var(--size);
  height: var(--size);
  opacity: var(--light);
  border-radius: 50%;
}
.cosmos i:nth-child(5n + 2),
.cosmos i:nth-child(19n + 1) {
  animation: twinkle 6s alternate infinite;
}
.cosmos i:nth-child(19n + 1) {
  background: #ffdda5;
  box-shadow: 0 0 11px 1px #fff2bba6;
}
.cosmos i:nth-child(12n) {
  box-shadow: 0 0 8px 1px #a2caffbb;
}
.shoot {
  position: absolute;
  width: 135px;
  height: 1px;
  background: linear-gradient(to right, #eaf5ff, transparent);
  opacity: 0;
  rotate: -29deg;
}
.shoot.one {
  left: 82%;
  top: 39%;
  animation: sweep 13s 1.5s infinite;
}
.shoot.two {
  left: 22%;
  top: 49%;
  animation: sweep 18s 7.4s infinite;
}
@keyframes sweep {
  0% {
    opacity: 0;
    transform: translateX(80px);
  }
  3% {
    opacity: 0.75;
  }
  9%,
  100% {
    opacity: 0;
    transform: translateX(-340px);
  }
}
@keyframes twinkle {
  to {
    opacity: calc(var(--light) * 0.32);
  }
}
.dawn {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(
      ellipse 52% 18% at 42% calc(var(--level) + 7px),
      #fbd7a6bf 0%,
      #c28b6994 29%,
      transparent 67%
    ),
    radial-gradient(
      ellipse 87% 40% at 50% calc(var(--level) + 80px),
      #acd7ff,
      #4776a5 42%,
      #2b517e8c 64%,
      transparent 93%
    );
}
.orbits {
  position: absolute;
  inset: 0;
  contain: paint;
}
.orbit {
  position: absolute;
  left: 50%;
  top: calc(var(--level) + 4%);
  translate: -50% -50%;
  width: 134%;
  height: 36%;
  border: 1px solid #a9d6ff33;
  border-radius: 50%;
}
.orbit.track-1 {
  rotate: -10deg;
}
.orbit.track-2 {
  width: 146%;
  height: 44%;
  rotate: 13deg;
  border-color: #a9d6ff28;
}
.orbit.track-3 {
  width: 125%;
  height: 38%;
  rotate: -6deg;
  border-color: #ffdbba45;
}
.orbit.track-4 {
  width: 151%;
  height: 50%;
  rotate: 8deg;
  border-color: #bcdffa16;
}
.orbit i {
  position: absolute;
  top: 50%;
  left: 50%;
  background: #d8eeff;
  box-shadow: 0 0 8px 2px #bcdfff99;
  border-radius: 100%;
  width: 4px;
  height: 4px;
}
.track-3 i {
  background: #ffedca;
  box-shadow: 0 0 11px 2px #ffd6a69c;
}
.earth {
  position: absolute;
  inset: var(--level) auto auto 50%;
  translate: -50% 0;
  width: 155%;
  height: 112%;
  border-radius: 50%;
  background: linear-gradient(#173454 0, #0a1422 26%);
  box-shadow:
    0 -1px 1px #ffffffca,
    0 -3px 9px #ffe2bdd1,
    0 -10px 46px #9ac8ffbb,
    inset 0 14px 38px #689dd175;
}
.sky:after {
  content: '';
  position: absolute;
  inset: 0;
  background:
    linear-gradient(180deg, #0a1422, transparent 18%, transparent 65%, #0a1422 98%),
    radial-gradient(ellipse 39% 32% at 50% 29%, #0e1d31ba 0%, #0e1d3144 78%, transparent);
}
@media (max-width: 760px) {
  .sky {
    --level: calc(100% - 402px);
  }
  .earth {
    width: 204%;
    height: 72%;
  }
  .orbit {
    width: 178%;
    height: 30%;
  }
  .orbit.track-3,
  .orbit.track-2,
  .orbit.track-4 {
    width: 188%;
    height: 34%;
  }
  .dawn {
    background-size: 140% 100%;
    background-position: center;
  }
  .shoot.one {
    left: 109%;
  }
}
.sky.resting *,
.sky.resting *:before,
.sky.resting *:after {
  animation-play-state: paused !important;
}
.orbits {
  inset: -2% -3%;
}
.chart {
  position: absolute;
  width: min(19vw, 316px);
  overflow: visible;
  color: #a9d5ff;
  opacity: 0.78;
}
.chart-0 {
  top: 11%;
  left: 3.4%;
  rotate: -12deg;
}
.chart-1 {
  top: 8%;
  right: 2.7%;
  rotate: 14deg;
}
.chart line {
  stroke: currentColor;
  stroke-width: 0.72;
  opacity: 0.25;
  stroke-dasharray: 1;
  stroke-dashoffset: 0;
  animation: trace 1.4s var(--ease-out) both;
  animation-delay: calc(0.32s + var(--node) * 0.14s);
}
.chart .gleam {
  stroke-width: 1.1;
  opacity: 0;
  stroke-dasharray: 0.23 1;
  animation: pass-signal 9s linear infinite;
  animation-delay: calc(var(--node) * 0.48s + 1.7s);
}
.chart-1 .gleam {
  animation-delay: calc(var(--node) * 0.41s + 4.6s);
}
.chart circle {
  fill: #e2f0ff;
  animation: beacon 3.3s ease-in-out alternate infinite;
  animation-delay: calc(var(--node) * -0.63s);
}
.chart circle:nth-of-type(3n) {
  fill: #ffd69e;
  filter: drop-shadow(0 0 4px #ffcf90);
}
.chart circle:nth-of-type(4n) {
  filter: drop-shadow(0 0 5px #90c3fa);
}
.orbit i:before {
  content: '';
  position: absolute;
  top: 1.5px;
  right: 1px;
  width: 64px;
  height: 1px;
  background: linear-gradient(90deg, transparent, #dfedffae);
}
.track-3 i:before {
  background: linear-gradient(90deg, transparent, #ffeabbac);
}
.orbit i:nth-child(2):before {
  left: 1px;
  right: auto;
  scale: -1 1;
}
.orbit i:after {
  content: '';
  position: absolute;
  border: 1px solid #b7deff;
  inset: -5px;
  border-radius: 50%;
  opacity: 0;
  animation: echo 5.3s infinite;
}
.track-2 i::after {
  animation-delay: -2.1s;
}
.track-3 i::after {
  animation-delay: -1.2s;
}
.track-4 i::after {
  animation-delay: -3.6s;
}
.earth {
  animation: planet-rise 1.64s cubic-bezier(0.25, 0.76, 0.21, 1) both;
}
.horizon-flare {
  position: absolute;
  top: calc(var(--level) + 2px);
  left: 50%;
  width: min(39vw, 565px);
  height: 88px;
  translate: -56% -50%;
  pointer-events: none;
}
.horizon-flare:after,
.horizon-flare:before {
  content: '';
  position: absolute;
  inset: 0;
  background: radial-gradient(ellipse at 50% 50%, #ffe0b487 0%, #f1b77836 24%, transparent 70%);
  animation: sunrise 7.7s ease-in-out infinite alternate;
}
.horizon-flare:after {
  inset: 39% -32%;
  background: radial-gradient(ellipse at center, #fff5dcdf, #ffd5a15c 23%, transparent 64%);
  animation-duration: 6s;
}
@keyframes trace {
  from {
    stroke-dashoffset: 1;
    opacity: 0;
  }
}
@keyframes pass-signal {
  0% {
    stroke-dashoffset: 0.23;
    opacity: 0;
  }
  2% {
    opacity: 0.72;
  }
  13% {
    opacity: 0;
    stroke-dashoffset: -1;
  }
  to {
    opacity: 0;
    stroke-dashoffset: -1;
  }
}
@keyframes beacon {
  0% {
    opacity: 0.28;
  }
  to {
    opacity: 1;
  }
}
@keyframes echo {
  0% {
    scale: 0.4;
    opacity: 0.88;
  }
  35%,
  to {
    scale: 2;
    opacity: 0;
  }
}
@keyframes planet-rise {
  from {
    transform: translateY(52px);
    opacity: 0.65;
  }
  to {
    transform: none;
    opacity: 1;
  }
}
@keyframes sunrise {
  from {
    opacity: 0.48;
    transform: translateX(-13%) scaleX(0.8);
  }
  to {
    opacity: 1;
    transform: translateX(10%) scaleX(1.1);
  }
}
@media (max-width: 1020px) {
  .chart {
    width: 17vw;
    opacity: 0.56;
  }
  .chart-0 {
    left: 1%;
  }
  .chart-1 {
    right: 1%;
  }
}
@media (max-width: 760px) {
  .chart {
    width: 24vw;
    opacity: 0.66;
  }
  .chart-0 {
    left: -3%;
    top: 4%;
  }
  .chart-1 {
    right: -4%;
    top: 4%;
  }
  .horizon-flare {
    width: 67vw;
  }
}
@media (max-width: 540px) {
  .chart {
    top: 2%;
    width: 28vw;
  }
  .chart-0 {
    left: -6%;
  }
  .chart-1 {
    right: -6%;
  }
}
</style>
