<template>
  <component :is="as" class="s-card" :class="{ 'is-flush': flush, 'is-interactive': interactive, 'is-sunken': sunken }">
    <header v-if="title || $slots.header || $slots.action" class="s-card-head"><slot name="header"><h2>{{ title }}</h2></slot><div v-if="$slots.action" class="s-card-action"><slot name="action" /></div></header>
    <slot />
  </component>
</template>
<script setup lang="ts">
withDefaults(defineProps<{ as?: string; title?: string; flush?: boolean; interactive?: boolean; sunken?: boolean }>(), { as: 'section', title: '' });
</script>
