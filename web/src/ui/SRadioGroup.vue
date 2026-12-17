<template>
  <div class="s-radios" :class="{ 'is-inline': inline }" role="radiogroup">
    <label v-for="option in options" :key="option.value" class="s-radio" :class="{ 'is-disabled': disabled || option.disabled }">
      <input type="radio" :name="group" :value="option.value" :checked="option.value === value" :disabled="disabled || option.disabled" @change="emit('update:value', option.value)"><i aria-hidden="true" /><span>{{ option.label }}<small v-if="option.description">{{ option.description }}</small></span>
    </label>
  </div>
</template>
<script setup lang="ts">
import { useId } from 'vue';
import type { SelectOption } from './types';
withDefaults(defineProps<{ value?: string | number; options: SelectOption[]; inline?: boolean; disabled?: boolean }>(), { value: undefined });
const emit = defineEmits<{ 'update:value': [value: string | number] }>();
const group = useId();
</script>
<style>
.s-radios { display: grid; gap: 2px; } .s-radios.is-inline { display: flex; flex-wrap: wrap; gap: 4px 20px; }
.s-radio { display: flex; align-items: flex-start; gap: 10px; min-height: 36px; padding: 6px 0; cursor: pointer; font: var(--text-callout); } .s-radio.is-disabled { opacity: 0.5; cursor: not-allowed; } .s-radio small { display: block; color: var(--label-3); font: var(--text-footnote); }
.s-radio input { position: absolute; opacity: 0; width: 1px; height: 1px; } .s-radio i { flex: none; width: 22px; height: 22px; border-radius: 50%; background: var(--surface); box-shadow: inset 0 0 0 1.5px var(--line-strong); transition: box-shadow 320ms var(--spring); } .s-radio input:checked + i { box-shadow: inset 0 0 0 6.5px var(--label); } .s-radio input:focus-visible + i { outline: 3px solid color-mix(in srgb, var(--accent-strong) 70%, transparent); outline-offset: 2px; }
</style>
