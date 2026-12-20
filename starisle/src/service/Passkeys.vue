<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
import Authenticator from './Authenticator.vue';
import { signOut, problem } from './client';
import {
  securityStatus,
  removePasskey,
  renamePasskey,
  addPasskey,
  passkeyProblem,
  supportsPasskeys,
  type SecurityStatus,
  type Passkey,
} from './account-security';

type Action = 'add' | 'rename' | 'replace' | 'remove';
const action = ref<Action>('add');
const title = computed(
  () =>
    ({
      add: t('auth.addPasskey'),
      rename: t('auth.renamePasskey'),
      replace: t('auth.replacePasskey'),
      remove: t('auth.removePasskey'),
    })[action.value],
);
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
function choose(next: Action, key?: Passkey) {
  if (busy.value) return;
  close();
  action.value = next;
  selected.value = key;
  label.value = key?.label ?? '';
  open.value = true;
}
const ready = computed(
  () =>
    !busy.value &&
    !!password.value &&
    (!status.value?.totp_enabled || !!code.value.trim()) &&
    (action.value === 'remove' ||
      (!!label.value.trim() &&
        (action.value !== 'rename' ||
          label.value.trim() !== selected.value?.label))),
);
async function save() {
  if (!ready.value) return;
  busy.value = true;
  error.value = '';
  const proof = { password: password.value, code: code.value.trim() };
  try {
    const id = selected.value?.id;
    const name = label.value.trim();
    if (action.value !== 'add' && !id) return;
    if (id && action.value === 'remove') {
      await removePasskey(id, proof);
      signOut();
      return;
    }
    if (id && action.value === 'rename') {
      await renamePasskey(id, name, proof);
      notify(t('auth.passkeyRenamed'));
    } else {
      await addPasskey(name, proof, id);
      if (id) {
        signOut();
        return;
      }
      notify(t('auth.passkeyAdded'));
    }
    open.value = false;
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
        @click="choose('add')"
      >
        <Icon name="plus" />{{ t('auth.addPasskey') }}
      </button>
    </div>
    <p v-if="fetchError" role="alert">
      {{ fetchError }} <button class="text-link" @click="load">{{ t('common.retry') }}</button>
    </p>
    <p class="muted" v-else-if="!status?.passkey_available">
      {{ t('auth.passkeyEnrollmentUnavailable') }}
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
        <div class="row key-actions">
          <button type="button" class="text-link rename-key" @click="choose('rename', item)">
            {{ t('auth.rename') }}
          </button>
          <button v-if="supported && status.passkey_available" type="button" class="text-link replace-key" @click="choose('replace', item)">
            {{ t('auth.replace') }}
          </button>
          <button type="button" class="text-link remove-key" @click="choose('remove', item)">
            {{ t('common.remove') }}
          </button>
        </div>
      </li>
    </ul>
  </section>
  <Dialog
    v-if="open"
    :title="title"
    @close="close"
  >
    <form class="passkey-form" @submit.prevent="save">
      <p v-if="action === 'replace' && selected">
        {{ t('auth.replacePasskeyHint', { name: selected.label }) }}
      </p>
      <p v-if="action === 'rename'">{{ t('auth.renamePasskeyHint') }}</p>
      <p v-if="action === 'remove' && selected">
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
        <button class="btn primary" :disabled="!ready">
          <i class="spinner" v-if="busy" />{{ action === 'remove' ? t('auth.remove') : action === 'rename' ? t('common.save') : t('common.continue') }}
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
  flex-wrap: wrap;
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
.key-actions {
  flex-shrink: 0;
  margin-left: auto;
}
.passkey-form p {
  margin: 0 0 16px;
  overflow-wrap: anywhere;
  color: var(--muted);
  line-height: 1.7;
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
