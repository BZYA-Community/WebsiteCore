<!-- Wraps content: dims it while `show`, with a centred spinner. -->
<template>
  <div class="s-loading" :class="{ 'is-on': show }" :aria-busy="show">
    <slot />
    <Transition name="fade"><div v-if="show" class="s-loading-mask"><SSpinner :size="26" /></div></Transition>
  </div>
</template>
<script setup lang="ts">
import SSpinner from './SSpinner.vue';
defineProps<{ show?: boolean }>();
</script>
<style>
.s-loading { position: relative; min-height: 48px; }
.s-loading > :not(.s-loading-mask) { transition: opacity var(--t) ease; }
.s-loading.is-on > :not(.s-loading-mask) { opacity: 0.4; pointer-events: none; }
.s-loading-mask { position: absolute; inset: 0; z-index: 2; display: grid; place-items: center; color: var(--accent-ink); }
</style>
