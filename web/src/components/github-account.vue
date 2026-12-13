<template>
  <n-card v-if="status?.available || status?.linked" :title="t('githubOAuth.account')" size="small" class="github-account-card">
    <p v-if="status.linked" class="github-account-status">
      {{ status.login ? t('githubOAuth.connectedAs', { login: `@${status.login}` }) : t('githubOAuth.connected') }}
    </p>
    <p v-else class="github-account-status">{{ t('githubOAuth.disconnected') }}</p>
    <p v-if="status.linked && !status.can_unlink" class="github-account-status">{{ t('githubOAuth.onlySignIn') }}</p>
    <div v-if="status.linked" class="github-avatar-sync">
      <div>
        <div>{{ t('githubOAuth.avatarSync') }}</div>
        <n-text depth="3">{{ t('githubOAuth.avatarSyncHelp') }}</n-text>
      </div>
      <n-switch :value="status.avatar_sync" :aria-label="t('githubOAuth.avatarSync')"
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
          {{ operation === 'link' ? t('githubOAuth.authorize') : t('githubOAuth.confirmUnlink') }}
        </n-button>
      </div>
    </form>
    <n-button v-else-if="status.available && !status.linked && status.has_password" @click="operation = 'link'">
      {{ t('githubOAuth.link') }}
    </n-button>
    <n-button v-else-if="status.linked && status.can_unlink" :disabled="savingAvatar" @click="operation = 'unlink'">
      {{ t('githubOAuth.unlink') }}
    </n-button>
  </n-card>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useMessage } from 'naive-ui';
import { getGitHubLink, openGitHubAuthorization, setGitHubAvatarSync, startGitHubLink, unlinkGitHub, type GitHubLink } from '@/api/github-oauth';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';

const emit = defineEmits<{
  'update:hasPassword': [value: boolean | undefined];
  'update:avatarSync': [enabled: boolean];
}>();
const { t } = useI18n();
const router = useRouter();
const message = useMessage();
const main = useStoreMain();
const user = useStoreUser();
const status = ref<GitHubLink>();
const operation = ref<'link' | 'unlink'>();
const password = ref('');
const code = ref('');
const busy = ref(false);
const savingAvatar = ref(false);

watch(() => user.userInfo.id, async (id, _previous, onCleanup) => {
  status.value = undefined;
  clear();
  emit('update:hasPassword', undefined);
  emit('update:avatarSync', false);
  if (!id) return;
  let cancelled = false;
  onCleanup(() => { cancelled = true; });
  try {
    const current = await getGitHubLink();
    if (cancelled) return;
    status.value = current;
    emit('update:hasPassword', current.has_password);
    emit('update:avatarSync', current.avatar_sync === true);
  } catch { /* The request layer reports errors. */ }
}, { immediate: true });

function clear() {
  operation.value = undefined;
  password.value = '';
  code.value = '';
}

async function updateAvatarSync(enabled: boolean) {
  const previous = status.value;
  const userID = user.userInfo.id;
  if (!previous?.linked || savingAvatar.value || operation.value || enabled === previous.avatar_sync) return;
  savingAvatar.value = true;
  try {
    const result = await setGitHubAvatarSync(enabled);
    if (user.userInfo.id !== userID || status.value !== previous) return;
    status.value = { ...previous, avatar_sync: result.avatar_sync };
    user.userInfo.avatar = result.avatar;
    emit('update:avatarSync', result.avatar_sync);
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
    if (action === 'link') {
      const { url } = await startGitHubLink(proof);
      if (!openGitHubAuthorization(url)) message.error(t('githubOAuth.unavailable'));
    } else {
      await unlinkGitHub(proof);
      message.success(t('githubOAuth.unlinked'));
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
