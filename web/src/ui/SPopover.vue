<template>
  <PopoverRoot v-model:open="open">
    <PopoverTrigger as-child><slot name="trigger" :open="open" /></PopoverTrigger>
    <PopoverPortal><PopoverContent class="s-popover glass s-menu-pop" :side="side" :align="align" :side-offset="8" :collision-padding="12" :style="{ width: typeof width === 'number' ? `${width}px` : width }"><slot :close="() => { open = false }" /></PopoverContent></PopoverPortal>
  </PopoverRoot>
</template>
<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui';
import { ref } from 'vue';
withDefaults(defineProps<{ side?: 'top' | 'bottom' | 'left' | 'right'; align?: 'start' | 'center' | 'end'; width?: number | string }>(), { side: 'bottom', align: 'center', width: 'auto' });
const open = ref(false);
defineExpose({ close: () => { open.value = false; } });
</script>
<style>
.s-popover { z-index: calc(var(--z-overlay) + 20); max-width: calc(100vw - 24px); padding: 16px; outline: 0; background: var(--surface); box-shadow: var(--shadow-3); font: var(--text-callout); transform-origin: var(--reka-popover-content-transform-origin); animation: s-pop 260ms var(--ease-out) both; } .s-popover[data-state='closed'] { animation: s-menu-out 130ms ease both; }
</style>
