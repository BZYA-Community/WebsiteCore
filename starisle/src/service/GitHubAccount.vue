<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import {
  getGitHubLink,
  startGitHubLink,
  unlinkGitHub,
  setGitHubAvatarSync,
  type GitHubLink,
} from '@websitecore/github-oauth';
import Dialog from '../components/Dialog.vue';
import SettingSwitch from '../components/SettingSwitch.vue';
import { t } from '../locales';
import { notify } from '../store';
import { api, can, enter, readIdentity, signOut } from './client';
import { useCodeCooldown, verificationError } from './verification';
import { getSite, withWriteCaptcha } from './write-captcha';
import { authorize, githubError, localGitHub } from './github';

const emit = defineEmits<{ password: [hasPassword: boolean] }>();
const link = ref<GitHubLink>();
const phone = ref(false);
const error = ref('');
const action = ref<'link' | 'unlink' | 'password'>();
const title = computed(() =>
  action.value === 'link'
    ? t('auth.githubBind')
    : action.value === 'unlink'
      ? t('auth.githubRemove')
      : t('auth.githubNewPassword'),
);
const busy = ref(false);
const password = ref('');
const repeat = ref('');
const code = ref('');
const { seconds, configure, sentCode } = useCodeCooldown();
const canSetPassword = computed(
  () =>
    !!password.value &&
    password.value === repeat.value &&
    /^\d{6}$/.test(code.value.trim()),
);

async function load() {
  error.value = '';
  try {
    const site = await getSite();
    configure(site.contact_cooldown_seconds);
    phone.value = !!site.phone_verification_available;
    if (!site.github_oauth_available && localGitHub) return;
    const info = await getGitHubLink();
    link.value = info;
    emit('password', info.has_password);
  } catch (e) {
    error.value = githubError(e);
  }
}
onMounted(load);
function close() {
  if (busy.value) return;
  action.value = undefined;
  password.value = repeat.value = code.value = error.value = '';
}
async function sendCode() {
  if (busy.value || seconds.value || !phone.value) return;
  busy.value = true;
  error.value = '';
  try {
    await withWriteCaptcha('sms', (proof) =>
      api('user/security/password/code', { captcha_verify_param: proof }),
    );
    notify(t('auth.githubCodeSent'));
    sentCode();
  } catch (e) {
    error.value = verificationError(e);
  } finally {
    busy.value = false;
  }
}
async function syncAvatar(value?: boolean) {
  if (!link.value || busy.value || value === undefined) return;
  busy.value = true;
  error.value = '';
  try {
    link.value.avatar_sync = (await setGitHubAvatarSync(value)).avatar_sync;
    await readIdentity();
    notify(t('auth.githubAvatarDone'));
  } catch (e) {
    error.value = githubError(e);
  } finally {
    busy.value = false;
  }
}
async function submit() {
  if (busy.value || !password.value || !action.value || !link.value) return;
  busy.value = true;
  error.value = '';
  const proof = { password: password.value, code: code.value.trim() };
  try {
    if (action.value === 'link') {
      const { url } = await startGitHubLink(proof);
      authorize(url, 'bind', '/settings?tab=account');
    } else if (action.value === 'unlink') {
      await unlinkGitHub(proof);
      signOut();
    } else if (canSetPassword.value && phone.value) {
      const result = await api<{ token: string }>(
        'user/security/password',
        proof,
      );
      await enter(result.token, '/settings?tab=account');
    }
  } catch (e) {
    error.value =
      action.value === 'password' ? verificationError(e) : githubError(e);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <section v-if="link?.available || link?.linked || localGitHub || error" class="setting-row github-settings">
    <div class="spread">
      <div>
        <h2 class="row"><Icon name="github-logo" />GitHub</h2>
        <p v-if="link?.linked" class="muted">
          <strong>@{{ link.login }}</strong> · {{ t('auth.githubLinkedHint') }}
        </p>
        <p v-else-if="link?.available" class="muted">{{ t('auth.githubBindHint') }}</p>
        <p v-else-if="localGitHub" class="muted">{{ t('auth.githubLocal') }}</p>
      </div>
      <button v-if="link?.linked && link.can_unlink" class="btn border" :disabled="busy" @click="action = 'unlink'">
        {{ t('auth.githubRemove') }}
      </button>
      <button v-else-if="link?.available && !link.linked && link.has_password" class="btn border" :disabled="busy" @click="action = 'link'">
        {{ t('auth.githubBind') }}
      </button>
    </div>
    <SettingSwitch v-if="link?.linked && can('profile.edit')"
      :label="t('auth.githubAvatar')" :help="t('auth.githubAvatarHint')"
      :model-value="link.avatar_sync" :disabled="busy" @update:model-value="syncAvatar" />
    <template v-if="link?.linked && !link.has_password">
      <p class="muted">{{ phone ? t('auth.githubPasswordHint') : t('auth.githubUnavailablePassword') }}</p>
      <button v-if="phone" class="text-link" :disabled="busy" @click="action = 'password'">
        {{ t('auth.githubNewPassword') }} <Icon name="arrow-right" />
      </button>
    </template>
    <p role="alert" v-if="error && !action">
      {{ error }}
      <button v-if="!link" class="text-link" @click="load">{{ t('common.retry') }}</button>
    </p>
    <Dialog v-if="action && link" :title="title" @close="close">
      <form class="github-proof" @submit.prevent="submit">
        <template v-if="action === 'password'">
          <label class="field">{{ t('auth.password') }}
            <input v-model="password" autocomplete="new-password" type="password" maxlength="128" required />
          </label>
          <label class="field">{{ t('auth.githubConfirmPassword') }}
            <input v-model="repeat" autocomplete="new-password" type="password" maxlength="128" required />
          </label>
          <p v-if="repeat && repeat !== password" role="alert">{{ t('auth.githubMismatch') }}</p>
          <label class="field">{{ t('auth.verificationCode') }}
            <input v-model="code" autocomplete="one-time-code" inputmode="numeric" maxlength="6" required />
          </label>
          <button type="button" class="text-link" :disabled="busy || seconds > 0" @click="sendCode">
            {{ t('auth.githubSendCode') }} {{ seconds ? '(' + seconds + 's)' : '' }}
          </button>
        </template>
        <template v-else>
          <p class="muted">{{ action === 'unlink' ? t('auth.githubUnlinkHint') : t('auth.githubBindHint') }}</p>
          <label class="field">{{ t('auth.currentPassword') }}
            <input type="password" autocomplete="current-password" v-model="password" required maxlength="128" />
          </label>
          <label v-if="link.totp_enabled" class="field">{{ t('auth.oneTimeCode') }}
            <input v-model="code" autocomplete="one-time-code" required maxlength="40" />
          </label>
        </template>
        <p v-if="error" role="alert">{{ error }}</p>
        <div class="actions">
          <button class="btn primary" :disabled="busy || (action === 'password' && !canSetPassword)">
            <i v-if="busy" class="spinner" />
            {{ action === 'link' ? t('auth.githubContinue') : title }}
          </button>
          <button type="button" class="btn border" @click="close" :disabled="busy">{{ t('common.cancel') }}</button>
        </div>
      </form>
    </Dialog>
  </section>
</template>

<style scoped>
.github-settings > .spread { gap: 16px; flex-wrap: wrap; }
.github-settings .muted { margin: 5px 0 0; line-height: 1.7; overflow-wrap: anywhere; }
.github-settings .setting-row { border: none; padding-bottom: 4px; }
.github-settings .text-link { margin-top: 10px; }
.github-proof .actions { margin-top: 25px; }
.github-settings [role='alert'], .github-proof [role='alert'] { color: #9d3a2f; font-size: 14px; }
</style>
