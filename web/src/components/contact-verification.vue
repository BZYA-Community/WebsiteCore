<template>
  <div class="contact-card">
    <div v-if="showOnboarding" ref="onboardingTarget" class="contact-onboarding">
      <n-alert type="info" :title="oauthPhoneRequired ? undefined : t('auth.msg.registerSuccess')">
        {{ t(oauthPhoneRequired ? 'setting.contact.oauthPhoneRequired' : mode === 'phone' ? 'auth.msg.phoneBindingPrompt' : 'auth.msg.emailBindingPrompt') }}
      </n-alert>
    </div>
    <n-space align="center" justify="space-between">
      <span>{{ currentAddress || t('setting.contact.notBound') }}</span>
      <n-tag :type="verified ? 'success' : 'warning'" size="small">{{ t(verified ? 'setting.contact.verified' : 'setting.contact.unverified') }}</n-tag>
    </n-space>
    <p v-if="!showOnboarding && !phoneChangeLocked">{{ t(mode === 'email' ? 'setting.contact.emailHelp' : 'setting.contact.phoneHelp') }}</p>
    <n-alert v-if="phoneChangeLocked" type="info" class="contact-message">{{ t('setting.contact.phoneChangeLocked') }}</n-alert>
    <n-alert v-else-if="!verificationAvailable" type="warning">{{ t(mode === 'phone' ? 'setting.contact.smsUnavailable' : 'setting.contact.unavailable') }}</n-alert>
    <n-form v-else label-placement="top" @submit.prevent="verify">
      <n-form-item :label="title" required>
        <n-input v-model:value="address" :input-props="{ 'aria-label': title, type: mode === 'email' ? 'email' : 'tel', autocomplete: mode === 'email' ? 'email' : 'tel' }" :maxlength="mode === 'email' ? 254 : 32" :disabled="sending || verifying" :placeholder="title" />
      </n-form-item>
      <n-form-item :label="t('setting.contact.code')" required>
        <div class="code-row">
          <n-input v-model:value="code" :input-props="{ 'aria-label': t('setting.contact.code'), inputmode: 'numeric', autocomplete: 'one-time-code' }" :maxlength="8" :disabled="verifying" />
          <n-button :loading="sending" :disabled="verifying || countdown > 0 || !address.trim()" @click="sendCode">{{ countdown ? t('setting.contact.resend', { seconds: countdown }) : t('setting.contact.send') }}</n-button>
        </div>
      </n-form-item>
      <template v-if="needsAccountProof">
        <n-form-item :label="t('security.password')" required>
          <n-input v-model:value="password" type="password" :disabled="verifying" :input-props="{
            autocomplete: 'current-password', 'aria-label': t('security.password'),
          }" />
        </n-form-item>
        <n-form-item v-if="totpEnabled" :label="t('security.code')" required>
          <n-input v-model:value="totpCode" :maxlength="40" :disabled="verifying" :input-props="{
            autocomplete: 'one-time-code', 'aria-label': t('security.code'),
          }" />
        </n-form-item>
        <n-spin v-if="checkingSecurity" :size="18" :aria-label="t('settingsPage.loading')" />
        <n-button v-else-if="totpEnabled === undefined" text @click="loadPhoneChangeSecurity">{{ t('setting.contact.reloadSecurity') }}</n-button>
      </template>
      <n-alert v-if="error" type="error" class="contact-message">{{ error }}</n-alert>
      <n-button attr-type="submit" type="primary" :loading="verifying" :disabled="sending || !canVerify">{{ t('setting.contact.verify') }}</n-button>
    </n-form>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';
import { securityStatus } from '@/utils/account-security';
import { request } from '@/utils/request';
import { withWriteCaptcha } from '@/utils/write-captcha';

const { t } = useI18n();
const emit = defineEmits<{ working: [value: boolean] }>();
const props = defineProps<{ mode: 'email' | 'phone' }>();
const route = useRoute();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const profile = computed(() => storeProfile.profile);
const mode = computed(() => props.mode);
const oauthPhoneRequired = computed(() => !!storeUser.userInfo.oauth_phone_required);
const verificationAvailable = computed(() => mode.value === 'phone'
  ? profile.value.phoneVerificationAvailable
  : profile.value.contactVerificationAvailable);
const verified = computed(() => mode.value === 'phone'
  ? storeUser.userInfo.phone_verified ?? storeUser.userInfo.contact_verified
  : !!storeUser.userInfo.email);
const phoneChangeLocked = computed(() => mode.value === 'phone' && oauthPhoneRequired.value
  && verified.value && storeUser.userInfo.has_password === false);
const needsAccountProof = computed(() => mode.value === 'phone' && storeUser.userInfo.has_password === true);
const showOnboarding = computed(() => !verified.value
  && (oauthPhoneRequired.value || (route.query.onboarding === 'contact' && verificationAvailable.value)));
const onboardingTarget = ref<HTMLElement>();
watch(onboardingTarget, (target) => target?.scrollIntoView({ block: 'center' }), { flush: 'post' });
const title = computed(() => mode.value === 'email' ? t('setting.contact.email') : t('setting.contact.phone'));
const currentAddress = computed(() => mode.value === 'email' ? storeUser.userInfo.email : storeUser.userInfo.phone);
const address = ref('');
const code = ref('');
const password = ref('');
const totpCode = ref('');
const totpEnabled = ref<boolean>();
const checkingSecurity = ref(false);
const error = ref('');
const sending = ref(false);
const verifying = ref(false);
const canVerify = computed(() => !!address.value.trim() && /^\d{6}$/.test(code.value.trim())
  && (!needsAccountProof.value || (!!password.value && totpEnabled.value !== undefined
    && (!totpEnabled.value || !!totpCode.value.trim()))));
watch([needsAccountProof, verificationAvailable], ([needsProof, available]) => {
  if (needsProof && available) void loadPhoneChangeSecurity();
}, { immediate: true });
watch(() => sending.value || verifying.value, value => emit('working', value));
const countdown = ref(0);
let timer: ReturnType<typeof setInterval> | undefined;
async function loadPhoneChangeSecurity() {
  checkingSecurity.value = true;
  try { totpEnabled.value = (await securityStatus()).totp_enabled; }
  catch { /* The request layer reports errors. */ }
  finally { checkingSecurity.value = false; }
}
async function sendCode() {
  if (!address.value.trim() || sending.value || countdown.value) return;
  sending.value = true; error.value = '';
  try {
    const data = { mode: mode.value, address: address.value.trim() };
    const send = (proof?: string) => request({
      method: 'post', url: '/v1/user/contact/code',
      data: proof === undefined ? data : { ...data, captcha_verify_param: proof },
    });
    if (data.mode === 'phone') await withWriteCaptcha('sms', send);
    else await send();
    window.$message.success(t('setting.contact.sent'));
    const deadline = Date.now() + 60000;
    countdown.value = 60;
    timer = setInterval(() => { countdown.value = Math.max(0, Math.ceil((deadline - Date.now()) / 1000)); if (!countdown.value) clearInterval(timer); }, 1000);
  } catch { error.value = t('setting.contact.sendFailed'); }
  finally { sending.value = false; }
}
async function verify() {
  if (!canVerify.value || verifying.value || sending.value) return;
  verifying.value = true; error.value = '';
  try {
    const data = { mode: mode.value, address: address.value.trim(), code: code.value.trim() };
    await request({ method: 'post', url: '/v1/user/contact/verify', data: needsAccountProof.value
      ? { ...data, password: password.value, totp_code: totpCode.value.trim() } : data });
    await storeUser.loadSession(true);
    code.value = ''; address.value = ''; password.value = ''; totpCode.value = '';
    window.$message.success(t('setting.contact.success'));
  } catch { error.value = t('setting.contact.verifyFailed'); }
  finally { verifying.value = false; }
}
onBeforeUnmount(() => clearInterval(timer));
</script>

<style scoped>
.code-row { display: flex; gap: 8px; width: 100%; }
.contact-message, .contact-onboarding { margin-bottom: 12px; }
p { line-height: 1.6; }
@media (max-width: 420px) { .code-row { flex-wrap: wrap; } }
</style>
