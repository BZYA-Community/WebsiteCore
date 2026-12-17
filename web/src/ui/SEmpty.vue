<!-- Empty state: the mark over moving water, one sentence, one action. -->
<template>
  <div class="s-empty" :class="{ 'is-compact': compact }">
    <brand-mark class="s-empty-art" live />
    <h3 v-if="title">{{ title }}</h3>
    <p v-if="description || $slots.default"><slot>{{ description }}</slot></p>
    <div v-if="$slots.action" class="s-empty-action"><slot name="action" /></div>
  </div>
</template>
<script setup lang="ts">
withDefaults(defineProps<{ title?: string; description?: string; compact?: boolean }>(), { title: '', description: '' });
</script>
<style>
.s-empty { display: grid; justify-items: start; gap: 8px; padding: clamp(40px, 8vw, 110px) 0; color: var(--label-2); font: var(--text-body); } .s-empty h3 { color: var(--label); font: var(--text-title-1); } .s-empty p { max-width: 34ch; } .s-empty-art { margin-bottom: 22px; color: var(--label); font-size: 72px; } .s-empty-action { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 18px; }
.s-empty.is-compact { gap: 4px; padding: 28px 0; } .s-empty.is-compact h3 { font: var(--text-title-3); } .s-empty.is-compact .s-empty-art { margin-bottom: 10px; font-size: 40px; }
</style>
