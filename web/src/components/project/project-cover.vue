<!-- A project's picture; without one (or when it fails to load) its first character on a quiet plane of green. -->
<template>
  <div class="project-cover">
    <SImage v-if="src && !broken" :src="src" :alt="alt" :plain="!group" :group="group" @error="broken = true" />
    <span v-else class="project-art" aria-hidden="true"><b>{{ initial }}</b></span>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
const props = withDefaults(defineProps<{ src?: string; /** the project's name */ alt?: string; /** pictures to page through in the viewer; omit for a decorative cover */ group?: string[] }>(), { src: '', alt: '', group: undefined });
const broken = ref(false);
watch(() => props.src, () => { broken.value = false; });
const initial = computed(() => [...props.alt.trim()][0]?.toUpperCase() ?? '');
</script>
<style>
.project-cover { position: relative; overflow: hidden; background: var(--accent); container-type: size; } .project-cover > * { position: absolute; inset: 0; width: 100%; height: 100%; }
.project-art { display: grid; place-items: center; overflow: hidden; background: var(--accent); } .project-art b { color: var(--label); font: 750 48cqh / 1 var(--font-display); letter-spacing: -0.04em; }
::view-transition-old(project-hero), ::view-transition-new(project-hero) { width: 100%; height: 100%; object-fit: cover; overflow: clip; }
::view-transition-old(project-name), ::view-transition-new(project-name) { width: auto; height: 100%; } ::view-transition-group(project-name) { z-index: 2; }
</style>
