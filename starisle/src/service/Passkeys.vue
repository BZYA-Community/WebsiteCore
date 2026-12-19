<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { notify, t } from '../state'
import Dialog from '../components/Dialog.vue'
import { signOut, problem } from './client'
import {
  securityStatus,
  removePasskey,
  addPasskey,
  passkeyProblem,
  supportsPasskeys,
  type SecurityStatus,
  type Passkey,
} from './account-security'

const status = ref<SecurityStatus>()
const supported = supportsPasskeys()
const open = ref(false),
  busy = ref(false),
  selected = ref<Passkey>()
const label = ref(''),
  password = ref(''),
  code = ref(''),
  error = ref(''),
  fetchError = ref('')
const date = (v: string) => new Date(v).toLocaleDateString(t('zh-CN', 'en-GB'))
async function load() {
  fetchError.value = ''
  try {
    status.value = await securityStatus()
  } catch (e) {
    fetchError.value = problem(e)
  }
}
onMounted(load)
function close() {
  if (busy.value) return
  open.value = false
  selected.value = undefined
  password.value = code.value = label.value = error.value = ''
}
function choose(key?: Passkey) {
  close()
  selected.value = key
  open.value = true
}
async function save() {
  if (busy.value || !password.value || (!selected.value && !label.value.trim())) return
  busy.value = true
  error.value = ''
  const proof = { password: password.value, code: code.value.trim() }
  try {
    if (selected.value) {
      await removePasskey(selected.value.id, proof)
      signOut()
      return
    }
    await addPasskey(label.value.trim(), proof)
    open.value = false
    notify(t('通行密钥已添加', 'Passkey added'))
    await load()
  } catch (e) {
    error.value = passkeyProblem(e) || problem(e)
  } finally {
    busy.value = false
    password.value = code.value = ''
  }
}
</script>
<template>
  <section
    class="setting-row passkey-settings"
    v-if="status?.passkey_available || status?.passkeys?.length || fetchError"
  >
    <div class="spread heading">
      <h2>{{ t('通行密钥', 'Passkeys') }}</h2>
      <button
        v-if="supported && status?.passkey_available"
        type="button"
        class="btn border add-key"
        @click="choose()"
      >
        <Icon name="plus" />{{ t('添加通行密钥', 'Add passkey') }}
      </button>
    </div>
    <p v-if="fetchError" role="alert">
      {{ fetchError }} <button class="text-link" @click="load">{{ t('重试', 'Retry') }}</button>
    </p>
    <p class="muted" v-else-if="!supported">
      {{ t('请使用支持通行密钥的系统浏览器。', 'Use a system browser with passkey support.') }}
    </p>
    <p class="muted" v-else>
      {{
        t(
          '使用指纹、面容、设备 PIN 或安全密钥登录。',
          'Sign in with your fingerprint, face, device PIN or security key.',
        )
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
                ? t('上次使用', 'Last used') + ' · ' + date(item.last_used_at)
                : t('添加于', 'Added') + ' · ' + date(item.created_at)
            }}</small>
          </div>
        </div>
        <button v-if="status.passkey_available" class="text-link remove-key" @click="choose(item)">
          {{ t('移除', 'Remove') }}
        </button>
      </li>
    </ul>
  </section>
  <Dialog
    v-if="open"
    :title="selected ? t('移除通行密钥', 'Remove passkey') : t('添加通行密钥', 'Add passkey')"
    @close="close"
  >
    <form class="passkey-form" @submit.prevent="save">
      <p v-if="selected">
        {{
          t(
            '移除「' + selected.label + '」后，所有会话都需要重新登录。',
            'Removing “' + selected.label + '” signs you out on all devices.',
          )
        }}
      </p>
      <label class="field" v-else
        >{{ t('密钥名称', 'Passkey name') }}
        <input
          v-model="label"
          name="keyLabel"
          maxlength="64"
          :placeholder="t('例如，我的电脑', 'e.g. My laptop')"
          required
          :disabled="busy"
        />
      </label>
      <label class="field"
        >{{ t('当前密码', 'Current password') }}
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
        >{{ t('动态验证码或恢复码', 'One-time or recovery code') }}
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
          {{ t('取消', 'Cancel') }}
        </button>
        <button class="btn primary" :disabled="busy || !password || (!selected && !label.trim())">
          <i class="spinner" v-if="busy" />{{ selected ? t('确认移除', 'Remove') : t('继续', 'Continue') }}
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
