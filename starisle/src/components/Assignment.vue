<script setup lang="ts">
import { computed } from 'vue';
import { type Pair, account, notify, localize } from '../store';
import { t } from '../locales';
import { type Course, type Unit, evidenceKey } from '../data/courses';
import MarkdownField from './MarkdownField.vue';
import RichText from './RichText.vue';
const props = defineProps<{ course: Course; unit: Unit; task: Pair }>();
const key = computed(() => evidenceKey(props.course, props.unit));
const submitted = computed(() => account.value.tasks[key.value]);
const response = computed(() => account.value.taskDrafts[key.value]?.trim());
function submit() {
  if (!response.value || response.value === submitted.value?.text) return;
  account.value.tasks[key.value] = {
    submitted: Date.now(),
    text: response.value,
  };
  notify(t('courseWatch.submittedYouCanNowMarkLessonComplete'));
}
</script>
<template>
  <section class="assignment">
    <h2>
      {{
        unit.kind === 'lab'
          ? t('courseWatch.labTask')
          : unit.id === 'review'
            ? t('courseWatch.reflection')
            : t('courseWatch.practice')
      }}
    </h2>
    <RichText v-if="!unit.custom || unit.kind !== 'lab' || unit.task" :body="localize(task)" />
    <form @submit.prevent="submit">
      <MarkdownField
        v-model="account.taskDrafts[key]"
        :label="t('courseWatch.myResponse')"
        :max="6000"
        :rows="4"
        :placeholder="t('courseWatch.describeYourApproachProcessOrResult')"
        required
      />
      <div class="spread">
        <small>{{
          submitted
            ? t('courseWatch.submittedLocally')
            : t('courseWatch.responsesAreSeparateFromPrivateNotes')
        }}</small>
        <button class="btn border" :disabled="!response || response === submitted?.text">
          <Icon :name="submitted ? 'check' : 'paper-plane-tilt'" />{{
            submitted ? t('courseWatch.resubmit') : t('courseWatch.submitResponse')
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
