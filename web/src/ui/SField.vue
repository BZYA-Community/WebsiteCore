<template>
  <div class="s-field" :class="{ 'is-invalid': message }" role="group" :aria-labelledby="label ? id : undefined" :aria-describedby="message || hint ? `${id}-note` : undefined" @focusout="blur" @input="touched && path && form?.check(path)">
    <div v-if="label || $slots.label" :id="id" class="s-field-label"><slot name="label">{{ label }}</slot><em v-if="needed" aria-hidden="true">*</em></div>
    <slot />
    <Transition name="fade"><p v-if="message?.trim()" :id="`${id}-note`" class="s-field-error" role="alert"><i-ph-warning-circle-fill />{{ message }}</p><p v-else-if="hint || $slots.hint" :id="`${id}-note`" class="s-field-hint"><slot name="hint">{{ hint }}</slot></p></Transition>
  </div>
</template>
<script setup lang="ts">
import { computed, inject, ref, useId } from 'vue';
import { formKey } from './form';
const props = withDefaults(defineProps<{ label?: string; path?: string; hint?: string; error?: string; required?: boolean }>(), { label: '', path: '', hint: '', error: '' });
const form = inject(formKey, undefined);
const id = useId();
const touched = ref(false);
const message = computed(() => props.error || (props.path && form?.errors[props.path]) || '');
const needed = computed(() => props.required || (props.path && [form?.rules.value[props.path] ?? []].flat().some((rule) => rule.required)));
function blur(event: FocusEvent) { if (!props.path || (event.currentTarget as HTMLElement).contains(event.relatedTarget as Node)) return; const target = event.target as HTMLInputElement; if (!target.value) return; touched.value = true; void form?.check(props.path); }
</script>
<style>
.s-field { min-width: 0; } .s-field-label { margin: 0 2px 7px; font: 600 0.875rem / 1.4 var(--font); margin-inline: 0; } .s-field-label em { margin-left: 3px; color: var(--red); font-style: normal; }
.s-field-hint, .s-field-error { margin: 6px 2px 0; font: var(--text-footnote); color: var(--label-3); } .s-field-error { display: flex; align-items: center; gap: 5px; color: var(--red); } .s-field.is-invalid .s-input { border-color: var(--red); }
</style>
