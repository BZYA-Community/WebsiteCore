<template>
  <section class="irc-auth">
    <h3 v-if="!isLink">{{ t('ircLogin.signIn') }}</h3>
    <n-spin v-if="isLink && !status" :size="18" :aria-label="t('settingsPage.loading')" />
    <n-alert v-if="isLink && status?.linked" type="success">{{ t('ircLogin.linked', { account: status.account }) }}</n-alert>
    <n-alert v-if="isLink && status && !status.available" type="warning">{{ t('ircLogin.unavailable') }}</n-alert>
    <n-alert v-if="isLink && status?.linked && !status.can_unlink" type="info">
      {{ status.has_password ? t('ircLogin.unlinkVerificationUnavailable') : t('ircLogin.unlinkNeedsPassword') }}
    </n-alert>
    <n-alert v-else-if="isLink && status?.available && !canManageLink" type="info">{{ t('ircLogin.linkRequirements') }}</n-alert>
    <template v-if="attempt">
      <p>{{ t('ircLogin.sendMessage', { bot: attempt.bot_nick, minutes: Math.ceil(attempt.expires_in / 60) }) }}</p>
      <n-input :value="attempt.command" readonly :input-props="{ 'aria-label': t('ircLogin.command') }" />
      <div class="irc-actions">
        <n-button :disabled="busy" @click="copyCommand">{{ t('ircLogin.copy') }}</n-button>
        <n-button type="primary" :loading="busy" @click="finish">{{ t('ircLogin.checkMessage') }}</n-button>
      </div>
    </template>
    <form v-else-if="!isLink || canManageLink" @submit.prevent="submit">
      <p v-if="isLink">{{ status?.linked ? t('ircLogin.unlinkHelp') : t('ircLogin.linkHelp') }}</p>
      <p v-else>{{ t('ircLogin.signInHelp') }}</p>
      <n-form-item v-if="!status?.linked" :label="t('ircLogin.accountName')">
        <n-input v-model:value="account" :maxlength="50" :disabled="busy"
          :input-props="{ autocapitalize: 'none', spellcheck: false, 'aria-label': t('ircLogin.accountName') }" />
      </n-form-item>
      <template v-if="isLink">
        <n-form-item :label="t('security.password')">
          <n-input v-model:value="password" type="password" :disabled="busy"
            :input-props="{ autocomplete: 'current-password', 'aria-label': t('security.password') }" />
        </n-form-item>
        <n-form-item v-if="status?.totp_enabled" :label="t('security.code')">
          <n-input v-model:value="proofCode" :maxlength="40" :disabled="busy"
            :input-props="{ autocomplete: 'one-time-code', 'aria-label': t('security.code') }" />
        </n-form-item>
      </template>
      <n-button attr-type="submit" :type="status?.linked ? 'error' : 'primary'" :loading="busy" :disabled="!canSubmit">
        {{ t(status?.linked ? 'ircLogin.unlink' : 'ircLogin.start') }}
      </n-button>
    </form>
    <n-button v-if="!isLink || attempt" text :disabled="busy" @click="cancel">{{ t('common.cancel') }}</n-button>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { request } from '@/utils/request';
import { withWriteCaptcha } from '@/utils/write-captcha';

type LinkStatus = {
  linked: boolean;
  account?: string;
  available: boolean;
  can_unlink: boolean;
  has_password: boolean;
  totp_enabled: boolean;
};
type IRCChallenge = { challenge: string; command: string; bot_nick: string; expires_in: number };
type IRCResult = { pending: boolean; two_factor_ticket?: string; linked?: boolean; account?: string };

const props = defineProps<{ mode: 'signin' | 'link' }>();
const emit = defineEmits<{ cancel: []; working: [boolean]; twoFactor: [string] }>();
const { t } = useI18n();
const router = useRouter();
const main = useStoreMain();
const user = useStoreUser();
const isLink = computed(() => props.mode === 'link');
const endpoint = computed(() => isLink.value ? '/v1/user/irc' : '/v1/auth/irc');
const status = ref<LinkStatus>();
const attempt = ref<IRCChallenge>();
const account = ref('');
const password = ref('');
const proofCode = ref('');
const busy = ref(false);
const canManageLink = computed(() => status.value?.linked ? status.value.can_unlink
  : !!(status.value?.available && status.value.has_password && status.value.totp_enabled));
const canSubmit = computed(() => !busy.value && (status.value?.linked || !!account.value.trim())
  && (!isLink.value || (canManageLink.value && !!password.value && (!status.value?.totp_enabled || !!proofCode.value.trim()))));

watch(busy, value => emit('working', value), { flush: 'sync' });
onMounted(async () => {
  if (!isLink.value) return;
  try { status.value = await request({ url: endpoint.value }); }
  catch { status.value = { linked: false, available: false, can_unlink: false, has_password: false, totp_enabled: false }; }
});

async function submit() {
  if (!canSubmit.value) return;
  busy.value = true;
  try {
    if (status.value?.linked) {
      await request({ method: 'post', url: `${endpoint.value}/unlink`, data: { password: password.value, code: proofCode.value.trim() } });
      window.$message.success(t('ircLogin.unlinked'));
      user.userLogout();
      await router.replace({ name: 'home' });
      main.triggerAuthKey('signin');
      main.triggerAuth(true);
    } else if (isLink.value) {
      attempt.value = await request({ method: 'post', url: `${endpoint.value}/start`,
        data: { account: account.value.trim(), password: password.value, code: proofCode.value.trim() } });
    } else {
      attempt.value = await withWriteCaptcha('login', proof => request({ method: 'post', url: `${endpoint.value}/start`,
        data: { account: account.value.trim(), captcha_verify_param: proof } }));
    }
  } catch { /* The request layer reports errors. */ }
  finally {
    password.value = '';
    proofCode.value = '';
    busy.value = false;
  }
}

async function finish() {
  if (!attempt.value || busy.value) return;
  busy.value = true;
  try {
    const result = await request<{ challenge: string }, IRCResult>({ method: 'post', url: `${endpoint.value}/finish`,
      data: { challenge: attempt.value.challenge } });
    if (result.pending) {
      window.$message.info(t('ircLogin.pending'));
    } else if (result.linked && isLink.value && status.value) {
      status.value = { ...status.value, linked: true, can_unlink: true, account: result.account };
      attempt.value = undefined;
    } else if (result.two_factor_ticket && !isLink.value) {
      emit('twoFactor', result.two_factor_ticket);
    }
  } catch (error) {
    if ((error as { code?: number } | null)?.code === 23322) attempt.value = undefined;
  } finally { busy.value = false; }
}

async function copyCommand() {
  if (!attempt.value) return;
  try { await navigator.clipboard.writeText(attempt.value.command); }
  catch { window.$message.info(t('ircLogin.copyManually')); }
}

function cancel() {
  if (attempt.value) attempt.value = undefined;
  else emit('cancel');
}
</script>

<style scoped>
.irc-auth { display: grid; gap: 12px; }
.irc-auth h3, .irc-auth p { margin: 0; }
.irc-auth form > p { margin-bottom: 12px; }
.irc-actions { display: flex; flex-wrap: wrap; gap: 8px; }
</style>
