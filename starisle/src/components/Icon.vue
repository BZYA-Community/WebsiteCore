<script setup lang="ts">
import icons from '../icons.json';
defineProps<{ name: string }>();
// Keep the SVG as the only root so Vue can forward styles from a scoped parent.
const paths: Record<string, string[]> = icons;
</script>

<template>
  <svg class="icon" viewBox="0 0 256 256" fill="currentColor" aria-hidden="true">
    <path v-for="(d, index) in Object.hasOwn(paths, name) ? paths[name] : []" :key="index" fill="currentColor" :d="d" />
  </svg>
</template>
