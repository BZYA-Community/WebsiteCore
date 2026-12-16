<!-- Three ripples, taken from the mark. -->
<template>
  <svg class="s-spinner" :width="size" :height="size" viewBox="0 0 24 24" fill="currentColor" role="status" :aria-label="label || undefined" :aria-hidden="label ? undefined : true"><rect v-for="n in 3" :key="n" x="2" :y="n * 6 - 1.4" width="20" height="2.8" :style="{ '--n': n }" /></svg>
</template>
<script setup lang="ts">
withDefaults(defineProps<{ size?: number; label?: string }>(), { size: 20, label: '' });
</script>
<style>
.s-spinner { flex: none; } .s-spinner rect { transform-origin: 12px 0; animation: s-ripple 760ms ease-in-out calc(var(--n) * 120ms) infinite alternate; } @keyframes s-ripple { from { transform: scaleX(1); } to { transform: scaleX(0.28); } }
@media (prefers-reduced-motion: reduce) { .s-spinner rect { animation: s-breathe 1.6s ease infinite !important; } }
</style>
