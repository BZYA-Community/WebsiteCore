<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { t } from '../locales';
import { newRecoveryCodes } from './account-security';
import { signOut } from './client';

const saved = ref(false);
function finish() {
  if (!saved.value) return;
  newRecoveryCodes.value = [];
  signOut();
}
function protect(event: BeforeUnloadEvent) {
  if (!newRecoveryCodes.value.length) return;
  event.preventDefault();
  event.returnValue = true;
}
onMounted(() => window.addEventListener('beforeunload', protect));
onBeforeUnmount(() => window.removeEventListener('beforeunload', protect));
</script>
<template>
  <form class="login-form recovery-codes" @submit.prevent="finish">
    <div class="eyebrow">{{ t('auth.enrolled') }}</div>
    <h1>{{ t('auth.saveCodes') }}</h1>
    <p>{{ t('auth.recoveryCodesHelp') }}</p>
    <ul>
      <li v-for="(item, i) in newRecoveryCodes" :key="i"><code>{{ item }}</code></li>
    </ul>
    <p>{{ t('auth.authenticatorAppLabel') }} {{ t('auth.factorNextCode') }}</p>
    <label class="agreement-check"><input type="checkbox" required v-model="saved" />
      {{ t('auth.codesSaved') }}
    </label>
    <button class="btn large" :disabled="!saved">{{ t('auth.backToSignIn') }} <Icon name="arrow-right" /></button>
  </form>
</template>
<style scoped>
.recovery-codes p { font-size:15px; line-height:1.75; }
ul { display:grid; grid-template-columns:repeat(auto-fit,minmax(142px,1fr)); gap:12px; padding:18px; border:1px solid var(--edge); border-radius:14px; background:var(--wash); list-style:none; }
code { font-size:14px; user-select:all; overflow-wrap:anywhere; }
</style>
