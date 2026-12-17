<template>
  <div class="s-progress" :class="[`tone-${tone}`, { 'is-ring': ring }]" role="progressbar" :aria-valuenow="Math.round(value)" aria-valuemin="0" aria-valuemax="100" :aria-label="label || undefined">
    <svg v-if="ring" :width="size" :height="size" viewBox="0 0 36 36"><circle cx="18" cy="18" r="15" /><circle class="on" cx="18" cy="18" r="15" pathLength="100" :stroke-dasharray="`${clamped} 100`" :opacity="clamped ? 1 : 0" /></svg>
    <span v-else><i :style="{ transform: `scaleX(${clamped / 100})` }" /></span>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
const props = withDefaults(defineProps<{ value: number; ring?: boolean; size?: number; tone?: 'accent' | 'red' | 'orange'; label?: string }>(), { size: 22, tone: 'accent', label: '' });
const clamped = computed(() => Math.max(0, Math.min(100, props.value || 0)));
</script>
<style>
.s-progress { --c: var(--label); width: 100%; } .s-progress.tone-red { --c: var(--red); } .s-progress.tone-orange { --c: var(--star); }
.s-progress.is-ring { width: auto; display: inline-flex; }
.s-progress span { display: block; height: 4px; overflow: hidden; background: var(--fill-hover); }
.s-progress i { display: block; height: 100%; border-radius: inherit; background: var(--c); transform-origin: 0 50%; transition: transform 420ms var(--ease-out); }
[dir='rtl'] .s-progress i { transform-origin: 100% 50%; }
.s-progress svg { rotate: -90deg; } .s-progress circle { fill: none; stroke: var(--fill-hover); stroke-width: 4.5; } .s-progress circle.on { stroke: var(--c); stroke-linecap: round; transition: stroke-dasharray 300ms var(--ease-out); }
</style>
