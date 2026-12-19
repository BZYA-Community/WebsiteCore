<script setup lang="ts">
import { t } from '../locales';
defineProps<{ hint: string }>();
const model = defineModel<string>({ required: true });
</script>
<template>
  <label class="search-field">
    <Icon name="magnifying-glass" />
    <input v-model="model" :placeholder="hint" :aria-label="hint" @keydown.esc="model = ''" maxlength="120" />
    <button v-if="model" type="button" :aria-label="t('common.clearSearch')" @click="model = ''">
      <Icon name="x" />
    </button>
  </label>
</template>
