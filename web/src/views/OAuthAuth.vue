<!-- Back from GitHub or Codeberg. The plane keeps the whole window until there is something to answer. -->
<template>
  <div class="oauth-auth-page auth-split" :class="{ 'is-waiting': waiting }">
    <auth-plane :text="codeberg ? 'Codeberg' : 'GitHub'" :level="failure ? 0.4 : twoFactorTicket ? 0.16 + 0.2 * Math.min(1, code.trim().length / 6) : 0" :busy="waiting || verifying" />
    <p v-if="waiting" class="oauth-auth-wait" role="status">{{ t(codeberg ? 'codebergOAuth.finishing' : 'githubOAuth.finishing') }}</p>
    <div v-else class="auth-paper">
      <h1 class="sr-only">{{ title }}</h1>
      <two-factor-proof v-if="twoFactorTicket" v-model:code="code" class="auth-sheet" :busy="verifying"
        @verify="verify" @cancel="goBack" />
      <section v-else class="auth-sheet" role="alert">
        <h2 class="auth-title lift"><span>{{ t('auth.heading.incomplete') }}</span></h2>
        <p class="auth-lead">{{ failure }}</p>
        <div class="auth-fill"><SButton class="auth-go" variant="prominent" size="lg" @click="goBack">{{ t('githubOAuth.backToSite') }}</SButton></div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { useMessage } from '@/ui';
import { finishGitHubAuth } from '@/api/github-oauth';
import { finishCodebergAuth } from '@/api/codeberg-oauth';
import type { OAuthIntent } from '@/api/oauth';
import { translateErrMsg } from '@/locales/errorCodes';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { finishTwoFactor, type LoginResult } from '@/utils/account-security';

const { t } = useI18n();
const main = useStoreMain();
const user = useStoreUser();
const site = useStoreProfile();
const route = useRoute();
const router = useRouter();
const message = useMessage();
const codeberg = computed(() => route.name === 'codeberg-auth');
const title = computed(() => t(codeberg.value ? 'codebergOAuth.callbackTitle' : 'githubOAuth.callbackTitle'));
const finishing = ref(true);
const verifying = ref(false);
const twoFactorTicket = ref('');
const code = ref('');
const failure = ref('');
const waiting = computed(() => finishing.value || (!twoFactorTicket.value && !failure.value));

function fail(error: unknown) {
  failure.value = translateErrMsg(errorCode(error), t(codeberg.value ? 'codebergOAuth.failed' : 'githubOAuth.failed'));
}

function errorCode(error: unknown) {
  return (error as { code?: number } | null)?.code;
}

async function establish(result: LoginResult, mode: OAuthIntent) {
  if (!result.token) throw new Error('Session unavailable');
  const session = await user.establishSession(result.token);
  main.doRefresh();
  message.success(t(mode === 'signup' ? 'auth.msg.registerSuccess' : 'auth.msg.loginSuccess'));
  if (mode === 'signup') await site.loadSiteProfile().catch(() => {});
  if (session.oauth_phone_required && !session.phone_verified) {
    await router.replace({ name: 'setting', query: { onboarding: 'phone' } });
    return;
  }
  const { contactVerificationAvailable, accountVerifyMode, allowPhoneBind } = site.profile;
  if (!session.oauth_phone_required && mode === 'signup' && !session.contact_verified && contactVerificationAvailable
      && (accountVerifyMode === 'email' || allowPhoneBind)) {
    await router.replace({ name: 'setting', query: { onboarding: 'contact' } });
  } else {
    await router.replace({ name: 'home' });
  }
}

async function finish() {
  try {
    const result = await (codeberg.value ? finishCodebergAuth() : finishGitHubAuth());
    if (result.mode === 'bind') {
      message.success(t(codeberg.value ? 'codebergOAuth.linked' : 'githubOAuth.linked'));
      await router.replace({ name: 'setting' });
    } else if (result.mode === 'signin' && result.two_factor_ticket) {
      twoFactorTicket.value = result.two_factor_ticket;
    } else if (result.mode === 'signin' || result.mode === 'signup') {
      await establish(result, result.mode);
    } else {
      throw new Error('Invalid OAuth result');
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

<style>
.oauth-auth-page { position: relative; min-height: calc(100dvh - var(--credit-h)); } .oauth-auth-page .auth-plane { position: sticky; top: 0; height: calc(100dvh - var(--credit-h)); } .oauth-auth-page.is-waiting .auth-plane { grid-column: 1 / -1; grid-row: 1 / -1; }
.oauth-auth-page .auth-paper { animation: s-unmask 820ms var(--tide) both; }
.oauth-auth-wait { position: absolute; bottom: calc(clamp(28px, 4vw, 56px) + var(--safe-b)); left: var(--gutter); font: var(--text-title-3); }
@media (max-width: 821px) { .oauth-auth-page .auth-plane { position: relative; height: auto; } .oauth-auth-page:not(.is-waiting) .auth-sheet { min-height: 75svh; } }
</style>
