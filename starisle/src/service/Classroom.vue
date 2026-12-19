<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { enrollCourse } from './library';
import { notify, account, download } from '../store';
import { t } from '../locales';
import {
  api,
  can,
  me,
  signed,
  type Course,
  problem,
  day,
  getWallet,
} from './client';
import RichText from '../components/RichText.vue';
import Dialog from '../components/Dialog.vue';
import ClassroomFrame from '../components/ClassroomFrame.vue';
import MarkdownField from '../components/MarkdownField.vue';
import Conversation from './Conversation.vue';
import Author from './Author.vue';
import {
  lessonFormat as format,
  type Lesson,
  type Checks,
  type CheckpointDraft,
} from './courseLesson';
import CourseEnrollment from './CourseEnrollment.vue';
import CheckpointEditor from './CheckpointEditor.vue';
import LessonMedia from './LessonMedia.vue';
import { useLessonMedia } from '../composables/useLessonMedia';

const route = useRoute(),
  router = useRouter();
const id = Number(route.params.id);
const busy = ref(false),
  loading = ref(true),
  error = ref('');
const course = ref<Course>(),
  lessons = ref<Lesson[]>([]),
  checks = ref<Checks>();
const needsEnrollment = computed(
  () => signed.value && !!course.value?.shelf && !course.value.shelf.started,
);
async function enroll() {
  if (!course.value || busy.value || !needsEnrollment.value) return;
  busy.value = true;
  try {
    const item = await enrollCourse(course.value);
    if (aborter.signal.aborted) return;
    if (!route.params.unit && route.path !== item.to)
      await router.replace(item.to);
    await load();
  } catch (e) {
    notify(problem(e));
  } finally {
    busy.value = false;
  }
}
const canEdit = computed(
  () =>
    !!course.value &&
    signed.value &&
    (can('course.manage') ||
      (can('course.manage_own') && me.value.id === course.value.teacher_id)),
);
const final = computed(() => route.params.unit === 'final');
// A course-level recording may predate the lesson tables. It is readable
// through the protected course endpoint and is never a graded lesson.
const recording = computed(
  () =>
    !!course.value?.has_course_video &&
    (route.params.unit === 'video' ||
      (!route.params.unit && !lessons.value.length)),
);
const active = computed(() =>
  recording.value
    ? undefined
    : final.value
      ? 0
      : route.params.unit
        ? Number(route.params.unit)
        : lessons.value[0]?.id,
);
const lesson = computed(() => lessons.value.find((l) => l.id === active.value));
const lookup = (lessonId?: number) =>
  checks.value?.items.find((c) => c.lesson_id === lessonId);
const checkpoint = computed(() => lookup(active.value));
const next = computed(
  () =>
    lessons.value[lessons.value.findIndex((l) => l.id === active.value) + 1]
      ?.id || (lookup(0) ? 'final' : null),
);
const ready = computed(
  () =>
    !final.value ||
    (!!checks.value?.lessons && checks.value.lessons === checks.value.passed),
);
const notes = ref(false),
  discussion = ref(false),
  answers = ref<number[]>([]),
  message = ref('');
const questions = computed(() =>
  checkpoint.value?.questions?.length
    ? checkpoint.value.questions
    : checkpoint.value
      ? [checkpoint.value]
      : [],
);
const answered = computed(
  () =>
    !!questions.value.length &&
    questions.value.every((_, i) => !!answers.value[i]),
);
const noteKey = computed(
  () => 'course/' + id + '/' + (recording.value ? 'video' : active.value),
);
const editOpen = ref(false);
const aborter = new AbortController();
onBeforeUnmount(() => aborter.abort());
const fetchChecks = async () => {
  checks.value = await api<Checks>(
    'course/checkpoints?course_id=' + id,
    undefined,
    aborter.signal,
  );
};
async function load() {
  loading.value = true;
  error.value = '';
  try {
    if (!can('course.view')) error.value = t('common.courseAccessIsRequired');
    else if (!Number.isSafeInteger(id) || id < 1)
      error.value = t('courseWatch.unknownCourse');
    else {
      const [info, units] = await Promise.all([
        api<{ course: Course }>('course?id=' + id, undefined, aborter.signal),
        api<{ lessons: Lesson[] }>(
          'course/lessons?course_id=' + id,
          undefined,
          aborter.signal,
        ),
      ]);
      course.value = info.course;
      lessons.value = units.lessons || [];
      if (!needsEnrollment.value) await fetchChecks();
    }
  } catch (e) {
    error.value = problem(e);
  } finally {
    loading.value = false;
  }
}
async function save(draft: CheckpointDraft) {
  if (busy.value || !canEdit.value) return;
  busy.value = true;
  try {
    const { points, bonus, certificate, ...question } = draft;
    await api('admin/course/checkpoint', {
      course_id: id,
      lesson_id: active.value,
      ...question,
      ...(final.value ? { points, bonus, certificate } : {}),
    });
    await fetchChecks();
    editOpen.value = false;
    notify(t('courseWatch.quizSaved'));
  } catch (e) {
    notify(problem(e));
  } finally {
    busy.value = false;
  }
}
async function answer() {
  const q = checkpoint.value;
  if (
    !q ||
    !answered.value ||
    !filesOpened.value ||
    busy.value ||
    !ready.value ||
    !watched.value
  )
    return;
  busy.value = true;
  message.value = '';
  try {
    const grade = await api<{
      passed: boolean;
      awarded: number;
      retry_at: number;
      score: number;
    }>('course/answer', {
      course_id: id,
      checkpoint_id: q.id,
      revision: q.revision,
      choice: answers.value[0],
      answers: answers.value,
      videos: playbackReport(),
    });
    if (q.id !== checkpoint.value?.id) {
      await fetchChecks();
      return;
    }
    if (!grade.passed) {
      message.value = grade.retry_at
        ? t('courseWatch.tryAgainInTenMinutes')
        : (questions.value.length > 1 ? grade.score + '% · ' : '') +
          t('courseWatch.tryAgainAfterReviewingTheMaterial');
      return;
    }
    await Promise.all([fetchChecks(), getWallet()]);
    notify(
      grade.awarded
        ? t('courseWatch.passedPoints', { points: grade.awarded })
        : t('courseWatch.quizPassed'),
    );
  } catch (e) {
    if (q.id === checkpoint.value?.id) message.value = problem(e);
    await fetchChecks().catch((issue) => {
      if (!aborter.signal.aborted) notify(problem(issue));
    });
  } finally {
    busy.value = false;
  }
}
// Older preview servers do not expose ungraded progress. Keep local
// acknowledgements out of grade, certificate and points calculations.
const resourcesFor = (unit: number) =>
  checks.value?.resources?.find((r) => r.lesson_id === unit);
const resource = computed(() =>
  active.value ? resourcesFor(active.value) : undefined,
);
const legacyDone = (l: Lesson) =>
  [
    'reading',
    me.value.id,
    id,
    l.id,
    ...(l.attachments || []).map((m) => m.attachment_id),
  ].join('/');
function isDone(l: Lesson) {
  const test = lookup(l.id);
  if (test) return !!test.passed_on;
  return checks.value?.resources
    ? !!resourcesFor(l.id)?.completed_on
    : account.value.done.includes(legacyDone(l));
}
const classroomReady = computed(
  () =>
    !!course.value && !loading.value && !error.value && !needsEnrollment.value,
);
const media = useLessonMedia({
  id,
  active,
  lesson,
  recording,
  classroomReady,
  confirmed: computed(
    () => !!(checkpoint.value?.files_opened || resource.value?.files_opened),
  ),
  signal: aborter.signal,
});
const { watched, filesOpened, playbackReport } = media;
const canAcknowledge = computed(
  () =>
    !!(
      lesson.value &&
      !final.value &&
      !checkpoint.value &&
      !canEdit.value &&
      signed.value &&
      can('course.view', 'course.catalog', 'community.interact') &&
      checks.value &&
      lesson.value.kind !== 'lab' &&
      (resource.value?.available ?? !checks.value.resources)
    ),
);
const completionHint = computed(() =>
  !watched.value
    ? t('courseWatch.watchTheEntireVideoToFinish')
    : !filesOpened.value
      ? t('courseWatch.openEachFileToFinish')
      : !checks.value?.resources
        ? t('courseWatch.progressLessonKeptOnDevice')
        : '',
);
async function finishLesson() {
  const current = lesson.value;
  if (
    !current ||
    !canAcknowledge.value ||
    isDone(current) ||
    busy.value ||
    !watched.value ||
    !filesOpened.value
  )
    return;
  if (!checks.value?.resources) {
    account.value.done.push(legacyDone(current));
    return;
  }
  if (!resource.value) return;
  busy.value = true;
  try {
    const input = {
      course_id: id,
      lesson_id: current.id,
      action: 'complete',
      revision: resource.value.revision,
      videos: playbackReport(),
    };
    await latestVisit;
    await api('course/library', input, aborter.signal);
    await fetchChecks();
  } catch (e) {
    if (!aborter.signal.aborted) notify(problem(e));
  } finally {
    busy.value = false;
  }
}
const showFinal = computed(() => !!lookup(0) || (canEdit.value && final.value));
const count = computed(() => lessons.value.length + Number(showFinal.value));
const passed = computed(
  () =>
    lessons.value.filter(isDone).length +
    Number(!!lookup(0)?.passed_on && readyForFinal.value),
);
const readyForFinal = computed(
  () => !!checks.value?.lessons && checks.value.passed === checks.value.lessons,
);
const percent = computed(() =>
  count.value
    ? Math.min(100, Math.round((100 * passed.value) / count.value))
    : 0,
);
const currentIndex = computed(() =>
  final.value
    ? lessons.value.length
    : lessons.value.findIndex((l) => l.id === active.value),
);
const previous = computed(() => lessons.value[currentIndex.value - 1]);
const title = computed(() =>
  final.value
    ? t('common.finalQuiz')
    : lesson.value?.title || course.value?.title || '',
);
function exportNotes() {
  if (!course.value) return;
  const items: { key: string | number; title: string }[] = lessons.value.map(
    (l) => ({
      key: l.id,
      title: l.title,
    }),
  );
  if (course.value.has_course_video)
    items.unshift({ key: 'video', title: t('courseWatch.courseVideo') });
  if (showFinal.value) items.push({ key: 0, title: t('common.finalQuiz') });
  download(
    'Starisle-' + id + '-notes.md',
    '# ' +
      course.value.title +
      '\n\n' +
      items
        .map(
          (l) =>
            '## ' +
            l.title +
            '\n\n' +
            (account.value.notes['course/' + id + '/' + l.key] || ''),
        )
        .join('\n\n'),
  );
}
watch(
  () => route.params.unit,
  () => {
    answers.value = [];
    message.value = '';
    editOpen.value = false;
    notes.value = false;
    discussion.value = false;
  },
);
// Reading a lesson updates the resume link only, never the assessment record.
let latestVisit = Promise.resolve();
watch([lesson, classroomReady], ([unit, ready]) => {
  if (!ready || !unit || !signed.value || !can('course.catalog') || final.value)
    return;
  if (!course.value?.shelf) {
    account.value.last[id] = String(unit.id);
    return;
  }
  latestVisit = latestVisit.then(async () => {
    try {
      await api('course/library', {
        course_id: id,
        lesson_id: unit.id,
        action: 'open',
      });
    } catch (e) {
      if (!aborter.signal.aborted) notify(problem(e));
    }
  });
});
void load();
</script>
<template>
  <div class="class-loader" v-if="loading || error || !course">
    <router-link class="text-link" to="/courses"
      ><Icon name="arrow-left" />{{ t('courseWatch.courses') }}</router-link
    >
    <div class="core-skeleton" v-if="loading" role="status" :aria-label="t('courseWatch.loadingClassroom')">
      <i /><i /><i />
    </div>
    <div v-else class="core-empty" role="alert">
      {{ error || t('courseWatch.courseUnavailable') }}
      <button class="text-link" @click="load">{{ t('common.retry') }}</button>
    </div>
  </div>
  <CourseEnrollment
    v-else-if="needsEnrollment"
    :course="course"
    :lessons="lessons"
    :busy="busy"
    @enroll="enroll"
  />
  <ClassroomFrame
    v-else
    class="core-classroom"
    :data-course-id="id"
    :title="course.title"
    :unit-key="noteKey"
    :logged-in="signed"
    :avatar="me.avatar"
    :name="me.name"
    :overlay="notes || discussion || editOpen"
    @notes="notes = true"
    @discuss="discussion = true"
  >
    <template #afterTitle><Author v-if="course.teacher" :author="course.teacher" /></template>
    <template #outline="{ close }">
      <router-link
        v-if="course.has_course_video"
        class="course-recording"
        :to="'/learn/' + id + '/video'"
        :aria-current="recording ? 'step' : undefined"
        @click="close()"
      >
        <span class="unit-icon"><Icon name="play-fill" /></span>
        <span
          >{{ t('courseWatch.courseVideo') }}<small>{{ t('courseWatch.fullRecording') }}</small></span
        >
      </router-link>
      <template v-for="(l, i) of lessons" :key="l.id">
        <h3 v-if="l.module && l.module !== lessons[i - 1]?.module" class="outline-module">{{ l.module }}</h3>
        <router-link
          :to="'/learn/' + id + '/' + l.id"
          :aria-current="l.id === active ? 'step' : undefined"
          :class="{ finished: isDone(l) }"
          @click="close()"
        >
          <span class="unit-icon"><Icon :name="isDone(l) ? 'check-bold' : format(l).icon" /></span>
          <span
            >{{ l.title
            }}<small
              >{{ format(l).text }} ·
              {{
                l.minutes
                  ? t('courseWatch.minutesMin', { minutes: l.minutes })
                  : t('common.lessonNumber', { index: i + 1 })
              }}{{ lookup(l.id) && l.kind !== 'quiz' ? t('courseWatch.quiz') : '' }}</small
            ></span
          >
        </router-link></template
      >
      <router-link
        class="go-final"
        v-if="showFinal"
        :aria-current="final ? 'step' : undefined"
        :class="{ finished: lookup(0)?.passed_on && readyForFinal }"
        :to="'/learn/' + id + '/final'"
        @click="close()"
      >
        <span class="unit-icon"
          ><Icon
            :name="
              lookup(0)?.passed_on && readyForFinal
                ? 'check-bold'
                : readyForFinal || canEdit
                  ? 'list-checks'
                  : 'lock'
            "
        /></span>
        <span
          >{{ t('common.finalQuiz')
          }}<small>{{
            lookup(0)?.certificate ? t('courseWatch.includesCertificate') : t('common.quiz')
          }}</small></span
        >
      </router-link>
    </template>
    <template #progress v-if="count">
      <div class="spread">
        <strong>{{ t('courseWatch.courseProgress') }}</strong
        ><strong>{{ percent }}%</strong>
      </div>
      <div class="progress"><i :style="{ width: percent + '%' }" /></div>
      <div class="spread muted">
        <span>{{ passed }} / {{ count }} {{ t('courseWatch.completed') }}</span
        ><Icon name="medal" />
      </div>
      <div v-if="checks?.completion_certificate" class="course-award row">
        <Icon name="certificate" />{{
          readyForFinal
            ? t('courseWatch.certificateEarned')
            : t('courseWatch.allLessonsCertificate')
        }}
      </div>
    </template>
    <template v-if="(!final && !recording && route.params.unit && !lesson) || (final && !showFinal)">
      <h1>{{ t('courseWatch.lessonUnavailable') }}</h1>
      <router-link class="text-link" :to="'/learn/' + id"
        >{{ t('courseWatch.courseOverview') }}<Icon name="arrow-right"
      /></router-link>
    </template>
    <template v-else>
      <div class="row lesson-kicker" v-if="lesson || final">
        <span
          ><Icon :name="lesson ? format(lesson).icon : 'list-checks'" />
          {{ lesson ? format(lesson).text : t('common.quiz') }}</span
        ><i class="dot" />{{ currentIndex + 1 }} / {{ count }}
      </div>
      <h1>{{ title }}</h1>
      <RichText v-if="!final && (lesson?.intro || !lesson)" :body="lesson?.intro || course.intro" />
      <LessonMedia :media="media" :title="title" :busy="busy" />
      <div v-if="checks?.completion_certificate && readyForFinal" class="core-certificate">
        <Icon name="certificate" />
        <h2>{{ checks.completion_certificate }}</h2>
        <router-link to="/profile?tab=certificates" class="text-link"
          >{{ t('courseWatch.openCertificate') }} <Icon name="arrow-right"
        /></router-link>
      </div>
      <section v-if="(lesson || final) && (checkpoint || canEdit)" class="core-quiz">
        <header class="spread">
          <h2>{{ final ? t('courseWatch.finishCourse') : t('courseWatch.lessonQuiz') }}</h2>
          <router-link
            class="text-link edit-quiz"
            v-if="canEdit && checkpoint"
            :to="'/studio/' + id + '?lesson=' + (final ? 'final' : lesson?.id)"
            ><Icon name="pencil-simple" />{{ t('courseWatch.editQuiz') }}</router-link
          >
          <button class="text-link edit-quiz" v-else-if="canEdit" @click="editOpen = true">
            <Icon name="pencil-simple" />{{
              checkpoint ? t('courseWatch.editQuiz') : t('courseWatch.addQuiz')
            }}
          </button>
        </header>
        <template v-if="checkpoint">
          <p class="muted" v-if="!ready && !canEdit">
            {{ t('courseWatch.passAllLessonQuizzesUnlockQuiz') }}
          </p>
          <p
            v-else-if="!watched && !checkpoint.passed_on && !canEdit"
            class="muted watch-first"
            role="status"
          >
            {{ t('courseWatch.watchLessonVideosUnlockQuiz') }}
          </p>
          <p v-else-if="!filesOpened && !checkpoint.passed_on && !canEdit" class="muted">
            {{ t('courseWatch.openAllLessonFilesUnlockQuiz') }}
          </p>
          <form @submit.prevent="answer" v-else>
            <p v-if="questions.length > 1" class="quiz-target">
              {{ questions.length }} {{ t('courseWatch.questionsPassMark') }}
              {{ checkpoint.threshold }}%
            </p>
            <fieldset
              v-for="(question, qi) in questions"
              :key="checkpoint.id + '-' + qi"
              :disabled="
                busy || !!checkpoint.passed_on || course.teacher_id === me.id || !can('community.interact')
              "
            >
              <legend>{{ questions.length > 1 ? qi + 1 + '. ' : '' }}{{ question.question }}</legend>
              <label v-for="(option, i) in question.choices" :key="i"
                ><input
                  type="radio"
                  v-model="answers[qi]"
                  :value="i + 1"
                  :name="qi ? 'answer' + qi : 'answer'"
                />
                {{ option }}</label
              >
              <p class="quiz-explanation" v-if="checkpoint.passed_on && checkpoint.explanations?.[qi]">
                {{ t('courseWatch.explanation') }} · {{ checkpoint.explanations[qi] }}
              </p>
            </fieldset>
            <span v-if="checkpoint.passed_on" class="core-kind approved passed"
              ><Icon name="check-circle-fill" />{{ t('courseWatch.passed') }} ·
              {{ checkpoint.score ? checkpoint.score + '% · ' : '' }}{{ day(checkpoint.passed_on) }}</span
            >
            <button
              v-else-if="can('community.interact') && me.id !== course.teacher_id"
              :disabled="!answered || busy || !watched || !filesOpened"
              class="btn primary grade"
            >
              {{ t('courseWatch.submitAnswer') }}
            </button>
            <p v-if="message" role="status" class="muted">{{ message }}</p>
          </form>
          <div class="core-certificate" v-if="final && checkpoint.passed_on && checkpoint.certificate">
            <Icon name="certificate" />
            <h2>{{ checkpoint.certificate }}</h2>
            <p>
              <PersonLink :id="me.id">{{ me.name }}</PersonLink> · {{ course.title }}
            </p>
            <time>{{ day(checkpoint.passed_on) }}</time>
          </div>
        </template>
      </section>
      <div class="resource-completion row" v-if="canAcknowledge && lesson">
        <span v-if="isDone(lesson)" class="row resource-finished"
          ><Icon name="check-circle-fill" />{{ t('courseWatch.lessonCompleted') }}</span
        >
        <button
          v-else
          class="btn primary complete-resource"
          :disabled="busy || !watched || !filesOpened"
          @click="finishLesson"
        >
          <Icon name="check-bold" />{{ t('courseWatch.markAsComplete') }}
        </button>
        <small v-if="completionHint && (!isDone(lesson) || !checks?.resources)" class="muted">{{
          completionHint
        }}</small>
      </div>
      <footer v-if="previous || (!final && lesson && next)" class="lesson-actions">
        <router-link v-if="previous" class="text-link" :to="'/learn/' + id + '/' + previous.id"
          ><Icon name="arrow-left" />{{ t('courseWatch.previousLesson') }}</router-link
        ><span v-else />
        <router-link
          v-if="!final && lesson && next"
          class="text-link next-unit"
          :to="'/learn/' + id + '/' + next"
          >{{ next === 'final' ? t('common.finalQuiz') : t('courseWatch.nextLesson') }}
          <Icon name="arrow-right"
        /></router-link>
      </footer>
    </template>
    <template #overlays>
      <Dialog v-if="notes" :title="t('courseWatch.courseNotes')" @close="notes = false">
        <MarkdownField v-model="account.notes[noteKey]" :label="title" :rows="10" :max="16000" />
        <p class="muted">
          {{ t('courseWatch.notesEachLessonAreSavedOnDevice') }}
        </p>
        <div class="spread" style="margin-top: 20px">
          <button class="btn soft" @click="exportNotes">
            <Icon name="download-simple" />{{ t('courseWatch.exportAllNotes') }}</button
          ><button class="btn" @click="notes = false">{{ t('common.done') }}</button>
        </div>
      </Dialog>
      <Dialog v-if="discussion" :title="t('courseWatch.courseDiscussion')" @close="discussion = false"
        ><div class="class-comments">
          <h3>{{ course.title }}</h3>
          <Conversation :item="{ kind: 'course', id }" /></div
      ></Dialog>
      <CheckpointEditor
        v-if="editOpen"
        :checkpoint="checkpoint"
        :busy="busy"
        :final="final"
        @save="save"
        @close="editOpen = false"
      />
    </template>
  </ClassroomFrame>
</template>
<style>
.enroll-preview {
  max-width: 890px;
  margin: auto;
  padding: 30px var(--side-pad) 80px;
  overflow-wrap: anywhere;
}
.enroll-preview header {
  margin: 40px 0;
  padding-bottom: 34px;
  border-bottom: 1px solid var(--edge);
}
.enroll-preview h1 {
  font-size: clamp(27px, 4vw, 42px);
  line-height: 1.34;
  margin: 16px 0 20px;
  letter-spacing: -0.025em;
}
.enroll-preview h2 {
  font-size: 21px;
  margin-bottom: 18px;
}
.enroll-preview h3 {
  font-size: 16px;
  background: var(--wash);
  padding: 12px 14px;
  margin: 20px 0 0;
  border-radius: 8px;
}
.enroll-preview .enroll-intro {
  margin-top: 18px;
  white-space: pre-line;
  line-height: 1.85;
}
.enroll-preview .actions {
  margin-top: 26px;
  gap: 20px;
  flex-wrap: wrap;
}
.enroll-preview .actions span {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
}
.outline-preview {
  display: flex;
  align-items: center;
  gap: 14px;
  border-bottom: 1px solid var(--edge);
  padding: 16px 6px;
}
.outline-preview .icon {
  color: var(--link);
  flex: none;
}
.outline-preview strong {
  font-weight: 500;
}
.outline-preview span {
  margin-left: auto;
  color: var(--muted);
  font-size: 13px;
  white-space: nowrap;
}
.class-loader {
  padding: 24px var(--side-pad);
}
.core-classroom .outline-head .byline {
  margin: 15px 0 0;
  font-size: 13px;
  --face: 24px;
}
.course-award {
  margin-top: 12px;
  font-size: 13px;
  color: var(--muted);
}
.lecture-parts,
.lecture-parts div {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.lecture-parts {
  justify-content: space-between;
  font-size: 13px;
  color: var(--muted);
}
.lecture-parts button {
  border: 1px solid var(--edge);
  min-width: 36px;
  height: 32px;
  border-radius: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 0 7px;
  font-variant-numeric: tabular-nums;
}
.lecture-parts button.seen {
  color: #24675e;
}
.lecture-parts button[aria-current],
.lecture-parts button:hover:not(:disabled) {
  background: #294866;
  color: white;
}
.outline-module {
  font-size: 14px;
  font-weight: 650;
  padding: 18px 14px 9px;
  color: var(--muted);
  overflow-wrap: anywhere;
}
.core-quiz fieldset + fieldset {
  margin-top: 22px;
}
.quiz-target {
  font-size: 13px;
  color: var(--muted);
  padding-bottom: 16px;
}
.quiz-explanation {
  font-size: 14px;
  background: var(--wash);
  padding: 12px;
  border-radius: 9px;
  margin: 12px 0;
  white-space: pre-wrap;
}
.core-classroom .core-quiz {
  background: #fff;
  border: 1px solid var(--edge);
  border-radius: 14px;
  padding: clamp(18px, 2.2vw, 32px);
}
.core-classroom .core-quiz legend {
  font-weight: 560;
  line-height: 1.7;
}
.core-classroom .core-quiz .grade {
  margin-top: 6px;
}
.core-classroom .core-quiz label {
  line-height: 1.6;
}
.resource-completion {
  gap: 14px;
  flex-wrap: wrap;
  margin-top: 28px;
}
.resource-finished {
  color: #1d655d;
  gap: 8px;
  font-weight: 650;
}
.core-classroom .next-unit {
  margin: 0;
}
.core-classroom .rich-text {
  font-size: 16px;
  line-height: 1.85;
}
.core-classroom .core-form .text-link:disabled {
  color: var(--muted);
  opacity: 1;
}
.core-classroom .core-form .lesson-video {
  width: 100%;
  max-height: 62dvh;
}
.core-classroom .core-form .text-link[aria-current] {
  font-weight: 700;
}
.core-classroom .core-form small {
  font-size: 12px;
  color: var(--muted);
}
.core-classroom .core-form {
  margin-top: 20px;
  gap: 14px;
}
.core-classroom .core-form .text-link {
  justify-self: start;
  text-align: left;
  overflow-wrap: anywhere;
}
</style>
