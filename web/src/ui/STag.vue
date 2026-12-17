<template>
  <span class="s-tag" :class="[`tone-${tone}`, { 'is-lg': large }]"><slot name="icon" /><span class="truncate"><slot /></span>
    <button v-if="closable" type="button" class="s-tag-x" :aria-label="closeLabel" @click.stop="emit('close')"><i-ph-x-bold /></button>
  </span>
</template>
<script setup lang="ts">
import type { Tone } from './types';
withDefaults(defineProps<{ tone?: Tone; closable?: boolean; large?: boolean; closeLabel?: string }>(), { tone: 'neutral', closeLabel: '×' });
const emit = defineEmits<{ close: [] }>();
</script>
<style>
.s-tag { display: inline-flex; align-items: center; gap: 4px; max-width: 100%; min-height: 20px; padding: 2px 6px; color: var(--label-2); background: var(--surface-3); font: 600 0.75rem / 1.35 var(--font); } .s-tag > svg { flex: none; } .s-tag.is-lg { min-height: 32px; padding: 5px 12px; font-size: 0.875rem; }
.s-tag.tone-accent { color: var(--label); background: var(--accent); } .s-tag.tone-red { color: var(--red); background: var(--red-tint); } .s-tag.tone-orange { color: var(--orange); background: var(--orange-tint); } .s-tag.tone-blue { color: var(--blue); background: var(--blue-tint); }
.s-tag-x { display: grid; place-items: center; width: 20px; height: 20px; margin-right: -4px; font-size: 10px; } .s-tag-x:hover { background: rgb(14 21 13 / 0.12); }
</style>
