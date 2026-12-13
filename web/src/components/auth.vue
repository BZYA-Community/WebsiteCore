<template>
    <n-modal
        v-model:show="authModalShow"
        class="auth-card"
        preset="card"
        size="small"
        :mask-closable="false"
        :close-on-esc="!loading"
        :trap-focus="!loading"
        :closable="!loading"
        :bordered="false"
        :style="{
            width: '360px',
        }"
    >
        <div class="auth-wrap">
            <n-card :bordered="false">
                <two-factor-proof v-if="twoFactorTicket" v-model:code="twoFactorCode" :busy="loading"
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
                            :loading="loading"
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
                            :loading="loading"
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
                            :loading="loading"
                            @click="handleRegister"
                        >
                            {{ t('auth.action.register') }}
                        </n-button>
                    </n-tab-pane>
                </n-tabs>
                <n-button v-if="!twoFactorTicket && profile.passkeyAvailable && passkeySupported
                    && (!profile.allowUserRegister || authModelTab === 'signin')"
                    block secondary class="auth-provider-action" :loading="loading" @click="handlePasskeyLogin">
                    {{ t('security.passkeyLogin') }}
                </n-button>
                <n-button v-if="!twoFactorTicket && profile.githubOAuthAvailable" block secondary
                    class="auth-provider-action" :loading="loading" @click="handleGitHubAuth">
                    <template #icon><n-icon :component="LogoGithub" /></template>
                    {{ gitHubIntent === 'signup' ? t('githubOAuth.signUp') : t('githubOAuth.signIn') }}
                </n-button>
            </n-card>
        </div>
    </n-modal>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { openGitHubAuthorization, startGitHubAuth, type GitHubAuthIntent } from '@/api/github-oauth';
import { LogoGithub } from '@vicons/ionicons5';
import type { FormInst, FormItemRule } from 'naive-ui';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import { useStoreProfile } from '@/store/profile';
import { withWriteCaptcha } from '@/utils/write-captcha';
import { finishTwoFactor, loginWithPasskey, supportsPasskeys, type LoginResult } from '@/utils/account-security';

const { t } = useI18n();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { authModalShow, authModelTab } = storeToRefs(storeMain);
const { profile } = storeToRefs(storeProfile);

const gitHubIntent = computed<GitHubAuthIntent>(() =>
  profile.value.allowUserRegister && authModelTab.value === 'signup' ? 'signup' : 'signin');

const onboardingMode = computed(() => {
  if (!profile.value.contactVerificationAvailable) return undefined;
  if (profile.value.accountVerifyMode === 'phone') return profile.value.allowPhoneBind ? 'phone' : undefined;
  return 'email';
});
const loading = ref(false);
const twoFactorTicket = ref('');
const twoFactorCode = ref('');
const passkeySupported = supportsPasskeys();
function clearTwoFactor() {
  twoFactorTicket.value = '';
  twoFactorCode.value = '';
}
watch(authModalShow, (show) => { if (!show) clearTwoFactor(); });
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
  loading.value = true;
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
    loading.value = false;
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
}
async function handlePasskeyLogin() {
  if (loading.value || !passkeySupported) return;
  loading.value = true;
  try {
    await handleFirstFactor(await withWriteCaptcha('login', (proof) => loginWithPasskey(proof)));
  } catch (error) {
    if (error instanceof DOMException && error.name !== 'NotAllowedError' && error.name !== 'AbortError') {
      window.$message.error(t('security.passkeyError'));
    }
  } finally {
    loading.value = false;
  }
}
async function handleGitHubAuth() {
  if (loading.value || !profile.value.githubOAuthAvailable) return;
  const intent = gitHubIntent.value;
  loading.value = true;
  try {
    const response = await withWriteCaptcha(intent === 'signup' ? 'register' : 'login', (proof) => startGitHubAuth(intent, proof));
    if (!openGitHubAuthorization(response.url)) window.$message.error(t('githubOAuth.unavailable'));
  } catch { /* The API/widget reports errors. */ } finally {
    loading.value = false;
  }
}
async function handleTwoFactor() {
  if (loading.value || !twoFactorTicket.value || !twoFactorCode.value.trim()) return;
  loading.value = true;
  try {
    await handleFirstFactor(await finishTwoFactor(twoFactorTicket.value, twoFactorCode.value.trim()));
  } catch {
    clearTwoFactor();
  } finally {
    loading.value = false;
  }
}

const handleRegister = async (e: Event) => {
  e.preventDefault();
  e.stopPropagation();
  const form = registerRef.value;
  if (loading.value || !form) return;
  loading.value = true;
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
    loading.value = false;
  }
};

</script>

<style lang="less" scoped>
.auth-provider-action { margin-top: 12px; }
.auth-wrap {
    margin-top: -30px;
}
.dark {
    .auth-wrap {
        background-color: var(--dark-surface);
    }
}
</style>
