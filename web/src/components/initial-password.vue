<template>
  <SNotice v-if="!phoneVerified">
    {{ t('setting.password.verifyPhoneFirst') }}
    <template #action><SButton size="sm" variant="tinted" @click="emit('bindPhone')">{{ t('setting.contact.phone') }}</SButton></template>
  </SNotice>
  <SNotice v-else-if="!smsAvailable" tone="orange">{{ t('setting.contact.smsUnavailable') }}</SNotice>
  <SForm v-else @submit.prevent="save">
    <p class="initial-password-help">{{ t('setting.password.initialHelp') }}</p>
    <SField :label="t('setting.password.newLabel')" :hint="t('auth.rule.passwordLength')" required>
      <SInput v-model:value="password" type="password" :readonly="saving" :input-props="{
        name: 'new-password', autocomplete: 'new-password', 'aria-label': t('setting.password.newLabel'),
      }" />
    </SField>
    <SField :label="t('setting.password.repeatLabel')" required :error="passwordMismatch ? t('setting.rule.passwordMismatch') : undefined">
      <SInput v-model:value="repeat" type="password" :readonly="saving" :invalid="passwordMismatch" :input-props="{
        name: 'repeat-password', autocomplete: 'new-password', 'aria-label': t('setting.password.repeatLabel'),
      }" />
    </SField>
    <SField :label="t('setting.contact.code')" required>
      <div class="verify-row">
        <SInput v-model:value="code" :maxlength="6" :readonly="saving" :input-props="{
          name: 'one-time-code', inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('setting.contact.code'),
        }" />
        <SButton class="num" variant="tinted" :loading="sending" :disabled="saving || countdown > 0" @click="sendCode">
          {{ countdown ? t('setting.contact.resend', { seconds: countdown }) : t('setting.contact.send') }}
        </SButton>
      </div>
    </SField>
    <SButton type="submit" class="verify-go" variant="prominent" size="lg" :loading="saving" :disabled="sending || !canSave">
      {{ t('setting.password.initialAction') }}
    </SButton>
  </SForm>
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
    clearInterval(timer);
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

<style>
.initial-password-help { max-width: 34em; color: var(--label-2); font: var(--text-body); text-wrap: pretty; }
/* The code and the button that asks for it share one line. */
.verify-row { display: flex; align-items: flex-end; gap: 16px; } .verify-row .s-input { flex: 1 1 0; width: auto; } .verify-row .s-btn { flex: none; min-width: 116px; } .verify-go { justify-self: start; min-width: 180px; }
@media (max-width: 821px) { .verify-go { justify-self: stretch; } }
</style>
