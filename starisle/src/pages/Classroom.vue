<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  courses,
  units,
  kinds,
  progress,
  unitDone,
  canFinish,
  certificateFor,
  quizFor,
} from '../data/courses';
import {
  account,
  avatar,
  name,
  state,
  notify,
  download,
  localize,
} from '../store';
import { t } from '../locales';
import { currentStreak } from '../data/study';
import { finishUnit, undoUnit, issue } from '../data/learning';
import { itemMap } from '../data/feed';
import CertificateDialog from '../components/CertificateDialog.vue';
import FinalQuiz from '../components/FinalQuiz.vue';
import CommentThread from '../components/CommentThread.vue';
import MarkdownField from '../components/MarkdownField.vue';
import Dialog from '../components/Dialog.vue';
import LessonBody from '../components/LessonBody.vue';
import ClassroomFrame from '../components/ClassroomFrame.vue';
import LabEditor from '../components/LabEditor.vue';

const route = useRoute();
const router = useRouter();
const course = computed(
  () => courses.find((c) => c.id === Number(route.params.id)) || courses[0],
);
const list = computed(() => units(course.value));
const index = computed(() =>
  Math.max(
    0,
    list.value.findIndex((u) => u.id === route.params.unit),
  ),
);
const current = computed(() => list.value[index.value]);
const key = computed(() => course.value.id + '/' + current.value.id);
const done = computed(() => unitDone(course.value, current.value));
const allowed = computed(() => canFinish(course.value, current.value));
const discussion = ref(false);
const thread = computed(() => itemMap.value.get('unit/' + key.value));
const required = computed(() => {
  if (allowed.value || current.value.kind === 'quiz') return '';
  if (current.value.kind === 'video')
    return t('courseWatch.watchFullVideoCompletesAutomatically');
  if (current.value.kind === 'file')
    return t('courseWatch.downloadAllFilesBeforeMarkingComplete');
  return t('courseWatch.submitYourResponseFirst');
});
const certificate = computed(() => account.value.certificates[course.value.id]);
const stats = computed(() => progress(course.value));
const notes = ref(false);
const editor = ref(false);
const showCertificate = ref(false);
watch(
  () => route.query.comment,
  (id) => {
    discussion.value = Boolean(id);
  },
  { immediate: true },
);
const link = (id: string) => '/learn/' + course.value.id + '/' + id;
function complete() {
  if (!allowed.value || current.value.kind === 'quiz') return;
  if (done.value) undoUnit(course.value, current.value);
  else finishUnit(course.value, current.value);
}
function added(id: string) {
  editor.value = false;
  router.push(link(id));
}
function exportNotes() {
  const text = list.value
    .map(
      (u) =>
        '## ' +
        localize(u.title) +
        '\n\n' +
        (account.value.notes[course.value.id + '/' + u.id] || ''),
    )
    .join('\n\n');
  download(
    'Starisle-' + course.value.id + '-notes.md',
    '# ' + localize(course.value.title) + '\n\n' + text,
  );
}
watch(
  key,
  () => {
    if (!route.path.startsWith('/learn/')) return;
    // A newly enabled certificate can also be issued for a course completed earlier.
    const message = issue(course.value);
    if (message) notify(message);
    account.value.recentCourse = course.value.id;
    account.value.last[course.value.id] = current.value.id;
  },
  { immediate: true },
);
</script>
<template>
  <ClassroomFrame
    :title="localize(course.title)"
    :unit-key="key"
    :logged-in="!!state.role"
    :avatar="avatar"
    :name="name"
    :overlay="editor || notes || discussion || showCertificate"
    @notes="notes = true"
    @discuss="discussion = true"
  >
    <template #afterTitle>
      <router-link v-if="state.role === 'admin'" class="text-link edit-course" :to="'/studio/' + course.id"
        ><Icon name="pencil-simple" />{{ t('common.editCourse') }}</router-link
      >
    </template>
    <template #outline="{ close }">
      <router-link
        v-for="u in list"
        :key="u.id"
        :to="link(u.id)"
        :aria-current="u.id === current.id ? 'step' : undefined"
        :class="{ finished: unitDone(course, u) }"
        @click="close()"
      >
        <span class="unit-icon"
          ><Icon :name="unitDone(course, u) ? 'check-bold' : kinds[u.kind].icon"
        /></span>
        <span
          >{{ localize(u.title) }}<small>{{ localize(kinds[u.kind].label) }} · {{ localize(u.duration) }}</small></span
        >
      </router-link>
      <button v-if="state.role === 'admin'" class="add-lab" @click="editor = true">
        <Icon name="plus" /> {{ t('common.addALab') }}
      </button>
    </template>
    <template #progress>
      <div class="spread">
        <strong>{{ t('courseWatch.courseProgress') }}</strong
        ><strong>{{ stats.percent }}%</strong>
      </div>
      <div class="progress"><i :style="{ width: stats.percent + '%' }" /></div>
      <div class="spread muted">
        <span>{{ stats.count }} / {{ stats.total }} {{ t('courseWatch.completed') }}</span
        ><router-link
          v-if="state.role && currentStreak && !account.profile.quietStreak"
          to="/points?tab=activity"
          class="mini-streak"
          ><Icon name="fire-fill" />
          {{ t('courseWatch.daysDStreak', { days: currentStreak }) }}</router-link
        ><Icon v-else name="medal" />
      </div>
      <button v-if="certificate" class="text-link earned-certificate" @click="showCertificate = true">
        <Icon name="certificate" />{{ t('courseWatch.viewCertificate') }}
      </button>
    </template>
    <div class="row lesson-kicker">
      <span><Icon :name="kinds[current.kind].icon" /> {{ localize(kinds[current.kind].label) }}</span>
      {{ localize(current.duration) }}<i class="dot" /> {{ index + 1 }} / {{ list.length }}
    </div>
    <h1>{{ localize(current.title) }}</h1>
    <div v-if="current.id === 'intro'" class="course-terms">
      <span v-if="quizFor(course).enabled"
        ><Icon name="list-checks" />{{ t('courseWatch.finalQuiz') }}</span
      >
      <span v-if="certificateFor(course).enabled"
        ><Icon name="certificate" />{{ t('courseWatch.certificateOnCompletion') }}</span
      >
      <span v-if="state.role"
        ><Icon name="coins" />{{ t('courseWatch.completion')
        }}{{ state.editions[course.id]?.points ?? 60 }}</span
      >
    </div>
    <FinalQuiz v-if="current.kind === 'quiz'" :course="course" />
    <div v-else class="prose">
      <LessonBody :course="course" :unit="current" @ended="!done && complete()" />
    </div>
    <p v-if="required" class="finish-hint"><Icon name="lock-simple" /> {{ required }}</p>
    <div v-if="current.kind === 'quiz' && done && stats.percent < 100" class="finish-hint">
      <Icon name="check-circle" />
      {{ t('courseWatch.quizPassedCompleteAllRemainingItemsGraduate') }}
      <router-link class="text-link" :to="link(list.find((u) => !unitDone(course, u))!.id)"
        >{{ t('courseWatch.continue') }}<Icon name="arrow-right"
      /></router-link>
    </div>
    <footer class="lesson-actions">
      <button
        v-if="current.kind !== 'quiz'"
        :disabled="!allowed"
        class="btn large"
        :class="{ primary: !done, soft: done }"
        :aria-pressed="done"
        @click="complete"
      >
        <Icon :name="done ? 'check-circle-fill' : 'check-bold'" />{{
          done ? t('courseWatch.markedComplete') : t('courseWatch.markAsComplete')
        }}
      </button>
      <button class="btn primary view-certificate" v-else-if="certificate" @click="showCertificate = true">
        <Icon name="certificate" />{{ t('courseWatch.openCertificate') }}
      </button>
      <div v-else />
      <div class="row">
        <router-link
          v-if="index > 0"
          class="icon-btn"
          :to="link(list[index - 1].id)"
          :aria-label="t('courseWatch.previousLesson')"
          ><Icon name="arrow-left"
        /></router-link>
        <router-link v-if="list[index + 1]" class="text-link" :to="link(list[index + 1].id)"
          >{{ t('courseWatch.nextLesson') }} <Icon name="arrow-right"
        /></router-link>
        <router-link v-else class="text-link" to="/courses?tab=mine"
          >{{ t('common.myLearning') }} <Icon name="arrow-right"
        /></router-link>
      </div>
    </footer>
    <template #overlays>
      <CertificateDialog
        v-if="showCertificate && certificate"
        :record="certificate"
        @close="showCertificate = false"
      />
      <Dialog
        v-if="discussion && thread"
        :title="t('courseWatch.lessonDiscussion')"
        @close="discussion = false"
      >
        <div class="class-comments">
          <h3>{{ localize(current.title) }}</h3>
          <CommentThread :item="thread" :key="thread.key" />
        </div>
      </Dialog>
      <Dialog v-if="notes" :title="t('courseWatch.courseNotes')" @close="notes = false">
        <MarkdownField v-model="account.notes[key]" :label="localize(current.title)" :rows="10" :max="6000" />
        <p class="muted">
          {{ t('courseWatch.notesEachLessonAreSavedOnDevice') }}
        </p>
        <div class="spread" style="margin-top: 20px">
          <button class="btn soft" @click="exportNotes">
            <Icon name="download-simple" />{{ t('courseWatch.exportAllNotes') }}
          </button>
          <button class="btn" @click="notes = false">{{ t('common.done') }}</button>
        </div>
      </Dialog>
      <LabEditor
        v-if="editor && state.role === 'admin'"
        :course-id="course.id"
        @close="editor = false"
        @added="added"
      />
    </template>
  </ClassroomFrame>
</template>
