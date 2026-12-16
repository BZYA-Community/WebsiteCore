<template>
  <div class="contact-card">
    <div v-if="showOnboarding" ref="onboardingTarget" class="contact-onboarding">
      <SNotice tone="accent" :title="oauthPhoneRequired ? undefined : t('auth.msg.registerSuccess')">
        {{ t(oauthPhoneRequired ? 'setting.contact.oauthPhoneRequired' : mode === 'phone' ? 'auth.msg.phoneBindingPrompt' : 'auth.msg.emailBindingPrompt') }}
      </SNotice>
    </div>
    <div class="contact-now">
      <b>{{ currentAddress || t('setting.contact.notBound') }}</b>
      <STag :tone="verified ? 'accent' : 'orange'">{{ t(verified ? 'setting.contact.verified' : 'setting.contact.unverified') }}</STag>
    </div>
    <p v-if="!showOnboarding && !phoneChangeLocked" class="contact-help">{{ t(mode === 'email' ? 'setting.contact.emailHelp' : 'setting.contact.phoneHelp') }}</p>
    <SNotice v-if="phoneChangeLocked">{{ t('setting.contact.phoneChangeLocked') }}</SNotice>
    <SNotice v-else-if="!verificationAvailable" tone="orange">{{ t(mode === 'phone' ? 'setting.contact.smsUnavailable' : 'setting.contact.unavailable') }}</SNotice>
    <SForm v-else @submit.prevent="verify">
      <SField :label="title" required>
        <SInput v-model:value="address" :type="mode === 'email' ? 'email' : 'tel'" :input-props="{ 'aria-label': title, inputmode: mode === 'email' ? 'email' : 'tel', autocomplete: mode === 'email' ? 'email' : 'tel' }" :maxlength="mode === 'email' ? 254 : 32" :readonly="sending || verifying" />
      </SField>
      <SField :label="t('setting.contact.code')" required>
        <div class="verify-row">
          <SInput v-model:value="code" :input-props="{ 'aria-label': t('setting.contact.code'), inputmode: 'numeric', autocomplete: 'one-time-code' }" :maxlength="8" :readonly="verifying" />
          <SButton class="num" variant="tinted" :loading="sending" :disabled="verifying || countdown > 0 || !address.trim()" @click="sendCode">{{ countdown ? t('setting.contact.resend', { seconds: countdown }) : t('setting.contact.send') }}</SButton>
        </div>
      </SField>
      <template v-if="needsAccountProof">
        <SField :label="t('security.password')" required>
          <SInput v-model:value="password" type="password" :readonly="verifying" :input-props="{
            autocomplete: 'current-password', 'aria-label': t('security.password'),
          }" />
        </SField>
        <SField v-if="totpEnabled" :label="t('security.code')" required>
          <SInput v-model:value="totpCode" :maxlength="40" :readonly="verifying" :input-props="{
            autocomplete: 'one-time-code', 'aria-label': t('security.code'),
          }" />
        </SField>
        <SSpinner v-if="checkingSecurity" :label="t('settingsPage.loading')" />
        <SButton v-else-if="totpEnabled === undefined" class="contact-reload" variant="tinted" size="sm" @click="loadPhoneChangeSecurity">{{ t('setting.contact.reloadSecurity') }}</SButton>
      </template>
      <Transition name="fade"><SNotice v-if="error" tone="red">{{ error }}</SNotice></Transition>
      <SButton type="submit" class="verify-go" variant="prominent" size="lg" :loading="verifying" :disabled="sending || !canVerify">{{ t('setting.contact.verify') }}</SButton>
    </SForm>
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
    clearInterval(timer);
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

<style>
.contact-card { display: grid; gap: 22px; grid-template-columns: minmax(0, 1fr); }
.contact-now { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px; min-width: 0; } .contact-now b { min-width: 0; font: var(--text-title-2); letter-spacing: -0.02em; }
.contact-help { max-width: 34em; color: var(--label-2); font: var(--text-body); text-wrap: pretty; } .contact-reload { justify-self: start; }
/* The code and the button that asks for it share one line. */
.verify-row { display: flex; align-items: flex-end; gap: 16px; } .verify-row .s-input { flex: 1 1 0; width: auto; } .verify-row .s-btn { flex: none; min-width: 116px; } .verify-go { justify-self: start; min-width: 180px; }
@media (max-width: 821px) { .verify-go { justify-self: stretch; } }
</style>
