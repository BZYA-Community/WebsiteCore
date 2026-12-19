<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { t } from '../locales';
import { securityStatus } from './account-security';
import { api, ApiError, identity, problem } from './client';
import { getSite, withWriteCaptcha } from './write-captcha';

type Account = {
  id: number;
  oauth_phone_required: boolean;
  has_password: boolean;
  contact_verified: boolean;
};
const emit = defineEmits<{ verified: [] }>();
const controller = new AbortController();
const channel = ref<'email' | 'phone'>();
const phone = computed(() => channel.value === 'phone');
const needsPassword = ref(false);
const needsTotp = ref(false);
const address = ref(''),
  code = ref(''),
  password = ref(''),
  totp = ref('');
const loading = ref(false),
  sending = ref(false),
  verifying = ref(false);
const loadError = ref(''),
  error = ref(''),
  sent = ref('');
const seconds = ref(0);
const codeField = ref<HTMLInputElement>();
let timer: number | undefined;
const busy = computed(() => sending.value || verifying.value);
const destination = computed(() =>
  phone.value ? address.value.replace(/[\s-]/g, '') : address.value.trim(),
);
const valid = computed(() =>
  phone.value
    ? /^(?:\+86)?1[3-9]\d{9}$/.test(destination.value)
    : /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(destination.value),
);
const ready = computed(
  () =>
    valid.value &&
    /^\d{6}$/.test(code.value) &&
    (!needsPassword.value || !!password.value) &&
    (!needsTotp.value || !!totp.value.trim()),
);

async function load() {
  loading.value = true;
  loadError.value = '';
  try {
    const [site, user] = await Promise.all([
      getSite(),
      api<Account>('user/info', undefined, controller.signal),
    ]);
    if (controller.signal.aborted) return;
    if (user.id !== identity.value.user?.id) {
      loadError.value = t('auth.contactReload');
      return;
    }
    if (user.contact_verified) {
      emit('verified');
      return;
    }
    const mode = user.oauth_phone_required ? 'phone' : site.account_verify_mode;
    if (
      !mode ||
      !(mode === 'phone'
        ? site.phone_verification_available
        : site.contact_verification_available)
    ) {
      loadError.value = t('auth.contactUnavailable');
      return;
    }
    needsPassword.value = mode === 'phone' && user.has_password;
    needsTotp.value =
      needsPassword.value && (await securityStatus()).totp_enabled;
    channel.value = mode;
  } catch (e) {
    loadError.value = problem(e);
  } finally {
    loading.value = false;
  }
}
function describe(e: unknown) {
  if (e instanceof ApiError) {
    switch (e.code) {
      case 23001:
        return t('auth.contactUnavailable');
      case 23002:
      case 23204:
        return t('auth.contactLimited');
      case 23003:
        return t('auth.contactInvalidCode');
      case 23004:
        return t('auth.contactTaken');
      case 23008:
      case 23201:
        return t('auth.contactCredentials');
    }
  }
  return problem(e);
}
async function send() {
  if (!channel.value || busy.value || seconds.value || !valid.value) return;
  sending.value = true;
  error.value = '';
  const data = { mode: channel.value, address: destination.value };
  const submit = (proof?: string) =>
    api(
      'user/contact/code',
      { ...data, captcha_verify_param: proof },
      controller.signal,
    );
  try {
    if (phone.value) await withWriteCaptcha('sms', submit);
    else await submit();
    if (controller.signal.aborted) return;
    code.value = '';
    sent.value = data.address;
    const until = Date.now() + 60000;
    seconds.value = 60;
    timer = window.setInterval(() => {
      seconds.value = Math.max(0, Math.ceil((until - Date.now()) / 1000));
      if (!seconds.value) window.clearInterval(timer);
    }, 1000);
    codeField.value?.focus();
  } catch (e) {
    error.value = describe(e);
  } finally {
    sending.value = false;
  }
}
async function verify() {
  if (!channel.value || !ready.value || busy.value) return;
  verifying.value = true;
  error.value = '';
  try {
    await api(
      'user/contact/verify',
      {
        mode: channel.value,
        address: destination.value,
        code: code.value,
        ...(needsPassword.value && {
          password: password.value,
          totp_code: totp.value.trim(),
        }),
      },
      controller.signal,
    );
    address.value = sent.value = code.value = '';
    emit('verified');
  } catch (e) {
    error.value = describe(e);
  } finally {
    password.value = totp.value = '';
    verifying.value = false;
  }
}
onMounted(load);
onBeforeUnmount(() => {
  controller.abort();
  window.clearInterval(timer);
});
</script>

<template>
  <section class="setting-row contact-verification" aria-labelledby="verify-heading">
    <h2 id="verify-heading">{{ t('auth.verifyContact') }}</h2>
    <div v-if="loading" class="core-skeleton"><i /><i /></div>
    <p v-else-if="loadError" role="alert">
      {{ loadError }} <button type="button" class="text-link" @click="load">{{ t('common.retry') }}</button>
    </p>
    <form v-else-if="channel" @submit.prevent="verify">
      <p class="muted">{{ phone ? t('auth.phoneHelp') : t('auth.emailHelp') }}</p>
      <div class="contact-destination">
        <label class="field">
          {{ phone ? t('auth.mobileNumber') : t('auth.emailAddress') }}
          <input
            v-model="address" :type="phone ? 'tel' : 'email'" :autocomplete="phone ? 'tel' : 'email'"
            :maxlength="phone ? 32 : 254" :disabled="busy" name="address" required
            @input="error = ''"
          />
        </label>
        <button type="button" class="btn soft send-code" :disabled="busy || !!seconds || !valid" @click="send">
          <i v-if="sending" class="spinner" />
          {{ seconds ? t('auth.resendAfter', { seconds }) : t('auth.sendCode') }}
        </button>
      </div>
      <p v-if="sent && sent === destination" role="status" class="muted">{{ t('auth.contactSent') }}</p>
      <label class="field">
        {{ t('auth.verificationCode') }}
        <input ref="codeField" v-model.trim="code" name="code" inputmode="numeric" autocomplete="one-time-code"
          maxlength="6" :disabled="verifying" required />
      </label>
      <label v-if="needsPassword" class="field">
        {{ t('auth.currentPassword') }}
        <input v-model="password" name="password" type="password" autocomplete="current-password"
          maxlength="128" :disabled="verifying" required />
      </label>
      <label v-if="needsTotp" class="field">
        {{ t('auth.oneTimeOrRecoveryCode') }}
        <input v-model="totp" name="totp" autocomplete="one-time-code" maxlength="40" :disabled="verifying" required />
      </label>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="actions">
        <button type="submit" class="btn primary" :disabled="busy || !ready">
          <i v-if="verifying" class="spinner" />{{ t('auth.confirmContact') }}
        </button>
      </div>
    </form>
  </section>
</template>
<style scoped>
.contact-verification form { max-width: 520px; }
.contact-destination { display: flex; align-items: end; flex-wrap: wrap; gap: 10px; }
.contact-destination .field { flex: 1 1 160px; min-width: 0; }
.send-code { flex-shrink: 0; }
[role='alert'] { color: #9d3a2f; margin-top: 12px; }
</style>
