<script setup lang="ts">
import { computed, ref, onBeforeUnmount, watch, nextTick } from 'vue';
import {
  useRoute,
  useRouter,
  onBeforeRouteLeave,
  onBeforeRouteUpdate,
} from 'vue-router';
import { connected } from '../service/env';
import { problem, can } from '../service/client';
import CourseBuilder from '../service/CourseBuilder.vue';
import { useStudio, courseIssue } from '../service/studio';
import {
  courses,
  initialCourse,
  groups,
  units,
  quizFor,
  certificateFor,
  type Course,
} from '../data/courses';
import {
  draft,
  newId,
  validate,
  saveEdition,
  attachments,
} from '../data/editor';
import type { Certificate } from '../data/config';
import {
  state,
  en,
  notify,
  words as w,
  storageError,
  localize,
} from '../store';
import { t } from '../locales';
import { warnOnUnload } from '../data/unsaved';
import { abandon } from '../data/attachments';
import { today } from '../data/study';
import PairField from '../components/PairField.vue';
import UploadField from '../components/UploadField.vue';
import QuizEditor from '../components/QuizEditor.vue';
import OutlineEditor from '../components/OutlineEditor.vue';
import CertificateSheet from '../components/CertificateSheet.vue';
const route = useRoute(),
  router = useRouter();
const creating = route.params.id === 'new';
const id = creating ? (connected ? -1 : newId()) : Number(route.params.id) || 0;
const editing = !!id;
const remote = connected ? useStudio(id) : null;
const shelf = (id: number) => remote?.shelf.value.find((x) => x.id === id);
const table = computed(() => {
  if (remote) return remote.table.value;
  const list = new Map<number, Course>(courses.map((c) => [c.id, c]));
  for (const d of Object.values(state.drafts)) list.set(d.course.id, d.course);
  return [...list.values()].sort(
    (a, b) =>
      Number(Boolean(state.drafts[b.id])) -
        Number(Boolean(state.drafts[a.id])) || a.id - b.id,
  );
});
const isLive = (course: Course) =>
  connected ? !!shelf(course.id) : courses.some((c) => c.id === course.id);
const form = ref(connected ? initialCourse(id) : draft(id));
const c = computed(() => form.value.course);
const template = computed(() => form.value.template);
const tab = ref(0);
const unitIndex = ref(0);
const tabs = computed(() => [
  t('courseEditor.details'),
  connected ? t('courseEditor.curriculum') : t('courseEditor.lessonsLabel'),
  t('courseEditor.quiz'),
  t('courseEditor.certificate'),
]);
const locale = ref<0 | 1>(!connected && en.value ? 1 : 0);
const processing = ref(false);
const pending = ref(0);
const dirty = ref(false);
const error = ref('');
const styles = computed(() => ({
  navy: t('courseEditor.navy'),
  pine: t('courseEditor.pine'),
  bronze: t('courseEditor.bronze'),
}));
const record = computed<Certificate>(() => ({
  template: template.value,
  course:
    c.value.title[0] || c.value.title[1]
      ? c.value.title
      : w('课程名称', 'Course title'),
  courseId: id,
  holder: w('学生姓名', 'Student name'),
  date: today.value,
  code: 'SI-' + id + '-PREVIEW',
  score: form.value.quiz.enabled ? 100 : undefined,
}));
function loading(value: boolean) {
  pending.value += value ? 1 : -1;
}
function show(section: number) {
  tab.value = section;
  error.value = '';
  window.scrollTo(0, 0);
}
watch(
  form,
  () => {
    dirty.value = true;
  },
  { deep: true, flush: 'sync' },
);
async function openStudio() {
  const item = await remote?.load();
  if (item) {
    form.value = item;
    if (route.query.lesson) {
      const index = item.outline.findIndex((x) => x.id === route.query.lesson);
      if (route.query.lesson === 'final') tab.value = 2;
      else if (index > 0) {
        tab.value = 1;
        unitIndex.value = index;
      }
    }
    dirty.value = false;
  }
}
if (remote) void openStudio();
warnOnUnload(() => dirty.value || processing.value || pending.value > 0);
function mayLeave() {
  if (processing.value) return false;
  return (
    (!dirty.value && !pending.value) ||
    window.confirm(t('courseEditor.discardUnsavedEditsAndLeave'))
  );
}
onBeforeRouteLeave(mayLeave);
onBeforeRouteUpdate((to, from) => to.path === from.path || mayLeave());
onBeforeUnmount(() => {
  for (const file of attachments(form.value)) abandon(file?.id);
});
async function save(publish: boolean) {
  if (
    (!connected && state.role !== 'admin') ||
    processing.value ||
    pending.value
  )
    return;
  const issue = publish
    ? connected
      ? courseIssue(form.value)
      : validate(form.value)
    : undefined;
  if (issue) {
    show(issue.tab);
    if (issue.index !== undefined) unitIndex.value = issue.index;
    error.value = issue.message;
    return;
  }
  processing.value = true;
  error.value = '';
  try {
    if (remote) await remote.save(form.value, publish);
    else await saveEdition(form.value, publish);
    await nextTick();
    if (storageError.value) throw Error('Storage unavailable');
    dirty.value = false;
    processing.value = false;
    notify(
      publish
        ? connected
          ? t('courseEditor.coursePublished')
          : t('courseEditor.publishedOnThisDevice')
        : t('courseEditor.draftSaved'),
    );
    await router.replace('/studio');
  } catch (e) {
    error.value = remote
      ? problem(e)
      : t('courseEditor.saveFailedCheckBrowserStoragePermissionAnd');
  } finally {
    processing.value = false;
  }
}
</script>
<template>
  <section class="content studio">
    <router-link :to="editing ? '/studio' : '/courses'" class="text-link"
      ><Icon name="arrow-left" />{{
        editing ? t('common.courseManager') : t('common.courses')
      }}</router-link
    >
    <div v-if="remote?.loading.value" class="core-skeleton" aria-busy="true"><i /><i /><i /></div>
    <div v-else-if="remote?.failure.value" class="empty" role="alert">
      {{ remote.failure.value }}
      <button class="text-link" @click="openStudio">{{ t('common.retry') }}</button>
    </div>
    <template v-else-if="!editing">
      <header class="page-head">
        <h1>{{ t('common.courseManager') }}</h1>
        <router-link class="btn primary new-course" to="/studio/new"
          ><Icon name="plus" />{{ t('common.newCourse') }}</router-link
        >
      </header>
      <p class="edit-info" v-if="connected">
        {{
          t('courseEditor.draftsStayOnDevicePublishingUpdatesCourse')
        }}
      </p>
      <p v-else class="edit-info">
        {{
          t('courseEditor.saveDraftsUntilReadyPublishPublishedLessons')
        }}
      </p>
      <div v-if="!table.length" class="empty">{{ t('courseEditor.noCoursesToManageYet') }}</div>
      <div class="studio-list">
        <article v-for="course in table" :key="course.id">
          <Art set="courses" :index="course.artwork ? 'upload:' + course.artwork.id : course.cover" />
          <div class="studio-title">
            <h3>{{ localize(course.title) || t('courseEditor.untitled') }}</h3>
            <div class="row">
              <span v-if="state.drafts[course.id]" class="draft-label">{{ t('courseEditor.draft') }}</span>
              <PersonLink :id="course.teacherId">{{ localize(course.teacher) }}</PersonLink>
              <template v-if="connected"
                ><span v-if="shelf(course.id)?.shelf"
                  >{{ shelf(course.id)?.shelf?.lessons }} {{ t('courseEditor.items') }}</span
                >
                <span v-if="shelf(course.id)?.shelf?.has_final">{{ t('common.quiz') }}</span>
                <span v-if="shelf(course.id)?.shelf?.certificate">{{
                  t('common.certificate')
                }}</span> </template
              ><template v-else-if="isLive(course)">
                <span>{{ units(course).length }} {{ t('courseEditor.items') }}</span>
                <span v-if="quizFor(course).enabled">{{ t('common.quiz') }}</span>
                <span v-if="certificateFor(course).enabled">{{ t('common.certificate') }}</span>
              </template>
            </div>
          </div>
          <div class="actions">
            <router-link
              v-if="isLive(course)"
              class="text-link"
              :to="'/learn/' + course.id + (connected ? '' : '/intro')"
              >{{ t('courseEditor.view') }}<Icon name="arrow-up-right"
            /></router-link>
            <router-link class="btn border" :to="course.id === -1 ? '/studio/new' : '/studio/' + course.id"
              ><Icon name="pencil-simple" />{{ t('common.edit') }}</router-link
            >
          </div>
        </article>
      </div>
    </template>
    <template v-else>
      <header class="page-head">
        <h1>{{ creating ? t('common.newCourse') : t('common.editCourse') }}</h1>
        <div class="actions">
          <button class="btn border save-draft" :disabled="processing || !!pending" @click="save(false)">
            {{ t('courseEditor.saveDraft') }}
          </button>
          <button class="btn primary publish-course" :disabled="processing || !!pending" @click="save(true)">
            <i v-if="processing" class="spinner" />{{ t('courseEditor.publishCourse') }}
          </button>
        </div>
      </header>
      <nav class="menu-tabs">
        <button
          v-for="(x, i) of tabs"
          :key="i"
          :disabled="!!pending"
          :class="{ active: i === tab }"
          :aria-pressed="i === tab"
          @click="show(i)"
        >
          {{ x }}
        </button>
      </nav>
      <p class="locale-row edit-info" v-if="connected">
        {{
          t('courseEditor.draftsAreLocalPublishUpdateWholeCourse')
        }}
      </p>
      <div class="locale-row spread" v-else>
        <span>{{
          t('courseEditor.translationsAreOptionalEmptyFieldsUseOther')
        }}</span>
        <div>
          <button :aria-pressed="locale === 0" @click="locale = 0">中文</button
          ><button :aria-pressed="locale === 1" @click="locale = 1">EN</button>
        </div>
      </div>
      <p v-if="remote?.progress.value" role="status" class="edit-info">{{ remote.progress.value }}</p>
      <p role="alert" class="edit-error" v-if="error">{{ error }}</p>
      <div :inert="processing" class="edit-body">
        <div class="details-edit" v-if="tab === 0">
          <div>
            <PairField
              :max="connected ? 128 : 120"
              v-model="c.title"
              :locale="locale"
              :label="t('courseEditor.courseName')"
            />
            <PairField
              v-model="c.lead"
              :locale="locale"
              :label="t('courseEditor.courseIntroduction')"
              :max="connected ? 2000 : 2400"
              :rows="4"
            />
            <template v-if="remote">
              <div class="form-pair">
                <label class="field"
                  >{{ t('common.instructor') }}<input readonly :value="localize(c.teacher) || c.teacher[0]"
                /></label>
                <label class="field"
                  >{{ t('courseEditor.category')
                  }}<select v-model="c.group">
                    <option v-for="g in remote.groups.value" :key="g.id" :value="g.id">{{ g.name }}</option>
                  </select></label
                >
              </div>
              <label class="field"
                >{{ t('courseEditor.instructorBio')
                }}<textarea rows="3" maxlength="2000" v-model="c.instructorBio" />
              </label> </template
            ><template v-else>
              <div class="form-pair">
                <PairField
                  v-model="c.teacher"
                  :locale="locale"
                  :max="60"
                  :label="t('common.instructor')"
                />
                <PairField v-model="c.topic" :locale="locale" :max="42" :label="t('courseEditor.topic')" />
              </div>
              <div class="form-pair">
                <label class="field"
                  >{{ t('courseEditor.category')
                  }}<select v-model="c.group">
                    <option v-for="(g, i) of groups.slice(1)" :key="i" :value="i + 1">{{ localize(g) }}</option>
                  </select></label
                >
                <PairField v-model="c.level" :locale="locale" :max="24" :label="t('courseEditor.level')" />
              </div> </template
            ><label v-if="!connected" class="field"
              >{{ t('courseEditor.completionPoints0100')
              }}<input v-model.number="form.points" type="number" min="0" max="100"
            /></label>
          </div>
          <div class="cover-field">
            <h3>{{ t('courseEditor.cover') }}</h3>
            <Art
              set="courses"
              :index="c.artwork ? 'upload:' + c.artwork.id : c.cover.startsWith('upload:') ? '' : c.cover"
            />
            <UploadField
              v-if="!connected || can('content.upload')"
              kind="image"
              :label="t('courseEditor.uploadCover')"
              v-model="c.artwork"
              @pending="loading"
            />
            <p class="edit-info">
              {{
                t('courseEditor.useOriginalImageYouHavePermissionPublish')
              }}
            </p>
          </div>
        </div>
        <CourseBuilder
          v-else-if="remote && tab === 1"
          v-model="form"
          v-model:index="unitIndex"
          @pending="loading"
        />
        <OutlineEditor
          v-else-if="tab === 1"
          v-model="form"
          v-model:index="unitIndex"
          :locale="locale"
          @pending="loading"
        />
        <div v-else-if="tab === 2">
          <QuizEditor v-model="form.quiz" :locale="locale" />
          <label v-if="connected && form.quiz.enabled" class="field"
            >{{ t('courseEditor.courseCompletionPoints0100')
            }}<input type="number" min="0" max="100" v-model.number="form.points"
          /></label>
        </div>
        <div class="template-edit" v-else>
          <div>
            <label class="edit-switch"
              ><input type="checkbox" v-model="template.enabled" />{{
                t('courseEditor.issueCertificates')
              }}</label
            >
            <p class="edit-info">
              {{
                connected && !form.quiz.enabled
                  ? t('courseEditor.certificateRequiresLessons')
                  : t('courseEditor.certificateRequiresQuiz')
              }}
            </p>
            <template v-if="template.enabled">
              <PairField
                :locale="locale"
                :label="t('courseEditor.certificateTitle')"
                v-model="template.title"
                :max="connected ? 120 : 55"
              /><template v-if="!connected">
                <PairField
                  :locale="locale"
                  :label="t('courseEditor.issuer')"
                  v-model="template.issuer"
                  :max="60" />
                <PairField
                  :locale="locale"
                  :label="t('courseEditor.certificateMessage')"
                  v-model="template.message"
                  :max="110"
                  :rows="2" />
                <label class="field"
                  >{{ t('courseEditor.color')
                  }}<select v-model="template.accent">
                    <option v-for="(v, k) of styles" :key="k" :value="k">{{ v }}</option>
                  </select></label
                >
                <UploadField
                  kind="image"
                  v-model="template.background"
                  :label="t('courseEditor.uploadBackground')"
                  @pending="loading"
              /></template>
            </template>
          </div>
          <div v-if="template.enabled" class="template-preview">
            <h3>{{ t('courseEditor.certificatePreview') }}</h3>
            <CertificateSheet :record="record" />
          </div>
        </div>
      </div>
      <footer class="spread editor-footer">
        <small v-if="connected">{{
          t('courseEditor.visibleMembersWithCourseAccessAfterPublishing')
        }}</small
        ><small v-else>{{ t('courseEditor.savedInThisBrowserOnly') }}</small>
        <button v-if="tab < 3" class="text-link" :disabled="!!pending" @click="show(tab + 1)">
          {{ tabs[tab + 1] }}<Icon name="arrow-right" />
        </button>
        <button v-else class="btn primary" :disabled="processing || !!pending" @click="save(true)">
          {{ t('courseEditor.publishCourse') }}
        </button>
      </footer>
    </template>
  </section>
</template>
<style>
.studio {
  max-width: 1220px;
}
.studio .page-head {
  margin: 22px 0;
}
.edit-info,
.locale-row,
.editor-footer small {
  color: var(--muted);
  font-size: 14px;
  line-height: 1.75;
}
.edit-info {
  margin: 10px 0 18px;
}
.studio-list {
  border-top: 1px solid var(--edge);
  margin-top: 24px;
}
.studio-list article {
  display: flex;
  align-items: center;
  gap: 24px;
  padding: 17px 0;
  border-bottom: 1px solid var(--edge);
}
.studio-list .art {
  width: clamp(100px, 11vw, 150px);
  border-radius: 10px;
  flex: none;
}
.studio-title {
  flex: 1;
  min-width: 0;
}
.studio-title h3 {
  font-size: 17px;
  font-weight: 620;
  margin-bottom: 8px;
  line-height: 1.55;
}
.studio-title .row {
  flex-wrap: wrap;
  gap: 6px 12px;
  color: var(--muted);
  font-size: 13px;
}
.studio-title .draft-label {
  color: var(--warm);
  font-weight: 650;
}
.locale-row {
  margin: 20px 0 28px;
  flex-wrap: wrap;
  gap: 9px;
}
.locale-row > div {
  display: inline-flex;
  border-radius: 18px;
  background: var(--wash);
  padding: 3px;
}
.locale-row button {
  font-size: 13px;
  padding: 5px 15px;
  border-radius: 18px;
}
.locale-row button[aria-pressed='true'] {
  background: white;
  color: var(--ink);
  box-shadow: 0 1px 5px #172c4017;
}
.edit-body {
  min-height: 345px;
}
.edit-body > div:not(.template-edit) h3,
.template-preview > h3 {
  font-size: 17px;
}
.details-edit,
.template-edit {
  display: grid;
  gap: clamp(28px, 4vw, 68px);
  grid-template-columns: minmax(0, 1.6fr) minmax(205px, 1fr);
}
.details-edit > div > .field:first-child {
  margin-top: 0;
}
.studio .field {
  min-width: 0;
  margin: 18px 0;
  line-height: 1.6;
}
.studio input,
.studio textarea,
.studio select {
  font-size: 15px;
}
.studio select {
  max-width: 100%;
}
.studio .form-pair {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.studio .form-pair > .field {
  margin: 0 0 18px;
}
.studio .form-pair + .field {
  margin-top: 0;
}
.cover-field .art {
  margin: 12px 0 18px;
  border-radius: 12px;
}
.cover-field .edit-info {
  font-size: 13px;
}
.edit-switch {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 16px;
  font-weight: 610;
}
.edit-switch input {
  width: 18px;
  height: 18px;
  margin: 0;
}
.template-edit {
  grid-template-columns: minmax(235px, 1fr) minmax(0, 1.5fr);
}
.template-preview {
  position: sticky;
  top: 24px;
  align-self: start;
}
.template-preview > h3 {
  margin-bottom: 14px;
}
.edit-error {
  padding: 12px 15px;
  color: #8f381f;
  background: #fff5ef;
  border-radius: 9px;
  font-size: 14px;
  margin: 14px 0 20px;
}
.editor-footer {
  border-top: 1px solid var(--edge);
  padding: 24px 0;
  gap: 12px;
  margin-top: 36px;
}
@media (max-width: 760px) {
  .studio-list article {
    gap: 10px 16px;
    flex-wrap: wrap;
  }
  .studio-title h3 {
    font-size: 15px;
  }
  .studio-list .actions {
    margin-left: auto;
    gap: 16px;
  }
  .studio-list .actions .btn {
    min-height: 35px;
  }
  .template-edit,
  .details-edit {
    grid-template-columns: minmax(0, 1fr);
  }
  .cover-field .art {
    max-width: 350px;
  }
  .studio .menu-tabs {
    gap: 13px;
    justify-content: space-between;
  }
  .studio .menu-tabs button {
    font-size: 13px;
  }
  .locale-row {
    font-size: 13px;
  }
  .studio .field {
    font-size: 14px;
  }
  .studio h1 {
    font-size: 24px;
  }
  .editor-footer small {
    font-size: 12px;
  }
}
@media (max-width: 480px) {
  .studio-list .actions {
    width: 100%;
    justify-content: flex-end;
  }
  .studio-title .row {
    font-size: 12px;
  }
  .studio-list .art {
    width: 88px;
  }
  .studio .page-head {
    gap: 12px;
  }
  .studio .actions {
    gap: 7px;
  }
  .studio .actions .btn {
    font-size: 13px;
    padding-inline: 12px;
    min-height: 38px;
  }
}
</style>
