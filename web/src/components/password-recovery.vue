<template>
  <div class="password-recovery">
    <h2 class="auth-title lift"><span>{{ t('auth.recovery.title') }}</span></h2>
    <p class="auth-lead">{{ t(step === 'account' ? 'auth.recovery.accountHelp' : step === 'code' ? 'auth.recovery.sent' : 'auth.recovery.passwordHelp') }}</p>
    <div class="recovery-steps" role="progressbar" :aria-label="t('auth.recovery.progress')" aria-valuemin="1" aria-valuemax="3" :aria-valuenow="steps.indexOf(step) + 1"><i :style="{ transform: `scaleX(${(steps.indexOf(step) + 1) / 3})` }" /></div>
    <SForm v-if="step === 'account'" @submit.prevent="sendCode">
      <SField :label="t('auth.field.username')" required>
        <SInput v-model:value="username" :readonly="busy" :input-props="{
          name: 'username', autocomplete: 'username', autocapitalize: 'none', spellcheck: false, 'aria-label': t('auth.field.username'),
        }" />
      </SField>
      <SField :label="t('auth.recovery.phone')" required>
        <SInput v-model:value="phone" :maxlength="32" :readonly="busy" type="tel" :input-props="{
          name: 'tel', autocomplete: 'tel', inputmode: 'tel', 'aria-label': t('auth.recovery.phone'),
        }" />
      </SField>
      <SButton class="auth-go" variant="prominent" size="lg" type="submit" :loading="busy" :disabled="!username.trim() || !phone.trim()">
        {{ t('setting.contact.send') }}
      </SButton>
    </SForm>
    <SForm v-else-if="step === 'code'" @submit.prevent="verify">
      <SField :label="t('setting.contact.code')" required>
        <SInput v-model:value="code" class="recovery-code" size="lg" :maxlength="6" :readonly="busy" :input-props="{
          name: 'one-time-code', inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('setting.contact.code'),
        }" />
      </SField>
      <SButton class="auth-go" variant="prominent" size="lg" type="submit" :loading="busy" :disabled="!validCode">
        {{ t('auth.recovery.verifyCode') }}
      </SButton>
      <div class="recovery-alt">
        <button type="button" class="auth-link" :disabled="busy" @click="step = 'account'"><span class="tide-link">{{ t('auth.recovery.editAccount') }}</span></button>
        <button type="button" class="auth-link num" :disabled="busy || countdown > 0" @click="sendCode"><span class="tide-link">{{ countdown ? t('setting.contact.resend', { seconds: countdown }) : t('auth.recovery.resend') }}</span></button>
      </div>
    </SForm>
    <SForm v-else @submit.prevent="reset">
      <!-- Lets a password manager file the new password under the right account. -->
      <input class="sr-only" type="text" name="username" autocomplete="username" :value="username" readonly tabindex="-1" aria-hidden="true">
      <SField :label="t('setting.password.newLabel')" :hint="t('auth.rule.passwordLength')" required>
        <SInput v-model:value="password" type="password" :readonly="busy" :input-props="{
          name: 'new-password', autocomplete: 'new-password', 'aria-label': t('setting.password.newLabel'),
        }" />
      </SField>
      <SField :label="t('setting.password.repeatLabel')" required :error="passwordMismatch ? t('setting.rule.passwordMismatch') : undefined">
        <SInput v-model:value="repeat" type="password" :readonly="busy" :invalid="passwordMismatch" :input-props="{
          name: 'repeat-password', autocomplete: 'new-password', 'aria-label': t('setting.password.repeatLabel'),
        }" />
      </SField>
      <SButton class="auth-go" variant="prominent" size="lg" type="submit" :loading="busy" :disabled="!password || password !== repeat">
        {{ t('setting.password.reset') }}
      </SButton>
    </SForm>
    <button type="button" class="auth-back" :disabled="busy" @click="emit('cancel')"><i-ph-arrow-left />{{ t('auth.recovery.back') }}</button>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { request } from '@/utils/request';
import { withWriteCaptcha } from '@/utils/write-captcha';

const props = defineProps<{ initialUsername: string }>();
const emit = defineEmits<{ working: [value: boolean]; cancel: []; complete: [username: string] }>();
const { t } = useI18n();
const step = ref<'account' | 'code' | 'password'>('account');
const username = ref(props.initialUsername);
const phone = ref('');
const code = ref('');
const ticket = ref('');
const password = ref('');
const repeat = ref('');
const busy = ref(false);
const validCode = computed(() => /^\d{6}$/.test(code.value.trim()));
const passwordMismatch = computed(() => !!repeat.value && password.value !== repeat.value);
const account = computed(() => ({ username: username.value.trim(), phone: phone.value.trim() }));
const endpoint = '/v1/auth/password/recovery';
const steps = ['account', 'code', 'password'] as const;
// Only holds back the resend button; a corrected account may request at once.
const countdown = ref(0);
let timer: ReturnType<typeof setInterval> | undefined;
function startCountdown() {
  clearInterval(timer);
  const deadline = Date.now() + 60000;
  countdown.value = 60;
  timer = setInterval(() => {
    countdown.value = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
    if (!countdown.value) clearInterval(timer);
  }, 1000);
}
onBeforeUnmount(() => clearInterval(timer));
watch(busy, value => emit('working', value), { flush: 'sync' });

async function sendCode() {
  if (busy.value || !account.value.username || !account.value.phone) return;
  busy.value = true;
  try {
    await withWriteCaptcha('recovery', (proof) => request({ method: 'post', url: `${endpoint}/code`,
      data: { ...account.value, captcha_verify_param: proof },
    }));
    code.value = '';
    step.value = 'code';
    startCountdown();
  } catch { /* The request layer reports errors. */ }
  finally { busy.value = false; }
}

async function verify() {
  if (busy.value || !validCode.value) return;
  busy.value = true;
  try {
    const result = await request<{ username: string; phone: string; code: string }, { ticket: string }>({
      method: 'post', url: `${endpoint}/verify`, data: { ...account.value, code: code.value.trim() },
    });
    ticket.value = result.ticket;
    code.value = '';
    step.value = 'password';
  } catch { /* The request layer reports errors. */ }
  finally { busy.value = false; }
}

async function reset() {
  if (busy.value || !ticket.value || !password.value || password.value !== repeat.value) return;
  busy.value = true;
  try {
    await request({ method: 'post', url: `${endpoint}/reset`, data: { ticket: ticket.value, password: password.value } });
    window.$message.success(t('auth.recovery.resetSuccess'));
    emit('complete', account.value.username);
  } catch (error) {
    if ((error as { code?: number })?.code === 23003) {
      ticket.value = '';
      password.value = '';
      repeat.value = '';
      step.value = 'account';
    }
  } finally { busy.value = false; }
}
</script>

<style>
/* One line, a third further with every step. */
.recovery-steps { height: 3px; margin: 0 0 28px; background: var(--fill-press); } .recovery-steps i { display: block; height: 100%; background: var(--label); transform-origin: 0 50%; transition: transform 820ms var(--tide); } .password-recovery > .auth-lead { margin-bottom: 28px; } .password-recovery .auth-go { justify-self: start; }
.auth-sheet .s-input input.recovery-code { font-size: 1.75rem; font-variant-numeric: tabular-nums; letter-spacing: 0.16em; } .auth-sheet .s-input.is-lg { min-height: 60px; }
.recovery-alt { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 0 24px; }
@media (max-width: 821px) { .password-recovery .auth-go { justify-self: stretch; } }
</style>
