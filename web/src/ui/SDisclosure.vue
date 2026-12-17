<template>
  <CollapsibleRoot v-model:open="open" class="s-disc"><CollapsibleTrigger class="s-disc-btn"><span><slot name="title">{{ title }}</slot></span><i-ph-caret-right-bold /></CollapsibleTrigger><CollapsibleContent class="s-disc-body"><div class="s-disc-inner"><slot /></div></CollapsibleContent></CollapsibleRoot>
</template>
<script setup lang="ts">
import { CollapsibleContent, CollapsibleRoot, CollapsibleTrigger } from 'reka-ui';
import { ref, watch } from 'vue';
const props = withDefaults(defineProps<{ title?: string; defaultOpen?: boolean }>(), { title: '' });
const emit = defineEmits<{ toggle: [open: boolean] }>();
const open = ref(props.defaultOpen);
watch(open, (value) => emit('toggle', value));
</script>
<style>
.s-disc { border-top: 1px solid var(--label); } .s-disc-btn { display: flex; align-items: center; justify-content: space-between; gap: 12px; width: 100%; min-height: 60px; padding: 12px 0; text-align: start; font: var(--text-title-3); } .s-disc-btn svg { font-size: 15px; transition: rotate 460ms var(--ease-out); } .s-disc-btn[data-state='open'] svg { rotate: 90deg; } .s-disc-inner { padding: 4px 0 24px; } .s-disc-body { overflow: hidden; } .s-disc-body[data-state='open'] { animation: disc-open 420ms var(--ease-out); } .s-disc-body[data-state='closed'] { animation: disc-open 200ms ease reverse; } @keyframes disc-open { from { height: 0; opacity: 0; } to { height: var(--reka-collapsible-content-height); opacity: 1; } }
</style>
