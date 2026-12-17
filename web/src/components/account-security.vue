<template>
  <div class="set-stack">
    <!-- Recovery codes: shown once, so they replace everything else until saved. -->
    <section v-if="recoveryCodes.length" class="sec-state is-on sec-codes">
      <h3>{{ t('security.recoveryTitle') }}</h3>
      <p>{{ t('security.recoveryHelp') }}</p>
      <ol>
        <li v-for="code in recoveryCodes" :key="code"><code>{{ code }}</code></li>
      </ol>
      <div class="sec-actions">
        <SButton variant="prominent" size="lg" @click="signInAgain">{{ t('security.recoverySaved') }}</SButton>
        <SButton variant="gray" size="lg" @click="copyText(recoveryCodes.join('\n'), 'codes')">
          <i-ph-check-bold v-if="copied === 'codes'" /><i-ph-copy-bold v-else />{{ t(copied === 'codes' ? 'security.copied' : 'security.copyAll') }}
        </SButton>
        <SButton variant="gray" size="lg" @click="downloadCodes"><i-ph-download-simple-bold />{{ t('security.downloadCodes') }}</SButton>
      </div>
    </section>

    <template v-else-if="state">
      <template v-if="section === 'totp'">
        <section class="sec-state" :class="{ 'is-on': state.totp_enabled }">
          <h3>{{ t(state.totp_enabled ? 'settingsPage.on' : 'settingsPage.off') }}</h3>
          <p>{{ t('security.totpAbout') }}</p>
          <div v-if="state.totp_available && !state.totp_enabled" class="sec-actions"><SButton variant="prominent" size="lg" class="set-main" @click="choose('enable')">{{ t('security.enable') }}</SButton></div>
        </section>
        <SNotice v-if="!state.totp_available" tone="orange">{{ t('security.notAvailable') }}</SNotice>
        <SList v-else-if="state.totp_enabled" :footer="t('security.signOutNote')">
          <SListRow button danger :chevron="false" :title="t('security.disable')" @click="choose('disable')" />
        </SList>
      </template>

      <template v-else>
        <SNotice v-if="!state.passkey_available" tone="orange">{{ t('settingsPage.passkeyUnavailable') }}</SNotice>
        <SNotice v-else-if="!passkeySupported" tone="blue">{{ t('security.passkeyUnsupported') }}</SNotice>
        <div v-if="state.passkeys.length" class="sec-keys">
          <ul class="sec-key-list" :aria-label="t('security.passkeyList')">
            <li v-for="key in state.passkeys" :key="key.id">
              <div><h3>{{ key.label }}</h3><p>{{ keyDates(key) }}</p></div>
              <SButton v-if="state.passkey_available" variant="plain" tone="danger" :aria-label="`${t('security.removePasskey')} ${key.label}`" @click="choose('remove', key.id)">{{ t('security.remove') }}</SButton>
            </li>
          </ul>
          <p v-if="state.passkey_available" class="set-hint">{{ t('security.removeNote') }}</p>
        </div>
        <section v-else-if="state.passkey_available" class="sec-state">
          <h3>{{ t('settingsPage.noPasskeys') }}</h3>
          <p>{{ t('security.passkeyAbout') }}</p>
        </section>
        <SButton v-if="state.passkey_available && passkeySupported" variant="prominent" size="lg" class="set-main" @click="choose('add')"><i-ph-plus-bold />{{ t('security.addPasskey') }}</SButton>
      </template>
    </template>

    <div v-else-if="loadingStatus" class="sec-state" role="status" :aria-label="t('settingsPage.loading')">
      <SSkeleton width="46%" :height="52" /><SSkeleton width="72%" :height="18" />
    </div>
    <SNotice v-else tone="orange">
      {{ t('security.loadFailed') }}
      <template #action><SButton size="sm" variant="plain" @click="refresh">{{ t('common.retry') }}</SButton></template>
    </SNotice>

    <!-- Every change is confirmed with the account password, in one sheet. -->
    <SSheet :show="!!operation || !!setup" :title="t(view.setup ? 'security.setupTitle' : viewLabel)" :width="440" :closable="!busy" :mask-closable="!busy && !setup" @update:show="clear" @after-leave="view = {}">
      <form v-if="view.setup" class="set-form" @submit.prevent="submitSetup">
        <ol class="sec-steps">
          <li>
            <p>{{ t('security.setupAdd') }}</p>
            <div class="sec-secret">
              <code class="setup-code" :aria-label="t('security.secret')"><span v-for="(part, i) in secretParts" :key="i">{{ part }}</span></code>
              <SButton icon variant="gray" :aria-label="t('security.copySecret')" @click="copyText(view.setup.secret, 'secret')"><i-ph-check-bold v-if="copied === 'secret'" /><i-ph-copy-bold v-else /></SButton>
            </div>
            <a v-if="view.setup.setup_uri" class="sec-open tide-link" :href="view.setup.setup_uri">{{ t('security.openAuthenticator') }}</a>
          </li>
          <li>
            <p>{{ t('security.setupVerify') }}</p>
            <SInput
              v-model:value="enrollCode" class="sec-otp" size="lg" :disabled="busy" :maxlength="6"
              :input-props="{ inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('security.setupCode') }"
            />
          </li>
        </ol>
        <SButton type="submit" variant="prominent" size="lg" block :loading="busy" :disabled="enrollCode.length !== 6">{{ t('security.verify') }}</SButton>
      </form>
      <form v-else-if="view.operation" class="set-form" @submit.prevent="submit">
        <p v-if="view.operation === 'remove'" class="set-note">{{ t('security.removeConfirm', { name: view.name }) }}</p>
        <p v-else-if="view.operation === 'disable'" class="set-note">{{ t('security.disableConfirm') }}</p>
        <SField v-if="view.operation === 'add'" :label="t('security.label')" :hint="t('security.labelHint')">
          <SInput v-model:value="label" size="lg" :input-props="{ 'aria-label': t('security.label') }" :maxlength="64" :disabled="busy" />
        </SField>
        <SField :label="t('security.password')">
          <SInput v-model:value="password" size="lg" type="password" :input-props="{ autocomplete: 'current-password', 'aria-label': t('security.password') }" :disabled="busy" />
        </SField>
        <SField v-if="state?.totp_enabled" :label="t('security.code')">
          <SInput v-model:value="proofCode" size="lg" :input-props="{ autocomplete: 'one-time-code', 'aria-label': t('security.code') }" :maxlength="40" :disabled="busy" />
        </SField>
        <SButton type="submit" variant="prominent" size="lg" block :tone="view.operation === 'remove' || view.operation === 'disable' ? 'danger' : 'accent'" :disabled="!canSubmit" :loading="busy">
          {{ t(view.operation === 'remove' || view.operation === 'disable' ? viewLabel : 'security.next') }}
        </SButton>
      </form>
    </SSheet>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import copy from 'copy-to-clipboard';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import {
  addPasskey, disableTOTP, finishTOTP, removePasskey, securityStatus, startTOTP,
  supportsPasskeys, type Passkey, type SecurityStatus, type TOTPSetup,
} from '@/utils/account-security';

type Operation = 'add' | 'remove' | 'enable' | 'disable';
defineProps<{ section: 'passkeys' | 'totp' }>();
/** `secret`: one-time recovery codes are on screen and would be lost by leaving. */
const emit = defineEmits<{ working: [value: boolean]; secret: [value: boolean] }>();
const { t, locale } = useI18n();
const main = useStoreMain();
const user = useStoreUser();
const router = useRouter();
const state = defineModel<SecurityStatus>('status');
const loadingStatus = ref(true);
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
const copied = ref('');
let copiedTimer = 0;
watch(busy, value => emit('working', value));
watch(() => recoveryCodes.value.length > 0, value => emit('secret', value), { flush: 'sync' });
const canSubmit = computed(() => !!password.value && (!state.value?.totp_enabled || !!proofCode.value.trim())
    && (operation.value !== 'add' || !!label.value.trim()));
// What the sheet shows; it outlives `operation` until the closing animation ends.
const view = ref<{ operation?: Operation; setup?: TOTPSetup; name?: string }>({});
watch([operation, setup], ([action, enrollment]) => {
  if (!action && !enrollment) return;
  view.value = { operation: action, setup: enrollment, name: state.value?.passkeys.find(key => key.id === selected.value)?.label };
});
const viewLabel = computed(() => ({
  add: 'security.addPasskey', remove: 'security.removePasskey',
  enable: 'security.enable', disable: 'security.disable',
})[view.value.operation ?? 'add']);
const secretParts = computed(() => view.value.setup?.secret.match(/.{1,4}/g) ?? []);

async function refresh() {
  loadingStatus.value = true;
  try { state.value = await securityStatus(); } catch { /* Request layer reports failure. */ }
  finally { loadingStatus.value = false; }
}
onMounted(refresh);
onBeforeUnmount(() => window.clearTimeout(copiedTimer));

function formatDate(value?: string) {
  const date = value ? new Date(value) : undefined;
  return date && date.getFullYear() > 2000 ? new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium' }).format(date) : '';
}
function keyDates(key: Passkey) {
  const created = formatDate(key.created_at);
  const used = formatDate(key.last_used_at);
  return [created && t('security.addedOn', { date: created }), used ? t('security.usedOn', { date: used }) : t('security.neverUsed')].filter(Boolean).join(' · ');
}
function copyText(text: string, what: string) {
  if (!copy(text)) return;
  copied.value = what;
  window.clearTimeout(copiedTimer);
  copiedTimer = window.setTimeout(() => { copied.value = ''; }, 2000);
}
function downloadCodes() {
  const url = URL.createObjectURL(new Blob([`${recoveryCodes.value.join('\n')}\n`], { type: 'text/plain' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = 'starisle-recovery-codes.txt';
  link.click();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}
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
    if (error instanceof DOMException && error.name !== 'AbortError') {
      window.$message.error(t(error.name === 'NotAllowedError' ? 'settingsPage.passkeyNotCompleted' : 'security.passkeyError'));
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

<style>
/* The state of a thing, said plainly. When it is on, the plane is full. */
.sec-state { display: grid; justify-items: start; gap: 8px; padding: 26px 0 0; border-top: 1px solid var(--label); transition: background-size 900ms var(--tide); }
.sec-state.is-on { padding: clamp(22px, 4cqi, 32px); border: 0; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 100% no-repeat; animation: sec-fill 900ms var(--tide); }
@keyframes sec-fill { from { background-size: 100% 0%; } }
.sec-state h3 { font: 700 1.625rem / 1.25 var(--font-display); letter-spacing: -0.025em; overflow-wrap: anywhere; }
.sec-state p { max-width: 34em; color: var(--label-2); font: var(--text-body); text-wrap: pretty; } .sec-state.is-on p { color: var(--label); }
.sec-actions { display: flex; flex-wrap: wrap; gap: 10px; width: 100%; margin-top: 14px; }
.sec-state.is-on .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); } .sec-state.is-on .s-btn.is-prominent { --accent: var(--surface); }

.sec-key-list { margin: 0; padding: 0; border-top: 1px solid var(--label); list-style: none; } .sec-key-list li { display: flex; align-items: center; justify-content: space-between; gap: 20px; padding: 22px 0; border-bottom: 1px solid var(--line); } .sec-key-list div { min-width: 0; }
.sec-key-list h3 { font: 600 1.25rem / 1.35 var(--font-display); letter-spacing: -0.015em; overflow-wrap: anywhere; } .sec-key-list p { margin-top: 6px; color: var(--label-2); font: var(--text-callout); } .sec-keys > .set-hint { margin-top: 14px; }

.sec-codes ol { display: grid; width: 100%; gap: 0 clamp(16px, 4cqi, 40px); grid-template-columns: repeat(2, minmax(0, 1fr)); margin: 12px 0 0; padding: 0; border-top: 1px solid var(--label); list-style: none; } .sec-codes li { min-width: 0; padding: 12px 0; border-bottom: 1px solid var(--line-strong); }
.sec-codes code { font: 600 clamp(0.875rem, 2.8cqi, 1.125rem) / 1.4 var(--font-mono); user-select: all; -webkit-user-select: all; }

.sec-steps { display: grid; gap: 34px; margin: 0; padding: 0; list-style: none; }
.sec-steps li { min-width: 0; } .sec-steps p { margin-bottom: 14px; font: var(--text-body); }
.sec-secret { display: flex; align-items: flex-start; gap: 12px; padding: 18px; background: var(--accent); }
.setup-code { display: flex; flex: 1; flex-wrap: wrap; gap: 2px 0.7em; min-width: 0; font: 600 1.25rem / 1.5 var(--font-mono); user-select: all; -webkit-user-select: all; }
.sec-open { display: inline-block; margin-top: 14px; padding: 6px 0; font: 600 1rem / 1.5 var(--font); }
.s-input input.sec-otp { font: 600 1.75rem / 1.3 var(--font-mono); letter-spacing: 0.24em; } .s-input:has(> .sec-otp) { min-height: 72px; }
@media (max-width: 821px) { .sec-state.is-on { margin-inline: calc(var(--gutter) * -1); padding: 26px var(--gutter) 30px; } .sec-actions .s-btn { flex: 1 1 auto; } }
</style>
