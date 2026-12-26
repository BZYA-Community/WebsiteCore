<template>
  <div class="password-recovery">
    <h2>{{ t('auth.recovery.title') }}</h2>
    <n-form v-if="step === 'account'" @submit.prevent="sendCode">
      <n-form-item :label="t('auth.field.username')" required>
        <n-input v-model:value="username" :disabled="busy" :input-props="{
          autocomplete: 'username', 'aria-label': t('auth.field.username'),
        }" />
      </n-form-item>
      <n-form-item :label="t('auth.recovery.phone')" required>
        <n-input v-model:value="phone" :maxlength="32" :disabled="busy" :input-props="{
          type: 'tel', autocomplete: 'tel', 'aria-label': t('auth.recovery.phone'),
        }" />
      </n-form-item>
      <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!username.trim() || !phone.trim()">
        {{ t('setting.contact.send') }}
      </n-button>
    </n-form>
    <n-form v-else-if="step === 'code'" @submit.prevent="verify">
      <n-alert type="info">{{ t('auth.recovery.sent') }}</n-alert>
      <n-form-item :label="t('setting.contact.code')" required>
        <n-input v-model:value="code" :maxlength="6" :disabled="busy" :input-props="{
          inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('setting.contact.code'),
        }" />
      </n-form-item>
      <n-space>
        <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!validCode">
          {{ t('auth.recovery.verifyCode') }}
        </n-button>
        <n-button :disabled="busy" @click="step = 'account'">{{ t('auth.recovery.editAccount') }}</n-button>
      </n-space>
    </n-form>
    <n-form v-else @submit.prevent="reset">
      <n-form-item :label="t('setting.password.newLabel')" required>
        <n-input v-model:value="password" type="password" :disabled="busy" :input-props="{
          autocomplete: 'new-password', 'aria-label': t('setting.password.newLabel'),
        }" />
      </n-form-item>
      <n-form-item :label="t('setting.password.repeatLabel')" required
        :validation-status="passwordMismatch ? 'error' : undefined"
        :feedback="passwordMismatch ? t('setting.rule.passwordMismatch') : undefined">
        <n-input v-model:value="repeat" type="password" :disabled="busy" :input-props="{
          autocomplete: 'new-password', 'aria-label': t('setting.password.repeatLabel'),
        }" />
      </n-form-item>
      <n-form-item v-if="twoFactor" :label="t('security.code')" required>
        <n-input v-model:value="factorCode" :maxlength="40" :disabled="busy" :input-props="{
          autocomplete: 'one-time-code', 'aria-label': t('security.code'),
        }" />
      </n-form-item>
      <n-button type="primary" attr-type="submit" :loading="busy"
        :disabled="!password || password !== repeat || (twoFactor && !factorCode.trim())">
        {{ t('setting.password.reset') }}
      </n-button>
    </n-form>
    <n-button class="back-to-login" text :disabled="busy" @click="emit('cancel')">{{ t('auth.recovery.back') }}</n-button>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { request } from '@/utils/request';
import { withWriteCaptcha } from '@/utils/write-captcha';

const props = defineProps<{ initialUsername: string }>();
const emit = defineEmits<{
  working: [value: boolean];
  cancel: [];
  complete: [username: string];
}>();
const { t } = useI18n();
const step = ref<'account' | 'code' | 'password'>('account');
const username = ref(props.initialUsername);
const phone = ref('');
const code = ref('');
const ticket = ref('');
const twoFactor = ref(false);
const factorCode = ref('');
const password = ref('');
const repeat = ref('');
const busy = ref(false);
const validCode = computed(() => /^\d{6}$/.test(code.value.trim()));
const passwordMismatch = computed(
  () => !!repeat.value && password.value !== repeat.value,
);
const account = computed(() => ({
  username: username.value.trim(),
  phone: phone.value.trim(),
}));
const endpoint = '/v1/auth/password/recovery';
watch(busy, (value) => emit('working', value), { flush: 'sync' });

async function sendCode() {
  if (busy.value || !account.value.username || !account.value.phone) return;
  busy.value = true;
  try {
    await withWriteCaptcha('recovery', (proof) =>
      request({
        method: 'post',
        url: `${endpoint}/code`,
        data: { ...account.value, captcha_verify_param: proof },
      }),
    );
    code.value = '';
    step.value = 'code';
  } catch {
    /* The request layer reports errors. */
  } finally {
    busy.value = false;
  }
}

async function verify() {
  if (busy.value || !validCode.value) return;
  busy.value = true;
  try {
    const result = await request<
      { username: string; phone: string; code: string },
      { ticket: string; totp_required?: boolean }
    >({
      method: 'post',
      url: `${endpoint}/verify`,
      data: { ...account.value, code: code.value.trim() },
    });
    ticket.value = result.ticket;
    twoFactor.value = !!result.totp_required;
    code.value = '';
    step.value = 'password';
  } catch {
    /* The request layer reports errors. */
  } finally {
    busy.value = false;
  }
}

async function reset() {
  if (
    busy.value ||
    !ticket.value ||
    !password.value ||
    password.value !== repeat.value ||
    (twoFactor.value && !factorCode.value.trim())
  )
    return;
  busy.value = true;
  try {
    await request({
      method: 'post',
      url: `${endpoint}/reset`,
      data: {
        ticket: ticket.value,
        password: password.value,
        ...(twoFactor.value ? { code: factorCode.value.trim() } : {}),
      },
    });
    window.$message.success(t('auth.recovery.resetSuccess'));
    emit('complete', account.value.username);
  } catch (error) {
    if ((error as { code?: number })?.code === 23003) {
      ticket.value = '';
      password.value = '';
      repeat.value = '';
      step.value = 'account';
    }
  } finally {
    factorCode.value = '';
    busy.value = false;
  }
}
</script>

<style scoped>
h2 { margin: 0 0 16px; font-size: 1.1rem; }
.password-recovery .n-alert { margin-bottom: 12px; }
.back-to-login { margin-top: 14px; }
</style>
