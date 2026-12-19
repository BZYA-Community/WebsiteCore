<script setup lang="ts">
import { computed, ref, nextTick } from 'vue';
import { state, localize } from '../store';
import { t } from '../locales';
import { type Course, quizFor, scoreFor } from '../data/courses';
import { grade } from '../data/learning';
const props = defineProps<{ course: Course }>();
const quiz = computed(() => quizFor(props.course));
const record = computed(() => scoreFor(props.course));
const answers = ref<number[]>([]);
const submitted = ref<ReturnType<typeof grade>>();
const started = ref(!record.value?.passed);
const ready = computed(() =>
  quiz.value.questions.every((_, i) => Number.isInteger(answers.value[i])),
);
const top = ref<HTMLElement>();
async function reset() {
  await nextTick();
  top.value?.focus({ preventScroll: true });
  top.value?.scrollIntoView({ block: 'start' });
}
function submit() {
  if (!ready.value || submitted.value) return;
  submitted.value = grade(props.course, answers.value);
  void reset();
}
function retry() {
  answers.value = [];
  submitted.value = undefined;
  started.value = true;
  void reset();
}
</script>
<template>
  <section class="quiz" tabindex="-1" ref="top">
    <p class="quiz-intro">
      {{
        t('courseWatch.chooseOneAnswerPerQuestionEqualWeight', { threshold: quiz.threshold })
      }}
      <span v-if="state.role && quiz.points">{{
        t('courseWatch.firstPassEarnsPointsPoints', { points: quiz.points })
      }}</span>
    </p>
    <div
      v-if="submitted || record?.passed"
      class="quiz-report"
      :class="{ passed: submitted ? submitted.passed : record?.passed }"
      aria-live="polite"
    >
      <strong>{{ submitted?.score ?? record?.score }}%</strong>
      <div>
        <b>{{
          (submitted ? submitted.passed : record?.passed) ? t('courseWatch.passed') : t('courseWatch.tryAgain')
        }}</b>
        <p v-if="submitted">
          {{
            t('courseWatch.correctOfTotalCorrect', { correct: submitted.correct, total: submitted.count })
          }}
        </p>
        <small v-if="record">{{
          t('courseWatch.bestScoreAttemptsAttempts', { score: record.score, attempts: record.attempts })
        }}</small>
      </div>
      <button class="btn border" type="button" v-if="submitted || !started" @click="retry">
        <Icon name="arrow-counter-clockwise" />{{ t('courseWatch.retake') }}
      </button>
    </div>
    <form v-if="started" @submit.prevent="submit">
      <fieldset v-for="(q, i) of quiz.questions" :key="i" :disabled="!!submitted">
        <legend>{{ i + 1 }}. {{ localize(q.prompt) }}</legend>
        <label
          v-for="(answer, j) of q.options"
          :key="j"
          :class="{
            selected: answers[i] === j,
            right: submitted && q.answer === j,
            wrong: submitted && answers[i] === j && q.answer !== j,
          }"
        >
          <input type="radio" :name="'answer' + i" v-model="answers[i]" :value="j" />
          <span>{{ localize(answer) }}</span>
          <Icon v-if="submitted && q.answer === j" name="check-circle-fill" />
          <Icon v-else-if="submitted && answers[i] === j" name="x-circle-fill" />
        </label>
        <p v-if="submitted">
          <strong>{{
            answers[i] === q.answer
              ? t('courseWatch.correct')
              : t('courseWatch.correctAnswer') + ' · ' + localize(q.options[q.answer])
          }}</strong>
          {{ localize(q.explanation) }}
        </p>
      </fieldset>
      <button v-if="!submitted" class="btn primary large" :disabled="!ready">
        {{ t('courseWatch.submitQuiz') }} <Icon name="check" />
      </button>
    </form>
    <router-link
      v-if="!state.role"
      class="text-link"
      :to="{ path: '/login', query: { next: '/learn/' + course.id + '/quiz' } }"
      >{{ t('courseWatch.signEarnPointsAndCertificates') }}
      <Icon name="arrow-right"
    /></router-link>
  </section>
</template>
<style scoped>
.quiz {
  outline: none;
}
.quiz-intro {
  font-size: 15px;
  color: var(--muted);
  line-height: 1.8;
}
.quiz fieldset {
  margin: 30px 0;
  padding: 0;
  border: 0;
  min-width: 0;
}
.quiz legend {
  padding: 0;
  margin-bottom: 12px;
  font-weight: 590;
  line-height: 1.7;
  font-size: 17px;
}
.quiz label {
  font-size: 16px;
  line-height: 1.65;
  cursor: pointer;
  margin: 8px 0;
  padding: 14px 18px;
  display: flex;
  align-items: center;
  gap: 14px;
  background: white;
  border-radius: 11px;
  border: 1px solid #dce1e7;
}
.quiz input {
  flex: none;
  width: 17px;
  height: 17px;
  margin: 0;
}
.quiz label.selected,
.quiz fieldset:enabled label:hover {
  border-color: #7996b6;
  background: #f3f8fc;
}
.quiz label .icon,
.quiz-report button {
  margin-left: auto;
}
.quiz label.right,
.quiz-report.passed {
  color: #165c49;
  background: #e6f3ec;
  border-color: #b0d4c7;
}
.quiz label.wrong {
  color: #843923;
  background: #fcf1ec;
  border-color: #f0c6b4;
}
.quiz fieldset p {
  font-size: 14px;
  line-height: 1.85;
  margin-top: 16px;
}
.quiz-report {
  display: flex;
  align-items: center;
  gap: 14px 23px;
  background: #fcf0e1;
  padding: 20px 22px;
  border-radius: 14px;
  color: #734319;
  margin: 20px 0;
}
.quiz-report strong {
  font-size: 34px;
  letter-spacing: -0.04em;
}
.quiz-report p,
.quiz-report small {
  font-size: 14px;
  margin: 2px 0;
}
.quiz-report small {
  font-size: 13px;
}
.quiz .text-link {
  margin-top: 24px;
}
@media (max-width: 560px) {
  .quiz-report {
    flex-wrap: wrap;
  }
  .quiz label {
    padding: 12px;
    font-size: 15px;
  }
  .quiz-report button {
    width: 100%;
  }
}
</style>
