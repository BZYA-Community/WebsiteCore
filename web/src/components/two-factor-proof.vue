<template>
  <form class="two-factor-proof" @submit.prevent="emit('verify')">
    <p>{{ t('security.loginHelp') }}</p>
    <n-input
      v-model:value="code"
      :placeholder="t('security.code')"
      :input-props="{ autocomplete: 'one-time-code', 'aria-label': t('security.code') }"
      :maxlength="40"
      :disabled="busy"
    />
    <n-button attr-type="submit" type="primary" block :loading="busy" :disabled="busy || !code.trim()">
      {{ t('security.verify') }}
    </n-button>
    <n-button text :disabled="busy" @click="emit('cancel')">{{ t('security.backToLogin') }}</n-button>
  </form>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const code = defineModel<string>('code', { required: true });
defineProps<{ busy: boolean }>();
const emit = defineEmits<{ verify: []; cancel: [] }>();
</script>

<style scoped>
.two-factor-proof { display: grid; gap: 12px; }
.two-factor-proof p { margin: 0; line-height: 1.6; }
</style>
