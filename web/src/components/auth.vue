<!-- Signing in takes the whole window: the brand in water on one side, two lines to write on at the other. -->
<template>
  <DialogRoot :open="authModalShow" @update:open="close">
    <DialogPortal>
      <!-- Never seen, but it is what stops the page behind from scrolling. -->
      <DialogOverlay class="auth-under" />
      <DialogContent ref="panel" class="auth-card auth-split" :aria-busy="loading" :aria-describedby="undefined" @open-auto-focus="opened" @escape-key-down="guard" @interact-outside.prevent @input="plane?.stir(1)">
        <DialogTitle class="sr-only">{{ t(recovering ? 'auth.recovery.title' : twoFactorTicket ? 'auth.twoFactor.title' : oauthIntent === 'signup' ? 'auth.tab.signup' : 'auth.title.login') }}</DialogTitle>
        <auth-plane ref="plane" :level="tide" :busy="loading" />

        <div class="auth-paper">
          <Transition name="auth-tide" @before-enter="top" @enter="focusStep" @leave="retire">
            <password-recovery v-if="recovering" class="auth-step auth-sheet" :initial-username="loginForm.username"
              @working="recoveryBusy = $event" @cancel="recovering = false" @complete="finishRecovery" />
            <two-factor-proof v-else-if="twoFactorTicket" v-model:code="twoFactorCode" class="auth-step auth-sheet" :busy="pendingAction === 'totp'"
              @verify="handleTwoFactor" @cancel="clearTwoFactor" />
            <div v-else :key="view" class="auth-step auth-sheet">
              <h2 class="auth-title lift"><span>{{ t(view === 'signup' ? 'auth.heading.signup' : 'auth.heading.signin') }}</span></h2>

              <SForm v-if="view === 'signin'" ref="loginRef" class="auth-fill" :model="loginForm" :rules="loginRule" @submit.prevent="handleLogin">
                <SField :label="t('auth.field.username')" path="username" :error="rejected.username">
                  <SInput v-model:value="loginForm.username" :readonly="loading" :invalid="!!rejected.username"
                    :input-props="{ name: 'username', autocomplete: 'username', autocapitalize: 'none', autocorrect: 'off', spellcheck: false, 'aria-label': t('auth.field.username') }" />
                </SField>
                <SField :label="t('auth.field.password')" path="password" :error="rejected.password">
                  <SInput v-model:value="loginForm.password" type="password" :readonly="loading" :invalid="!!rejected.password"
                    :input-props="{ name: 'password', autocomplete: 'current-password', 'aria-label': t('auth.field.password') }" />
                </SField>
                <div class="auth-row">
                  <SButton type="submit" class="auth-go" variant="prominent" size="lg" :loading="pendingAction === 'password'" :disabled="loading && pendingAction !== 'password'">{{ t('auth.action.login') }}</SButton>
                  <button v-if="profile.passwordRecoveryAvailable" type="button" class="auth-link" :disabled="loading" @click="recovering = true"><span class="tide-link">{{ t('auth.recovery.action') }}</span></button>
                </div>
              </SForm>

              <SForm v-else ref="registerRef" class="auth-fill" :model="registerForm" :rules="registerRule" @submit.prevent="handleRegister">
                <SField :label="t('auth.field.registerUsername')" path="username" :hint="t('auth.hint.username')" :error="rejected.username">
                  <SInput v-model:value="registerForm.username" :readonly="loading" :invalid="!!rejected.username"
                    :input-props="{ name: 'username', autocomplete: 'username', autocapitalize: 'none', autocorrect: 'off', spellcheck: false, 'aria-label': t('auth.field.registerUsername') }" />
                </SField>
                <SField :label="t('auth.field.password')" path="password" :hint="t('auth.rule.passwordLength')" :error="rejected.password">
                  <SInput v-model:value="registerForm.password" type="password" :readonly="loading" :invalid="!!rejected.password"
                    :input-props="{ name: 'new-password', autocomplete: 'new-password', 'aria-label': t('auth.field.password') }" />
                </SField>
                <SField :label="t('auth.field.repassword')" path="repassword">
                  <SInput v-model:value="registerForm.repassword" type="password" :readonly="loading"
                    :input-props="{ name: 'repeat-password', autocomplete: 'new-password', 'aria-label': t('auth.field.repassword') }" />
                </SField>
                <SNotice v-if="!onboardingMode" tone="orange">{{ t('identity.guestVerifyUnavailable') }}</SNotice>
                <div class="auth-row">
                  <SButton type="submit" class="auth-go" variant="prominent" size="lg" :loading="pendingAction === 'register'" :disabled="loading && pendingAction !== 'register'">{{ t('auth.action.register') }}</SButton>
                  <p v-if="onboardingMode" class="auth-note">{{ onboardingMode === 'phone' ? t('auth.msg.phoneVerificationNext') : t('auth.msg.verificationNext') }}</p>
                </div>
              </SForm>

              <SNotice v-if="providerCount && oauthSignupUnavailable" class="auth-notice" tone="orange">{{ t('auth.msg.oauthSignupUnavailable') }}</SNotice>
              <div v-if="ways.length" class="auth-ways" role="group" :aria-label="t(view === 'signup' ? 'auth.heading.otherSignup' : 'auth.heading.otherSignin')">
                <button v-for="way in ways" :key="way.key" type="button" class="auth-way" :class="{ 'is-loading': pendingAction === way.key }" :disabled="way.disabled || loading" :aria-label="way.label" :aria-busy="pendingAction === way.key || undefined" @click="way.run">
                  <SSpinner v-if="pendingAction === way.key" :size="20" /><component :is="way.icon" v-else aria-hidden="true" /><span>{{ way.name }}</span>
                </button>
              </div>

              <p v-if="profile.allowUserRegister" class="auth-switch">
                <span>{{ t(view === 'signup' ? 'auth.heading.hasAccount' : 'auth.heading.noAccount') }}</span>
                <button type="button" class="auth-link" :disabled="loading" @click="changeTab(view === 'signup' ? 'signin' : 'signup')"><span class="tide-link">{{ t(view === 'signup' ? 'auth.heading.toSignin' : 'auth.heading.toSignup') }}</span></button>
              </p>
            </div>
          </Transition>
        </div>
        <DialogClose as-child><SButton icon size="lg" variant="gray" tone="neutral" class="auth-close" :disabled="loading" :aria-label="t('common.close')"><i-ph-x-bold /></SButton></DialogClose>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onBeforeUnmount, onMounted, watch, type Component } from 'vue';
import { DialogClose, DialogContent, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { openGitHubAuthorization, startGitHubAuth } from '@/api/github-oauth';
import { openCodebergAuthorization, startCodebergAuth } from '@/api/codeberg-oauth';
import type { OAuthIntent, OAuthProvider } from '@/api/oauth';
import type { FormInst, FormItemRule } from '@/ui';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import PasswordRecovery from '@/components/password-recovery.vue';
import { useStoreProfile } from '@/store/profile';
import AuthPlane from '@/components/auth-plane.vue';
import Key from '~icons/ph/key-bold';
import GitHub from '~icons/ph/github-logo-fill';
import Codeberg from '~icons/simple-icons/codeberg';
import { translateErrMsg } from '@/locales/errorCodes';
import { withWriteCaptcha } from '@/utils/write-captcha';
import { finishTwoFactor, startPasskeyLogin, loginWithPasskey, PasskeyBrowserError, supportsPasskeys, type LoginResult } from '@/utils/account-security';

const { t } = useI18n();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { authModalShow, authModelTab } = storeToRefs(storeMain);
const { profile } = storeToRefs(storeProfile);

const oauthIntent = computed<OAuthIntent>(() =>
  profile.value.allowUserRegister && authModelTab.value === 'signup' ? 'signup' : 'signin');
const oauthSignupUnavailable = computed(() => oauthIntent.value === 'signup' && profile.value.phoneVerificationAvailable === false);

const onboardingMode = computed(() => {
  if (!profile.value.contactVerificationAvailable) return undefined;
  if (profile.value.accountVerifyMode === 'phone') return profile.value.allowPhoneBind ? 'phone' : undefined;
  return 'email';
});
const pendingAction = ref<'password' | 'register' | OAuthProvider | 'passkey' | 'totp'>();
const recovering = ref(false);
const recoveryBusy = ref(false);
const loading = computed(() => pendingAction.value !== undefined || recoveryBusy.value);
const twoFactorTicket = ref('');
const twoFactorCode = ref('');
const passkeySupported = supportsPasskeys();
const view = computed(() => recovering.value ? 'recovery' : twoFactorTicket.value ? 'totp' : oauthIntent.value);
const providerCount = computed(() => [profile.value.githubOAuthAvailable, profile.value.codebergOAuthAvailable].filter(Boolean).length);

// Every way in besides a password, in one list.
interface Way { key: string; name: string; label: string; icon: Component; disabled?: boolean; run: () => void }
const ways = computed<Way[]>(() => {
  const signup = oauthIntent.value === 'signup';
  const list: Way[] = [];
  if (profile.value.passkeyAvailable && passkeySupported && !signup) list.push({ key: 'passkey', name: t('auth.heading.passkey'), label: t('security.passkeyLogin'), icon: Key, run: handlePasskeyLogin });
  if (profile.value.githubOAuthAvailable) list.push({ key: 'github', name: 'GitHub', label: t(signup ? 'githubOAuth.signUp' : 'githubOAuth.signIn'), icon: GitHub, disabled: oauthSignupUnavailable.value, run: () => handleOAuth('github') });
  if (profile.value.codebergOAuthAvailable) list.push({ key: 'codeberg', name: 'Codeberg', label: t(signup ? 'codebergOAuth.signUp' : 'codebergOAuth.signIn'), icon: Codeberg, disabled: oauthSignupUnavailable.value, run: () => handleOAuth('codeberg') });
  return list;
});

/* ---------- the window itself ---------- */
const panel = ref<{ $el: HTMLElement } | null>(null);
const plane = ref<InstanceType<typeof AuthPlane> | null>(null);
const close = (open: boolean) => { if (!open && !loading.value) storeMain.triggerAuth(false); };
const guard = (event: Event) => { if (loading.value) event.preventDefault(); };
function opened(event: Event) {
  event.preventDefault();
  const el = panel.value?.$el;
  el?.focus?.({ preventScroll: true });
  if (el) focusStep(el);
}
const top = () => { panel.value?.$el?.scrollTo?.({ top: 0 }); };
// The focus trap listens on document and would pull focus out of a CAPTCHA field or
// its cancel button. Stop those events at <body>, only while this window is open.
const CHALLENGE = '.write-captcha-host, [id^="aliyunCaptcha"]';
function freeChallenge(event: FocusEvent) {
  const next = (event.type === 'focusin' ? event.target : event.relatedTarget) as Element | null;
  if (next instanceof Element && next.closest(CHALLENGE)) event.stopPropagation();
}
function listen(open: boolean) {
  for (const type of ['focusin', 'focusout'] as const) document.body[open ? 'addEventListener' : 'removeEventListener'](type, freeChallenge as EventListener);
}
onMounted(() => { watch(authModalShow, listen, { immediate: true }); });
onBeforeUnmount(() => listen(false));
// The step being washed away must not take focus or answer to a password manager.
const retire = (el: Element) => { (el as HTMLElement).inert = true; };
// A keyboard that pops up by itself would cover the step on phones.
function focusStep(el: Element) {
  if (window.matchMedia('(pointer: coarse)').matches) return;
  const inputs = Array.from(el.querySelectorAll<HTMLInputElement>('input:not([tabindex="-1"])'));
  (inputs.find((input) => !input.value) ?? inputs[0])?.focus({ preventScroll: true });
}
function clearTwoFactor() {
  twoFactorTicket.value = '';
  twoFactorCode.value = '';
}
watch(authModalShow, (show) => {
  if (show) return;
  clearTwoFactor();
  recovering.value = false;
  recoveryBusy.value = false;
});
// Known rejections are shown on the field they belong to, beside the toast.
const FIELD_BY_CODE: Record<number, 'username' | 'password'> = {
  10003: 'username', 10004: 'password', 20001: 'username', 20002: 'username', 20003: 'username',
  20004: 'password', 20006: 'username', 20011: 'password', 20014: 'password', 20021: 'username',
};
const rejectedCode = ref<number>();
const rejected = computed(() => {
  const code = rejectedCode.value;
  const field = code && FIELD_BY_CODE[code];
  return field ? { [field]: translateErrMsg(code) } as { username?: string; password?: string } : {};
});
const changeTab = (tab: string) => { if (!loading.value) storeMain.triggerAuthKey(tab); };
const loginRef = ref<FormInst>();
const loginForm = reactive({
  username: '',
  password: '',
});
const registerRef = ref<FormInst>();
const registerForm = reactive({
  username: '',
  password: '',
  repassword: '',
});
function finishRecovery(username: string) {
  loginForm.username = username;
  loginForm.password = '';
  recovering.value = false;
  storeMain.triggerAuthKey('signin');
}
// Same limits as the server, which answers a bad password with a generic failure.
const USERNAME = /^[a-zA-Z0-9]{3,12}$/;
const passwordFits = (value: string) => [...value].length >= 6 && [...value].length <= 16;
const loginRule = computed(() => ({
  username: { required: true, message: t('auth.rule.usernameRequired') },
  password: { required: true, message: t('auth.rule.passwordRequired') },
}));
watch([loginForm, registerForm, view], () => { rejectedCode.value = undefined; });

const signupProgress = computed(() => Number(USERNAME.test(registerForm.username)) + Number(passwordFits(registerForm.password))
  + Number(passwordFits(registerForm.password) && registerForm.repassword === registerForm.password));
// The tide comes up the brand as the lines are filled in.
const tide = computed(() => {
  switch (view.value) {
    case 'signup': return 0.1 * signupProgress.value;
    case 'totp': return 0.1 + 0.2 * Math.min(1, twoFactorCode.value.trim().length / 6);
    case 'recovery': return 0.15;
    default: return 0.15 * (Number(!!loginForm.username) + Number(!!loginForm.password));
  }
});
const registerRule = computed(() => ({
  username: [
    { required: true, message: t('auth.rule.usernameRequired') },
    { validator: (_rule: FormItemRule, value: string) => USERNAME.test(value), message: t('auth.rule.usernameFormat') },
  ],
  password: [
    { required: true, message: t('auth.rule.passwordRequired') },
    { validator: (_rule: FormItemRule, value: string) => passwordFits(value), message: t('auth.rule.passwordLength') },
  ],
  repassword: [
    {
      required: true,
      message: t('auth.rule.passwordRequired'),
    },
    {
      validator: (_rule: FormItemRule, value: string) =>
        !!registerForm.password && value === registerForm.password,
      message: t('auth.rule.repasswordMismatch'),
      trigger: ['input', 'blur'],
    },
  ],
}));
const handleLogin = async (e: Event) => {
  e.preventDefault();
  e.stopPropagation();
  const form = loginRef.value;
  if (loading.value || !form) return;
  pendingAction.value = 'password';
  try {
    await form.validate();
    const data = { username: loginForm.username, password: loginForm.password };
    const response = await withWriteCaptcha('login', (proof) => Api.v1.auth.post.login(
      proof === undefined ? data : { ...data, captcha_verify_param: proof },
    ));
    await handleFirstFactor(response);
  } catch (error) {
    // The API/widget reports errors. Leave the form ready to retry or cancel.
    rejectedCode.value = (error as { code?: number } | null)?.code;
  } finally {
    pendingAction.value = undefined;
  }
};

async function handleFirstFactor(result: LoginResult) {
  loginForm.password = '';
  if (result.two_factor_ticket) {
    twoFactorTicket.value = result.two_factor_ticket;
    return;
  }
  if (!result.token) throw new Error('Session unavailable');
  await storeUser.establishSession(result.token);
  clearTwoFactor();
  window.$message.success(t('auth.msg.loginSuccess'));
  storeMain.triggerAuth(false);
  storeMain.doRefresh();
  loginForm.username = '';
  const current = router.currentRoute.value;
  if (current.name === 'home' && !current.hash && Object.keys(current.query).length === 0) {
    void router.replace({ name: 'home', force: true });
  }
}
async function handlePasskeyLogin() {
  if (loading.value || !passkeySupported) return;
  pendingAction.value = 'passkey';
  try {
    const challenge = await withWriteCaptcha('login', startPasskeyLogin);
    await handleFirstFactor(await loginWithPasskey(challenge));
  } catch (error) {
    if (error instanceof PasskeyBrowserError && error.stage === 'response') {
      window.$message.error(t('security.passkeyResponseError'));
    } else if (error instanceof DOMException) {
      if (error.name === 'NotAllowedError') window.$message.info(t('settingsPage.passkeyNotCompleted'));
      else if (error.name !== 'AbortError') window.$message.error(t('security.passkeyError'));
    }
  } finally {
    pendingAction.value = undefined;
  }
}
async function handleOAuth(provider: OAuthProvider) {
  const github = provider === 'github';
  if (loading.value || oauthSignupUnavailable.value || !(github ? profile.value.githubOAuthAvailable : profile.value.codebergOAuthAvailable)) return;
  const intent = oauthIntent.value;
  const start = github ? startGitHubAuth : startCodebergAuth;
  const open = github ? openGitHubAuthorization : openCodebergAuthorization;
  pendingAction.value = provider;
  try {
    const response = await withWriteCaptcha(intent === 'signup' ? 'register' : 'login', (proof) => start(intent, proof));
    if (!open(response.url)) window.$message.error(t(github ? 'githubOAuth.unavailable' : 'codebergOAuth.unavailable'));
  } catch { /* The API/widget reports errors. */ } finally {
    pendingAction.value = undefined;
  }
}
async function handleTwoFactor() {
  if (loading.value || !twoFactorTicket.value || !twoFactorCode.value.trim()) return;
  pendingAction.value = 'totp';
  try {
    await handleFirstFactor(await finishTwoFactor(twoFactorTicket.value, twoFactorCode.value.trim()));
  } catch {
    clearTwoFactor();
  } finally {
    pendingAction.value = undefined;
  }
}

const handleRegister = async (e: Event) => {
  e.preventDefault();
  e.stopPropagation();
  const form = registerRef.value;
  if (loading.value || !form) return;
  pendingAction.value = 'register';
  try {
    await form.validate();
    const data = { username: registerForm.username, password: registerForm.password };
    const response = await withWriteCaptcha('register', (proof) => Api.v1.auth.post.register(
      proof === undefined ? data : { ...data, captcha_verify_param: proof },
    ));
    registerForm.username = '';
    registerForm.password = '';
    registerForm.repassword = '';
    let session: Awaited<ReturnType<typeof storeUser.establishSession>> | undefined;
    if (response.token) {
      try {
        session = await storeUser.establishSession(response.token);
      } catch {
        // The account was created. Offer sign-in instead of retrying registration.
      }
    }
    if (!session) {
      loginForm.username = data.username;
      storeMain.triggerAuthKey('signin');
      window.$message.success(t('auth.msg.registerSignIn'));
      return;
    }
    window.$message.success(t('auth.msg.registerSuccess'));
    storeMain.triggerAuth(false);
    storeMain.doRefresh();
    if (!session.contact_verified && onboardingMode.value) {
      await router.push({ name: 'setting', query: { onboarding: 'contact' } });
    }
  } catch (error) {
    // Leave values intact if verification or registration was not completed.
    rejectedCode.value = (error as { code?: number } | null)?.code;
  } finally {
    pendingAction.value = undefined;
  }
};

</script>

<style>
/* The tide comes in: green over the whole window, then the paper surfaces on one side. */
.auth-under { position: fixed; z-index: var(--z-overlay); inset: 0; } .auth-card { position: fixed; z-index: var(--z-overlay); inset: 0; outline: 0; animation: auth-in 720ms var(--tide) both; } .auth-card[data-state='closed'] { animation: auth-out 460ms var(--tide) both; }
@keyframes auth-in { from { clip-path: inset(100% 0 0 0); } to { clip-path: inset(0); } } @keyframes auth-out { from { clip-path: inset(0); } to { clip-path: inset(0 0 100% 0); } }
.auth-card .auth-paper { overflow: hidden auto; overscroll-behavior: contain; animation: auth-in 820ms var(--tide) 260ms both; }
.auth-close.s-btn { position: absolute; z-index: 3; top: 24px; right: clamp(16px, 2.4vw, 40px); }
.auth-note { flex: 1 1 14em; color: var(--label-2); font: var(--text-subhead); text-wrap: pretty; } .auth-notice { margin-top: 28px; }
/* The other ways in: ruled lines, flooded from below. */
.auth-ways { display: grid; grid-template-columns: 1fr 1fr; column-gap: 28px; margin-top: 30px; } .auth-way { display: flex; align-items: center; gap: 12px; min-height: 54px; border-top: 1px solid var(--line-strong); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; font: 600 1rem / 1.3 var(--font); text-align: start; transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out); } .auth-way:first-child:last-child { grid-column: 1 / -1; } .auth-way svg { flex: none; font-size: 21px; } .auth-way:disabled:not(.is-loading) { color: var(--label-3); }
@media (hover: hover) { .auth-way:hover:not(:disabled) { padding-inline: 14px; background-size: 100% 100%; } }
.auth-switch { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0 16px; margin-top: 30px; padding-top: 8px; border-top: 1px solid var(--line); color: var(--label-2); } .auth-switch .auth-link { color: var(--label); } .auth-ways + .auth-switch { margin-top: 0; } 

/* Changing step is turning a page: the line sweeps up, green shows between old and new. */
.auth-tide-enter-active { transition: clip-path 720ms var(--tide) 130ms; } .auth-tide-leave-active { position: absolute; z-index: 1; top: 0; left: 0; transition: clip-path 620ms var(--tide); pointer-events: none; }
.auth-tide-enter-from { clip-path: inset(100% 0 0 0); } .auth-tide-leave-to { clip-path: inset(0 0 100% 0); } .auth-tide-enter-to, .auth-tide-leave-from { clip-path: inset(0); }
@media (max-width: 821px) { .auth-card { overflow: hidden auto; overscroll-behavior: contain; } .auth-card .auth-paper { overflow: clip; } .auth-close.s-btn { top: calc(10px + var(--safe-t)); right: 12px; } .auth-ways { margin-top: 26px; } .auth-switch { margin-top: 26px; } }
</style>
