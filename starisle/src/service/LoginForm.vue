<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '../state'
import { api, enter, problem } from './client'
import { withWriteCaptcha, getSite } from './write-captcha'
import {
  supportsPasskeys,
  startPasskeyLogin,
  loginWithPasskey,
  finishTwoFactor,
  passkeyProblem,
  type LoginResult,
} from './account-security'
import Dialog from '../components/Dialog.vue'
import Agreement from '../components/Agreement.vue'

const route = useRoute()
const signup = computed(() => route.query.mode === 'register')
const emit = defineEmits<{ busy: [value: boolean] }>()
const username = ref(''),
  password = ref(''),
  code = ref(''),
  ticket = ref(''),
  error = ref('')
const accepted = ref(false),
  guardian = ref(false),
  age = ref(''),
  policy = ref(false),
  busy = ref(false)
const registration = ref<boolean>()
const passkey = ref(false),
  supported = supportsPasskeys()
const mode = (value?: string) => ({ path: '/login', query: { next: route.query.next, mode: value } })
onMounted(async () => {
  try {
    const profile = await getSite()
    registration.value = profile.allow_user_register
    passkey.value = !!profile.passkey_available
  } catch (e) {
    error.value = problem(e)
  }
})
watch(
  () => route.query.mode,
  () => {
    password.value = code.value = ticket.value = error.value = age.value = ''
    guardian.value = false
    if (signup.value) accepted.value = false
  },
)
watch(age, () => {
  guardian.value = false
})
async function attempt(useKey = false) {
  if (
    busy.value ||
    !accepted.value ||
    (signup.value && (!age.value || (age.value !== 'adult' && !guardian.value)))
  )
    return
  error.value = ''
  busy.value = true
  emit('busy', true)
  try {
    let result: LoginResult
    if (ticket.value) {
      result = await finishTwoFactor(ticket.value, code.value.trim())
    } else if (useKey) {
      const options = await withWriteCaptcha('login', (proof) => startPasskeyLogin(proof))
      result = await loginWithPasskey(options)
    } else {
      const account = { username: username.value.trim(), password: password.value }
      const action = signup.value ? 'register' : 'login'
      result = await withWriteCaptcha(action, (proof) =>
        api<LoginResult>('auth/' + action, { ...account, captcha_verify_param: proof }),
      )
    }
    password.value = ''
    if (result?.two_factor_ticket) {
      ticket.value = result.two_factor_ticket
      return
    }
    if (!result?.token) {
      error.value = t('请使用注册的账号登录。', 'Please sign in with your registered account.')
      return
    }
    await enter(result.token, String(route.query.next || '/home'))
  } catch (e) {
    error.value = passkeyProblem(e) || problem(e)
    code.value = ''
  } finally {
    busy.value = false
    emit('busy', false)
  }
}
</script>
<template>
  <form class="login-form enter" @submit.prevent="attempt()">
    <div class="eyebrow">
      STARISLE &nbsp; / &nbsp; {{ t('社区账号', 'COMMUNITY') }}
    </div>
    <h1>
      {{
        ticket
          ? t('两步验证', 'Two-step verification')
          : signup
            ? t('加入星屿', 'Join Starisle')
              : t('欢迎来到星屿', 'Welcome to Starisle')
      }}
    </h1>
    <template v-if="ticket">
      <label class="field"
        >{{ t('动态验证码', 'One-time code') }}
        <input v-model="code" autocomplete="one-time-code" inputmode="numeric" maxlength="40" required />
      </label>
      <button type="button" class="text-link" @click="ticket = code = ''" :disabled="busy">
        {{ t('返回密码登录', 'Use password') }}
      </button>
    </template>
    <template v-else>
      <label class="field"
        >{{ t('用户名', 'Username') }}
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
          t('密码', 'Password')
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
          >{{ t('年龄范围', 'Age group') }}
          <select v-model="age" required>
            <option disabled value="">{{ t('请选择', 'Choose') }}</option>
            <option value="child">{{ t('未满 14 周岁', 'Under 14') }}</option>
            <option value="teen">{{ t('14 至 17 周岁', '14 to 17') }}</option>
            <option value="adult">{{ t('已满 18 周岁', '18 or older') }}</option>
          </select>
        </label>
        <label v-if="age && age !== 'adult'" class="agreement-check"
          ><input type="checkbox" v-model="guardian" required /><span>{{
            age === 'child'
              ? t(
                  '我是监护人，已阅读未成年人保护规则并同意陪同体验。',
                  'I am the guardian and have read the youth rules.',
                )
              : t('已和监护人一起阅读保护规则。', 'I read the rules with my guardian.')
          }}</span></label
        >
      </template>
    </template>
    <div class="agreement-check">
      <input id="accepted" type="checkbox" v-model="accepted" required :disabled="busy" />
      <div>
        <label for="accepted">{{ t('已阅读并同意', 'I agree to the ') }}</label
        ><button type="button" class="policy-link" @click="policy = true">
          {{ t('《用户协议和隐私保护规则》', 'terms and privacy notice') }}
        </button>
      </div>
    </div>
    <p role="alert" v-if="signup && registration === false">
      {{ t('社区暂未开放注册。', 'Registration is closed.') }}
    </p>
    <p v-if="error" role="alert">{{ error }}</p>
    <button class="btn large" :disabled="busy || !accepted || (signup && registration === false)">
      <i v-if="busy" class="spinner" />
      {{
        ticket
          ? t('确认登录', 'Verify')
          : signup
            ? t('注册', 'Register')
              : t('登录星屿', 'Sign in')
      }}
      <Icon v-if="!busy" name="arrow-right" />
    </button>
    <template v-if="!ticket && !signup && passkey">
      <button
        v-if="supported"
        type="button"
        class="btn border passkey-login"
        :disabled="busy || !accepted"
        @click="attempt(true)"
      >
        <Icon name="lock-key" />{{ t('使用通行密钥登录', 'Sign in with a passkey') }}
      </button>
      <p class="local-hint" v-else>
        {{
          t('此浏览器不支持通行密钥，可用系统浏览器打开。', 'Use a system browser to sign in with a passkey.')
        }}
      </p>
    </template>
    <div class="auth-swap" v-if="!busy && !ticket && (registration || signup)">
      <router-link :to="mode(signup ? undefined : 'register')" class="text-link">
        {{ signup ? t('返回登录', 'Back to sign in') : t('注册账号', 'Create account') }}
        <Icon name="arrow-right" />
      </router-link>
    </div>
  </form>
  <Dialog v-if="policy" :title="t('协议与保护', 'Terms and privacy')" @close="policy = false"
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
</style>
