<script setup lang="ts">
import { ref, onBeforeUnmount } from 'vue'
import { t } from '../state'
// Offline interaction only. A public client must use WebsiteCore's server-verified challenge.
const code = ref(''),
  typed = ref(''),
  error = ref(''),
  input = ref<HTMLInputElement>()
let until = 0,
  timer: number
const charset = '23456789ACDEFGHJKMNPQRTUVWXY'
function refresh() {
  const old = code.value
  do {
    code.value = Array.from(
      crypto.getRandomValues(new Uint8Array(4)),
      (n) => charset[n % charset.length],
    ).join('')
  } while (code.value === old)
  typed.value = ''
  error.value = ''
  until = Date.now() + 120000
  window.clearTimeout(timer)
  timer = window.setTimeout(() => {
    error.value = t('验证码已过期，请刷新。', 'Code expired. Refresh to continue.')
  }, 120000)
}
function check() {
  const expired = Date.now() >= until
  if (!expired && code.value === typed.value.trim().toUpperCase()) return true
  refresh()
  error.value = expired
    ? t('验证码过期，已换新。', 'Code expired. Try the new one.')
    : t('验证码不正确，请输入新验证码。', 'Incorrect code. Enter the new one.')
  input.value?.focus()
  return false
}
defineExpose({ check, refresh })
refresh()
onBeforeUnmount(() => window.clearTimeout(timer))
</script>
<template>
  <div class="code-verification">
    <div class="code-line">
      <input
        ref="input"
        v-model="typed"
        autocomplete="off"
        maxlength="4"
        required
        autocapitalize="characters"
        :placeholder="t('输入验证码', 'Enter code')"
        :aria-label="t('验证码', 'Verification code')"
      />
      <div
        class="code-text"
        role="img"
        :aria-label="t('验证码内容 ', 'Verification characters ') + code.split('').join(' ')"
      >
        <span v-for="(c, i) of code" :key="i">{{ c }}</span>
      </div>
      <button
        type="button"
        class="icon-btn"
        :aria-label="t('刷新验证码', 'New code')"
        :title="t('换一个', 'Refresh')"
        @click="refresh"
      >
        <Icon name="arrows-clockwise" />
      </button>
    </div>
    <div class="code-error" role="alert" v-if="error">{{ error }}</div>
  </div>
</template>
<style scoped>
.code-line {
  display: flex;
  gap: 10px;
  align-items: center;
}
.code-line input {
  min-width: 0;
  flex: 1;
  font-size: 15px;
}
.code-text {
  display: flex;
  width: 120px;
  justify-content: center;
  align-items: center;
  gap: 8px;
  border-radius: 10px;
  height: 44px;
  font: italic 650 21px var(--font);
  color: #224468;
  background: repeating-linear-gradient(127deg, #e4edf6 0 8px, #d6e3ef 9px, #e8eff7 10px 13px);
  user-select: none;
}
.code-text span:nth-child(even) {
  transform: translateY(1px) rotate(-9deg);
  color: #243e50;
}
.code-text span:nth-child(odd) {
  transform: translateY(-1px) rotate(6deg);
}
.code-error {
  color: #953c30;
  font-size: 13px;
  margin-top: 6px;
}
@media (max-width: 390px) {
  .code-text {
    width: 102px;
    gap: 6px;
  }
  .code-line {
    gap: 6px;
  }
  .code-line input {
    font-size: 14px;
  }
}
</style>
