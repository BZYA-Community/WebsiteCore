<template><span class="s-skeleton" :style="{ width: typeof width === 'number' ? `${width}px` : width, height: `${height}px`, borderRadius: circle ? '50%' : '0' }" aria-hidden="true" /></template>
<script setup lang="ts">
withDefaults(defineProps<{ width?: number | string; height?: number; radius?: number; circle?: boolean }>(), { width: '100%', height: 14, radius: 8 });
</script>
<style>
.s-skeleton { display: block; flex: none; max-width: 100%; background: linear-gradient(100deg, var(--surface-3) 30%, var(--mint-200) 48%, var(--surface-3) 66%) 0 0 / 200% 100%; animation: s-shimmer 1.5s linear infinite; }
</style>
