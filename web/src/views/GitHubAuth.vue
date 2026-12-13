<template>
  <div>
    <main-nav :title="t('githubOAuth.callbackTitle')" />
    <main class="github-auth-page main-content-wrap">
      <n-card class="github-auth-result" :title="t('githubOAuth.callbackTitle')">
        <div v-if="finishing" role="status">{{ t('githubOAuth.finishing') }}</div>
        <two-factor-proof v-else-if="twoFactorTicket" v-model:code="code" :busy="verifying"
          @verify="verify" @cancel="goBack" />
        <div v-else-if="failure" class="github-auth-failure">
          <n-alert type="error" role="alert">{{ failure }}</n-alert>
          <n-button @click="goBack">{{ t('githubOAuth.backToSite') }}</n-button>
        </div>
      </n-card>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useMessage } from 'naive-ui';
import { finishGitHubAuth, type GitHubAuthIntent } from '@/api/github-oauth';
import { translateErrMsg } from '@/locales/errorCodes';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { finishTwoFactor, type LoginResult } from '@/utils/account-security';

const { t } = useI18n();
const main = useStoreMain();
const user = useStoreUser();
const site = useStoreProfile();
const router = useRouter();
const message = useMessage();
const finishing = ref(true);
const verifying = ref(false);
const twoFactorTicket = ref('');
const code = ref('');
const failure = ref('');

function fail(error: unknown) {
  failure.value = translateErrMsg(errorCode(error), t('githubOAuth.failed'));
}

function errorCode(error: unknown) {
  return (error as { code?: number } | null)?.code;
}

async function establish(result: LoginResult, mode: GitHubAuthIntent) {
  if (!result.token) throw new Error('Session unavailable');
  const session = await user.establishSession(result.token);
  main.doRefresh();
  message.success(t(mode === 'signup' ? 'auth.msg.registerSuccess' : 'auth.msg.loginSuccess'));
  if (mode === 'signup') await site.loadSiteProfile().catch(() => {});
  const { contactVerificationAvailable, accountVerifyMode, allowPhoneBind } = site.profile;
  if (mode === 'signup' && !session.contact_verified && contactVerificationAvailable
      && (accountVerifyMode === 'email' || allowPhoneBind)) {
    await router.replace({ name: 'setting', query: { onboarding: 'contact' } });
  } else {
    await router.replace({ name: 'home' });
  }
}

async function finish() {
  try {
    const result = await finishGitHubAuth();
    if (result.mode === 'bind') {
      message.success(t('githubOAuth.linked'));
      await router.replace({ name: 'setting' });
    } else if (result.mode === 'signin' && result.two_factor_ticket) {
      twoFactorTicket.value = result.two_factor_ticket;
    } else if (result.mode === 'signin' || result.mode === 'signup') {
      await establish(result, result.mode);
    } else {
      throw new Error('Invalid GitHub authentication result');
    }
  } catch (error) {
    fail(error);
  } finally {
    finishing.value = false;
  }
}
onMounted(finish);

async function verify() {
  if (verifying.value || !twoFactorTicket.value || !code.value.trim()) return;
  verifying.value = true;
  try {
    const result = await finishTwoFactor(twoFactorTicket.value, code.value.trim());
    twoFactorTicket.value = '';
    code.value = '';
    await establish(result, 'signin');
  } catch (error) {
    // The traffic gate runs before the TOTP handler and leaves the ticket valid.
    if (twoFactorTicket.value && errorCode(error) === 23103) return;
    twoFactorTicket.value = '';
    code.value = '';
    fail(error);
  } finally {
    verifying.value = false;
  }
}

async function goBack() {
  twoFactorTicket.value = '';
  code.value = '';
  await router.replace({ name: 'home' });
  if (user.userLogined) {
    await router.replace({ name: 'setting' });
  } else {
    main.triggerAuthKey('signin');
    main.triggerAuth(true);
  }
}
</script>

<style scoped>
.github-auth-page { box-sizing: border-box; display: grid; place-items: start center; padding: 24px 16px; }
.github-auth-result { width: min(100%, 420px); }
.github-auth-failure { display: grid; justify-items: start; gap: 12px; }
</style>
