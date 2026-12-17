<template>
  <form class="s-search" role="search" @submit.prevent="emit('search', value)">
    <SInput :value="value" type="search" size="sm" clearable :placeholder="placeholder" :aria-label="placeholder" enterkeyhint="search" @update:value="emit('update:value', $event)" @clear="emit('search', '')"><template #prefix><i-ph-magnifying-glass-bold /></template></SInput>
  </form>
</template>
<script setup lang="ts">
import SInput from './SInput.vue';
withDefaults(defineProps<{ value?: string; placeholder?: string }>(), { value: '', placeholder: '' });
const emit = defineEmits<{ 'update:value': [value: string]; search: [value: string] }>();
</script>
<style>
.s-search { width: 100%; min-width: 0; }
</style>
