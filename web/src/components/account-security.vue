<template>
    <n-card v-if="showCard" :title="t('security.title')" size="small" class="security-card">
        <div class="security-fields">
            <template v-if="recoveryCodes.length">
                <n-alert type="warning">{{ t('security.recoveryHelp') }}</n-alert>
                <ul class="codes">
                    <li v-for="code in recoveryCodes" :key="code"><code>{{ code }}</code></li>
                </ul>
                <n-button type="primary" @click="signInAgain">{{ t('security.recoverySaved') }}</n-button>
            </template>
            <template v-else-if="state">
                <n-alert v-if="state.totp_enabled && !state.totp_available" type="warning">
                    {{ t('security.notAvailable') }}
                </n-alert>
                <span>{{ t(state.totp_enabled ? 'security.totpOn' : 'security.totpOff') }}</span>
                <p v-if="state.passkey_available && !passkeySupported">{{ t('security.passkeyUnsupported') }}</p>
                <n-space v-if="!operation">
                    <n-button v-if="state.passkey_available && passkeySupported" @click="choose('add')">
                        {{ t('security.addPasskey') }}
                    </n-button>
                    <n-button v-if="state.totp_available" @click="choose(state.totp_enabled ? 'disable' : 'enable')">
                        {{ t(state.totp_enabled ? 'security.disable' : 'security.enable') }}
                    </n-button>
                </n-space>
                <ul v-if="state.passkeys.length" class="passkeys">
                    <li v-for="key in state.passkeys" :key="key.id">
                        <span>{{ key.label }}</span>
                        <n-button v-if="!operation" text @click="choose('remove', key.id)">
                            {{ t('security.removePasskey') }}
                        </n-button>
                    </li>
                </ul>
                <template v-if="setup">
                    <p>{{ t('security.setupHelp') }}</p>
                    <code class="setup-code">{{ setup.secret }}</code>
                    <n-input v-model:value="enrollCode" :placeholder="t('security.code')"
                        :input-props="{ inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('security.code') }"
                        :disabled="busy" :maxlength="6" @keyup.enter.prevent="submitSetup" />
                    <n-space>
                        <n-button type="primary" :loading="busy" :disabled="enrollCode.length !== 6" @click="submitSetup">
                            {{ t('security.verify') }}
                        </n-button>
                        <n-button :disabled="busy" @click="clear">{{ t('security.cancel') }}</n-button>
                    </n-space>
                </template>
                <template v-else-if="operation">
                    <span>{{ t(operationLabel) }}</span>
                    <n-input v-if="operation === 'add'" v-model:value="label" :placeholder="t('security.label')"
                        :input-props="{ 'aria-label': t('security.label') }" :maxlength="64" :disabled="busy" />
                    <n-input v-model:value="password" type="password" :placeholder="t('security.password')"
                        :input-props="{ autocomplete: 'current-password', 'aria-label': t('security.password') }" :disabled="busy" />
                    <n-input v-if="state.totp_enabled" v-model:value="proofCode" :placeholder="t('security.code')"
                        :input-props="{ autocomplete: 'one-time-code', 'aria-label': t('security.code') }" :maxlength="40" :disabled="busy" />
                    <n-space>
                        <n-button type="primary" :disabled="!canSubmit" :loading="busy" @click="submit">
                            {{ t('security.confirm') }}
                        </n-button>
                        <n-button :disabled="busy" @click="clear">{{ t('security.cancel') }}</n-button>
                    </n-space>
                </template>
            </template>
        </div>
    </n-card>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import {
  addPasskey, disableTOTP, finishTOTP, removePasskey, securityStatus, startTOTP,
  supportsPasskeys, type SecurityStatus, type TOTPSetup,
} from '@/utils/account-security';

type Operation = 'add' | 'remove' | 'enable' | 'disable';
const { t } = useI18n();
const main = useStoreMain();
const user = useStoreUser();
const router = useRouter();
const state = ref<SecurityStatus>();
const operation = ref<Operation>();
const passkeySupported = supportsPasskeys();
const selected = ref('');
const label = ref('');
const password = ref('');
const proofCode = ref('');
const enrollCode = ref('');
const busy = ref(false);
const setup = ref<TOTPSetup>();
const recoveryCodes = ref<string[]>([]);
const showCard = computed(() => !!state.value && (state.value.passkey_available
    || state.value.totp_available || state.value.totp_enabled || state.value.passkeys.length > 0));
const canSubmit = computed(() => !!password.value && (!state.value?.totp_enabled || !!proofCode.value.trim())
    && (operation.value !== 'add' || !!label.value.trim()));
const operationLabel = computed(() => ({
  add: 'security.addPasskey', remove: 'security.removePasskey',
  enable: 'security.enable', disable: 'security.disable',
})[operation.value ?? 'add']);

async function refresh() {
  try { state.value = await securityStatus(); } catch { /* Request layer reports failure. */ }
}
onMounted(refresh);
function clear() {
  operation.value = undefined;
  selected.value = '';
  label.value = '';
  password.value = '';
  proofCode.value = '';
  enrollCode.value = '';
  setup.value = undefined;
}
function choose(action: Operation, id = '') {
  clear();
  operation.value = action;
  selected.value = id;
}
async function signInAgain() {
  recoveryCodes.value = [];
  clear();
  user.userLogout();
  await router.push({ name: 'home' });
  main.triggerAuthKey('signin');
  main.triggerAuth(true);
}
async function submit() {
  if (busy.value || !canSubmit.value) return;
  const proof = { password: password.value, code: proofCode.value.trim() };
  busy.value = true;
  try {
    if (operation.value === 'enable') {
      setup.value = await startTOTP(proof.password);
      password.value = '';
    } else if (operation.value === 'add') {
      await addPasskey(label.value.trim(), proof);
      clear();
      await refresh();
      window.$message.success(t('security.passkeyAdded'));
    } else if (operation.value === 'remove') {
      await removePasskey(selected.value, proof);
      await signInAgain();
    } else if (operation.value === 'disable') {
      await disableTOTP(proof);
      await signInAgain();
    }
  } catch (error) {
    if (error instanceof DOMException && error.name !== 'NotAllowedError' && error.name !== 'AbortError') {
      window.$message.error(t('security.passkeyError'));
    }
  } finally {
    password.value = '';
    proofCode.value = '';
    busy.value = false;
  }
}
async function submitSetup() {
  if (busy.value || !setup.value || enrollCode.value.length !== 6) return;
  busy.value = true;
  try {
    const result = await finishTOTP(setup.value.ticket, enrollCode.value);
    recoveryCodes.value = result.recovery_codes;
  } catch { /* Retry from a fresh enrollment; tickets are single-use. */ }
  finally {
    clear();
    busy.value = false;
  }
}
</script>

<style scoped>
.security-card { margin-bottom: 12px; }
.security-fields { display: grid; gap: 12px; }
.passkeys, .codes { margin: 0; padding-inline-start: 22px; }
.passkeys li { margin-block: 4px; overflow-wrap: anywhere; }
.passkeys button { margin-inline-start: 8px; }
.setup-code { overflow-wrap: anywhere; user-select: all; }
</style>
