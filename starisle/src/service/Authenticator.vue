<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import qrcode from 'qrcode-generator';
import Dialog from '../components/Dialog.vue';
import { t } from '../locales';
import {
  disableTOTP,
  finishTOTP,
  newRecoveryCodes,
  startTOTP,
  type SecurityStatus,
  type TOTPSetup,
} from './account-security';
import { ApiError, leaveSession, problem, signOut } from './client';

const props = defineProps<{ status: SecurityStatus }>();
const router = useRouter();
const enabled = computed(() => props.status.totp_enabled);
const action = computed(() =>
  enabled.value ? t('auth.removeAuthenticator') : t('auth.addAuthenticator'),
);
const open = ref(false);
const busy = ref(false);
const password = ref('');
const code = ref('');
const error = ref('');
const setup = ref<TOTPSetup>();

// Feed the otpauth URI directly to a local encoder. No network QR service,
// raw HTML or remotely loaded image is involved.
const qr = computed(() => {
  if (!setup.value?.setup_uri.startsWith('otpauth://totp/')) return;
  const matrix = qrcode(0, 'M');
  matrix.addData(setup.value.setup_uri);
  matrix.make();
  const n = matrix.getModuleCount();
  let path = '';
  for (let y = 0; y < n; y++)
    for (let x = 0; x < n; x++)
      if (matrix.isDark(y, x)) path += `M${x} ${y}h1v1h-1z`;
  return { path, viewBox: `-4 -4 ${n + 8} ${n + 8}` };
});
function close() {
  if (busy.value) return;
  setup.value = undefined;
  password.value = code.value = error.value = '';
  open.value = false;
}
async function submit() {
  if (busy.value) return;
  busy.value = true;
  error.value = '';
  try {
    if (enabled.value) {
      await disableTOTP({ password: password.value, code: code.value.trim() });
      signOut();
    } else if (!setup.value) {
      setup.value = await startTOTP(password.value);
    } else {
      const result = await finishTOTP(setup.value.ticket, code.value.trim());
      setup.value = undefined;
      newRecoveryCodes.value = result.recovery_codes;
      leaveSession();
      await router.replace('/login');
    }
  } catch (e) {
    if (setup.value) {
      // Enrollment tickets are consumed even when the first code is wrong.
      setup.value = undefined;
      error.value = t('auth.setupRetry');
    } else if (e instanceof ApiError && e.code === 23201) {
      error.value = t('auth.invalidProof');
    } else error.value = problem(e);
  } finally {
    password.value = code.value = '';
    busy.value = false;
  }
}
</script>

<template>
  <section class="setting-row authenticator" v-if="status.totp_available || enabled">
    <div class="spread auth-heading">
      <h2>{{ t('auth.authenticator') }}</h2>
      <button type="button" class="btn border" v-if="status.totp_available" @click="open = true">
        {{ action }}
      </button>
    </div>
    <p class="muted">{{ !status.totp_available ? t('auth.authenticatorUnavailable') : enabled ? t('auth.factorOn') : t('auth.factorOff') }}</p>
    <Dialog v-if="open" :title="action" @close="close">
      <form class="factor-form" @submit.prevent="submit">
        <template v-if="setup">
          <p>{{ t('auth.authenticatorScan') }}</p>
          <svg v-if="qr" class="factor-qr" role="img" :aria-label="t('auth.addAuthenticator')"
            :viewBox="qr.viewBox" shape-rendering="crispEdges">
            <path :d="qr.path" fill="#101620" />
          </svg>
          <details>
            <summary>{{ t('auth.manualSetup') }}</summary>
            <code>{{ setup.secret }}</code>
          </details>
          <label class="field">{{ t('auth.oneTimeCode') }}
            <input v-model="code" name="enroll-code" required maxlength="6" pattern="[0-9]{6}"
              inputmode="numeric" autocomplete="one-time-code" :disabled="busy" />
          </label>
        </template>
        <template v-else>
          <p>{{ enabled ? t('auth.disableWarning') : t('auth.enrollWarning') }}</p>
          <label class="field">{{ t('auth.currentPassword') }}
            <input v-model="password" name="current-password" type="password" required maxlength="128"
              autocomplete="current-password" :disabled="busy" />
          </label>
          <label v-if="enabled" class="field">{{ t('auth.oneTimeOrRecoveryCode') }}
            <input v-model="code" name="disable-code" required maxlength="40" autocomplete="one-time-code" :disabled="busy" />
          </label>
        </template>
        <p role="alert" v-if="error">{{ error }}</p>
        <div class="actions">
          <button class="btn border" type="button" :disabled="busy" @click="close">{{ t('common.cancel') }}</button>
          <button class="btn primary" :disabled="busy">
            <i class="spinner" v-if="busy" />{{ setup || enabled ? action : t('auth.showSetup') }}
          </button>
        </div>
      </form>
    </Dialog>
  </section>
</template>

<style scoped>
.auth-heading { gap:10px; flex-wrap:wrap; margin-bottom:9px; }
.factor-form p, .authenticator > p { font-size:14px; color:var(--muted); line-height:1.75; }
.factor-qr { display:block; width:min(100%,214px); height:auto; margin:12px auto; background:white; }
details { color:var(--link); font-size:14px; }
summary { cursor:pointer; }
details code { display:block; user-select:all; margin-top:7px; overflow-wrap:anywhere; }
.factor-form .actions { margin-top:22px; justify-content:flex-end; }
.factor-form p[role=alert] { color:#9d3a2f; margin-top:10px; }
</style>
