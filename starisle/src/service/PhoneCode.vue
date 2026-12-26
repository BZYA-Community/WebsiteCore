<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { t } from '../locales';
import { api } from './client';
import { useCodeCooldown, verificationError } from './verification';
import { withWriteCaptcha } from './write-captcha';

const props = defineProps<{
  username?: string;
  cooldown?: number;
  busy: boolean;
}>();
const emit = defineEmits<{ sending: [value: boolean] }>();
const recovery = computed(() => props.username !== undefined);
const phone = ref('');
const code = ref('');
const sent = ref(false);
const error = ref('');
const valid = computed(() => /^(?:\+86)?1[3-9]\d{9}$/.test(phone.value.trim()));
const { seconds, configure, sentCode } = useCodeCooldown('phoneAccessUntil');
watch(() => props.cooldown, configure, { immediate: true });
watch([phone, () => props.username], () => {
  error.value = code.value = '';
  sent.value = false;
});
const identity = computed(() => ({
  phone: phone.value.trim(),
  username: props.username?.trim(),
}));
async function send() {
  if (
    props.busy ||
    seconds.value ||
    !valid.value ||
    (recovery.value && !props.username?.trim())
  )
    return;
  error.value = code.value = '';
  emit('sending', true);
  try {
    const action = recovery.value ? 'recovery' : 'sms-login';
    const endpoint = recovery.value
      ? 'auth/password/recovery/code'
      : 'auth/sms/code';
    await withWriteCaptcha(action, (proof) =>
      api(endpoint, { ...identity.value, captcha_verify_param: proof }),
    );
    sentCode();
    sent.value = true;
  } catch (e) {
    error.value = verificationError(e);
  } finally {
    emit('sending', false);
  }
}
defineExpose({
  credentials: () => ({ ...identity.value, code: code.value.trim() }),
});
</script>

<template>
  <label class="field">{{ t('auth.boundPhone') }}
    <input name="phone" v-model="phone" type="tel" autocomplete="tel" maxlength="25"
      required :disabled="busy" pattern="(?:\+86)?1[3-9][0-9]{9}" :placeholder="t('auth.phoneFormat')" />
  </label>
  <div class="field">
    <label for="phone-code">{{ t('auth.smsCode') }}</label>
    <div class="phone-row">
      <input id="phone-code" v-model="code" name="sms" inputmode="numeric" autocomplete="one-time-code"
        pattern="[0-9]{6}" maxlength="6" required :disabled="busy" :placeholder="t('auth.sixDigits')" />
      <button type="button" class="send-sms" @click="send"
        :disabled="busy || !!seconds || !valid || (recovery && !username?.trim())">
        {{ seconds ? t('auth.resendAfter', { seconds }) : t('auth.sendCode') }}
      </button>
    </div>
  </div>
  <p v-if="error" class="sms-hint" role="alert">{{ error }}</p>
  <p v-else-if="sent" class="sms-hint" role="status">{{ recovery ? t('auth.recoverySent') : t('auth.smsSent') }}</p>
</template>

<style scoped>
.phone-row { display:flex; gap:10px; align-items:stretch; }
.phone-row input { flex: 1; min-width:0; }
.send-sms { background:var(--wash); border:1px solid var(--edge); color:var(--link); font-size:14px; font-weight:560; flex:none; border-radius:10px; padding:0 13px; }
.send-sms:disabled { opacity:.6; }
.login-form .sms-hint { font-size:13px; line-height:1.6; margin:8px 0 0; }
.login-form .sms-hint[role=alert] { color:#9d3a2f; }
</style>
