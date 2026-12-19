<script setup lang="ts">
import { connected } from '../service/env'
import { t } from '../state'
import type { Quiz } from '../data/config'
import { newQuestion } from '../data/quizzes'
import { blank } from '../data/editor'
import PairField from './PairField.vue'
const data = defineModel<Quiz>({ required: true })
defineProps<{ locale: 0 | 1; inline?:boolean; mandatory?:boolean }>()
function enable() {
  if (data.value.enabled && !data.value.questions.length) data.value.questions.push(newQuestion())
}
function remove(i: number, j: number) {
  const q = data.value.questions[i]
  if (q.options.length <= 2) return
  q.options.splice(j, 1)
  if (q.answer === j) q.answer = -1
  else if (q.answer > j) q.answer--
}
</script>
<template>
  <div class="quiz-edit">
    <label class="edit-switch"
      ><input
        :disabled="mandatory"
        type="checkbox"
        v-model="data.enabled"
        @change="enable"
      />{{ inline ? t('随堂测验','Lesson quiz') : t('启用结课测验', 'Include a final quiz') }}</label
    >
    <p v-if="connected" class="edit-info">
      {{
        t(
          '支持 1–30 道单选题。通过后显示解析。修改题目或通过线后，学生需重新答题。',
          'Add up to 30 single-choice questions. Explanations appear after passing. Changing a quiz requires a new attempt.',
        )
      }}
    </p>
    <p v-else class="edit-info">
      {{
        t(
          '启用后，学生须通过测验才能结课。更改题目或通过线后，学生要重做新版测验，已获得的积分和证书保留。',
          'Students must pass to graduate. Editing questions or the pass mark creates a new attempt requirement. Earned points and certificates remain.',
        )
      }}
    </p>
    <template v-if="data.enabled">
      <div class="form-pair">
        <label class="field"
          >{{ t('通过线（%）', 'Pass mark (%)')
          }}<input type="number" min="1" max="100" v-model.number="data.threshold"
        /></label>
        <label v-if="!inline" class="field"
          >{{ t('首次通过积分', 'First pass points')
          }}<input type="number" min="0" :max="connected ? 60 : 100" v-model.number="data.points"
        /></label>
      </div>
      <section v-for="(q, i) of data.questions" :key="i" class="edit-question">
        <div class="spread">
          <h3>{{ t('第 ' + (i + 1) + ' 题', 'Question ' + (i + 1)) }}</h3>
          <div class="row">
          <button class="icon-btn" v-if="connected" :aria-label="t('上移题目','Move question up')" :disabled="!i" @click="data.questions.splice(i-1,0,...data.questions.splice(i,1))"><Icon name="arrow-up"/></button>
          <button class="icon-btn" v-if="connected" :aria-label="t('下移题目','Move question down')" :disabled="i===data.questions.length-1" @click="data.questions.splice(i+1,0,...data.questions.splice(i,1))"><Icon name="arrow-down"/></button>
          <button class="action"
            :disabled="data.questions.length === 1"
            @click="data.questions.splice(i, 1)"
          >
            <Icon name="trash" />{{ t('移除题目', 'Remove') }}
          </button></div>
        </div>
        <PairField
          v-model="q.prompt"
          :locale="locale"
          :max="connected ? 600 : 320"
          :label="t('题目', 'Question')"
        />
        <p class="edit-info">{{ t('点选正确答案', 'Select the correct answer') }}</p>
        <div class="option-edit" v-for="(_, j) in q.options" :key="j">
          <input
            type="radio"
            :name="'correct' + i"
            :value="j"
            v-model="q.answer"
            :aria-label="t('正确答案', 'Correct option') + ' ' + (j + 1)"
          />
          <PairField
            v-model="q.options[j]"
            :locale="locale"
            :label="t('选项', 'Option') + ' ' + (j + 1)"
            :max="connected ? 240 : 250"
          />
          <button
            class="icon-btn"
            :aria-label="t('删除选项', 'Remove option') + ' ' + (j + 1)"
            @click="remove(i, j)"
            :disabled="q.options.length <= 2"
          >
            <Icon name="x" />
          </button>
        </div>
        <button class="text-link" v-if="q.options.length < 6" @click="q.options.push(blank())">
          <Icon name="plus" />{{ t('添加选项', 'Add option') }}
        </button>
        <PairField
          v-model="q.explanation"
          :locale="locale"
          :rows="2"
          :max="800"
          :label="t('答题解析（选填）', 'Explanation (optional)')"
        />
      </section>
      <button v-if="!connected||data.questions.length<30" class="btn border add-question" @click="data.questions.push(newQuestion())">
        <Icon name="plus" />{{ t('添加题目', 'Add question') }}
      </button>
    </template>
  </div>
</template>
<style scoped>
.quiz-edit {
  max-width: 760px;
}
.edit-question {
  padding: 23px 0 10px;
  border-top: 1px solid var(--edge);
}
.option-edit {
  display: grid;
  grid-template-columns: 24px minmax(0, 1fr) 38px;
  gap: 10px;
  align-items: center;
}
.option-edit .field {
  display: flex;
  align-items: center;
  flex-direction: row;
  margin: 6px 0;
  white-space: nowrap;
  color: var(--muted);
  font-size: 13px;
}
.option-edit input {
  width: 18px;
  height: 18px;
  margin: 0;
}
.edit-question .text-link {
  margin: 10px 0;
}
@media (max-width: 470px) {
  .option-edit {
    gap: 5px;
  }
  .option-edit .field {
    font-size: 12px;
  }
}
</style>
