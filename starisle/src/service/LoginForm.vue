<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import { t } from '../locales';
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
const signup = computed(() => route.query.mode === 'register');
const emit = defineEmits<{ busy: [value: boolean] }>();
const username = ref(''),
  password = ref(''),
  code = ref(''),
  ticket = ref(''),
  error = ref('');
const accepted = ref(false),
  guardian = ref(false),
  age = ref(''),
  policy = ref(false);
const agreement = ref<HTMLInputElement>();
const showAgreementHint = ref(false);
const pending = ref<'passkey' | 'form'>();
const busy = computed(() => !!pending.value);
const registration = ref<boolean>();
const passkey = ref(false),
  supported = supportsPasskeys();
const mode = (value?: string) => ({
  path: '/login',
  query: { next: route.query.next, mode: value },
});
onMounted(async () => {
  try {
    const profile = await getSite();
    registration.value = profile.allow_user_register;
    passkey.value = !!profile.passkey_available;
  } catch (e) {
    error.value = problem(e);
  }
});
watch(
  () => route.query.mode,
  () => {
    password.value = code.value = ticket.value = error.value = age.value = '';
    guardian.value = showAgreementHint.value = false;
    if (signup.value) accepted.value = false;
  },
);
watch(age, () => {
  guardian.value = false;
});
async function attempt(useKey = false) {
  if (busy.value) return;
  if (!accepted.value) {
    error.value = '';
    showAgreementHint.value = true;
    agreement.value?.focus();
    return;
  }
  if (
    signup.value &&
    (!age.value || (age.value !== 'adult' && !guardian.value))
  )
    return;
  error.value = '';
  pending.value = useKey ? 'passkey' : 'form';
  emit('busy', true);
  try {
    let result: LoginResult;
    if (ticket.value) {
      result = await finishTwoFactor(ticket.value, code.value.trim());
    } else if (useKey) {
      const options = await withWriteCaptcha('login', (proof) =>
        startPasskeyLogin(proof),
      );
      result = await loginWithPasskey(options);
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
    );
  } catch (e) {
    error.value = passkeyProblem(e) || problem(e);
    code.value = '';
  } finally {
    pending.value = undefined;
    emit('busy', false);
  }
}
</script>
<template>
  <form class="login-form enter" @submit.prevent="attempt()">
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
    <template v-if="ticket">
      <label class="field"
        >{{ t('auth.oneTimeCode') }}
        <input v-model="code" autocomplete="one-time-code" inputmode="numeric" maxlength="40" required />
      </label>
      <button type="button" class="text-link" @click="ticket = code = ''" :disabled="busy">
        {{ t('auth.usePassword') }}
      </button>
    </template>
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
          <select v-model="age" required>
            <option disabled value="">{{ t('common.choose') }}</option>
            <option value="child">{{ t('auth.under14') }}</option>
            <option value="teen">{{ t('auth.value14To17') }}</option>
            <option value="adult">{{ t('auth.value18OrOlder') }}</option>
          </select>
        </label>
        <label v-if="age && age !== 'adult'" class="agreement-check"
          ><input type="checkbox" v-model="guardian" required /><span>{{
            age === 'child'
              ? t('auth.iAmGuardianAndHaveReadYouth')
              : t('auth.iReadRulesWithMyGuardian')
          }}</span></label
        >
      </template>
    </template>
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
    <p v-if="showAgreementHint" id="agreement-hint" role="alert">{{ t('auth.acceptBeforePasskey') }}</p>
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
        @click="attempt(true)"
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
.login-form .passkey-login {
  margin: 0 0 12px;
}
.login-form .passkey-login[aria-busy='true'] {
  cursor: progress;
  opacity: 1;
}
.agreement-check input[aria-invalid='true'] {
  outline: 2px solid #9d3a2f;
  outline-offset: 2px;
}
</style>
