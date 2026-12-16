<template>
  <div v-if="status?.available || status?.linked" class="set-stack" :class="`${provider}-account-card`">
    <section class="sec-state" :class="{ 'is-on': status.linked }">
      <h3>{{ status.linked && status.login ? `@${status.login}` : t(status.linked ? 'settingsPage.linked' : 'settingsPage.notLinked') }}</h3>
      <p v-if="!status.linked || status.login">{{ status.linked ? text('connected') : t('settingsPage.linkAbout', { name }) }}</p>
      <div v-if="status.available && !status.linked && status.has_password" class="sec-actions"><SButton class="set-main" variant="prominent" size="lg" @click="operation = 'link'"><i-ph-github-logo-fill v-if="provider === 'github'" /><i-simple-icons-codeberg v-else />{{ text('link') }}</SButton></div>
    </section>
    <SNotice v-if="status.linked && !status.can_unlink">{{ text('onlySignIn') }}</SNotice>
    <SNotice v-if="!status.linked && status.available && !status.has_password">
      {{ t('settingsPage.linkNeedsPassword', { name }) }}
      <template #action><SButton size="sm" variant="plain" :to="{ name: 'setting', query: { section: 'password' } }">{{ t('setting.password.initialAction') }}</SButton></template>
    </SNotice>
    <SList v-if="provider === 'github' && status.linked">
      <SListRow :title="t('githubOAuth.avatarSync')" :subtitle="t('githubOAuth.avatarSyncHelp')">
        <template #value>
          <SSwitch :value="status.avatar_sync" :aria-label="t('githubOAuth.avatarSync')" :disabled="busy || !!operation" :loading="savingAvatar" @update:value="updateAvatarSync" />
        </template>
      </SListRow>
    </SList>
    <SList v-if="status.linked && status.can_unlink" :footer="t('security.signOutNote')">
      <SListRow button danger :chevron="false" :disabled="savingAvatar" :title="text('unlink')" @click="operation = 'unlink'" />
    </SList>

    <SSheet :show="!!operation" :title="text(shownOperation === 'unlink' ? 'unlink' : 'link')" :width="440" :closable="!busy" :mask-closable="!busy" @update:show="clear">
      <form class="set-form github-account-proof" @submit.prevent="submit">
        <p class="set-note">{{ t(shownOperation === 'unlink' ? 'settingsPage.unlinkNote' : 'settingsPage.linkNote', { name }) }}</p>
        <SField :label="t('security.password')">
          <SInput v-model:value="password" size="lg" type="password" :input-props="{ autocomplete: 'current-password', 'aria-label': t('security.password') }" :disabled="busy" />
        </SField>
        <SField v-if="status.totp_enabled" :label="t('security.code')">
          <SInput v-model:value="code" size="lg" :input-props="{ autocomplete: 'one-time-code', 'aria-label': t('security.code') }" :maxlength="40" :disabled="busy" />
        </SField>
        <SButton type="submit" variant="prominent" size="lg" block :tone="shownOperation === 'unlink' ? 'danger' : 'accent'" :loading="busy" :disabled="!password || (status.totp_enabled && !code.trim())">
          {{ text(shownOperation === 'unlink' ? 'confirmUnlink' : 'authorize') }}
        </SButton>
      </form>
    </SSheet>
  </div>
  <div v-else-if="loading" class="sec-state" role="status" :aria-label="t('settingsPage.loading')">
    <SSkeleton width="46%" :height="52" /><SSkeleton width="72%" :height="18" />
  </div>
  <SNotice v-else tone="orange">
    {{ text('unavailable') }}
    <template v-if="!status" #action><SButton size="sm" variant="plain" @click="emit('reload')">{{ t('common.retry') }}</SButton></template>
  </SNotice>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useMessage } from '@/ui';
import { openGitHubAuthorization, setGitHubAvatarSync, startGitHubLink, unlinkGitHub, type GitHubLink } from '@/api/github-oauth';
import { openCodebergAuthorization, startCodebergLink, unlinkCodeberg } from '@/api/codeberg-oauth';
import type { OAuthProvider } from '@/api/oauth';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';

const emit = defineEmits<{ working: [value: boolean]; reload: [] }>();
const props = defineProps<{ provider: OAuthProvider; loading?: boolean }>();
const { t } = useI18n();
const router = useRouter();
const message = useMessage();
const main = useStoreMain();
const user = useStoreUser();
const status = defineModel<GitHubLink>('status');
const operation = ref<'link' | 'unlink'>();
// Keeps the sheet's wording still while it animates away.
const shownOperation = ref<'link' | 'unlink'>('link');
watch(operation, value => { if (value) shownOperation.value = value; }, { flush: 'sync' });
const password = ref('');
const code = ref('');
const busy = ref(false);
const savingAvatar = ref(false);
const name = computed(() => props.provider === 'github' ? 'GitHub' : 'Codeberg');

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
