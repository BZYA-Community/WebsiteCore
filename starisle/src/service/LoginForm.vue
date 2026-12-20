<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import PhoneCode from './PhoneCode.vue';
import PasswordRecovery from './PasswordRecovery.vue';
import { secondFactorError, verificationError } from './verification';
import { t } from '../locales';
import { startGitHubAuth } from '@websitecore/github-oauth';
import { authorize, githubError, localGitHub } from './github';
import { api, enter, problem } from './client';
import { withWriteCaptcha, getSite } from './write-captcha';
import {
  supportsPasskeys,
  startPasskeyLogin,
  loginWithPasskey,
  finishTwoFactor,
  passkeyProblem,
  type LoginResult,
} from './account-security';
import Dialog from '../components/Dialog.vue';
import Agreement from '../components/Agreement.vue';

const route = useRoute();
const router = useRouter();
const smsEnabled = ref(false);
const recoveryEnabled = ref(false);
const cooldown = ref<number>();
const sms = computed(() => smsEnabled.value && route.query.mode === 'sms');
const recovering = computed(
  () => recoveryEnabled.value && route.query.mode === 'recover',
);
const mobile = ref<InstanceType<typeof PhoneCode>>();
const sending = ref(false);
const recovered = ref(false);
const signup = computed(() => route.query.mode === 'register');
const emit = defineEmits<{ busy: [value: boolean] }>();
const username = ref(''),
  password = ref(''),
  code = ref(''),
  ticket = ref(''),
  error = ref('');
const remember = ref(true);
const accepted = ref(false),
  guardian = ref(false),
  age = ref(''),
  policy = ref(false);
const agreement = ref<HTMLInputElement>();
const showAgreementHint = ref(false);
type Method = 'passkey' | 'form' | 'github';
const pending = ref<Method>();
const github = ref(false);
const phone = ref(false);
const githubHint = ref(false);
const ageField = ref<HTMLSelectElement>();
const guardianField = ref<HTMLInputElement>();
const busy = computed(() => !!pending.value || sending.value);
const registration = ref<boolean>();
const passkey = ref(false),
  supported = supportsPasskeys();
const mode = (value?: string) => ({
  path: '/login',
  query: { next: route.query.next, mode: value },
});
function recoveryComplete(user: string) {
  username.value = user;
  recovered.value = true;
  void router.replace(mode());
}
onMounted(async () => {
  try {
    const profile = await getSite();
    registration.value = profile.allow_user_register;
    passkey.value = !!profile.passkey_available;
    github.value = !!profile.github_oauth_available;
    phone.value = !!profile.phone_verification_available;
    smsEnabled.value = !!profile.sms_login_available;
    recoveryEnabled.value = !!profile.password_recovery_available;
    cooldown.value = profile.contact_cooldown_seconds;
  } catch (e) {
    error.value = problem(e);
  }
});
watch(
  () => route.query.mode,
  () => {
    password.value = code.value = ticket.value = error.value = age.value = '';
    guardian.value = githubHint.value = showAgreementHint.value = false;
    if (route.query.mode) recovered.value = false;
    if (signup.value || recovering.value) accepted.value = false;
  },
);
watch(age, () => {
  guardian.value = false;
});
async function attempt(method: Method = 'form') {
  if (busy.value) return;
  if (
    method === 'github' &&
    (!github.value || (signup.value && !phone.value))
  ) {
    githubHint.value = !githubHint.value;
    return;
  }
  if (!accepted.value) {
    error.value = '';
    showAgreementHint.value = true;
    githubHint.value = method === 'github';
    agreement.value?.focus();
    return;
  }
  if (
    signup.value &&
    (!age.value || (age.value !== 'adult' && !guardian.value))
  ) {
    (!age.value ? ageField : guardianField).value?.reportValidity();
    return;
  }
  error.value = '';
  pending.value = method;
  emit('busy', true);
  try {
    let result: LoginResult;
    if (ticket.value) {
      result = await finishTwoFactor(ticket.value, code.value.trim());
    } else if (method === 'github') {
      const intent = signup.value ? 'signup' : 'signin';
      const next = String(route.query.next || '/home');
      const result = await withWriteCaptcha(
        signup.value ? 'register' : 'login',
        (proof) => startGitHubAuth(intent, proof),
      );
      authorize(result.url, intent, next, remember.value);
      return;
    } else if (method === 'passkey') {
      const options = await withWriteCaptcha('login', (proof) =>
        startPasskeyLogin(proof),
      );
      result = await loginWithPasskey(options);
    } else if (sms.value && mobile.value) {
      const credentials = mobile.value.credentials();
      result = await withWriteCaptcha('login', (proof) =>
        api<LoginResult>('auth/sms/login', {
          ...credentials,
          captcha_verify_param: proof,
        }),
      );
    } else {
      const account = {
        username: username.value.trim(),
        password: password.value,
      };
      const action = signup.value ? 'register' : 'login';
      result = await withWriteCaptcha(action, (proof) =>
        api<LoginResult>('auth/' + action, {
          ...account,
          captcha_verify_param: proof,
        }),
      );
    }
    password.value = '';
    if (result?.two_factor_ticket) {
      ticket.value = result.two_factor_ticket;
      return;
    }
    if (!result?.token) {
      error.value = t('auth.pleaseSignWithRegisteredAccount');
      return;
    }
    await enter(
      result.token,
      String(route.query.next || '/home'),
      signup.value,
      undefined,
      remember.value,
    );
  } catch (e) {
    if (ticket.value) {
      // The server consumes a second-factor ticket on the first attempt.
      ticket.value = '';
      error.value = secondFactorError(e);
    } else {
      error.value =
        method === 'github'
          ? githubError(e)
          : passkeyProblem(e) ||
            (sms.value ? verificationError(e) : problem(e));
    }
    code.value = '';
  } finally {
    pending.value = undefined;
    emit('busy', false);
  }
}
</script>
<template>
  <PasswordRecovery v-if="recovering" :initial-username="username" :cooldown="cooldown"
    @busy="emit('busy', $event)" @cancel="router.replace(mode())" @complete="recoveryComplete" />
  <form v-else class="login-form enter" @submit.prevent="attempt()">
    <div class="eyebrow">
      STARISLE &nbsp; / &nbsp; {{ t('auth.community') }}
    </div>
    <h1>
      {{
        ticket
          ? t('auth.twoStepVerification')
          : signup
            ? t('common.joinStarisle')
              : t('auth.welcomeToStarisle')
      }}
    </h1>
    <p v-if="recovered && !ticket" class="local-hint" role="status">{{ t('auth.recovered') }}</p>
    <nav v-if="!ticket && !signup && smsEnabled" class="login-methods" :aria-label="t('auth.loginMethod')">
      <router-link :to="mode()" :aria-current="!sms ? 'page' : undefined" :aria-disabled="busy" @click="busy && $event.preventDefault()">
        {{ t('auth.passwordLogin') }}
      </router-link>
      <router-link :to="mode('sms')" :aria-current="sms ? 'page' : undefined" :aria-disabled="busy" @click="busy && $event.preventDefault()">
        {{ t('auth.smsLogin') }}
      </router-link>
    </nav>
    <template v-if="ticket">
      <label class="field"
        >{{ t('auth.oneTimeOrRecoveryCode') }}
        <input name="second-factor" v-model="code" autocomplete="one-time-code" maxlength="40" :disabled="busy" required />
      </label>
      <p class="local-hint">{{ t('auth.factorNextCode') }}</p>
      <button type="button" class="text-link" @click="ticket = code = ''; router.replace(mode())" :disabled="busy">
        {{ t('auth.usePassword') }}
      </button>
    </template>
    <PhoneCode v-else-if="sms" ref="mobile" :busy="busy" :cooldown="cooldown" @sending="sending = $event" />
    <template v-else>
      <label class="field"
        >{{ t('common.username') }}
        <input
          name="username"
          autocomplete="username"
          v-model="username"
          :disabled="busy"
          required
          maxlength="64"
        />
      </label>
      <div class="local-password-line spread">
        <label for="password">{{
          t('auth.password')
        }}</label>
        <router-link v-if="!signup && !busy && recoveryEnabled" class="forgot-link text-link" :to="mode('recover')">
          {{ t('auth.forgot') }}
        </router-link>
      </div>
      <label class="field local-password-input">
        <input
          id="password"
          name="password"
          :autocomplete="signup ? 'new-password' : 'current-password'"
          type="password"
          v-model="password"
          :disabled="busy"
          required
          maxlength="128"
        />
      </label>
      <template v-if="signup">
        <label class="field"
          >{{ t('auth.ageGroup') }}
          <select ref="ageField" v-model="age" required :disabled="busy">
            <option disabled value="">{{ t('common.choose') }}</option>
            <option value="child">{{ t('auth.under14') }}</option>
            <option value="teen">{{ t('auth.value14To17') }}</option>
            <option value="adult">{{ t('auth.value18OrOlder') }}</option>
          </select>
        </label>
        <label v-if="age && age !== 'adult'" class="agreement-check"
          ><input ref="guardianField" type="checkbox" v-model="guardian" required :disabled="busy" /><span>{{
            age === 'child'
              ? t('auth.iAmGuardianAndHaveReadYouth')
              : t('auth.iReadRulesWithMyGuardian')
          }}</span></label
        >
      </template>
    </template>
    <div class="login-options">
      <div class="agreement-check">
        <input
          id="accepted" ref="agreement" type="checkbox" v-model="accepted" required :disabled="busy"
          :aria-invalid="showAgreementHint" :aria-describedby="showAgreementHint ? 'agreement-hint' : undefined"
          @change="showAgreementHint = false"
        />
        <div>
          <label for="accepted">{{ t('auth.iAgreeToThe') }}</label
          ><button type="button" class="policy-link" @click="policy = true">
            {{ t('auth.termsAndPrivacyNotice') }}
          </button>
        </div>
      </div>
      <label class="agreement-check remember-option" :title="t('auth.sharedDevice')">
        <input id="remember" type="checkbox" v-model="remember" :disabled="busy" />
        <span>{{ t('auth.rememberMe') }}</span>
      </label>
    </div>
    <p v-if="showAgreementHint" id="agreement-hint" role="alert">{{ githubHint ? t('auth.githubAgreement') : t('auth.acceptBeforePasskey') }}</p>
    <p role="alert" v-if="signup && registration === false">
      {{ t('auth.registrationIsClosed') }}
    </p>
    <p v-if="error" role="alert">{{ error }}</p>
    <button class="btn large" :disabled="busy || !accepted || (signup && registration === false)">
      <i v-if="pending === 'form'" class="spinner" />
      {{
        ticket
          ? t('auth.verify')
          : signup
            ? t('auth.register')
              : t('auth.signIn')
      }}
      <Icon v-if="!busy" name="arrow-right" />
    </button>
    <template v-if="!ticket && !signup && passkey">
      <button
        v-if="supported"
        type="button"
        class="btn border passkey-login"
        :disabled="busy"
        :aria-busy="pending === 'passkey'"
        aria-live="polite"
        @click="attempt('passkey')"
      >
        <i v-if="pending === 'passkey'" class="spinner" />
        <Icon v-else name="lock-key" />
        {{ pending === 'passkey' ? t('auth.verifyingPasskey') : t('auth.signInWithAPasskey') }}
      </button>
      <p class="local-hint" v-else>
        {{
          t('auth.useSystemBrowserSignWithPasskey')
        }}
      </p>
    </template>
    <template v-if="!ticket && (github || localGitHub) && (!signup || registration)">
      <button
        type="button"
        class="btn border github-login"
        :disabled="busy"
        :aria-busy="pending === 'github'"
        :aria-expanded="!github || (signup && !phone) ? githubHint : undefined"
        @click="attempt('github')"
      >
        <i v-if="pending === 'github'" class="spinner" />
        <Icon v-else name="github-logo" />
        {{ signup ? t('auth.githubRegister') : t('auth.githubLogin') }}
        <small v-if="localGitHub && !github">{{ t('auth.githubNotConfigured') }}</small>
      </button>
      <p v-if="githubHint && !github" class="local-hint" role="status">{{ t('auth.githubLocal') }}</p>
      <p v-else-if="githubHint && signup && !phone" class="local-hint" role="status">{{ t('auth.githubPhoneUnavailable') }}</p>
      <p v-else-if="signup && github" class="local-hint">{{ t('auth.githubSignupHint') }}</p>
    </template>
    <div class="auth-swap" v-if="!busy && !ticket && (registration || signup)">
      <router-link :to="mode(signup ? undefined : 'register')" class="text-link">
        {{ signup ? t('auth.backToSignIn') : t('auth.createAccount') }}
        <Icon name="arrow-right" />
      </router-link>
    </div>
  </form>
  <Dialog v-if="policy" :title="t('auth.termsAndPrivacy')" @close="policy = false"
    ><Agreement
  /></Dialog>
</template>
<style scoped>
.login-methods { display:flex; gap:24px; border-bottom:1px solid var(--edge); margin:14px 0 20px; }
.login-methods a { padding:8px 0 10px; color:var(--muted); font-size:15px; }
.login-methods a[aria-current=page] { color:var(--ink); border-bottom:2px solid currentColor; font-weight:650; margin-bottom:-1px; }
.forgot-link { font-size:13px; font-weight:500; }

.login-form p[role='alert'] {
  color: #9d3a2f;
  margin: 8px 0 0;
  font-size: 14px;
}
.login-form .local-hint {
  color: var(--muted);
  font-size: 13px;
  line-height: 1.6;
  margin: 7px 0 18px;
}
.local-password-line {
  font-size: 14px;
  font-weight: 600;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 16px;
}
.login-form .local-password-input {
  margin-top: 7px;
}
.login-form .github-login small {
  color: var(--muted);
  font-size: 12px;
  font-weight: 400;
}
.login-form .github-login,
.login-form .passkey-login {
  margin: 0 0 12px;
}
.login-form .github-login[aria-busy='true'],
.login-form .passkey-login[aria-busy='true'] {
  cursor: progress;
  opacity: 1;
}
.login-options {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 5px 16px;
  margin: 13px 0 10px;
}
.login-form .login-options .agreement-check {
  margin: 0;
}
.remember-option {
  cursor: pointer;
  white-space: nowrap;
}
.agreement-check input[aria-invalid='true'] {
  outline: 2px solid #9d3a2f;
  outline-offset: 2px;
}
</style>
