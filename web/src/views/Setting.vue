<template>
  <n-config-provider namespace="settings-ui" :theme-overrides="settingsTheme">
    <main-nav :title="t('setting.title')" />
    <div v-if="userInfo.id" class="settings-index">
      <section
        v-for="group in groups"
        :key="group.id"
        class="settings-group"
        :aria-labelledby="'settings-' + group.id"
      >
        <h2 :id="'settings-' + group.id">{{ group.title }}</h2>
        <n-card size="small" :content-style="{ padding: 0 }" class="settings-card">
          <button
            v-for="row in group.rows"
            :key="row.id"
            type="button"
            class="settings-row"
            aria-haspopup="dialog"
            @click="openDialog(row.id)"
          >
            <span>
              {{ row.title }}
              <span v-if="row.expression" class="row-expression" aria-hidden="true">{{ row.expression }}</span>
            </span>
            <n-avatar v-if="row.id === 'avatar'" :size="30" :src="userInfo.avatar" round />
            <n-text v-else-if="row.detail" depth="3" class="row-detail">{{ row.detail }}</n-text>
            <n-icon :component="ChevronRight" :size="18" class="row-chevron" aria-hidden="true" />
          </button>
        </n-card>
      </section>
    </div>

    <n-modal
      :show="showDialog"
      :title="activeRow?.title"
      :aria-label="activeRow?.title"
      :closable="!dialogBusy"
      :close-on-esc="!dialogBusy"
      :mask-closable="!dialogBusy"
      :trap-focus="trapDialogFocus"
      :internal-appear="false"
      preset="card"
      class="settings-dialog"
      style="width: min(560px, calc(100vw - 24px))"
      @update:show="updateDialogVisibility"
    >
      <div v-if="active === 'avatar'" class="avatar-setting">
        <n-avatar :size="80" :src="userInfo.avatar" round />
        <n-upload
          v-if="canEditProfile && !githubAvatarSync"
          ref="avatarRef"
          accept="image/png,image/jpeg"
          :show-file-list="false"
          @before-upload="beforeUpload"
        >
          <n-button>{{ t('setting.base.changeAvatar') }}</n-button>
        </n-upload>
        <n-text v-if="githubAvatarSync" depth="3">{{ t('githubOAuth.avatarSync') }}</n-text>
      </div>
      <form v-else-if="active === 'nickname' && canEditNickname" @submit.prevent="saveNickname">
        <n-input
          v-model:value="nicknameDraft"
          :input-props="{ 'aria-label': t('setting.base.nickname') }"
          :placeholder="t('setting.base.nicknamePlaceholder')"
          :disabled="savingNickname"
          :maxlength="16"
        />
        <div class="settings-actions">
          <n-button attr-type="submit" type="primary" :loading="savingNickname" :disabled="!nicknameDraft">
            {{ t('common.save') }}
          </n-button>
        </div>
      </form>
      <n-text v-else-if="active === 'nickname'">{{ userInfo.nickname }}</n-text>
      <n-text v-else-if="active === 'username'">@{{ userInfo.username }}</n-text>
      <contact-verification v-else-if="active === 'contact'" :mode="contactMode" @working="sectionBusy = $event" />
      <template v-else-if="active === 'password'">
        <initial-password v-if="hasLocalPassword === false"
          :phone-verified="userInfo.phone_verified === true"
          :sms-available="storeProfile.profile.phoneVerificationAvailable === true"
          @working="sectionBusy = $event" @bind-phone="openDialog('contact')" @saved="finishInitialPassword" />
        <n-form
          v-else
          ref="passwordForm"
          :model="passwordData"
          :rules="passwordRules"
          :disabled="savingPassword"
          @submit.prevent="savePassword"
        >
          <n-form-item path="old_password" :label="t('setting.password.oldLabel')">
            <n-input
              v-model:value="passwordData.old_password"
              type="password"
              :input-props="{ autocomplete: 'current-password', 'aria-label': t('setting.password.oldLabel') }"
              :placeholder="t('setting.password.oldPlaceholder')"
            />
          </n-form-item>
          <n-form-item path="password" :label="t('setting.password.newLabel')">
            <n-input
              v-model:value="passwordData.password"
              type="password"
              :input-props="{ autocomplete: 'new-password', 'aria-label': t('setting.password.newLabel') }"
              :placeholder="t('setting.password.newPlaceholder')"
            />
          </n-form-item>
          <n-form-item path="repeat" :label="t('setting.password.repeatLabel')">
            <n-input
              v-model:value="passwordData.repeat"
              type="password"
              :input-props="{ autocomplete: 'new-password', 'aria-label': t('setting.password.repeatLabel') }"
              :placeholder="t('setting.password.repeatPlaceholder')"
            />
          </n-form-item>
          <div class="settings-actions">
            <n-button attr-type="submit" type="primary" :loading="savingPassword">
              {{ t('setting.password.update') }}
            </n-button>
          </div>
        </n-form>
      </template>
      <account-security
        v-else-if="active === 'passkeys' || active === 'totp'"
        :key="active"
        :section="active"
        @working="sectionBusy = $event"
      />
      <oauth-account v-else-if="active === 'github'" provider="github"
        v-model:status="githubConnection" @working="sectionBusy = $event" />
      <oauth-account v-else-if="active === 'codeberg'" provider="codeberg"
        v-model:status="codebergConnection" @working="sectionBusy = $event" />
      <irc-account-auth v-else-if="active === 'irc'" mode="link" @working="sectionBusy = $event" />
      <div v-else-if="active === 'language'" class="language-options">
        <n-button
          v-for="option in localeOptions"
          :key="option.value"
          :lang="option.value"
          :aria-pressed="locale === option.value"
          :type="locale === option.value ? 'primary' : 'default'"
          secondary
          @click="selectLanguage(option.value)"
        >
          {{ option.label }}
        </n-button>
      </div>
      <ui-bundle-settings v-else-if="active === 'frontend'" @working="sectionBusy = $event" />
      <custom-ui-settings v-else-if="active === 'appearance'" />
      <template v-else-if="active === 'activation'">
        <p v-if="userInfo.activation" class="activation-note">{{ userInfo.activation }}</p>
        <n-alert v-else :title="t('setting.activation.alertTitle')" type="warning" class="activation-note">
          {{ t('setting.activation.alertContent') }}
        </n-alert>
        <n-form
          ref="activationForm"
          :model="activationData"
          :rules="activationRules"
          :disabled="activating"
          @submit.prevent="saveActivation"
        >
          <n-form-item path="code" :label="t('setting.activation.label')">
            <n-input
              v-model:value="activationData.code"
              :input-props="{ 'aria-label': t('setting.activation.label') }"
              :placeholder="t('setting.activation.placeholder')"
            />
          </n-form-item>
          <n-form-item :label="t('setting.phone.imgCaptchaLabel')">
            <div class="captcha-row">
              <n-input
                v-model:value="activationData.imgCaptcha"
                :input-props="{ 'aria-label': t('setting.phone.imgCaptchaLabel') }"
                :placeholder="t('setting.phone.imgCaptchaPlaceholder')"
              />
              <button type="button" :aria-label="t('settingsPage.refreshCaptcha')" :disabled="activating" @click="loadActivationCaptcha">
                <img v-if="activationData.b64s" :src="activationData.b64s" :alt="t('setting.phone.imgCaptchaLabel')" />
                <span v-else>{{ t('settingsPage.refreshCaptcha') }}</span>
              </button>
            </div>
          </n-form-item>
          <div class="settings-actions">
            <n-button attr-type="submit" type="primary" :loading="activating">
              {{ t(userInfo.activation ? 'setting.activation.reActivate' : 'setting.activation.activate') }}
            </n-button>
          </div>
        </n-form>
      </template>
    </n-modal>
    <avatar-cropper v-model:show="showAvatarCropper" :src="cropSrc" :loading="cropUploading" @confirm="saveAvatar" />
  </n-config-provider>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { ChevronRight } from '@vicons/tabler';
import type { FormInst, FormItemRule, GlobalThemeOverrides, UploadFileInfo, UploadInst } from 'naive-ui';
import { storeToRefs } from 'pinia';
import { userInfo as fetchUserInfo } from '@/api/auth';
import { getCodebergLink } from '@/api/codeberg-oauth';
import IrcAccountAuth from '@/components/irc-account-auth.vue';
import { getGitHubLink, type GitHubLink } from '@/api/github-oauth';
import type { OAuthLink } from '@/api/oauth';
import AccountSecurity from '@/components/account-security.vue';
import AvatarCropper from '@/components/AvatarCropper.vue';
import ContactVerification from '@/components/contact-verification.vue';
import CustomUiSettings from '@/components/custom-ui-settings.vue';
import InitialPassword from '@/components/initial-password.vue';
import OauthAccount from '@/components/oauth-account.vue';
import UiBundleSettings from '@/components/ui-bundle-settings.vue';
import { localeOptions, setLocale, type SupportedLocale } from '@/locales';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { Api, request } from '@/utils/request';
import { nameInputError } from '@/utils/text-input';

type Setting = 'avatar' | 'nickname' | 'username' | 'contact' | 'password' | 'passkeys'
  | 'totp' | 'github' | 'codeberg' | 'irc' | 'language' | 'appearance' | 'frontend' | 'activation';
type SettingsRow = { id: Setting; title: string; detail?: string; expression?: string };
type SettingsGroup = { id: string; title: string; rows: SettingsRow[] };

const settingsTheme = {
  common: { borderRadius: '0px', borderRadiusSmall: '0px' },
} satisfies GlobalThemeOverrides;

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { userInfo } = storeToRefs(storeUser);
const allowActivation = import.meta.env.VITE_ALLOW_ACTIVATION?.toLowerCase() === 'true';
const canEditProfile = computed(() => storeUser.hasPermission('profile.edit'));
const canEditNickname = computed(() => canEditProfile.value && !userInfo.value.oauth_phone_required);
const githubConnection = ref<GitHubLink>();
const codebergConnection = ref<OAuthLink>();
const hasLocalPassword = computed(() => userInfo.value.has_password ?? githubConnection.value?.has_password ?? codebergConnection.value?.has_password);
const githubAvatarSync = computed(() => githubConnection.value?.avatar_sync === true);
const contactMode = computed(() => userInfo.value.oauth_phone_required ? 'phone' : storeProfile.profile.accountVerifyMode);
const contactVerified = computed(() => contactMode.value === 'phone'
  ? userInfo.value.phone_verified ?? userInfo.value.contact_verified
  : !!userInfo.value.email);

const active = ref<Setting>();
const showDialog = ref(false);
const sectionBusy = ref(false);
const avatarRef = ref<UploadInst>();
const showAvatarCropper = ref(false);
const cropSrc = ref('');
const cropUploading = ref(false);
const nicknameDraft = ref('');
const savingNickname = ref(false);
const passwordForm = ref<FormInst>();
const passwordData = reactive({ old_password: '', password: '', repeat: '' });
const savingPassword = ref(false);
const activationForm = ref<FormInst>();
const activationData = reactive({ code: '', id: '', b64s: '', imgCaptcha: '' });
const activating = ref(false);

const dialogBusy = computed(() => sectionBusy.value || showAvatarCropper.value || cropUploading.value
  || savingNickname.value || savingPassword.value || activating.value);
const trapDialogFocus = computed(() => !showAvatarCropper.value && !(storeProfile.profile.writeCaptcha
  && (active.value === 'contact' || (active.value === 'password' && hasLocalPassword.value === false))));
const groups = computed<SettingsGroup[]>(() => {
  const accountRows: SettingsRow[] = [
    { id: 'password', title: t(hasLocalPassword.value === false ? 'setting.password.initialAction' : 'settingsPage.password') },
  ];
  if (!storeUser.needsPhoneVerification && hasLocalPassword.value !== false) {
    accountRows.push(
      { id: 'passkeys', title: t('settingsPage.passkeys') },
      { id: 'totp', title: t('settingsPage.totp') },
    );
  }
  if (!storeUser.needsPhoneVerification) {
    accountRows.push({
      id: 'github',
      title: t('githubOAuth.account'),
      detail: githubConnection.value?.linked
        ? githubConnection.value.login
          ? '@' + githubConnection.value.login
          : t('githubOAuth.connected')
        : githubConnection.value?.available
          ? t('githubOAuth.disconnected')
          : undefined,
    });
  }
  if (!storeUser.needsPhoneVerification && (storeProfile.profile.codebergOAuthAvailable || codebergConnection.value?.linked)) {
    accountRows.push({
      id: 'codeberg',
      title: t('codebergOAuth.account'),
      detail: codebergConnection.value?.linked
        ? codebergConnection.value.login
          ? '@' + codebergConnection.value.login
          : t('codebergOAuth.connected')
        : codebergConnection.value?.available
          ? t('codebergOAuth.disconnected')
          : undefined,
    });
  }
  if (!storeUser.needsPhoneVerification && storeProfile.profile.ircLoginConfigured) {
    accountRows.push({ id: 'irc', title: t('ircLogin.account') });
  }
  const sections: SettingsGroup[] = [
    {
      id: 'profile',
      title: t('setting.base.title'),
      rows: [
        { id: 'avatar', title: t('settingsPage.avatar'), expression: '(・ᴗ・)' },
        { id: 'nickname', title: t('setting.base.nickname'), detail: userInfo.value.nickname },
        { id: 'username', title: t('setting.base.username'), detail: '@' + userInfo.value.username },
        {
          id: 'contact',
          title: t(contactMode.value === 'phone' ? 'setting.contact.phone' : 'setting.contact.email'),
          detail: t(contactVerified.value ? 'setting.contact.verified' : 'setting.contact.unverified'),
        },
      ],
    },
    { id: 'security', title: t('settingsPage.loginSecurity'), rows: accountRows },
    {
      id: 'personalization',
      title: t('settingsPage.personalization'),
      rows: [
        { id: 'language', title: t('sidebar.language'), detail: localeOptions.find(item => item.value === locale.value)?.label },
        ...(!storeUser.needsPhoneVerification ? [
          { id: 'frontend', title: t('uiBundle.settingsTitle'), detail: t('uiBundle.settingsDetail'), expression: '(´▽`)' },
          { id: 'appearance', title: t('settingsPage.nativeAppearance'), detail: t('settingsPage.nativeAppearanceDetail') },
        ] as const : []),
      ],
    },
  ];
  if (allowActivation && !storeUser.needsPhoneVerification) {
    sections.push({
      id: 'activation',
      title: t('settingsPage.accountAccess'),
      rows: [{ id: 'activation', title: t('setting.activation.title') }],
    });
  }
  return sections;
});
const activeRow = computed(() => groups.value.flatMap(group => group.rows).find(row => row.id === active.value));

watch([() => userInfo.value.id, () => storeUser.needsPhoneVerification], ([id, needsPhone], _previous, onCleanup) => {
  githubConnection.value = undefined;
  codebergConnection.value = undefined;
  if (!id) {
    showDialog.value = false;
    return;
  }
  if (needsPhone) return;
  let current = true;
  onCleanup(() => { current = false; });
  void getGitHubLink().then(connection => {
    if (current) githubConnection.value = connection;
  }).catch(() => {});
  void getCodebergLink().then(connection => {
    if (current) codebergConnection.value = connection;
  }).catch(() => {});
}, { immediate: true });

watch(
  () => {
    if (!userInfo.value.id) return;
    if (route.query.onboarding === 'frontend' && !storeUser.needsPhoneVerification) return 'frontend';
    if (route.query.onboarding === 'phone' && storeUser.needsPhoneVerification) return 'contact';
    if (route.query.onboarding === 'contact' && !contactVerified.value) return 'contact';
  },
  (onboarding) => { if (onboarding) openDialog(onboarding); },
  { immediate: true },
);

function updateDialogVisibility(show: boolean) {
  showDialog.value = show;
  if (!show && active.value === 'contact' && route.query.onboarding === 'phone') {
    const query = { ...route.query };
    delete query.onboarding;
    void router.replace({ name: 'setting', query });
  }
}

function openDialog(setting: Setting) {
  if (showDialog.value && dialogBusy.value) return;
  if (setting === 'nickname') nicknameDraft.value = userInfo.value.nickname || '';
  if (setting === 'password') Object.assign(passwordData, { old_password: '', password: '', repeat: '' });
  if (setting === 'activation') {
    Object.assign(activationData, { code: '', id: '', b64s: '', imgCaptcha: '' });
    void loadActivationCaptcha();
  }
  active.value = setting;
  showDialog.value = true;
}

function selectLanguage(value: SupportedLocale) {
  setLocale(value);
  showDialog.value = false;
}

function releaseCropSource() {
  if (cropSrc.value) URL.revokeObjectURL(cropSrc.value);
  cropSrc.value = '';
}
watch(showAvatarCropper, show => { if (!show) releaseCropSource(); });
onBeforeUnmount(releaseCropSource);

function beforeUpload({ file: upload }: { file: UploadFileInfo }) {
  const file = upload.file;
  if (!file) return false;
  if (!['image/png', 'image/jpg', 'image/jpeg'].includes(file.type)) {
    window.$message.warning(t('setting.avatar.formatError'));
    return false;
  }
  if (file.size > 10 * 1024 * 1024) {
    window.$message.warning(t('setting.avatar.sizeError'));
    return false;
  }
  cropSrc.value = URL.createObjectURL(file);
  showAvatarCropper.value = true;
  avatarRef.value?.clear();
  return false;
}

async function saveAvatar(blob: Blob) {
  if (cropUploading.value) return;
  const limit = storeProfile.profile.uploadLimits.attachment_max_bytes;
  if (blob.size > limit) {
    window.$message.warning(t('compose.attachmentSizeError', { limit: limit / 1024 ** 2 }));
    return;
  }
  cropUploading.value = true;
  try {
    const data = new FormData();
    data.append('type', 'public/avatar');
    data.append('file', blob, 'avatar.png');
    const { content } = await request<FormData, { content: string }>({ method: 'post', url: '/v1/attachment', data });
    const result = await Api.v1.user.post.avatar({ avatar: content });
    if (result?.pending) {
      window.$message.success(t('setting.avatar.auditPending'));
    } else {
      storeUser.updateUserinfo({ ...userInfo.value, avatar: content });
      window.$message.success(t('setting.avatar.updateSuccess'));
    }
    showAvatarCropper.value = false;
  } catch {
    window.$message.error(t('setting.avatar.uploadFailed'));
  } finally {
    cropUploading.value = false;
  }
}

async function saveNickname() {
  if (savingNickname.value || !canEditNickname.value) return;
  const error = nameInputError(nicknameDraft.value);
  if (error) return window.$message.warning(t(error));
  const nickname = nicknameDraft.value.trim();
  if (nickname === userInfo.value.nickname) {
    showDialog.value = false;
    return;
  }
  savingNickname.value = true;
  try {
    await Api.v1.user.post.nickname({ nickname });
    showDialog.value = false;
    try {
      const fresh = await fetchUserInfo();
      storeUser.updateUserinfo(fresh);
      if (fresh.nickname === nickname) window.$message.success(t('setting.nickname.changeSuccess'));
      else window.$message.info(t('setting.nickname.auditPending'));
    } catch {
      window.$message.success(t('setting.nickname.submitted'));
    }
  } catch { /* The request layer reports errors. */ }
  finally { savingNickname.value = false; }
}

const passwordRules = computed(() => ({
  password: { required: true, message: t('setting.rule.newPasswordRequired') },
  old_password: { required: true, message: t('setting.rule.oldPasswordRequired') },
  repeat: [
    { required: true, message: t('setting.rule.repeatRequired') },
    {
      validator: (_rule: FormItemRule, value: string) => value === passwordData.password,
      trigger: ['blur', 'change'],
      message: t('setting.rule.passwordMismatch'),
    },
  ],
}));

async function savePassword() {
  if (!passwordForm.value || savingPassword.value) return;
  savingPassword.value = true;
  try {
    await passwordForm.value.validate();
    await Api.v1.user.post.password({
      password: passwordData.password,
      old_password: passwordData.old_password,
    });
    showDialog.value = false;
    window.$message.success(t('setting.password.resetSuccess'));
    storeUser.userLogout();
    storeMain.triggerAuthKey('signin');
    storeMain.triggerAuth(true);
  } catch { /* Form validation and the request layer provide feedback. */ }
  finally { savingPassword.value = false; }
}

async function finishInitialPassword(token: string) {
  showDialog.value = false;
  window.$message.success(t('setting.password.initialSuccess'));
  try {
    await storeUser.establishSession(token);
    storeMain.doRefresh();
  } catch {
    storeMain.triggerAuthKey('signin');
    storeMain.triggerAuth(true);
  }
}

const activationRules = computed(() => ({
  code: {
    required: true,
    message: t('setting.rule.activationRequired'),
    validator: (_rule: FormItemRule, value: string) => /\d{6}$/.test(value?.trim() ?? ''),
  },
}));

async function loadActivationCaptcha() {
  try {
    const { id, b64s } = await Api.v1.captcha.get._self({});
    Object.assign(activationData, { id, b64s, imgCaptcha: '' });
  } catch { /* The request layer reports errors. */ }
}

async function saveActivation() {
  if (!activationForm.value || activating.value) return;
  if (!activationData.imgCaptcha.trim()) {
    window.$message.warning(t('setting.imgCaptchaRequired'));
    return;
  }
  activating.value = true;
  try {
    await activationForm.value.validate();
    const code = activationData.code.trim();
    await Api.v1.user.post.activate({
      activate_code: code,
      captcha_id: activationData.id,
      imgCaptcha: activationData.imgCaptcha,
    });
    storeUser.updateUserinfo({ ...userInfo.value, activation: code });
    showDialog.value = false;
    window.$message.success(t('setting.activation.activateSuccess'));
  } catch (error) {
    if ((error as { code?: number })?.code === 20012) await loadActivationCaptcha();
  } finally { activating.value = false; }
}

onMounted(() => {
  if (userInfo.value.id) return;
  storeMain.triggerAuthKey('signin');
  storeMain.triggerAuth(true);
});
</script>

<style scoped>
.settings-index {
  display: grid;
  gap: 24px;
  padding: 20px clamp(12px, 4%, 28px) 32px;
}
.settings-group h2 {
  font-size: 0.9rem;
  font-weight: 600;
  margin: 0 0 8px;
}
:global(.dark) .settings-card { background-color: var(--dark-surface); }
:global(.settings-ui.n-modal-container > .n-modal-mask) { background-color: transparent; }
.settings-row {
  align-items: center;
  background: transparent;
  border: 0;
  border-radius: 0;
  color: inherit;
  cursor: pointer;
  display: grid;
  font: inherit;
  gap: 12px;
  grid-template-columns: minmax(0, 1fr) minmax(0, auto) auto;
  min-height: 53px;
  padding: 8px 14px;
  text-align: start;
  width: 100%;
}
.settings-row + .settings-row { border-top: 1px solid color-mix(in srgb, currentColor 12%, transparent); }
.settings-row:hover { background-color: color-mix(in srgb, currentColor 6%, transparent); }
.settings-row:focus-visible { outline: 2px solid currentColor; outline-offset: -3px; }
.row-expression { font-size: 0.82em; margin-inline-start: 6px; opacity: 0.65; white-space: nowrap; }
.row-detail { font-size: 0.85rem; max-width: min(42vw, 200px); overflow-wrap: anywhere; text-align: end; }
.row-chevron { grid-column: 3; opacity: 0.65; }
.avatar-setting, .language-options { align-items: start; display: grid; gap: 12px; }
.settings-actions { display: flex; justify-content: flex-end; margin-top: 12px; }
.activation-note { margin: 0 0 16px; overflow-wrap: anywhere; }
.captcha-row { align-items: center; display: flex; gap: 8px; width: 100%; }
.captcha-row button { color: inherit; background: none; border: 0; cursor: pointer; padding: 0; flex-shrink: 0; }
.captcha-row img { display: block; max-width: 100px; }
</style>
