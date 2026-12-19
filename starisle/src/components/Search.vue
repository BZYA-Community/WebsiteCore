<script setup lang="ts">
import { t } from '../state'
defineProps<{ hint: string }>()
const model = defineModel<string>({ required: true })
</script>
<template>
  <label class="search-field">
    <Icon name="magnifying-glass" />
    <input v-model="model" :placeholder="hint" :aria-label="hint" @keydown.esc="model = ''" maxlength="120" />
    <button v-if="model" type="button" :aria-label="t('清空搜索', 'Clear search')" @click="model = ''">
      <Icon name="x" />
    </button>
  </label>
</template>
