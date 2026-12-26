<script setup lang="ts">
import { ref } from 'vue';
import { en, language } from '../store';
import { t } from '../locales';
import GitHubCallback from '../service/GitHubCallback.vue';
import { onBeforeRouteLeave, useRoute } from 'vue-router';
import { newRecoveryCodes } from '../service/account-security';
import RecoveryCodes from '../service/RecoveryCodes.vue';
import LoginForm from '../service/LoginForm.vue';
import WaterWord from '../brand/water-word.vue';
import Word from '../brand/brand-word.vue';

const busy = ref(false);
const route = useRoute();
onBeforeRouteLeave(() => !newRecoveryCodes.value.length);
</script>
<template>
  <main class="login" :class="{ submitting: busy }">
    <div class="login-art">
      <Brand />
      <div class="ripple">
        <WaterWord :pale="true" :level="busy ? 1 : 0"
          ><Word
        /></WaterWord>
      </div>
    </div>
    <section class="signin">
      <div class="spread">
        <router-link v-if="!newRecoveryCodes.length" to="/" class="text-link"
          ><Icon name="arrow-left" />{{ t('auth.back') }}</router-link
        >
        <button class="action" @click="language"><Icon name="globe" />{{ en ? '中文' : 'EN' }}</button>
      </div>
      <RecoveryCodes v-if="newRecoveryCodes.length" />
      <GitHubCallback v-else-if="route.path === '/github-auth'" @busy="busy = $event" />
      <LoginForm v-else @busy="busy = $event" />
    </section>
  </main>
</template>
<style>
.login {
  display: grid;
  grid-template-columns: 1.25fr minmax(440px, 1fr);
  min-height: 100dvh;
}
.login-art {
  background: #c7d4df;
  position: relative;
  display: grid;
  place-items: center;
  overflow: hidden;
}
.login-art .brand {
  position: absolute;
  top: 32px;
  left: var(--side-pad);
}
.ripple {
  width: 66%;
  height: min(60vh, 490px);
}
.signin {
  display: flex;
  flex-direction: column;
  padding: 30px var(--side-pad) 58px;
}
.login-form {
  margin: auto;
  width: min(100%, 415px);
  padding: 24px 0;
}
.login-form h1 {
  font-size: clamp(32px, 2.8vw, 44px);
  margin: 14px 0 10px;
}
.login-form p {
  color: var(--muted);
  margin-bottom: 21px;
}
.login-form .choice {
  display: flex;
  width: 100%;
  justify-content: flex-start;
  border: 1px solid var(--edge);
  border-radius: 15px;
  margin-bottom: 14px;
  padding: 12px 18px;
  --face: 44px;
  gap: 16px;
  text-align: left;
}
.login-form .choice small {
  display: block;
  color: var(--muted);
  font-size: 13px;
  font-weight: 450;
  margin-top: 2px;
}
.login-form .choice .icon {
  margin-left: auto;
  font-size: 18px;
  color: #9ba6b2;
}
.login-form .choice[aria-pressed='true'] {
  background: #f1f5f8;
  border-color: #637f9c;
}
.login-form .choice[aria-pressed='true'] .icon {
  color: #365d83;
}
.login-form .btn {
  width: 100%;
  margin: 8px 0 13px;
}
.submitting .login-art::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  width: 100%;
  height: 4px;
  background: var(--ink);
  animation: loading 0.65s both;
}
@media (max-width: 820px) {
  .login {
    display: flex;
    flex-direction: column;
  }
  .login-art {
    height: 26svh;
    min-height: 160px;
  }
  .login-art .brand {
    top: 14px;
  }
  .ripple {
    width: 50%;
    height: 75%;
    margin-top: 28px;
  }
  .signin {
    padding: 12px var(--side-pad) 24px;
  }
  .login-form {
    padding: 22px 0;
  }
  .login-form p {
    margin-bottom: 20px;
  }
}
.login-form .code-verification {
  margin: 21px 0 17px;
}
.login-form .agreement-check {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  font-size: 13px;
  --agreement-line: 1.85em;
  line-height: var(--agreement-line);
  color: #525f70;
  margin: 13px 0 10px;
}
.agreement-check input {
  width: 16px;
  height: 16px;
  font: inherit;
  margin: calc((var(--agreement-line) - 16px) / 2) 0 0;
  flex-shrink: 0;
  cursor: pointer;
}
.agreement-check label {
  cursor: pointer;
}
.policy-link {
  line-height: inherit;
  vertical-align: baseline;
  color: #254f76;
  font-weight: 540;
}
.policy-link:hover {
  text-decoration: underline;
}
html[lang='en'] .policy-link {
  margin-right: 6px;
  text-decoration: underline;
  text-underline-offset: 3px;
}
.child-rule {
  background: var(--wash);
  padding: 10px;
  font-size: 13px;
}
.auth-swap {
  margin-bottom: 14px;
  text-align: center;
}
.login-form .auth-swap a {
  font-size: 14px;
  line-height: 2.2;
}
.login-form .byline {
  font-size: 12px;
}
.login-form .choice span:not(.art) {
  min-width: 0;
  overflow-wrap: anywhere;
}
@media (max-height: 780px) and (min-width: 821px) {
  .signin {
    padding-block: 13px;
  }
  .login-form {
    padding: 12px 0;
  }
  .login-form h1 {
    font-size: 32px;
    margin: 10px 0 5px;
  }
  .login-form .choice {
    padding: 9px 15px;
  }
  .login-form p {
    margin-bottom: 15px;
  }
  .login-form .code-verification {
    margin: 16px 0;
  }
}
@media (max-width: 820px) {
  .login-art {
    height: 21svh;
    min-height: 130px;
  }
  .signin {
    padding-top: 5px;
  }
  .login-form {
    padding-top: 16px;
  }
  .login-form h1 {
    font-size: 28px;
    margin-top: 10px;
  }
  .login-form .choice {
    --face: 38px;
    padding: 9px 14px;
    margin-bottom: 11px;
  }
  .login-form p {
    font-size: 14px;
    margin-bottom: 14px;
  }
  .login-form .agreement-check {
    font-size: 12px;
  }
  .login-form .code-verification {
    margin-block: 16px 10px;
  }
}
@media (max-width: 820px) {
  .login-art .brand .word {
    display: none;
  }
  .login-art .ripple {
    margin-top: 0;
    height: 78%;
  }
}
</style>
