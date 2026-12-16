<template>
  <button type="button" role="switch" class="s-switch" :class="{ 'is-on': value }" :aria-checked="value" :aria-busy="loading || undefined" :disabled="disabled || loading" @click="emit('update:value', !value)"><span><SSpinner v-if="loading" :size="14" /></span></button>
</template>
<script setup lang="ts">
import SSpinner from './SSpinner.vue';
defineProps<{ value?: boolean; disabled?: boolean; loading?: boolean }>();
const emit = defineEmits<{ 'update:value': [value: boolean] }>();
</script>
<style>
.s-switch { position: relative; flex: none; width: 52px; height: 32px; border-radius: 32px; background: var(--fill-press); transition: background-color 260ms ease; } .s-switch span { position: absolute; top: 3px; left: 3px; display: grid; place-items: center; width: 26px; height: 26px; border-radius: 26px; background: #fff; box-shadow: 0 1px 3px rgb(14 21 13 / 0.22); transition: transform 420ms var(--ease-out), width 240ms var(--ease-out); color: var(--label-3); } .s-switch.is-on { background: var(--mint-500); } .s-switch.is-on span { transform: translateX(20px); } .s-switch:active:not(:disabled) span { width: 31px; } .s-switch.is-on:active:not(:disabled) span { transform: translateX(15px); } .s-switch:disabled { opacity: 0.45; }
</style>
