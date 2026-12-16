<template>
  <SPage class="set" :class="shown ? 'is-open' : 'is-index'" :title="phone && activeRow ? activeRow.title : ''" :large="shown !== 'profile'" :back="phone && !!activeRow" :back-to="fromList ? undefined : { name: 'setting' }">
    <div v-if="userInfo.id || secretShown" class="set-split">
      <settings-index
        v-if="userInfo.id && (!phone || !shown)" :groups="groups" :avatar="userInfo.avatar" :name="userInfo.nickname" :username="userInfo.username"
        profile-id="profile" :active="shown" :replace="!phone" :to="rowLink"
      >
        <button type="button" class="set-item" :disabled="dialogBusy" @click="confirmLogout"><i-ph-sign-out class="set-icon" aria-hidden="true" />{{ t('sidebar.logout') }}</button>
      </settings-index>

      <Transition :name="phone ? 'pane-none' : direction" mode="out-in">
        <section v-if="shown" :key="shown" ref="paneEl" class="set-pane" :class="`is-${shown}`" tabindex="-1" :aria-labelledby="phone ? undefined : 'set-pane-title'" :aria-label="phone ? activeRow?.title : undefined">
          <h2 v-if="!phone" id="set-pane-title" class="set-pane-title lift"><span>{{ activeRow?.title }}</span></h2>

          <div v-if="shown === 'profile'" class="set-profile">
            <SUpload v-if="canEditProfile && !githubAvatarSync" ref="avatarRef" accept="image/png,image/jpeg" :on-before-upload="beforeUpload">
              <template #default="{ open }">
                <button type="button" class="set-face" @click="open">
                  <span class="set-face-pic"><SAvatar :src="userInfo.avatar" :name="userInfo.nickname" :size="280" /><i-ph-camera-bold /></span>
                  <span class="set-face-text"><b class="tide-link">{{ t('setting.base.changeAvatar') }}</b><small>{{ t('settingsPage.avatarHint') }}</small></span>
                </button>
              </template>
            </SUpload>
            <div v-else class="set-face">
              <span class="set-face-pic"><SAvatar :src="userInfo.avatar" :name="userInfo.nickname" :alt="t('settingsPage.avatar')" :size="280" /></span>
              <router-link v-if="githubAvatarSync" class="set-face-text" :to="rowLink('github')" :replace="!phone"><i-ph-github-logo-fill /><b class="tide-link">{{ t('githubOAuth.avatarSync') }}</b></router-link>
            </div>

            <form v-if="canEditNickname" class="set-nick" :style="{ '--u': nameUnits }" @submit.prevent="saveNickname">
              <SField :label="t('setting.base.nickname')">
                <SInput
                  v-model:value="nicknameDraft" :input-props="{ 'aria-label': t('setting.base.nickname'), autocomplete: 'nickname', spellcheck: false }"
                  :placeholder="t('setting.base.nicknamePlaceholder')" :disabled="savingNickname" :maxlength="16" show-count
                />
              </SField>
              <Transition name="expand">
                <div v-if="nicknameChanged || savingNickname">
                  <div class="settings-actions">
                    <SButton variant="plain" tone="neutral" :disabled="savingNickname" @click="nicknameDraft = userInfo.nickname || ''">{{ t('common.cancel') }}</SButton>
                    <SButton type="submit" variant="prominent" :loading="savingNickname" :disabled="!nicknameDraft">{{ t('common.save') }}</SButton>
                  </div>
                </div>
              </Transition>
            </form>
            <p v-else class="set-nick is-fixed" :style="{ '--u': nameUnits }">{{ userInfo.nickname }}</p>
            <SList>
              <SListRow :title="t('setting.base.username')">
                <template #value><span class="set-copy"><span>@{{ userInfo.username }}</span><SButton icon variant="plain" :aria-label="t('settingsPage.copyUsername')" @click="copyUsername"><i-ph-check-bold v-if="usernameCopied" /><i-ph-copy v-else /></SButton></span></template>
              </SListRow>
              <SListRow :to="{ name: 'profile' }" :title="t('settingsPage.viewProfile')" />
            </SList>
          </div>

          <contact-verification v-else-if="shown === 'contact'" :mode="contactMode" @working="sectionBusy = $event" />

          <template v-else-if="shown === 'password'">
            <initial-password
              v-if="hasLocalPassword === false"
              :phone-verified="userInfo.phone_verified === true"
              :sms-available="storeProfile.profile.phoneVerificationAvailable === true"
              @working="sectionBusy = $event" @bind-phone="openSection('contact')" @saved="finishInitialPassword"
            />
            <SForm v-else ref="passwordForm" class="set-lines" :model="passwordData" :rules="passwordRules" @submit.prevent="savePassword">
              <SField path="old_password" :label="t('setting.password.oldLabel')">
                <SInput
                  v-model:value="passwordData.old_password" type="password" size="lg" :disabled="savingPassword"
                  :input-props="{ autocomplete: 'current-password', 'aria-label': t('setting.password.oldLabel') }" :placeholder="t('setting.password.oldPlaceholder')"
                />
              </SField>
              <SField path="password" :label="t('setting.password.newLabel')">
                <SInput
                  v-model:value="passwordData.password" type="password" size="lg" :disabled="savingPassword"
                  :input-props="{ autocomplete: 'new-password', 'aria-label': t('setting.password.newLabel') }" :placeholder="t('setting.password.newPlaceholder')"
                />
              </SField>
              <SField path="repeat" :label="t('setting.password.repeatLabel')">
                <SInput
                  v-model:value="passwordData.repeat" type="password" size="lg" :disabled="savingPassword"
                  :input-props="{ autocomplete: 'new-password', 'aria-label': t('setting.password.repeatLabel') }" :placeholder="t('setting.password.repeatPlaceholder')"
                />
              </SField>
              <div class="settings-actions">
                <span class="set-hint">{{ t('security.signOutNote') }}</span>
                <SButton type="submit" variant="prominent" size="lg" :loading="savingPassword">{{ t('setting.password.update') }}</SButton>
              </div>
            </SForm>
          </template>

          <account-security
            v-else-if="shown === 'passkeys' || shown === 'totp'" v-model:status="security" :section="shown"
            @working="sectionBusy = $event" @secret="secretShown = $event"
          />
          <oauth-account
            v-else-if="shown === 'github'" v-model:status="githubConnection" provider="github" :loading="linksLoading"
            @working="sectionBusy = $event" @reload="reloadLinks"
          />
          <oauth-account
            v-else-if="shown === 'codeberg'" v-model:status="codebergConnection" provider="codeberg" :loading="linksLoading"
            @working="sectionBusy = $event" @reload="reloadLinks"
          />

          <div v-else-if="shown === 'language'" class="s-list language-options" role="radiogroup" :aria-label="t('sidebar.language')">
            <button v-for="option in localeOptions" :key="option.value" type="button" role="radio" class="s-row is-tappable" :lang="option.value" :aria-checked="locale === option.value" @click="selectLanguage(option.value)">
              <span class="s-row-main">{{ option.label }}</span><Transition name="pop"><i-ph-check-bold v-if="locale === option.value" class="set-tick" /></Transition>
            </button>
          </div>
          <custom-ui-settings v-else-if="shown === 'appearance'" @working="sectionBusy = $event" />

          <div v-else-if="shown === 'activation'" class="set-stack">
            <SList v-if="userInfo.activation"><SListRow :title="t('setting.activation.label')"><template #value><span class="activation-note num">{{ userInfo.activation }}</span></template></SListRow></SList>
            <SNotice v-else :title="t('setting.activation.alertTitle')" tone="orange">{{ t('setting.activation.alertContent') }}</SNotice>
            <SForm ref="activationForm" class="set-lines" :model="activationData" :rules="activationRules" @submit.prevent="saveActivation">
              <SField path="code" :label="t('setting.activation.label')">
                <SInput v-model:value="activationData.code" size="lg" :disabled="activating" :input-props="{ 'aria-label': t('setting.activation.label'), inputmode: 'numeric' }" :placeholder="t('setting.activation.placeholder')" />
              </SField>
              <SField :label="t('setting.phone.imgCaptchaLabel')">
                <div class="captcha-row">
                  <SInput v-model:value="activationData.imgCaptcha" size="lg" :disabled="activating" :input-props="{ 'aria-label': t('setting.phone.imgCaptchaLabel'), autocomplete: 'off' }" :placeholder="t('setting.phone.imgCaptchaPlaceholder')" />
                  <button type="button" :aria-label="t('settingsPage.refreshCaptcha')" :disabled="activating" @click="loadActivationCaptcha">
                    <img v-if="activationData.b64s" :src="activationData.b64s" :alt="t('setting.phone.imgCaptchaLabel')">
                    <span v-else>{{ t('settingsPage.refreshCaptcha') }}</span>
                  </button>
                </div>
              </SField>
              <div class="settings-actions">
                <SButton type="submit" variant="prominent" size="lg" :loading="activating">{{ t(userInfo.activation ? 'setting.activation.reActivate' : 'setting.activation.activate') }}</SButton>
              </div>
            </SForm>
          </div>
        </section>
      </Transition>
    </div>
    <avatar-cropper v-model:show="showAvatarCropper" :src="cropSrc" :loading="cropUploading" @confirm="saveAvatar" />
  </SPage>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch, type Component } from 'vue';
import { useI18n } from 'vue-i18n';
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter, type RouteLocationNormalized } from 'vue-router';
import copy from 'copy-to-clipboard';
import { storeToRefs } from 'pinia';
import At from '~icons/ph/envelope-simple';
import Phone from '~icons/ph/device-mobile';
import Lock from '~icons/ph/password';
import Fingerprint from '~icons/ph/fingerprint-simple';
import Shield from '~icons/ph/shield-check';
import Person from '~icons/ph/user-circle';
import GitHubMark from '~icons/ph/github-logo';
import CodebergMark from '~icons/simple-icons/codeberg';
import Translate from '~icons/ph/translate';
import Palette from '~icons/ph/palette';
import Ticket from '~icons/ph/ticket';
import { userInfo as fetchUserInfo } from '@/api/auth';
import { getCodebergLink } from '@/api/codeberg-oauth';
import { getGitHubLink, type GitHubLink } from '@/api/github-oauth';
import type { OAuthLink } from '@/api/oauth';
import AccountSecurity from '@/components/account-security.vue';
import AvatarCropper from '@/components/AvatarCropper.vue';
import ContactVerification from '@/components/contact-verification.vue';
import CustomUiSettings from '@/components/custom-ui-settings.vue';
import InitialPassword from '@/components/initial-password.vue';
import OauthAccount from '@/components/oauth-account.vue';
import SettingsIndex from '@/components/settings-index.vue';
import { useNavigation } from '@/composables/useNavigation';
import { localeOptions, setLocale, type SupportedLocale } from '@/locales';
import { useStoreCustomUI } from '@/store/customUI';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { mediaQuery, prefersReducedMotion, useDialog, type FormInst, type FormItemRule, type UploadFileInfo, type UploadInst } from '@/ui';
import { securityStatus, type SecurityStatus } from '@/utils/account-security';
import { Api, request } from '@/utils/request';
import { nameInputError } from '@/utils/text-input';

type Setting = 'profile' | 'contact' | 'password' | 'passkeys'
  | 'totp' | 'github' | 'codeberg' | 'language' | 'appearance' | 'activation';
type SettingsRow = { id: Setting; title: string; icon: Component; detail?: string; warn?: boolean };
type SettingsGroup = { id: string; title: string; rows: SettingsRow[] };

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const storeCustomUI = useStoreCustomUI();
const dialog = useDialog();
const { onAccount } = useNavigation();
const phone = mediaQuery('(max-width: 821px)');
const { userInfo } = storeToRefs(storeUser);
const allowActivation = import.meta.env.VITE_ALLOW_ACTIVATION?.toLowerCase() === 'true';
const canEditProfile = computed(() => storeUser.hasPermission('profile.edit'));
const canEditNickname = computed(() => canEditProfile.value && !userInfo.value.oauth_phone_required);
const githubConnection = ref<GitHubLink>();
const codebergConnection = ref<OAuthLink>();
const linksLoading = ref(false);
const security = ref<SecurityStatus>();
const hasLocalPassword = computed(() => userInfo.value.has_password ?? githubConnection.value?.has_password ?? codebergConnection.value?.has_password);
const githubAvatarSync = computed(() => githubConnection.value?.avatar_sync === true);
const contactMode = computed(() => userInfo.value.oauth_phone_required ? 'phone' : storeProfile.profile.accountVerifyMode);
const contactVerified = computed(() => contactMode.value === 'phone'
  ? userInfo.value.phone_verified ?? userInfo.value.contact_verified
  : !!userInfo.value.email);

const active = ref<Setting>();
const fromList = ref(false);
const direction = ref('pane-down');
const paneEl = ref<HTMLElement>();
const sectionBusy = ref(false);
const secretShown = ref(false);
const usernameCopied = ref(false);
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
const groups = computed<SettingsGroup[]>(() => {
  const accountRows: SettingsRow[] = [
    {
      id: 'contact',
      title: t(contactMode.value === 'phone' ? 'setting.contact.phone' : 'setting.contact.email'),
      icon: contactMode.value === 'phone' ? Phone : At,
      detail: t(contactVerified.value ? 'setting.contact.verified' : 'setting.contact.unverified'),
      warn: !contactVerified.value,
    },
    {
      id: 'password', icon: Lock,
      title: t(hasLocalPassword.value === false ? 'setting.password.initialAction' : 'settingsPage.password'),
      detail: hasLocalPassword.value === undefined ? undefined : t(hasLocalPassword.value ? 'settingsPage.isSet' : 'settingsPage.notSet'),
    },
  ];
  if (!storeUser.needsPhoneVerification && hasLocalPassword.value !== false) {
    accountRows.push(
      {
        id: 'passkeys', title: t('settingsPage.passkeys'), icon: Fingerprint,
        detail: security.value?.passkeys && (security.value.passkeys.length ? t('settingsPage.passkeyCount', { n: security.value.passkeys.length }) : t('settingsPage.none')),
      },
      { id: 'totp', title: t('settingsPage.totp'), icon: Shield, detail: security.value && t(security.value.totp_enabled ? 'settingsPage.on' : 'settingsPage.off') },
    );
  }
  const linkRows: SettingsRow[] = [];
  const linkDetail = (link?: OAuthLink) => link?.linked
    ? link.login ? '@' + link.login : t('settingsPage.linked')
    : link ? t(link.available ? 'settingsPage.notLinked' : 'settingsPage.unavailable') : undefined;
  if (!storeUser.needsPhoneVerification) {
    linkRows.push({ id: 'github', title: t('githubOAuth.account'), icon: GitHubMark, detail: linkDetail(githubConnection.value) });
  }
  if (!storeUser.needsPhoneVerification && (storeProfile.profile.codebergOAuthAvailable || codebergConnection.value?.linked)) {
    linkRows.push({ id: 'codeberg', title: t('codebergOAuth.account'), icon: CodebergMark, detail: linkDetail(codebergConnection.value) });
  }
  const look = storeCustomUI.preview === undefined ? storeCustomUI.preference.config : storeCustomUI.preview;
  const sections: SettingsGroup[] = [
    { id: 'security', title: t('settingsPage.loginSecurity'), rows: accountRows },
    ...(linkRows.length ? [{ id: 'links', title: t('settingsPage.linkedAccounts'), rows: linkRows }] : []),
    {
      id: 'personalization',
      title: t('settingsPage.personalization'),
      rows: [
        { id: 'language', title: t('sidebar.language'), icon: Translate, detail: localeOptions.find(item => item.value === locale.value)?.label },
        ...(!storeUser.needsPhoneVerification ? [
          {
            id: 'appearance', title: t('settingsPage.appearance'), icon: Palette,
            detail: look?.surfaceStyle === 'paper' ? t('settingsPage.appearancePaper') : t(look ? 'settingsPage.appearanceCustom' : 'settingsPage.appearanceDefault'),
          },
        ] satisfies SettingsRow[] : []),
      ],
    },
  ];
  if (allowActivation && !storeUser.needsPhoneVerification) {
    sections.push({
      id: 'activation',
      title: t('settingsPage.accountAccess'),
      rows: [{
        id: 'activation', title: t('setting.activation.title'), icon: Ticket,
        detail: t(userInfo.value.activation ? 'settingsPage.activated' : 'settingsPage.notActivated'), warn: !userInfo.value.activation,
      }],
    });
  }
  return sections;
});
const order = computed<SettingsRow[]>(() => [{ id: 'profile', title: t('settingsPage.profile'), icon: Person }, ...groups.value.flatMap(group => group.rows)]);
/** On wide screens something is always open beside the list. */
const shown = computed<Setting | undefined>(() => {
  if (active.value && order.value.some(row => row.id === active.value)) return active.value;
  return phone.value ? undefined : 'profile';
});
const activeRow = computed(() => order.value.find(row => row.id === shown.value));
/** Width of the name in ems, so it can be set as large as its line allows. */
const nameUnits = computed(() => {
  const text = canEditNickname.value ? nicknameDraft.value || t('setting.base.nicknamePlaceholder') : userInfo.value.nickname || '';
  return Math.max(2, [...text].reduce((sum, char) => sum + (char.charCodeAt(0) > 0x2e7f ? 1 : /[A-Zmw@]/.test(char) ? 0.8 : 0.6), 0)).toFixed(2);
});
const nicknameChanged = computed(() => nicknameDraft.value.trim() !== (userInfo.value.nickname || ''));

let linksRevision = 0;
function loadLinks() {
  const revision = ++linksRevision;
  linksLoading.value = true;
  void Promise.allSettled([
    getGitHubLink().then(connection => { if (revision === linksRevision) githubConnection.value = connection; }),
    getCodebergLink().then(connection => { if (revision === linksRevision) codebergConnection.value = connection; }),
  ]).then(() => { if (revision === linksRevision) linksLoading.value = false; });
}
function reloadLinks() { if (!linksLoading.value) loadLinks(); }

watch([() => userInfo.value.id, () => storeUser.needsPhoneVerification], ([id, needsPhone], _previous, onCleanup) => {
  githubConnection.value = undefined;
  codebergConnection.value = undefined;
  linksRevision++;
  linksLoading.value = false;
  // One-time recovery codes must survive the session ending underneath them.
  if (!secretShown.value) security.value = undefined;
  if (!id || needsPhone) return;
  let current = true;
  onCleanup(() => { current = false; });
  loadLinks();
  void securityStatus().then(status => { if (current) security.value = status; }).catch(() => {});
}, { immediate: true });

const onboardingSection = computed<Setting | undefined>(() => {
  if (route.query.onboarding === 'phone' && storeUser.needsPhoneVerification) return 'contact';
  if (route.query.onboarding === 'contact' && !contactVerified.value) return 'contact';
  return undefined;
});
watch(
  [() => userInfo.value.id, () => route.query.section, onboardingSection],
  ([id, section, onboarding]) => {
    if (!id || route.name !== 'setting') return;
    if (typeof section === 'string') openSetting(section as Setting);
    else if (onboarding) openSetting(onboarding);
    // Finishing an onboarding step clears its condition; stay on the result.
    else if (!route.query.onboarding) openSetting(undefined);
  },
  { immediate: true },
);

/** Resets the drafts a pane edits and shows it. Navigation itself goes through the URL. */
function openSetting(setting: Setting | undefined) {
  const changed = setting !== active.value;
  const place = (id?: Setting) => order.value.findIndex(row => row.id === (id ?? 'profile'));
  direction.value = place(setting) < place(active.value) ? 'pane-up' : 'pane-down';
  if (!changed && setting) return;
  if (!setting || setting === 'profile') nicknameDraft.value = userInfo.value.nickname || '';
  if (setting === 'password') Object.assign(passwordData, { old_password: '', password: '', repeat: '' });
  if (setting === 'activation') {
    Object.assign(activationData, { code: '', id: '', b64s: '', imgCaptcha: '' });
    void loadActivationCaptcha();
  }
  active.value = setting;
}

const rowLink = (id: Setting) => ({ name: 'setting', query: { section: id } });
function openSection(id: Setting) { void router[phone.value ? 'push' : 'replace'](rowLink(id)); }

// ---- Moving between the list and a pane -------------------------------------------
// Saving blocks the move; recovery codes ask first, because they are shown only once.
function mayLeave() {
  if (secretShown.value) {
    return new Promise<boolean>((resolve) => {
      dialog.warning({
        title: t('security.leaveTitle'), content: t('security.leaveContent'),
        positiveText: t('security.leaveConfirm'), negativeText: t('security.leaveStay'), danger: true,
        onPositiveClick: () => resolve(true), onNegativeClick: () => resolve(false), onClose: () => resolve(false),
      });
    });
  }
  return true;
}
let nativeGesture = false;
let settle: (() => void) | undefined;
const onPop = (event: PopStateEvent) => { nativeGesture = !!(event as PopStateEvent & { hasUAVisualTransition?: boolean }).hasUAVisualTransition; };
const paneOf = (to: RouteLocationNormalized) => String(to.query.section ?? to.query.onboarding ?? '');
onBeforeRouteUpdate(async (to, from) => {
  if (paneOf(to) === paneOf(from)) return true;
  if (dialogBusy.value) return false;
  if (!await mayLeave()) return false;
  const swiped = nativeGesture;
  nativeGesture = false;
  if (!phone.value || swiped || !document.startViewTransition || prefersReducedMotion()) return true;
  // Phones: the section rises with the water, and sinks back with it.
  const root = document.documentElement.dataset;
  return new Promise<boolean>((proceed) => {
    root.setPush = paneOf(to) ? 'in' : 'out';
    const transition = document.startViewTransition(() => new Promise<void>((done) => {
      settle = done;
      proceed(true);
      window.setTimeout(done, 600);
    }));
    for (const step of [transition.ready, transition.updateCallbackDone]) step.catch(() => {});
    transition.finished.catch(() => {}).finally(() => { delete root.setPush; });
  });
});
onBeforeRouteLeave(mayLeave);
watch(() => route.fullPath, async () => {
  if (route.name !== 'setting') return;
  fromList.value = window.history.state?.back === '/setting';
  await nextTick();
  if (shown.value && active.value) {
    window.scrollTo(0, 0);
    if (phone.value) paneEl.value?.focus({ preventScroll: true });
  }
  settle?.();
  settle = undefined;
}, { immediate: true });
const guardUnload = (event: BeforeUnloadEvent) => { if (secretShown.value) event.preventDefault(); };
onMounted(() => { window.addEventListener('popstate', onPop, true); window.addEventListener('beforeunload', guardUnload); });
onBeforeUnmount(() => { window.removeEventListener('popstate', onPop, true); window.removeEventListener('beforeunload', guardUnload); });

function selectLanguage(value: SupportedLocale) { setLocale(value); }

function copyUsername() {
  if (!copy(userInfo.value.username)) return;
  usernameCopied.value = true;
  window.setTimeout(() => { usernameCopied.value = false; }, 2000);
}

function confirmLogout() {
  dialog.warning({
    title: t('settingsPage.logoutTitle'), content: t('settingsPage.logoutContent'),
    positiveText: t('sidebar.logout'), negativeText: t('common.cancel'), danger: true,
    onPositiveClick: () => onAccount('logout'),
  });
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
    nicknameDraft.value = nickname;
    return;
  }
  savingNickname.value = true;
  try {
    await Api.v1.user.post.nickname({ nickname });
    try {
      const fresh = await fetchUserInfo();
      storeUser.updateUserinfo(fresh);
      nicknameDraft.value = fresh.nickname || '';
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
    window.$message.success(t('setting.password.resetSuccess'));
    storeUser.userLogout();
    await router.push({ name: 'home' });
    storeMain.triggerAuthKey('signin');
    storeMain.triggerAuth(true);
  } catch { /* Form validation and the request layer provide feedback. */ }
  finally { savingPassword.value = false; }
}

async function finishInitialPassword(token: string) {
  window.$message.success(t('setting.password.initialSuccess'));
  try {
    await storeUser.establishSession(token);
    storeMain.doRefresh();
    // The pane would otherwise turn into the change-password form.
    await router.replace({ name: 'setting' });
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

<style>
.set-split { display: grid; align-items: start; grid-template-columns: minmax(0, 1fr); }
.set-pane { min-width: 0; outline: 0; container: pane / inline-size; }
.set-pane-title { margin-bottom: clamp(26px, 3vw, 44px); font: 800 clamp(2.5rem, 4.8vw, 4.75rem) / 1.08 var(--font-display); letter-spacing: -0.04em; }
.set-stack { display: grid; gap: 40px; grid-template-columns: minmax(0, 1fr); }
.set-lines { gap: 34px; padding-top: 24px; border-top: 1px solid var(--label); }
.set-main { justify-self: start; min-width: 200px; }
.set-form { display: grid; gap: 26px; grid-template-columns: minmax(0, 1fr); }
.set-note { max-width: 36em; color: var(--label-2); font: var(--text-body); }
.set-hint { color: var(--label-3); font: var(--text-subhead); }
.set-pane .s-input input, .set-form .s-input input { height: auto; }
.settings-actions { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 10px; }
.settings-actions .set-hint { flex: 1 1 180px; }

/* Rows carry their value in full ink: it is what people came to check. */
.set-pane .s-row { min-height: var(--row-h, 68px); font-size: 1.0625rem; }
.set-pane .s-row-value { color: var(--label); font: 500 1rem / 1.5 var(--font); }
.set-copy { display: inline-flex; align-items: center; gap: 4px; margin-right: -10px; overflow-wrap: anywhere; }

/* Profile: the face, then the name as large as its line allows. Writing on that line changes it. */
.set-pane.is-profile .set-pane-title { margin-bottom: clamp(20px, 2.4vw, 32px); font: var(--text-title-2); letter-spacing: -0.02em; } .set-tick { flex: none; font-size: 20px; }
.set-profile { display: grid; gap: clamp(22px, 2.6vw, 36px); grid-template-columns: minmax(0, 1fr); }
.set-face { display: flex; align-items: flex-end; gap: clamp(16px, 2.4vw, 32px); width: 100%; text-align: start; }
.set-face-pic { position: relative; display: block; flex: none; overflow: hidden; border-radius: 50%; animation: set-face 1100ms var(--ease-out) both; } .set-face .s-avatar { --size: clamp(136px, 16vw, 232px) !important; display: grid; }
@keyframes set-face { from { clip-path: circle(0% at 50% 100%); } to { clip-path: circle(142% at 50% 100%); } }
button.set-face .set-face-pic::after { content: ''; position: absolute; inset: 0; background: var(--accent); transform: translateY(101%); transition: transform 620ms var(--ease-out); } button.set-face svg { position: absolute; z-index: 1; bottom: 17%; left: 50%; font-size: 34px; translate: -50% 110px; transition: translate 620ms var(--ease-out); }
button.set-face:active .set-face-pic::after, button.set-face:focus-visible .set-face-pic::after { transform: translateY(58%); } button.set-face:focus-visible { outline-offset: 8px; } button.set-face:is(:active, :focus-visible) svg { translate: -50% 12px; }
@media (hover: hover) { button.set-face:hover .set-face-pic::after { transform: translateY(58%); } button.set-face:hover svg { translate: -50% 12px; } button.set-face:hover .tide-link { background-size: 100% 100%; } }
.set-face-text { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 10px; padding-bottom: 10px; color: var(--label); font: 600 1.125rem / 1.4 var(--font); } .set-face-text b { font-weight: inherit; } .set-face-text small { flex: 1 0 100%; color: var(--label-3); font: var(--text-subhead); }
.set-profile .s-list { border-top: 0; }
.set-nick { --name: clamp(1.125rem, calc(82cqi / var(--u)), 5.5rem); min-width: 0; } .set-nick .s-input input, .set-nick.is-fixed { font: 800 var(--name) / 1.25 var(--font-display); letter-spacing: -0.045em; } .set-nick .s-input input { height: auto; } .set-nick .s-input-count { align-self: flex-end !important; padding-bottom: 12px !important; } .set-nick .s-field-label { margin-bottom: 0; color: var(--label-2); font-weight: 500; }
.set-nick .settings-actions { padding-top: 16px; }

.activation-note { overflow-wrap: anywhere; }
.captcha-row { display: flex; align-items: flex-end; gap: 14px; }
.captcha-row > button { flex: none; min-height: 44px; font: 600 0.9375rem / 1.3 var(--font); }
.captcha-row img { max-width: 120px; }
@media (min-width: 822px) {
  .set.is-open { padding-bottom: 0; }
  .set-split { grid-template-columns: minmax(264px, 350px) minmax(0, 720px); gap: clamp(36px, 8vw, 128px); min-height: var(--view-h-full); }
  .set-pane { grid-column: 2; padding: clamp(28px, 5vh, 52px) 0 120px; }
}
@media (max-width: 821px) {
  .set-main { width: 100%; } .set-pane { padding-top: 8px; } .set-stack { gap: 32px; }
  .set.is-open .s-page-head .lift > span { animation: none; } .set-pane.is-profile { padding-top: 24px; }
  .set-nick .s-input { flex-wrap: nowrap; }
}

/* A section surfaces from below; the one it replaces is gone before the water arrives. */
.pane-down-enter-active, .pane-up-enter-active { transition: clip-path 760ms var(--tide), transform 760ms var(--ease-out); }
.pane-down-leave-active, .pane-up-leave-active { transition: opacity 110ms ease; }
.pane-down-enter-from { clip-path: inset(70vh 0 0 0); transform: translateY(56px); } .pane-up-enter-from { clip-path: inset(70vh 0 0 0); transform: translateY(-40px); }
.pane-down-enter-to, .pane-up-enter-to { clip-path: inset(0); } .pane-down-leave-to, .pane-up-leave-to { opacity: 0; }

/* Phones: the page change of the rest of the site, and the same one run backwards on the way out. */
:root[data-set-push]::view-transition-old(main), :root[data-set-push]::view-transition-new(main) { background: var(--surface); }
:root[data-set-push]::view-transition-new(root) { display: none; } /* the band between the two pages is the light green behind them */
:root[data-set-push='in']::view-transition-old(main) { animation: set-drain 520ms var(--tide) both; } :root[data-set-push='in']::view-transition-new(main) { animation: set-rise 560ms var(--tide) 90ms both; }
:root[data-set-push='out']::view-transition-old(main) { animation: set-sink 520ms var(--tide) both; } :root[data-set-push='out']::view-transition-new(main) { animation: set-return 560ms var(--tide) 90ms both; }
@keyframes set-drain { from { clip-path: inset(0 0 calc(100% - 100vh) 0); } to { clip-path: inset(0 0 100% 0); } }
@keyframes set-rise { from { clip-path: inset(100vh 0 0 0); } to { clip-path: inset(0); } }
@keyframes set-sink { from { clip-path: inset(0); } to { clip-path: inset(100vh 0 0 0); } }
@keyframes set-return { from { clip-path: inset(0 0 100% 0); } to { clip-path: inset(0 0 calc(100% - 100vh) 0); } }
</style>
