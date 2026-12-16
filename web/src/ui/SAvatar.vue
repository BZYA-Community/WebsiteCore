<template>
  <span class="s-avatar" :class="{ 'has-ring': ring }" :style="{ '--size': `${size}px` }">
    <img v-if="src && !broken" :src="src" :alt="alt" loading="lazy" decoding="async" @error="broken = true">
    <span v-else class="s-avatar-initial" aria-hidden="true">{{ initial }}</span>
    <i v-if="dot" class="s-avatar-dot" />
  </span>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
const props = withDefaults(defineProps<{ src?: string; name?: string; alt?: string; size?: number; ring?: boolean; dot?: boolean }>(), { src: '', name: '', alt: '', size: 40 });
const broken = ref(false);
watch(() => props.src, () => { broken.value = false; });
const initial = computed(() => [...(props.name || props.alt || '·')][0]?.toUpperCase());
</script>
<style>
.s-avatar { position: relative; display: inline-grid; flex: none; place-items: center; width: var(--size); height: var(--size); border-radius: 50%; color: var(--mint-800); background: linear-gradient(160deg, var(--mint-100), var(--mint-300)); font: 600 calc(var(--size) * 0.42) / 1 var(--font-round); }
.s-avatar img { position: absolute; inset: 0; width: 100%; height: 100%; border-radius: 50%; object-fit: cover; }
.s-avatar::after { content: ''; position: absolute; inset: 0; border-radius: 50%; box-shadow: inset 0 0 0 0.5px rgb(8 48 28 / 0.14); pointer-events: none; }
.s-avatar.has-ring { box-shadow: 0 0 0 3px var(--surface), 0 0 0 5.5px var(--accent); }
.s-avatar-dot { position: absolute; right: -1px; top: -1px; width: max(10px, calc(var(--size) * 0.24)); aspect-ratio: 1; border: 2px solid var(--surface); border-radius: 50%; background: var(--heart); }
</style>
