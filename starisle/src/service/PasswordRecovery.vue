<script setup lang="ts">
import { computed, ref } from 'vue';
import { t } from '../locales';
import { api, ApiError } from './client';
import { verificationError } from './verification';
import PhoneCode from './PhoneCode.vue';

const props = defineProps<{ initialUsername: string; cooldown?: number }>();
const emit = defineEmits<{
  busy: [value: boolean];
  complete: [username: string];
  cancel: [];
}>();
const username = ref(props.initialUsername);
const phone = ref<InstanceType<typeof PhoneCode>>();
const grant = ref<{ ticket: string; totp_required: boolean }>();
const sending = ref(false);
const saving = ref(false);
const busy = computed(() => sending.value || saving.value);
const password = ref('');
const repeat = ref('');
const code = ref('');
const error = ref('');
const endpoint = 'auth/password/recovery/';

async function submit() {
  if (busy.value) return;
  saving.value = true;
  emit('busy', true);
  error.value = '';
  try {
    if (!grant.value) {
      if (!phone.value) return;
      grant.value = await api(endpoint + 'verify', phone.value.credentials());
      return;
    }
    if (password.value !== repeat.value) {
      error.value = t('auth.githubMismatch');
      return;
    }
    await api(endpoint + 'reset', {
      ticket: grant.value.ticket,
      password: password.value,
      code: code.value.trim(),
    });
    grant.value = undefined;
    emit('complete', username.value.trim());
  } catch (e) {
    if (grant.value && e instanceof ApiError && e.code === 23003) {
      grant.value = undefined;
      password.value = repeat.value = '';
      error.value = t('auth.recoveryExpired');
    } else if (grant.value && e instanceof ApiError && e.code === 23201) {
      error.value = t('auth.wrongFactor');
    } else error.value = verificationError(e);
  } finally {
    code.value = '';
    saving.value = false;
    emit('busy', false);
  }
}
</script>

<template>
  <form class="login-form enter recovery-form" @submit.prevent="submit">
    <div class="eyebrow">STARISLE &nbsp; / &nbsp; {{ t('auth.community') }}</div>
    <h1>{{ grant ? t('auth.newPassword') : t('auth.recoverTitle') }}</h1>
    <template v-if="!grant">
      <label class="field">{{ t('common.username') }}
        <input name="username" v-model="username" autocomplete="username" :disabled="busy" maxlength="64" required />
      </label>
      <PhoneCode ref="phone" :busy="busy" :username="username" :cooldown="cooldown" @sending="sending = $event" />
    </template>
    <template v-else>
      <p class="recovery-hint">{{ t('auth.resetHelp') }}</p>
      <label class="field">{{ t('auth.newPassword') }}
        <input name="new-password" v-model="password" type="password" minlength="6" maxlength="16"
          autocomplete="new-password" required :disabled="busy" />
      </label>
      <label class="field">{{ t('auth.githubConfirmPassword') }}
        <input name="repeat-password" v-model="repeat" type="password" minlength="6" maxlength="16"
          autocomplete="new-password" required :disabled="busy" />
      </label>
      <label class="field" v-if="grant.totp_required">{{ t('auth.oneTimeOrRecoveryCode') }}
        <input name="second-factor" v-model="code" autocomplete="one-time-code" maxlength="40" required :disabled="busy" />
      </label>
    </template>
    <p role="alert" v-if="error">{{ error }}</p>
    <button class="btn large" :disabled="busy">
      <i class="spinner" v-if="saving" />{{ grant ? t('auth.resetPassword') : t('auth.verifyPhoneCode') }}
    </button>
    <button type="button" class="text-link" @click="emit('cancel')" :disabled="busy">
      <Icon name="arrow-left" />{{ t('auth.backToSignIn') }}
    </button>
  </form>
</template>

<style scoped>
.recovery-form .btn { margin: 24px 0 19px; }
.recovery-form .recovery-hint { margin-bottom:12px; font-size:14px; line-height:1.7; }
.recovery-form p[role=alert] { color:#9d3a2f; font-size:14px; margin:10px 0; }
</style>
