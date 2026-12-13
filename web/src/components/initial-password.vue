<template>
  <div v-if="!phoneVerified" class="initial-password-notice">
    <n-alert type="info">{{ t('setting.password.verifyPhoneFirst') }}</n-alert>
    <n-button type="primary" @click="emit('bindPhone')">{{ t('setting.contact.phone') }}</n-button>
  </div>
  <n-alert v-else-if="!smsAvailable" type="warning">{{ t('setting.contact.smsUnavailable') }}</n-alert>
  <n-form v-else @submit.prevent="save">
    <p>{{ t('setting.password.initialHelp') }}</p>
    <n-form-item :label="t('setting.password.newLabel')" required>
      <n-input v-model:value="password" type="password" :disabled="saving" :input-props="{
        autocomplete: 'new-password', 'aria-label': t('setting.password.newLabel'),
      }" />
    </n-form-item>
    <n-form-item :label="t('setting.password.repeatLabel')" required
      :validation-status="passwordMismatch ? 'error' : undefined"
      :feedback="passwordMismatch ? t('setting.rule.passwordMismatch') : undefined">
      <n-input v-model:value="repeat" type="password" :disabled="saving" :input-props="{
        autocomplete: 'new-password', 'aria-label': t('setting.password.repeatLabel'),
      }" />
    </n-form-item>
    <n-form-item :label="t('setting.contact.code')" required>
      <div class="initial-password-code">
        <n-input v-model:value="code" :maxlength="6" :disabled="saving" :input-props="{
          inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('setting.contact.code'),
        }" />
        <n-button :loading="sending" :disabled="saving || countdown > 0" @click="sendCode">
          {{ countdown ? t('setting.contact.resend', { seconds: countdown }) : t('setting.contact.send') }}
        </n-button>
      </div>
    </n-form-item>
    <n-button attr-type="submit" type="primary" :loading="saving" :disabled="sending || !canSave">
      {{ t('setting.password.initialAction') }}
    </n-button>
  </n-form>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { request } from '@/utils/request';
import { withWriteCaptcha } from '@/utils/write-captcha';

const props = defineProps<{ phoneVerified: boolean; smsAvailable: boolean }>();
const emit = defineEmits<{ working: [value: boolean]; bindPhone: []; saved: [token: string] }>();
const { t } = useI18n();
const password = ref('');
const repeat = ref('');
const code = ref('');
const sending = ref(false);
const saving = ref(false);
const countdown = ref(0);
let timer: ReturnType<typeof setInterval> | undefined;
const passwordMismatch = computed(() => !!repeat.value && password.value !== repeat.value);
const canSave = computed(() => !!password.value && password.value === repeat.value && /^\d{6}$/.test(code.value.trim()));
watch(() => sending.value || saving.value, busy => emit('working', busy), { flush: 'sync' });
onBeforeUnmount(() => clearInterval(timer));

async function sendCode() {
  if (sending.value || saving.value || countdown.value || !props.smsAvailable || !props.phoneVerified) return;
  sending.value = true;
  try {
    await withWriteCaptcha('sms', (proof) => request({
      method: 'post', url: '/v1/user/security/password/code', data: { captcha_verify_param: proof },
    }));
    window.$message.success(t('setting.password.initialCodeSent'));
    const deadline = Date.now() + 60000;
    countdown.value = 60;
    timer = setInterval(() => {
      countdown.value = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
      if (!countdown.value) clearInterval(timer);
    }, 1000);
  } catch { /* The request layer reports errors. */ }
  finally { sending.value = false; }
}

async function save() {
  if (sending.value || saving.value || !canSave.value || !props.smsAvailable || !props.phoneVerified) return;
  saving.value = true;
  try {
    const { token } = await request<{ password: string; code: string }, { token: string }>({
      method: 'post', url: '/v1/user/security/password',
      data: { password: password.value, code: code.value.trim() },
    });
    emit('saved', token);
  } catch { /* The request layer reports errors. */ }
  finally { saving.value = false; }
}
</script>

<style scoped>
.initial-password-notice { display: grid; justify-items: start; gap: 12px; }
.initial-password-code { display: flex; flex-wrap: wrap; gap: 8px; width: 100%; }
.initial-password-code .n-input { flex: 1 1 140px; }
p { line-height: 1.6; }
</style>
