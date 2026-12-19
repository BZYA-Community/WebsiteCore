<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
import Authenticator from './Authenticator.vue';
import { signOut, problem } from './client';
import {
  securityStatus,
  removePasskey,
  addPasskey,
  passkeyProblem,
  supportsPasskeys,
  type SecurityStatus,
  type Passkey,
} from './account-security';

const status = ref<SecurityStatus>();
const supported = supportsPasskeys();
const open = ref(false),
  busy = ref(false),
  selected = ref<Passkey>();
const label = ref(''),
  password = ref(''),
  code = ref(''),
  error = ref(''),
  fetchError = ref('');
const date = (v: string) => new Date(v).toLocaleDateString(t('common.enGb'));
async function load() {
  fetchError.value = '';
  try {
    status.value = await securityStatus();
  } catch (e) {
    fetchError.value = problem(e);
  }
}
onMounted(load);
function close() {
  if (busy.value) return;
  open.value = false;
  selected.value = undefined;
  password.value = code.value = label.value = error.value = '';
}
function choose(key?: Passkey) {
  close();
  selected.value = key;
  open.value = true;
}
async function save() {
  if (busy.value || !password.value || (!selected.value && !label.value.trim()))
    return;
  busy.value = true;
  error.value = '';
  const proof = { password: password.value, code: code.value.trim() };
  try {
    if (selected.value) {
      await removePasskey(selected.value.id, proof);
      signOut();
      return;
    }
    await addPasskey(label.value.trim(), proof);
    open.value = false;
    notify(t('auth.passkeyAdded'));
    await load();
  } catch (e) {
    error.value = passkeyProblem(e) || problem(e);
  } finally {
    busy.value = false;
    password.value = code.value = '';
  }
}
</script>
<template>
  <Authenticator v-if="status" :status="status" />
  <section
    class="setting-row passkey-settings"
    v-if="status?.passkey_available || status?.passkeys?.length || fetchError"
  >
    <div class="spread heading">
      <h2>{{ t('auth.passkeys') }}</h2>
      <button
        v-if="supported && status?.passkey_available"
        type="button"
        class="btn border add-key"
        @click="choose()"
      >
        <Icon name="plus" />{{ t('auth.addPasskey') }}
      </button>
    </div>
    <p v-if="fetchError" role="alert">
      {{ fetchError }} <button class="text-link" @click="load">{{ t('common.retry') }}</button>
    </p>
    <p class="muted" v-else-if="!supported">
      {{ t('auth.useSystemBrowserWithPasskeySupport') }}
    </p>
    <p class="muted" v-else>
      {{
        t('auth.signWithFingerprintFaceDevicePinOr')
      }}
    </p>
    <ul class="credentials" v-if="status?.passkeys.length">
      <li v-for="item in status.passkeys" :key="item.id" class="spread">
        <div class="row">
          <Icon name="lock-key" />
          <div>
            <strong>{{ item.label }}</strong>
            <small>{{
              item.last_used_at
                ? t('auth.lastUsed') + ' · ' + date(item.last_used_at)
                : t('auth.added') + ' · ' + date(item.created_at)
            }}</small>
          </div>
        </div>
        <button v-if="status.passkey_available" class="text-link remove-key" @click="choose(item)">
          {{ t('common.remove') }}
        </button>
      </li>
    </ul>
  </section>
  <Dialog
    v-if="open"
    :title="selected ? t('auth.removePasskey') : t('auth.addPasskey')"
    @close="close"
  >
    <form class="passkey-form" @submit.prevent="save">
      <p v-if="selected">
        {{
          t('auth.removingNameSignsYouOutOnAll', { name: selected.label })
        }}
      </p>
      <label class="field" v-else
        >{{ t('auth.passkeyName') }}
        <input
          v-model="label"
          name="keyLabel"
          maxlength="64"
          :placeholder="t('auth.eGMyLaptop')"
          required
          :disabled="busy"
        />
      </label>
      <label class="field"
        >{{ t('auth.currentPassword') }}
        <input
          name="password"
          type="password"
          v-model="password"
          required
          autocomplete="current-password"
          :disabled="busy"
        />
      </label>
      <label v-if="status?.totp_enabled" class="field"
        >{{ t('auth.oneTimeOrRecoveryCode') }}
        <input
          name="code"
          v-model="code"
          autocomplete="one-time-code"
          required
          maxlength="40"
          :disabled="busy"
        />
      </label>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="actions">
        <button type="button" :disabled="busy" class="btn border" @click="close">
          {{ t('common.cancel') }}
        </button>
        <button class="btn primary" :disabled="busy || !password || (!selected && !label.trim())">
          <i class="spinner" v-if="busy" />{{ selected ? t('auth.remove') : t('common.continue') }}
        </button>
      </div>
    </form>
  </Dialog>
</template>
<style scoped>
.heading {
  flex-wrap: wrap;
  gap: 10px;
}
.passkey-settings .heading h2 {
  margin: 0;
}
.passkey-settings p {
  margin: 8px 0 0;
  font-size: 14px;
  line-height: 1.7;
}
.credentials {
  padding: 0;
  list-style: none;
  margin: 16px 0 0;
}
.credentials li {
  border-top: 1px solid var(--line);
  padding: 14px 0;
  gap: 14px;
}
.credentials .row {
  min-width: 0;
  gap: 12px;
  overflow-wrap: anywhere;
}
.credentials small {
  display: block;
  color: var(--muted);
  margin-top: 3px;
}
.remove-key {
  flex-shrink: 0;
}
.passkey-form .actions {
  justify-content: flex-end;
  margin-top: 16px;
}
.passkey-form [role='alert'] {
  color: #9d3a2f;
  margin-top: 8px;
}
</style>
