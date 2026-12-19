<script setup lang="ts">
import { computed, ref, onBeforeUnmount, watch, nextTick } from 'vue'
import { useRoute, useRouter, onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { connected } from '../service/env'
import { problem, can } from '../service/client'
import CourseBuilder from '../service/CourseBuilder.vue'
import { useStudio, courseIssue } from '../service/studio'
import { courses, initialCourse, groups, units, quizFor, certificateFor, type Course } from '../data/courses'
import { draft, newId, validate, saveEdition, attachments } from '../data/editor'
import type { Certificate } from '../data/config'
import { state, t, en, notify, words as w, storageError } from '../state'
import { warnOnUnload } from '../data/unsaved'
import { abandon } from '../data/attachments'
import { today } from '../data/study'
import PairField from '../components/PairField.vue'
import UploadField from '../components/UploadField.vue'
import QuizEditor from '../components/QuizEditor.vue'
import OutlineEditor from '../components/OutlineEditor.vue'
import CertificateSheet from '../components/CertificateSheet.vue'
const route = useRoute(),
  router = useRouter()
const creating = route.params.id === 'new'
const id = creating ? (connected ? -1 : newId()) : Number(route.params.id) || 0
const editing = !!id
const remote = connected ? useStudio(id) : null
const shelf = (id: number) => remote?.shelf.value.find((x) => x.id === id)
const table = computed(() => {
  if (remote) return remote.table.value
  const list = new Map<number, Course>(courses.map((c) => [c.id, c]))
  for (const d of Object.values(state.drafts)) list.set(d.course.id, d.course)
  return [...list.values()].sort(
    (a, b) => Number(Boolean(state.drafts[b.id])) - Number(Boolean(state.drafts[a.id])) || a.id - b.id,
  )
})
const isLive = (course: Course) => (connected ? !!shelf(course.id) : courses.some((c) => c.id === course.id))
const form = ref(connected ? initialCourse(id) : draft(id))
const c = computed(() => form.value.course)
const template = computed(() => form.value.template)
const tab = ref(0)
const unitIndex = ref(0)
const tabs = [
  w('课程信息', 'Details'),
  connected ? w('模块与课节', 'Curriculum') : w('课节与资料', 'Lessons'),
  w('结课测验', 'Quiz'),
  w('结业证书', 'Certificate'),
]
const locale = ref<0 | 1>(!connected && en.value ? 1 : 0)
const processing = ref(false)
const pending = ref(0)
const dirty = ref(false)
const error = ref('')
const styles = { navy: w('深蓝', 'Navy'), pine: w('松绿', 'Pine'), bronze: w('铜棕', 'Bronze') }
const record = computed<Certificate>(() => ({
  template: template.value,
  course: c.value.title[0] || c.value.title[1] ? c.value.title : w('课程名称', 'Course title'),
  courseId: id,
  holder: w('学生姓名', 'Student name'),
  date: today.value,
  code: 'SI-' + id + '-PREVIEW',
  score: form.value.quiz.enabled ? 100 : undefined,
}))
function loading(value: boolean) {
  pending.value += value ? 1 : -1
}
function show(section: number) {
  tab.value = section
  error.value = ''
  window.scrollTo(0, 0)
}
watch(
  form,
  () => {
    dirty.value = true
  },
  { deep: true, flush: 'sync' },
)
async function openStudio() {
  const item = await remote?.load()
  if (item) {
    form.value = item
    if (route.query.lesson) {
      const index = item.outline.findIndex((x) => x.id === route.query.lesson)
      if (route.query.lesson === 'final') tab.value = 2
      else if (index > 0) {
        tab.value = 1
        unitIndex.value = index
      }
    }
    dirty.value = false
  }
}
if (remote) void openStudio()
warnOnUnload(() => dirty.value || processing.value || pending.value > 0)
function mayLeave() {
  if (processing.value) return false
  return (
    (!dirty.value && !pending.value) ||
    window.confirm(t('修改尚未保存。放弃修改并离开？', 'Discard unsaved edits and leave?'))
  )
}
onBeforeRouteLeave(mayLeave)
onBeforeRouteUpdate((to, from) => to.path === from.path || mayLeave())
onBeforeUnmount(() => {
  for (const file of attachments(form.value)) abandon(file?.id)
})
async function save(publish: boolean) {
  if ((!connected && state.role !== 'admin') || processing.value || pending.value) return
  const issue = publish ? (connected ? courseIssue(form.value) : validate(form.value)) : undefined
  if (issue) {
    show(issue.tab)
    if (issue.index !== undefined) unitIndex.value = issue.index
    error.value = issue.message
    return
  }
  processing.value = true
  error.value = ''
  try {
    if (remote) await remote.save(form.value, publish)
    else await saveEdition(form.value, publish)
    await nextTick()
    if (storageError.value) throw Error('Storage unavailable')
    dirty.value = false
    processing.value = false
    notify(
      publish
        ? connected
          ? t('课程已发布', 'Course published')
          : t('已在本机发布课程', 'Published on this device')
        : t('已保存草稿', 'Draft saved'),
    )
    await router.replace('/studio')
  } catch (e) {
    error.value = remote
      ? problem(e)
      : t(
          '无法保存到本机。请确认浏览器允许本地存储且空间足够。',
          'Save failed. Check browser storage permission and available space.',
        )
  } finally {
    processing.value = false
  }
}
</script>
<template>
  <section class="content studio">
    <router-link :to="editing ? '/studio' : '/courses'" class="text-link"
      ><Icon name="arrow-left" />{{
        editing ? t('课程管理', 'Course manager') : t('课程', 'Courses')
      }}</router-link
    >
    <div v-if="remote?.loading.value" class="core-skeleton" aria-busy="true"><i /><i /><i /></div>
    <div v-else-if="remote?.failure.value" class="empty" role="alert">
      {{ remote.failure.value }}
      <button class="text-link" @click="openStudio">{{ t('重试', 'Retry') }}</button>
    </div>
    <template v-else-if="!editing">
      <header class="page-head">
        <h1>{{ t('课程管理', 'Course manager') }}</h1>
        <router-link class="btn primary new-course" to="/studio/new"
          ><Icon name="plus" />{{ t('新建课程', 'New course') }}</router-link
        >
      </header>
      <p class="edit-info" v-if="connected">
        {{
          t(
            '草稿仅自己在本机可见。发布后，课程和课节将同步到学习中心。',
            'Drafts stay on this device. Publishing updates the course catalog and classroom.',
          )
        }}
      </p>
      <p v-else class="edit-info">
        {{
          t(
            '先保存草稿，准备好后再发布。课程与附件保存在本机，发布后其他体验身份也能看到。',
            'Save drafts until ready to publish. Published lessons and local attachments are shared across demo profiles on this device.',
          )
        }}
      </p>
      <div v-if="!table.length" class="empty">{{ t('还没有可管理的课程', 'No courses to manage yet') }}</div>
      <div class="studio-list">
        <article v-for="course in table" :key="course.id">
          <Art set="courses" :index="course.artwork ? 'upload:' + course.artwork.id : course.cover" />
          <div class="studio-title">
            <h3>{{ t(course.title) || t('未命名课程', 'Untitled') }}</h3>
            <div class="row">
              <span v-if="state.drafts[course.id]" class="draft-label">{{ t('草稿', 'Draft') }}</span>
              <PersonLink :id="course.teacherId">{{ t(course.teacher) }}</PersonLink>
              <template v-if="connected"
                ><span v-if="shelf(course.id)?.shelf"
                  >{{ shelf(course.id)?.shelf?.lessons }} {{ t('项', 'items') }}</span
                >
                <span v-if="shelf(course.id)?.shelf?.has_final">{{ t('测验', 'Quiz') }}</span>
                <span v-if="shelf(course.id)?.shelf?.certificate">{{
                  t('证书', 'Certificate')
                }}</span> </template
              ><template v-else-if="isLive(course)">
                <span>{{ units(course).length }} {{ t('项', 'items') }}</span>
                <span v-if="quizFor(course).enabled">{{ t('测验', 'Quiz') }}</span>
                <span v-if="certificateFor(course).enabled">{{ t('证书', 'Certificate') }}</span>
              </template>
            </div>
          </div>
          <div class="actions">
            <router-link
              v-if="isLive(course)"
              class="text-link"
              :to="'/learn/' + course.id + (connected ? '' : '/intro')"
              >{{ t('查看', 'View') }}<Icon name="arrow-up-right"
            /></router-link>
            <router-link class="btn border" :to="course.id === -1 ? '/studio/new' : '/studio/' + course.id"
              ><Icon name="pencil-simple" />{{ t('编辑', 'Edit') }}</router-link
            >
          </div>
        </article>
      </div>
    </template>
    <template v-else>
      <header class="page-head">
        <h1>{{ creating ? t('新建课程', 'New course') : t('编辑课程', 'Edit course') }}</h1>
        <div class="actions">
          <button class="btn border save-draft" :disabled="processing || !!pending" @click="save(false)">
            {{ t('保存草稿', 'Save draft') }}
          </button>
          <button class="btn primary publish-course" :disabled="processing || !!pending" @click="save(true)">
            <i v-if="processing" class="spinner" />{{ t('发布课程', 'Publish course') }}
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
          {{ t(x) }}
        </button>
      </nav>
      <p class="locale-row edit-info" v-if="connected">
        {{
          t(
            '草稿保存在本机。发布时，整门课的改动会一起生效。',
            'Drafts are local. Publish to update the whole course at once.',
          )
        }}
      </p>
      <div class="locale-row spread" v-else>
        <span>{{
          t(
            '可选填另一种语言，留空时沿用已有内容。',
            'Translations are optional. Empty fields use the other language.',
          )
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
              :label="t('课程名称', 'Course name')"
            />
            <PairField
              v-model="c.lead"
              :locale="locale"
              :label="t('课程简介', 'Course introduction')"
              :max="connected ? 2000 : 2400"
              :rows="4"
            />
            <template v-if="remote">
              <div class="form-pair">
                <label class="field"
                  >{{ t('授课老师', 'Instructor') }}<input readonly :value="t(c.teacher) || c.teacher[0]"
                /></label>
                <label class="field"
                  >{{ t('分类', 'Category')
                  }}<select v-model="c.group">
                    <option v-for="g in remote.groups.value" :key="g.id" :value="g.id">{{ g.name }}</option>
                  </select></label
                >
              </div>
              <label class="field"
                >{{ t('老师简介', 'Instructor bio')
                }}<textarea rows="3" maxlength="2000" v-model="c.instructorBio" />
              </label> </template
            ><template v-else>
              <div class="form-pair">
                <PairField
                  v-model="c.teacher"
                  :locale="locale"
                  :max="60"
                  :label="t('授课老师', 'Instructor')"
                />
                <PairField v-model="c.topic" :locale="locale" :max="42" :label="t('主题', 'Topic')" />
              </div>
              <div class="form-pair">
                <label class="field"
                  >{{ t('分类', 'Category')
                  }}<select v-model="c.group">
                    <option v-for="(g, i) of groups.slice(1)" :key="i" :value="i + 1">{{ t(g) }}</option>
                  </select></label
                >
                <PairField v-model="c.level" :locale="locale" :max="24" :label="t('难度', 'Level')" />
              </div> </template
            ><label v-if="!connected" class="field"
              >{{ t('首次结课积分（0 至 100）', 'Completion points (0–100)')
              }}<input v-model.number="form.points" type="number" min="0" max="100"
            /></label>
          </div>
          <div class="cover-field">
            <h3>{{ t('课程封面', 'Cover') }}</h3>
            <Art
              set="courses"
              :index="c.artwork ? 'upload:' + c.artwork.id : c.cover.startsWith('upload:') ? '' : c.cover"
            />
            <UploadField
              v-if="!connected || can('content.upload')"
              kind="image"
              :label="t('上传封面', 'Upload cover')"
              v-model="c.artwork"
              @pending="loading"
            />
            <p class="edit-info">
              {{
                t(
                  '请使用有权发布的原图，建议比例 16∶9。',
                  'Use an original image you have permission to publish. A 16∶9 crop works best.',
                )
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
            >{{ t('首次结课积分（0 至 100）', 'Course completion points (0–100)')
            }}<input type="number" min="0" max="100" v-model.number="form.points"
          /></label>
        </div>
        <div class="template-edit" v-else>
          <div>
            <label class="edit-switch"
              ><input type="checkbox" v-model="template.enabled" />{{
                t('颁发结业证书', 'Issue certificates')
              }}</label
            >
            <p class="edit-info">
              {{
                connected && !form.quiz.enabled
                  ? t(
                      '完成全部课节后，学生可在课堂和个人主页查看证书。',
                      'Students earn a certificate after completing all lessons.',
                    )
                  : t(
                      '完成全部课节并通过结课测验后，学生可在课堂和个人主页查看证书。',
                      'Students earn a certificate after completing all lessons and passing the final quiz.',
                    )
              }}
            </p>
            <template v-if="template.enabled">
              <PairField
                :locale="locale"
                :label="t('证书标题', 'Certificate title')"
                v-model="template.title"
                :max="connected ? 120 : 55"
              /><template v-if="!connected">
                <PairField
                  :locale="locale"
                  :label="t('签发方', 'Issuer')"
                  v-model="template.issuer"
                  :max="60" />
                <PairField
                  :locale="locale"
                  :label="t('证书说明', 'Certificate message')"
                  v-model="template.message"
                  :max="110"
                  :rows="2" />
                <label class="field"
                  >{{ t('配色', 'Color')
                  }}<select v-model="template.accent">
                    <option v-for="(v, k) of styles" :key="k" :value="k">{{ t(v) }}</option>
                  </select></label
                >
                <UploadField
                  kind="image"
                  v-model="template.background"
                  :label="t('上传证书底图', 'Upload background')"
                  @pending="loading"
              /></template>
            </template>
          </div>
          <div v-if="template.enabled" class="template-preview">
            <h3>{{ t('证书预览', 'Certificate preview') }}</h3>
            <CertificateSheet :record="record" />
          </div>
        </div>
      </div>
      <footer class="spread editor-footer">
        <small v-if="connected">{{
          t('发布后对有课程权限的成员可见', 'Visible to members with course access after publishing')
        }}</small
        ><small v-else>{{ t('仅在当前浏览器内保存', 'Saved in this browser only') }}</small>
        <button v-if="tab < 3" class="text-link" :disabled="!!pending" @click="show(tab + 1)">
          {{ t(tabs[tab + 1]) }}<Icon name="arrow-right" />
        </button>
        <button v-else class="btn primary" :disabled="processing || !!pending" @click="save(true)">
          {{ t('发布课程', 'Publish course') }}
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
