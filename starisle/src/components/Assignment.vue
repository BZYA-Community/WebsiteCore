<script setup lang="ts">
import { computed } from 'vue'
import { type Pair, t, account, notify } from '../state'
import { type Course, type Unit, evidenceKey } from '../data/courses'
import MarkdownField from './MarkdownField.vue'
import RichText from './RichText.vue'
const props = defineProps<{ course: Course; unit: Unit; task: Pair }>()
const key = computed(() => evidenceKey(props.course, props.unit))
const submitted = computed(() => account.value.tasks[key.value])
const response = computed(() => account.value.taskDrafts[key.value]?.trim())
function submit() {
  if (!response.value || response.value === submitted.value?.text) return
  account.value.tasks[key.value] = { submitted: Date.now(), text: response.value }
  notify(t('已提交，可以标记完成', 'Submitted. You can now mark the lesson complete.'))
}
</script>
<template>
  <section class="assignment">
    <h2>
      {{
        unit.kind === 'lab'
          ? t('实操任务', 'Lab task')
          : unit.id === 'review'
            ? t('思考题', 'Reflection')
            : t('随堂练习', 'Practice')
      }}
    </h2>
    <RichText v-if="!unit.custom || unit.kind !== 'lab' || unit.task" :body="t(task)" />
    <form @submit.prevent="submit">
      <MarkdownField
        v-model="account.taskDrafts[key]"
        :label="t('我的作答', 'My response')"
        :max="6000"
        :rows="4"
        :placeholder="t('写下解题思路、过程或结果', 'Describe your approach, process or result')"
        required
      />
      <div class="spread">
        <small>{{
          submitted
            ? t('已提交 · 本机记录', 'Submitted locally')
            : t('作答与个人笔记分开保存', 'Responses are separate from private notes')
        }}</small>
        <button class="btn border" :disabled="!response || response === submitted?.text">
          <Icon :name="submitted ? 'check' : 'paper-plane-tilt'" />{{
            submitted ? t('重新提交', 'Resubmit') : t('提交作答', 'Submit response')
          }}
        </button>
      </div>
    </form>
  </section>
</template>
<style scoped>
.assignment {
  margin-top: 24px;
}
.assignment small {
  font-size: 13px;
  color: var(--muted);
}
.assignment .spread {
  gap: 10px;
}
</style>
