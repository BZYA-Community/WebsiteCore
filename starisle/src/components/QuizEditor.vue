<script setup lang="ts">
import { connected } from '../service/env';
import { t } from '../locales';
import type { Quiz } from '../data/config';
import { newQuestion } from '../data/quizzes';
import { blank } from '../data/editor';
import PairField from './PairField.vue';
const data = defineModel<Quiz>({ required: true });
defineProps<{ locale: 0 | 1; inline?: boolean; mandatory?: boolean }>();
function enable() {
  if (data.value.enabled && !data.value.questions.length)
    data.value.questions.push(newQuestion());
}
function remove(i: number, j: number) {
  const q = data.value.questions[i];
  if (q.options.length <= 2) return;
  q.options.splice(j, 1);
  if (q.answer === j) q.answer = -1;
  else if (q.answer > j) q.answer--;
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
      />{{ inline ? t('courseEditor.lessonQuiz') : t('courseEditor.includeAFinalQuiz') }}</label
    >
    <p v-if="connected" class="edit-info">
      {{
        t('courseEditor.addUp30SingleChoiceQuestionsExplanations')
      }}
    </p>
    <p v-else class="edit-info">
      {{
        t('courseEditor.studentsMustPassGraduateEditingQuestionsOr')
      }}
    </p>
    <template v-if="data.enabled">
      <div class="form-pair">
        <label class="field"
          >{{ t('courseEditor.passMark')
          }}<input type="number" min="1" max="100" v-model.number="data.threshold"
        /></label>
        <label v-if="!inline" class="field"
          >{{ t('courseEditor.firstPassPoints')
          }}<input type="number" min="0" :max="connected ? 60 : 100" v-model.number="data.points"
        /></label>
      </div>
      <section v-for="(q, i) of data.questions" :key="i" class="edit-question">
        <div class="spread">
          <h3>{{ t('courseEditor.questionIndex', { index: i + 1 }) }}</h3>
          <div class="row">
          <button class="icon-btn" v-if="connected" :aria-label="t('courseEditor.moveQuestionUp')" :disabled="!i" @click="data.questions.splice(i-1,0,...data.questions.splice(i,1))"><Icon name="arrow-up"/></button>
          <button class="icon-btn" v-if="connected" :aria-label="t('courseEditor.moveQuestionDown')" :disabled="i===data.questions.length-1" @click="data.questions.splice(i+1,0,...data.questions.splice(i,1))"><Icon name="arrow-down"/></button>
          <button class="action"
            :disabled="data.questions.length === 1"
            @click="data.questions.splice(i, 1)"
          >
            <Icon name="trash" />{{ t('courseEditor.remove') }}
          </button></div>
        </div>
        <PairField
          v-model="q.prompt"
          :locale="locale"
          :max="connected ? 600 : 320"
          :label="t('courseEditor.question')"
        />
        <p class="edit-info">{{ t('courseEditor.selectTheCorrectAnswer') }}</p>
        <div class="option-edit" v-for="(_, j) in q.options" :key="j">
          <input
            type="radio"
            :name="'correct' + i"
            :value="j"
            v-model="q.answer"
            :aria-label="t('courseEditor.correctOption') + ' ' + (j + 1)"
          />
          <PairField
            v-model="q.options[j]"
            :locale="locale"
            :label="t('courseEditor.option') + ' ' + (j + 1)"
            :max="connected ? 240 : 250"
          />
          <button
            class="icon-btn"
            :aria-label="t('courseEditor.removeOption') + ' ' + (j + 1)"
            @click="remove(i, j)"
            :disabled="q.options.length <= 2"
          >
            <Icon name="x" />
          </button>
        </div>
        <button class="text-link" v-if="q.options.length < 6" @click="q.options.push(blank())">
          <Icon name="plus" />{{ t('common.addOption') }}
        </button>
        <PairField
          v-model="q.explanation"
          :locale="locale"
          :rows="2"
          :max="800"
          :label="t('courseEditor.explanationOptional')"
        />
      </section>
      <button v-if="!connected||data.questions.length<30" class="btn border add-question" @click="data.questions.push(newQuestion())">
        <Icon name="plus" />{{ t('courseEditor.addQuestion') }}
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
