<script setup lang="ts">
import { ref, watch } from 'vue'
import { account, state, t } from '../state'
const shown = ref(false)
// Only time in a visible, signed-in tab counts. Pause while the reminder is open.
watch(
  [() => state.role, () => account.value.profile.studyReminder],
  ([role, minutes], _, cleanup) => {
    shown.value = false
    if (!role || !minutes) return
    let elapsed = 0
    const tick = window.setInterval(() => {
      if (document.hidden || shown.value) return
      elapsed += 5
      if (elapsed >= minutes * 60) {
        elapsed = 0
        shown.value = true
      }
    }, 5000)
    cleanup(() => window.clearInterval(tick))
  },
  { immediate: true },
)
</script>
<template>
  <aside v-if="shown" class="break-reminder" role="status">
    <Icon name="clock" />
    <div>
      <strong>{{ t('休息一下吧', 'Time for a break') }}</strong>
      <p>
        {{
          t(
            '已经使用 ' + account.profile.studyReminder + ' 分钟，起身走走，看看远处。',
            'You’ve been here for ' +
              account.profile.studyReminder +
              ' minutes. Take a stretch and rest your eyes.',
          )
        }}
      </p>
    </div>
    <button class="icon-btn" :aria-label="t('知道了', 'Dismiss')" @click="shown = false">
      <Icon name="x" />
    </button>
  </aside>
</template>
<style scoped>
.break-reminder {
  position: fixed;
  z-index: 180;
  bottom: 22px;
  right: 20px;
  max-width: min(calc(100vw - 40px), 370px);
  display: flex;
  align-items: center;
  gap: 13px;
  background: white;
  padding: 18px;
  border-radius: 16px;
  box-shadow: 0 10px 58px #1020352e;
  border: 1px solid var(--edge);
}
.break-reminder > .icon {
  font-size: 27px;
  color: var(--link);
}
.break-reminder p {
  font-size: 14px;
  color: var(--muted);
  line-height: 1.6;
  margin-top: 4px;
}
</style>
