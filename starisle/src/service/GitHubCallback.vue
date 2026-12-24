<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { finishGitHubAuth } from '@websitecore/github-oauth';
import { t } from '../locales';
import { notify } from '../store';
import { secondFactorError } from './verification';
import { finishTwoFactor } from './account-security';
import { ApiError, enter, signed } from './client';
import { githubDraftKey, workspaceId } from './env';
import { githubError, takeIntent, type Prefill } from './github';

const router = useRouter();
const emit = defineEmits<{ busy: [value: boolean] }>();
const intent = takeIntent();
const ticket = ref('');
const code = ref('');
const busy = ref(false);
const error = ref('');
const unlinked = ref(false);
const back = computed(() =>
  signed.value
    ? '/settings?tab=account'
    : {
        path: '/login',
        query: { next: intent?.next },
      },
);
async function finish() {
  if (busy.value) return;
  if (!intent) {
    error.value = t('auth.githubExpired');
    return;
  }
  busy.value = true;
  emit('busy', true);
  error.value = '';
  try {
    if (ticket.value) {
      const result = await finishTwoFactor(ticket.value, code.value.trim());
      if (!result.token)
        throw new ApiError(t('auth.githubExpired'), 23301, 401);
      await enter(result.token, intent.next, false, undefined, intent.remember);
      return;
    }
    const result = await finishGitHubAuth();
    if (result.mode !== intent.mode)
      throw new ApiError(t('auth.githubExpired'), 23301, 401);
    if (result.mode === 'bind') {
      if (!signed.value)
        throw new ApiError(t('auth.githubExpired'), 23301, 401);
      if (result.profile) {
        const draft: Prefill = {
          user: workspaceId,
          signup: false,
          at: Date.now(),
          next: '/settings?tab=account',
          profile: result.profile,
        };
        sessionStorage.setItem(githubDraftKey, JSON.stringify(draft));
      }
      notify(t('auth.githubBound'));
      await router.replace(
        result.profile ? '/settings' : '/settings?tab=account',
      );
      return;
    }
    if (result.two_factor_ticket) {
      ticket.value = result.two_factor_ticket;
      return;
    }
    if (!result.token) throw new ApiError(t('auth.githubExpired'), 23301, 401);
    const signup = result.mode === 'signup';
    await enter(
      result.token,
      intent.next,
      signup,
      signup ? result.profile : undefined,
      intent.remember,
    );
  } catch (e) {
    error.value = ticket.value ? secondFactorError(e) : githubError(e);
    ticket.value = '';
    unlinked.value = e instanceof ApiError && e.code === 23304;
    code.value = '';
  } finally {
    busy.value = false;
    emit('busy', false);
  }
}
onMounted(finish);
</script>
<template>
  <form class="login-form github-callback enter" @submit.prevent="finish">
    <div class="eyebrow">STARISLE &nbsp; / &nbsp; GITHUB</div>
    <h1>{{ ticket ? t('auth.twoStepVerification') : t('auth.githubAuthorization') }}</h1>
    <div v-if="!ticket && !error" class="row" role="status">
      <i class="spinner" /> {{ t('auth.githubChecking') }}
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <template v-if="ticket">
      <label class="field">{{ t('auth.oneTimeOrRecoveryCode') }}
        <input name="second-factor" v-model="code" autocomplete="one-time-code" required maxlength="40" :disabled="busy" />
      </label>
      <p class="local-hint">{{ t('auth.factorNextCode') }}</p>
      <button class="btn large" :disabled="busy || !code.trim()">{{ t('auth.verify') }}</button>
    </template>
    <router-link v-if="unlinked" class="btn" :to="{ path: '/login', query: { mode: 'register', next: intent?.next } }">
      {{ t('auth.createAccount') }}
    </router-link>
    <router-link v-if="!busy" class="text-link" :to="back">
      <Icon name="arrow-left" />{{ signed ? t('auth.githubAccountSettings') : t('auth.backToSignIn') }}
    </router-link>
  </form>
</template>

<style scoped>
.github-callback [role='alert'] { color: #9d3a2f; line-height: 1.7; }
.github-callback .text-link { margin-top: 16px; }
</style>
