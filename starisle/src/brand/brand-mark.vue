<!--
  The Starisle mark: one peak above the waterline, its reflection cut by three
  ripples below. Together they close into a four-point star. `live` lets the water move.
-->
<template>
  <svg class="mark" :class="{ 'is-live': live }" viewBox="0 0 64 64" fill="currentColor" aria-hidden="true">
    <path class="mark-peak" d="M1.00 36.00C1.75 35.75 4.13 35.11 5.50 34.52C6.88 33.94 8.05 33.21 9.24 32.49C10.42 31.76 11.54 30.97 12.63 30.17C13.71 29.36 14.75 28.51 15.76 27.64C16.76 26.77 17.72 25.87 18.65 24.95C19.58 24.03 20.47 23.09 21.33 22.13C22.18 21.16 23.00 20.18 23.78 19.18C24.57 18.18 25.32 17.16 26.02 16.12C26.73 15.09 27.40 14.03 28.02 12.97C28.64 11.90 29.23 10.82 29.75 9.73C30.27 8.63 30.77 7.52 31.15 6.40C31.52 5.28 31.86 3.57 32.00 3.00C32.14 3.57 32.48 5.28 32.85 6.40C33.23 7.52 33.73 8.63 34.25 9.73C34.77 10.82 35.36 11.90 35.98 12.97C36.60 14.03 37.27 15.09 37.98 16.12C38.68 17.16 39.43 18.18 40.22 19.18C41.00 20.18 41.82 21.16 42.67 22.13C43.53 23.09 44.42 24.03 45.35 24.95C46.28 25.87 47.24 26.77 48.24 27.64C49.25 28.51 50.29 29.36 51.37 30.17C52.46 30.97 53.58 31.76 54.76 32.49C55.95 33.21 57.12 33.94 58.50 34.52C59.87 35.11 62.25 35.75 63.00 36.00Z" />
    <path v-for="(bar, i) in bars" :key="i" class="mark-wave" :style="{ '--n': i }" :d="bar" />
  </svg>
</template>

<script setup lang="ts">
defineProps<{ live?: boolean }>();
const bars = [
  'M9.05 39.40H54.95L48.66 44.00H15.34Z',
  'M18.80 47.20H45.20L41.70 51.00H22.30Z',
  'M24.98 54.40H39.02L36.98 57.40H27.02Z',
];
</script>

<style>
.mark { width: 1em; height: 1em; overflow: visible; }
.mark-wave { transform-origin: 32px 0; }
.mark.is-live .mark-wave, :is(a, button):hover > .mark .mark-wave { animation: mark-wave 1.5s ease-in-out calc(var(--n) * 130ms) infinite alternate; }
@keyframes mark-wave { from { transform: scaleX(1); } to { transform: scaleX(0.62); } }
</style>
