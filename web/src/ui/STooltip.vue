<template>
  <TooltipProvider :delay-duration="450"><TooltipRoot><TooltipTrigger as-child><slot /></TooltipTrigger><TooltipPortal><TooltipContent class="s-tooltip" :side="side" :side-offset="8" :collision-padding="8"><slot name="content">{{ text }}</slot></TooltipContent></TooltipPortal></TooltipRoot></TooltipProvider>
</template>
<script setup lang="ts">
import { TooltipContent, TooltipPortal, TooltipProvider, TooltipRoot, TooltipTrigger } from 'reka-ui';
withDefaults(defineProps<{ text?: string; side?: 'top' | 'bottom' | 'left' | 'right' }>(), { text: '', side: 'top' });
</script>
<style>.s-tooltip { z-index: calc(var(--z-overlay) + 30); max-width: 260px; padding: 7px 12px; color: #fff; background: var(--label); font: 500 0.8125rem / 1.35 var(--font); animation: s-pop 260ms var(--spring) both; } @media (hover: none) { .s-tooltip { display: none; } }</style>
