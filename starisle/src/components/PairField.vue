<script setup lang="ts">
import { computed } from 'vue';
import { type Pair, words } from '../store';

import MarkdownField from './MarkdownField.vue';
const props = withDefaults(
  defineProps<{
    label: string;
    locale: 0 | 1;
    rows?: number;
    max?: number;
    markdown?: boolean;
  }>(),
  { max: 120, rows: undefined },
);
const model = defineModel<Pair>();
const value = computed({
  get: () => model.value?.[props.locale] || '',
  set: (text: string | undefined) => {
    const pair = model.value || words('', '');
    model.value =
      props.locale === 0
        ? words(text || '', pair[1])
        : words(pair[0], text || '');
  },
});
const fallback = computed(
  () => model.value?.[1 - props.locale]?.slice(0, 90) || '',
);
</script>
<template>
  <MarkdownField
    v-if="markdown"
    :label="label"
    :max="max"
    v-model="value"
    :rows="rows"
    :placeholder="fallback"
  />
  <label v-else class="field pair-field"
    >{{ label }}
    <textarea v-if="rows" v-model="value" :rows="rows" :placeholder="fallback" :maxlength="max" />
    <input v-else v-model="value" :maxlength="max" :placeholder="fallback" />
  </label>
</template>
