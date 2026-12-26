<template>
    <!-- Suspending the focus trap for CAPTCHA re-creates the card. Keep it in place on submit. -->
    <n-modal
        v-model:show="authModalShow"
        class="auth-card"
        preset="card"
        size="small"
        :mask-closable="false"
        :close-on-esc="!loading"
        :trap-focus="trapFocus"
        :internal-appear="false"
        :closable="!loading"
        :bordered="false"
        :aria-label="t(recovering ? 'auth.recovery.title' : ircSigningIn ? 'ircLogin.signIn' : twoFactorTicket ? 'security.title' : oauthIntent === 'signup' ? 'auth.tab.signup' : 'auth.title.login')"
        :aria-busy="loading"
        style="width: min(360px, calc(100vw - 24px))"
        header-style="min-height: 40px; padding: 0 16px"
    >
        <template #header><span aria-hidden="true" /></template>
        <password-recovery v-if="recovering" :initial-username="loginForm.username"
            @working="recoveryBusy = $event" @cancel="recovering = false" @complete="finishRecovery" />
        <irc-account-auth v-else-if="ircSigningIn" mode="signin" @working="ircBusy = $event"
            @cancel="ircSigningIn = false" @two-factor="finishIRC" />
        <two-factor-proof v-else-if="twoFactorTicket" v-model:code="twoFactorCode" :busy="pendingAction === 'totp'"
            @verify="handleTwoFactor" @cancel="clearTwoFactor" />
        <div v-else-if="!profile.allowUserRegister">
            <n-space justify="center"><n-h3><n-text type="success">{{ t('auth.title.login') }}</n-text></n-h3></n-space>
            <n-form
                    ref="loginRef"
                    :model="loginForm"
                    :disabled="loading"
                    :rules="{
                        username: {
                            required: true,
                            message: t('auth.rule.usernameRequired'),
                        },
                        password: {
                            required: true,
                            message: t('auth.rule.passwordRequired'),
                        },
                    }"
                >
                    <n-form-item-row :label="t('auth.field.username')" path="username">
                        <n-input
                            v-model:value="loginForm.username"
                            :placeholder="t('auth.placeholder.username')"
                            @keyup.enter.prevent="handleLogin"
                        />
                    </n-form-item-row>
                    <n-form-item-row :label="t('auth.field.password')" path="password">
                        <n-input
                            type="password"
                            show-password-on="click"
                            v-model:value="loginForm.password"
                            :placeholder="t('auth.placeholder.password')"
                            @keyup.enter.prevent="handleLogin"
                        />
                    </n-form-item-row>
                </n-form>
                <n-button
                    type="primary"
                    block
                    secondary
                    strong
                    :loading="pendingAction === 'password'"
                    :disabled="loading && pendingAction !== 'password'"
                    @click="handleLogin"
                >
                    {{ t('auth.action.login') }}
                </n-button>
        </div>
        <n-tabs
            v-else
            :value="authModelTab"
            @update:value="changeTab"
            size="large"
            justify-content="space-evenly"
        >
            <n-tab-pane name="signin" :disabled="loading"><template #tab>{{ t('auth.tab.signin') }}</template>
                <n-form
                    ref="loginRef"
                    :model="loginForm"
                    :disabled="loading"
                    :rules="{
                        username: {
                            required: true,
                            message: t('auth.rule.usernameRequired'),
                        },
                        password: {
                            required: true,
                            message: t('auth.rule.passwordRequired'),
                        },
                    }"
                >
                    <n-form-item-row :label="t('auth.field.username')" path="username">
                        <n-input
                            v-model:value="loginForm.username"
                            :placeholder="t('auth.placeholder.username')"
                            @keyup.enter.prevent="handleLogin"
                        />
                    </n-form-item-row>
                    <n-form-item-row :label="t('auth.field.password')" path="password">
                        <n-input
                            type="password"
                            show-password-on="click"
                            v-model:value="loginForm.password"
                            :placeholder="t('auth.placeholder.password')"
                            @keyup.enter.prevent="handleLogin"
                        />
                    </n-form-item-row>
                </n-form>
                <n-button
                    type="primary"
                    block
                    secondary
                    strong
                    :loading="pendingAction === 'password'"
                    :disabled="loading && pendingAction !== 'password'"
                    @click="handleLogin"
                >
                    {{ t('auth.action.login') }}
                </n-button>
            </n-tab-pane>
            <n-tab-pane name="signup" :disabled="loading"><template #tab>{{ t('auth.tab.signup') }}</template>
                <n-alert :type="onboardingMode ? 'info' : 'warning'" style="margin-bottom: 16px">
                    {{ onboardingMode === 'phone' ? t('auth.msg.phoneVerificationNext') : onboardingMode === 'email' ? t('auth.msg.verificationNext') : t('identity.guestVerifyUnavailable') }}
                </n-alert>
                <n-form
                    ref="registerRef"
                    :model="registerForm"
                    :disabled="loading"
                    :rules="registerRule"
                >
                    <n-form-item-row :label="t('auth.field.registerUsername')" path="username">
                        <n-input
                            v-model:value="registerForm.username"
                            :placeholder="t('auth.placeholder.registerUsername')"
                        />
                    </n-form-item-row>
                    <n-form-item-row :label="t('auth.field.password')" path="password">
                        <n-input
                            type="password"
                            show-password-on="click"
                            :placeholder="t('auth.placeholder.registerPassword')"
                            v-model:value="registerForm.password"
                            @keyup.enter.prevent="handleRegister"
                        />
                    </n-form-item-row>
                    <n-form-item-row :label="t('auth.field.repassword')" path="repassword">
                        <n-input
                            type="password"
                            show-password-on="click"
                            :placeholder="t('auth.placeholder.repassword')"
                            v-model:value="registerForm.repassword"
                            @keyup.enter.prevent="handleRegister"
                        />
                    </n-form-item-row>
                </n-form>
                <n-button
                    type="primary"
                    block
                    secondary
                    strong
                    :loading="pendingAction === 'register'"
                    :disabled="loading && pendingAction !== 'register'"
                    @click="handleRegister"
                >
                    {{ t('auth.action.register') }}
                </n-button>
            </n-tab-pane>
        </n-tabs>
        <n-button v-if="showLoginActions && profile.passwordRecoveryAvailable && oauthIntent === 'signin'"
            text type="primary" class="auth-provider-action" :disabled="loading" @click="recovering = true">
            {{ t('auth.recovery.action') }}
        </n-button>
        <n-button v-if="showLoginActions && profile.passkeyAvailable && passkeySupported
            && (!profile.allowUserRegister || authModelTab === 'signin')"
            block secondary class="auth-provider-action" :loading="pendingAction === 'passkey'"
            :disabled="loading && pendingAction !== 'passkey'" @click="handlePasskeyLogin">
            <template #icon><n-icon :component="KeyOutline" aria-hidden="true" /></template>
            {{ t('security.passkeyLogin') }}
        </n-button>
        <n-alert v-if="showLoginActions && oauthSignupUnavailable && (profile.githubOAuthAvailable || profile.codebergOAuthAvailable)"
            type="warning" class="auth-provider-action">{{ t('auth.msg.oauthSignupUnavailable') }}</n-alert>
        <n-button v-if="showLoginActions && profile.githubOAuthAvailable" block secondary
            class="auth-provider-action" :loading="pendingAction === 'github'"
            :disabled="oauthSignupUnavailable || (loading && pendingAction !== 'github')" @click="handleOAuth('github')">
            <template #icon><n-icon :component="LogoGithub" aria-hidden="true" /></template>
            {{ oauthIntent === 'signup' ? t('githubOAuth.signUp') : t('githubOAuth.signIn') }}
        </n-button>
        <n-button v-if="showLoginActions && profile.codebergOAuthAvailable" block secondary
            class="auth-provider-action" :loading="pendingAction === 'codeberg'"
            :disabled="oauthSignupUnavailable || (loading && pendingAction !== 'codeberg')" @click="handleOAuth('codeberg')">
            <template #icon><n-icon :component="GitNetworkOutline" aria-hidden="true" /></template>
            {{ oauthIntent === 'signup' ? t('codebergOAuth.signUp') : t('codebergOAuth.signIn') }}
        </n-button>
        <n-button v-if="showLoginActions && profile.ircLoginAvailable && oauthIntent === 'signin'" block secondary
            class="auth-provider-action" :disabled="loading" @click="ircSigningIn = true">
            <template #icon><n-icon :component="ChatbubblesOutline" aria-hidden="true" /></template>
            {{ t('ircLogin.signIn') }}
        </n-button>
    </n-modal>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, watchEffect } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { openGitHubAuthorization, startGitHubAuth } from '@/api/github-oauth';
import { openCodebergAuthorization, startCodebergAuth } from '@/api/codeberg-oauth';
import type { OAuthIntent, OAuthProvider } from '@/api/oauth';
import { ChatbubblesOutline, GitNetworkOutline, KeyOutline, LogoGithub } from '@vicons/ionicons5';
import type { FormInst, FormItemRule } from 'naive-ui';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import PasswordRecovery from '@/components/password-recovery.vue';
import IrcAccountAuth from '@/components/irc-account-auth.vue';
import { useStoreProfile } from '@/store/profile';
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
const ircSigningIn = ref(false);
const ircBusy = ref(false);
const loading = computed(() => pendingAction.value !== undefined || recoveryBusy.value || ircBusy.value);
const trapFocus = ref(true);
watchEffect(() => {
  // Keep the focus wrapper stable during leave so Naive UI can remove the mask and unlock scrolling.
  if (authModalShow.value) {
    trapFocus.value = recovering.value || ircSigningIn.value ? !profile.value.writeCaptcha : !loading.value;
  }
});
const twoFactorTicket = ref('');
const twoFactorCode = ref('');
const showLoginActions = computed(() => !recovering.value && !ircSigningIn.value && !twoFactorTicket.value);
const passkeySupported = supportsPasskeys();
function clearTwoFactor() {
  twoFactorTicket.value = '';
  twoFactorCode.value = '';
}
watch(authModalShow, (show) => {
  if (show) {
    if (profile.value.ircLoginConfigured) void storeProfile.loadSiteProfile(true).catch(() => {});
    return;
  }
  clearTwoFactor();
  recovering.value = false;
  recoveryBusy.value = false;
  ircSigningIn.value = false;
  ircBusy.value = false;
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
function finishIRC(ticket: string) {
  ircSigningIn.value = false;
  ircBusy.value = false;
  twoFactorCode.value = '';
  twoFactorTicket.value = ticket;
}
const registerRule = computed(() => ({
  username: {
    required: true,
    message: t('auth.rule.usernameRequired'),
  },
  password: {
    required: true,
    message: t('auth.rule.passwordRequired'),
  },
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
  } catch {
    // The API/widget reports errors. Leave the form ready to retry or cancel.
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
  } catch {
    // Leave values intact if verification or registration was not completed.
  } finally {
    pendingAction.value = undefined;
  }
};

</script>

<style lang="less" scoped>
.auth-provider-action { margin-top: 12px; }
</style>
