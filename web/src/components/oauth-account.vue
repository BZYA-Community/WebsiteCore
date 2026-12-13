<template>
  <div v-if="status?.available || status?.linked" :class="`${provider}-account-card`">
    <p v-if="status.linked" class="github-account-status">
      {{ status.login ? text('connectedAs', { login: `@${status.login}` }) : text('connected') }}
    </p>
    <p v-else class="github-account-status">{{ text('disconnected') }}</p>
    <p v-if="status.linked && !status.can_unlink" class="github-account-status">{{ text('onlySignIn') }}</p>
    <div v-if="provider === 'github' && status.linked" class="github-avatar-sync">
      <div>
        <div>{{ t('githubOAuth.avatarSync') }}</div>
        <n-text depth="3">{{ t('githubOAuth.avatarSyncHelp') }}</n-text>
      </div>
      <n-switch :value="status.avatar_sync" :round="false" :aria-label="t('githubOAuth.avatarSync')"
        :disabled="busy || !!operation" :loading="savingAvatar" @update:value="updateAvatarSync" />
    </div>
    <form v-if="operation" class="github-account-proof" @submit.prevent="submit">
      <n-input
        v-model:value="password"
        type="password"
        :placeholder="t('security.password')"
        :input-props="{ autocomplete: 'current-password', 'aria-label': t('security.password') }"
        :disabled="busy"
      />
      <n-input
        v-if="status.totp_enabled"
        v-model:value="code"
        :placeholder="t('security.code')"
        :input-props="{ autocomplete: 'one-time-code', 'aria-label': t('security.code') }"
        :maxlength="40"
        :disabled="busy"
      />
      <div class="github-account-actions">
        <n-button :disabled="busy" @click="clear">{{ t('common.cancel') }}</n-button>
        <n-button attr-type="submit" :type="operation === 'link' ? 'primary' : 'error'" :loading="busy"
          :disabled="!password || (status.totp_enabled && !code.trim())">
          {{ text(operation === 'link' ? 'authorize' : 'confirmUnlink') }}
        </n-button>
      </div>
    </form>
    <n-button v-else-if="status.available && !status.linked && status.has_password" @click="operation = 'link'">
      {{ text('link') }}
    </n-button>
    <n-button v-else-if="status.linked && status.can_unlink" :disabled="savingAvatar" @click="operation = 'unlink'">
      {{ text('unlink') }}
    </n-button>
  </div>
  <n-alert v-else type="warning">{{ text('unavailable') }}</n-alert>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useMessage } from 'naive-ui';
import { openGitHubAuthorization, setGitHubAvatarSync, startGitHubLink, unlinkGitHub, type GitHubLink } from '@/api/github-oauth';
import { openCodebergAuthorization, startCodebergLink, unlinkCodeberg } from '@/api/codeberg-oauth';
import type { OAuthProvider } from '@/api/oauth';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';

const emit = defineEmits<{ working: [value: boolean] }>();
const props = defineProps<{ provider: OAuthProvider }>();
const { t } = useI18n();
const router = useRouter();
const message = useMessage();
const main = useStoreMain();
const user = useStoreUser();
const status = defineModel<GitHubLink>('status');
const operation = ref<'link' | 'unlink'>();
const password = ref('');
const code = ref('');
const busy = ref(false);
const savingAvatar = ref(false);

watch(() => busy.value || savingAvatar.value, value => emit('working', value));

function text(key: string, params: Record<string, string> = {}) {
  const namespace = props.provider === 'github' ? 'githubOAuth' : 'codebergOAuth';
  return t(`${namespace}.${key}`, params);
}

function clear() {
  operation.value = undefined;
  password.value = '';
  code.value = '';
}

async function updateAvatarSync(enabled: boolean) {
  const previous = status.value;
  const userID = user.userInfo.id;
  if (props.provider !== 'github' || !previous?.linked || savingAvatar.value || operation.value || enabled === previous.avatar_sync) return;
  savingAvatar.value = true;
  try {
    const result = await setGitHubAvatarSync(enabled);
    if (user.userInfo.id !== userID || status.value !== previous) return;
    status.value = { ...previous, avatar_sync: result.avatar_sync };
    user.userInfo.avatar = result.avatar;
  } catch { /* The request layer reports errors. */ } finally {
    savingAvatar.value = false;
  }
}

async function submit() {
  const action = operation.value;
  if (!action || !password.value || (status.value?.totp_enabled && !code.value.trim()) || busy.value) return;
  const proof = { password: password.value, code: code.value.trim() || undefined };
  busy.value = true;
  try {
    const github = props.provider === 'github';
    if (action === 'link') {
      const start = github ? startGitHubLink : startCodebergLink;
      const open = github ? openGitHubAuthorization : openCodebergAuthorization;
      const { url } = await start(proof);
      if (!open(url)) message.error(text('unavailable'));
    } else {
      const unlink = github ? unlinkGitHub : unlinkCodeberg;
      await unlink(proof);
      message.success(text('unlinked'));
      user.userLogout();
      await router.replace({ name: 'home' });
      main.triggerAuthKey('signin');
      main.triggerAuth(true);
    }
  } catch { /* The request layer reports errors. */ } finally {
    password.value = '';
    code.value = '';
    busy.value = false;
  }
}
</script>

<style scoped>
.github-account-status { margin: 0 0 12px; line-height: 1.6; overflow-wrap: anywhere; }
.github-avatar-sync { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-bottom: 16px; }
.github-avatar-sync :deep(.n-switch) { flex-shrink: 0; }
.github-account-proof { display: grid; gap: 12px; width: min(100%, 420px); }
.github-account-actions { display: flex; flex-wrap: wrap; gap: 8px; }
</style>
