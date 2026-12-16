<!-- Minimal form: lays out <SField>s and validates `model` against `rules`. -->
<template><form class="s-form" novalidate><slot /></form></template>
<script setup lang="ts">
import { provide, reactive, toRef } from 'vue';
import type { FormItemRule } from './types';
import { formKey } from './form';
const props = withDefaults(defineProps<{ model?: Record<string, unknown>; rules?: Record<string, FormItemRule | FormItemRule[]> }>(), { model: () => ({}), rules: () => ({}) });
const errors = reactive<Record<string, string>>({});
async function check(path: string) {
  const list = [props.rules[path] ?? []].flat();
  const value = props.model[path] as string;
  delete errors[path];
  for (const rule of list) {
    let failed = rule.required && (value === undefined || value === null || String(value).trim() === '');
    let message = rule.message;
    if (!failed && rule.validator) {
      try { const result = await rule.validator(rule, value); failed = result === false || result instanceof Error; if (result instanceof Error) message = result.message; } catch (error) { failed = true; if (error instanceof Error) message = error.message; }
    }
    if (failed) { errors[path] = message || ' '; return false; }
  }
  return true;
}
async function validate() {
  const results = await Promise.all(Object.keys(props.rules).map(check));
  if (results.includes(false)) throw Object.values(errors);
}
provide(formKey, { errors, rules: toRef(props, 'rules'), check });
defineExpose({ validate, restoreValidation: () => Object.keys(errors).forEach((key) => delete errors[key]) });
</script>
<style>.s-form { display: grid; gap: var(--s-4); grid-template-columns: minmax(0, 1fr); }</style>
