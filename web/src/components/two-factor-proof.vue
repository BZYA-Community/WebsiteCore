<template>
  <form class="two-factor-proof" @submit.prevent="emit('verify')">
    <h2 class="auth-title lift"><span>{{ t('auth.twoFactor.title') }}</span></h2>
    <p class="auth-lead">{{ t('security.loginHelp') }}</p>
    <div class="auth-fill">
      <SInput
        v-model:value="code"
        class="two-factor-code"
        size="lg"
        :input-props="{ name: 'one-time-code', autocomplete: 'one-time-code', autocapitalize: 'none', autocorrect: 'off', spellcheck: false, 'aria-label': t('security.code') }"
        :maxlength="40"
        :readonly="busy"
      />
      <SButton type="submit" class="auth-go" variant="prominent" size="lg" :loading="busy" :disabled="busy || !code.trim()">
        {{ t('security.verify') }}
      </SButton>
    </div>
    <button type="button" class="auth-back" :disabled="busy" @click="emit('cancel')"><i-ph-arrow-left />{{ t('security.backToLogin') }}</button>
  </form>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const code = defineModel<string>('code', { required: true });
defineProps<{ busy: boolean }>();
const emit = defineEmits<{ verify: []; cancel: [] }>();
</script>

<style>
.two-factor-proof .auth-go { margin-top: 28px; } .auth-sheet .s-input input.two-factor-code { font-size: 1.75rem; font-variant-numeric: tabular-nums; letter-spacing: 0.1em; } .two-factor-proof .s-input.is-lg { min-height: 60px; }
@media (max-width: 821px) { .two-factor-proof .auth-go { width: 100%; } }
</style>
