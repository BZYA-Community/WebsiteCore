<template>
  <label class="s-check" :class="{ 'is-disabled': disabled }">
    <input type="checkbox" :checked="checked" :disabled="disabled" :indeterminate="indeterminate" v-bind="$attrs" @change="change"><span class="s-check-box" aria-hidden="true"><svg viewBox="0 0 16 16"><path :d="indeterminate ? 'M4 8h8' : 'M3.6 8.4l2.9 2.9 5.9-6.4'" pathLength="1" /></svg></span>
    <span v-if="$slots.default || label" class="s-check-label"><slot>{{ label }}</slot></span>
  </label>
</template>
<script setup lang="ts">
import { nextTick } from 'vue';
defineOptions({ inheritAttrs: false });
const props = withDefaults(defineProps<{ checked?: boolean; indeterminate?: boolean; disabled?: boolean; label?: string }>(), { label: '' });
const emit = defineEmits<{ 'update:checked': [value: boolean] }>();
async function change(event: Event) { const node = event.target as HTMLInputElement; emit('update:checked', node.checked); await nextTick(); node.checked = props.checked; }
</script>
<style>
.s-check { display: inline-flex; align-items: flex-start; gap: 10px; min-height: 32px; padding: 4px 0; cursor: pointer; font: var(--text-callout); } .s-check.is-disabled { opacity: 0.5; cursor: not-allowed; }
.s-check input { position: absolute; opacity: 0; width: 1px; height: 1px; }
.s-check-box { display: grid; flex: none; place-items: center; width: 22px; height: 22px; border-radius: 2px; background: var(--surface); box-shadow: inset 0 0 0 1.5px var(--line-strong); transition: background-color 180ms ease, box-shadow 180ms ease, transform 360ms var(--spring-bouncy); }
.s-check-box svg { width: 16px; } .s-check-box path { fill: none; stroke: #fff; stroke-width: 2.2; stroke-linecap: round; stroke-linejoin: round; stroke-dasharray: 1; stroke-dashoffset: 1; transition: stroke-dashoffset 260ms var(--ease-out); }
.s-check input:checked + .s-check-box, .s-check input:indeterminate + .s-check-box { background: var(--label); box-shadow: none; } .s-check input:checked + .s-check-box path, .s-check input:indeterminate + .s-check-box path { stroke-dashoffset: 0; }
.s-check input:focus-visible + .s-check-box { outline: 3px solid color-mix(in srgb, var(--accent-strong) 70%, transparent); outline-offset: 2px; } .s-check:active .s-check-box { transform: scale(0.88); }
</style>
