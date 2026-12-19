<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { enrollCourse } from './library'
import { t, notify, account, download } from '../state'
import { api, can, me, signed, type Course, problem, day, getWallet } from './client'
import { sameOriginMedia } from './env'
import RichText from '../components/RichText.vue'
import Dialog from '../components/Dialog.vue'
import VideoPlayer from '../components/VideoPlayer.vue'
import { watchedAll } from '../data/playback'
import ClassroomFrame from '../components/ClassroomFrame.vue'
import MarkdownField from '../components/MarkdownField.vue'
import Conversation from './Conversation.vue'
import Author from './Author.vue'
import { kinds } from '../data/courses'
type Material = {
  courseVideo?: boolean
  id: number
  attachment_id: number
  name: string
  kind: string
  mime_type: string
}
type Lesson = {
  id: number
  title: string
  intro: string
  kind?: 'lab' | 'read' | 'file' | 'video' | 'quiz'
  module?: string
  minutes?: number
  attachments: Material[]
}
type Checkpoint = {
  questions?: { question: string; choices: string[] }[]
  threshold?: number
  score?: number
  files_opened?: boolean
  explanations?: string[]
  id: number
  lesson_id: number
  revision: number
  question: string
  choices: string[]
  points: number
  bonus: number
  certificate: string
  passed_on: number
}
type ResourceState = {
  lesson_id: number
  revision: number
  completed_on: number
  files_opened: boolean
  available: boolean
}
type Checks = {
  completion_certificate?: string
  resources?: ResourceState[]
  items: Checkpoint[]
  lessons: number
  passed: number
}
const route = useRoute(),
  router = useRouter()
const id = Number(route.params.id)
const busy = ref(false),
  loading = ref(true),
  error = ref('')
const course = ref<Course>(),
  lessons = ref<Lesson[]>([]),
  checks = ref<Checks>()
const needsEnrollment = computed(() => signed.value && !!course.value?.shelf && !course.value.shelf.started)
async function enroll() {
  if (!course.value || busy.value || !needsEnrollment.value) return
  busy.value = true
  try {
    const item = await enrollCourse(course.value)
    if (aborter.signal.aborted) return
    if (!route.params.unit && route.path !== item.to) await router.replace(item.to)
    await load()
  } catch (e) {
    notify(problem(e))
  } finally {
    busy.value = false
  }
}
const canEdit = computed(
  () =>
    !!course.value &&
    signed.value &&
    (can('course.manage') || (can('course.manage_own') && me.value.id === course.value.teacher_id)),
)
const final = computed(() => route.params.unit === 'final')
// A course-level recording may predate the lesson tables. It is readable
// through the protected course endpoint and is never a graded lesson.
const recording = computed(
  () =>
    !!course.value?.has_course_video &&
    (route.params.unit === 'video' || (!route.params.unit && !lessons.value.length)),
)
const active = computed(() =>
  recording.value
    ? undefined
    : final.value
      ? 0
      : route.params.unit
        ? Number(route.params.unit)
        : lessons.value[0]?.id,
)
const lesson = computed(() => lessons.value.find((l) => l.id === active.value))
const lookup = (lessonId?: number) => checks.value?.items.find((c) => c.lesson_id === lessonId)
const checkpoint = computed(() => lookup(active.value))
const next = computed(
  () =>
    lessons.value[lessons.value.findIndex((l) => l.id === active.value) + 1]?.id ||
    (lookup(0) ? 'final' : null),
)
const ready = computed(
  () => !final.value || (!!checks.value?.lessons && checks.value.lessons === checks.value.passed),
)
const notes = ref(false),
  discussion = ref(false),
  answers = ref<number[]>([]),
  message = ref(''),
  video = ref<{
    source: string
    material: Material
    ticket: number
    record: string
    rate?: number
    resumeAt?: number
  }>()
const questions = computed(() =>
  checkpoint.value?.questions?.length
    ? checkpoint.value.questions
    : checkpoint.value
      ? [checkpoint.value]
      : [],
)
const answered = computed(
  () => !!questions.value.length && questions.value.every((_, i) => !!answers.value[i]),
)
const noteKey = computed(() => 'course/' + id + '/' + (recording.value ? 'video' : active.value))
const editOpen = ref(false)
const draft = ref({
  question: '',
  choices: ['', ''],
  solution: 0,
  points: 30,
  bonus: 60,
  certificate: '',
  revision: 0,
})
const aborter = new AbortController()
onBeforeUnmount(() => aborter.abort())
const fetchChecks = async () => {
  checks.value = await api<Checks>('course/checkpoints?course_id=' + id, undefined, aborter.signal)
}
async function load() {
  loading.value = true
  error.value = ''
  try {
    if (!can('course.view')) error.value = t('当前账号未开通课程内容。', 'Course access is required.')
    else if (!Number.isSafeInteger(id) || id < 1) error.value = t('课程不存在', 'Unknown course')
    else {
      const [info, units] = await Promise.all([
        api<{ course: Course }>('course?id=' + id, undefined, aborter.signal),
        api<{ lessons: Lesson[] }>('course/lessons?course_id=' + id, undefined, aborter.signal),
      ])
      course.value = info.course
      lessons.value = units.lessons || []
      if (!needsEnrollment.value) await fetchChecks()
    }
  } catch (e) {
    error.value = problem(e)
  } finally {
    loading.value = false
  }
}
function trimChoice() {
  draft.value.choices.pop()
  draft.value.solution = 0
}
function edit() {
  const item = checkpoint.value
  draft.value = {
    question: item?.question || '',
    choices: [...(item?.choices || ['', ''])],
    solution: 0,
    points: item?.points ?? 30,
    bonus: item?.bonus ?? 60,
    certificate: item?.certificate || '',
    revision: item?.revision || 0,
  }
  editOpen.value = true
}
async function save() {
  if (busy.value || !canEdit.value) return
  busy.value = true
  try {
    const { points, bonus, certificate, ...question } = draft.value
    await api('admin/course/checkpoint', {
      course_id: id,
      lesson_id: active.value,
      ...question,
      ...(final.value ? { points, bonus, certificate } : {}),
    })
    await fetchChecks()
    editOpen.value = false
    notify(t('测验已保存', 'Quiz saved'))
  } catch (e) {
    notify(problem(e))
  } finally {
    busy.value = false
  }
}
async function answer() {
  const q = checkpoint.value
  if (!q || !answered.value || !filesOpened.value || busy.value || !ready.value || !watched.value) return
  busy.value = true
  message.value = ''
  try {
    const grade = await api<{ passed: boolean; awarded: number; retry_at: number; score: number }>(
      'course/answer',
      {
        course_id: id,
        checkpoint_id: q.id,
        revision: q.revision,
        choice: answers.value[0],
        answers: answers.value,
        videos: playbackReport(),
      },
    )
    if (q.id !== checkpoint.value?.id) {
      await fetchChecks()
      return
    }
    if (!grade.passed) {
      message.value = grade.retry_at
        ? t('请在十分钟后再试。', 'Try again in ten minutes.')
        : (questions.value.length > 1 ? grade.score + '% · ' : '') +
          t('再想一想，回到上面的内容找找线索。', 'Try again after reviewing the material.')
      return
    }
    await Promise.all([fetchChecks(), getWallet()])
    notify(
      grade.awarded
        ? t('通过测验，获得 ' + grade.awarded + ' 积分', 'Passed · +' + grade.awarded)
        : t('测验已通过', 'Quiz passed'),
    )
  } catch (e) {
    if (q.id === checkpoint.value?.id) message.value = problem(e)
    await fetchChecks().catch((issue) => {
      if (!aborter.signal.aborted) notify(problem(issue))
    })
  } finally {
    busy.value = false
  }
}
const movie = (m: Material) => m.mime_type?.startsWith('video/') || m.kind === 'video'
const mediaKey = (m: Material) =>
  ['core-video', me.value.id, id, active.value, m.id, m.attachment_id].join('/')
const materials = computed<Material[]>(() =>
  recording.value
    ? [
        {
          courseVideo: true,
          id: 0,
          attachment_id: 0,
          name: t('课程视频', 'Course video'),
          kind: 'video',
          mime_type: 'video/*',
        },
      ]
    : lesson.value?.attachments || [],
)
const videos = computed(() => materials.value.filter(movie))
const watched = computed(() => videos.value.every((m) => watchedAll(mediaKey(m))))
// Older preview servers do not expose ungraded progress. Keep local
// acknowledgements out of grade, certificate and points calculations.
const opened = ref(new Set<number>())
const resourcesFor = (unit: number) => checks.value?.resources?.find((r) => r.lesson_id === unit)
const resource = computed(() => (active.value ? resourcesFor(active.value) : undefined))
const legacyDone = (l: Lesson) =>
  ['reading', me.value.id, id, l.id, ...(l.attachments || []).map((m) => m.attachment_id)].join('/')
function isDone(l: Lesson) {
  const test = lookup(l.id)
  if (test) return !!test.passed_on
  return checks.value?.resources
    ? !!resourcesFor(l.id)?.completed_on
    : account.value.done.includes(legacyDone(l))
}
const playbackReport = () =>
  videos.value.map((m) => {
    const playback = account.value.watched[mediaKey(m)]!
    const [from, to] = playback.ranges[0]!
    return {
      ref_id: m.id,
      attachment_id: m.attachment_id,
      from_ms: Math.round(from * 1000),
      to_ms: Math.round(to * 1000),
      duration_ms: Math.round(playback.duration * 1000),
      ended: playback.ended,
    }
  })
const filesOpened = computed(
  () =>
    checkpoint.value?.files_opened ||
    resource.value?.files_opened ||
    (lesson.value?.attachments || []).every((m) => movie(m) || opened.value.has(m.id)),
)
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
)
const completionHint = computed(() =>
  !watched.value
    ? t('看完视频后可以标记完成。', 'Watch the entire video to finish.')
    : !filesOpened.value
      ? t('请先打开本节的全部资料。', 'Open each file to finish.')
      : !checks.value?.resources
        ? t('本课节进度仅保存在此设备。', 'Progress for this lesson is kept on this device.')
        : '',
)
async function finishLesson() {
  const current = lesson.value
  if (
    !current ||
    !canAcknowledge.value ||
    isDone(current) ||
    busy.value ||
    !watched.value ||
    !filesOpened.value
  )
    return
  if (!checks.value?.resources) {
    account.value.done.push(legacyDone(current))
    return
  }
  if (!resource.value) return
  busy.value = true
  try {
    const input = {
      course_id: id,
      lesson_id: current.id,
      action: 'complete',
      revision: resource.value.revision,
      videos: playbackReport(),
    }
    await latestVisit
    await api('course/library', input, aborter.signal)
    await fetchChecks()
  } catch (e) {
    if (!aborter.signal.aborted) notify(problem(e))
  } finally {
    busy.value = false
  }
}
const signing = ref(false)
let mediaRequest = 0
const links = computed(() => materials.value.filter((m) => !movie(m)))
const firstClip = computed(() => videos.value.find((m) => !watchedAll(mediaKey(m))) || videos.value[0])
const clipIndex = computed(() => videos.value.findIndex((m) => m.id === video.value?.material.id))
function advance(rate: number) {
  const next = videos.value[clipIndex.value + 1]
  if (next && !signing.value) void openMaterial(next, rate)
}
async function openMaterial(m: Material, rate?: number, resumeAt?: number) {
  const ticket = ++mediaRequest
  const selected = active.value
  signing.value = true
  try {
    const { signed_url } = await api<{ signed_url: string }>(
      m.courseVideo
        ? 'course/video?id=' + id
        : 'course/attachment?id=' + m.id + (movie(m) ? '' : '&download=true'),
      undefined,
      aborter.signal,
    )
    if (selected !== active.value || ticket !== mediaRequest || aborter.signal.aborted) return
    if (!signed_url) throw new Error()
    const url = new URL(signed_url, location.origin)
    if (url.username || url.password || !(url.protocol === 'https:' || sameOriginMedia(url.href)))
      throw new Error()
    if (movie(m)) video.value = { source: url.href, material: m, ticket, record: mediaKey(m), rate, resumeAt }
    else {
      const link = document.createElement('a')
      link.href = url.href
      link.target = '_blank'
      link.rel = 'noopener noreferrer'
      link.download = m.name
      link.click()
      opened.value.add(m.id)
    }
  } catch (e) {
    if (ticket === mediaRequest && !aborter.signal.aborted) {
      notify(problem(e))
    }
  } finally {
    if (ticket === mediaRequest) signing.value = false
  }
}
const showFinal = computed(() => !!lookup(0) || (canEdit.value && final.value))
const count = computed(() => lessons.value.length + Number(showFinal.value))
const passed = computed(
  () => lessons.value.filter(isDone).length + Number(!!lookup(0)?.passed_on && readyForFinal.value),
)
const readyForFinal = computed(() => !!checks.value?.lessons && checks.value.passed === checks.value.lessons)
const percent = computed(() =>
  count.value ? Math.min(100, Math.round((100 * passed.value) / count.value)) : 0,
)
const currentIndex = computed(() =>
  final.value ? lessons.value.length : lessons.value.findIndex((l) => l.id === active.value),
)
const previous = computed(() => lessons.value[currentIndex.value - 1])
const title = computed(() =>
  final.value ? t('结课测验', 'Final quiz') : lesson.value?.title || course.value?.title || '',
)
function format(l: Lesson) {
  if (l.kind && kinds[l.kind]) return { icon: kinds[l.kind].icon, text: t(kinds[l.kind].label) }
  if (l.attachments?.some(movie)) return { icon: 'play-fill', text: t('视频', 'Video') }
  if (l.attachments?.length) return { icon: 'file', text: t('文件资料', 'Files') }
  return { icon: 'book-open-text', text: t('阅读', 'Reading') }
}
function exportNotes() {
  if (!course.value) return
  const items: { key: string | number; title: string }[] = lessons.value.map((l) => ({
    key: l.id,
    title: l.title,
  }))
  if (course.value.has_course_video) items.unshift({ key: 'video', title: t('课程视频', 'Course video') })
  if (showFinal.value) items.push({ key: 0, title: t('结课测验', 'Final quiz') })
  download(
    'Starisle-' + id + '-notes.md',
    '# ' +
      course.value.title +
      '\n\n' +
      items
        .map((l) => '## ' + l.title + '\n\n' + (account.value.notes['course/' + id + '/' + l.key] || ''))
        .join('\n\n'),
  )
}
watch(
  () => route.params.unit,
  () => {
    answers.value = []
    message.value = ''
    editOpen.value = false
    notes.value = false
    discussion.value = false
  },
)
const classroomReady = computed(
  () => !!course.value && !loading.value && !error.value && !needsEnrollment.value,
)
watch([lesson, recording, () => route.params.unit, classroomReady], () => {
  ++mediaRequest
  video.value = undefined
  signing.value = false
  const first = firstClip.value
  if (first && classroomReady.value) void openMaterial(first)
})
// Reading a lesson updates the resume link only, never the assessment record.
let latestVisit = Promise.resolve()
watch([lesson, classroomReady], ([unit, ready]) => {
  if (!ready || !unit || !signed.value || !can('course.catalog') || final.value) return
  if (!course.value?.shelf) {
    account.value.last[id] = String(unit.id)
    return
  }
  latestVisit = latestVisit.then(async () => {
    try {
      await api('course/library', { course_id: id, lesson_id: unit.id, action: 'open' })
    } catch (e) {
      if (!aborter.signal.aborted) notify(problem(e))
    }
  })
})
void load()
</script>
<template>
  <div class="class-loader" v-if="loading || error || !course">
    <router-link class="text-link" to="/courses"
      ><Icon name="arrow-left" />{{ t('返回课程', 'Courses') }}</router-link
    >
    <div class="core-skeleton" v-if="loading" role="status" :aria-label="t('载入课堂', 'Loading classroom')">
      <i /><i /><i />
    </div>
    <div v-else class="core-empty" role="alert">
      {{ error || t('没有找到课程', 'Course unavailable') }}
      <button class="text-link" @click="load">{{ t('重试', 'Retry') }}</button>
    </div>
  </div>
  <main v-else-if="needsEnrollment" class="enroll-preview" :data-course-id="id">
    <router-link class="text-link" to="/courses"
      ><Icon name="arrow-left" />{{ t('返回课程', 'Courses') }}</router-link
    >
    <header>
      <p v-if="course.group_name && course.group_name !== course.title" class="muted">
        {{ course.group_name }}
      </p>
      <h1>{{ course.title }}</h1>
      <Author v-if="course.teacher" :author="course.teacher" />
      <p v-if="course.intro" class="enroll-intro">{{ course.intro }}</p>
      <div class="actions">
        <button class="btn primary course-enroll" :disabled="busy" @click="enroll">
          {{ busy ? t('正在报名…', 'Enrolling…') : t('立即报名', 'Enroll Now') }}<Icon name="arrow-right" />
        </button>
        <span class="muted" v-if="course.shelf?.certificate"
          ><Icon name="certificate" />{{ t('完成课程可获得证书', 'Certificate on completion') }}</span
        >
      </div>
    </header>
    <section v-if="lessons.length || course.has_course_video">
      <h2>{{ t('课程大纲', 'Syllabus') }}</h2>
      <div v-if="course.has_course_video" class="outline-preview">
        <Icon name="play-fill" />{{ t('课程视频', 'Course video') }}
      </div>
      <template v-for="(l, i) of lessons" :key="l.id">
        <h3 v-if="l.module && lessons[i - 1]?.module !== l.module">{{ l.module }}</h3>
        <div class="outline-preview">
          <Icon :name="format(l).icon" /><strong>{{ l.title }}</strong
          ><span>{{ format(l).text }}</span>
        </div>
      </template>
      <div v-if="course.shelf?.has_final" class="outline-preview">
        <Icon name="list-checks" />{{ t('结课测验', 'Final quiz') }}
      </div>
    </section>
  </main>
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
          >{{ t('课程视频', 'Course video') }}<small>{{ t('完整录像', 'Full recording') }}</small></span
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
                  ? t(l.minutes + ' 分钟', l.minutes + ' min')
                  : t('第 ' + (i + 1) + ' 节', 'Lesson ' + (i + 1))
              }}{{ lookup(l.id) && l.kind !== 'quiz' ? t(' · 含测验', ' · Quiz') : '' }}</small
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
          >{{ t('结课测验', 'Final quiz')
          }}<small>{{
            lookup(0)?.certificate ? t('通过可获证书', 'Includes certificate') : t('测验', 'Quiz')
          }}</small></span
        >
      </router-link>
    </template>
    <template #progress v-if="count">
      <div class="spread">
        <strong>{{ t('课程进度', 'Course progress') }}</strong
        ><strong>{{ percent }}%</strong>
      </div>
      <div class="progress"><i :style="{ width: percent + '%' }" /></div>
      <div class="spread muted">
        <span>{{ passed }} / {{ count }} {{ t('项已完成', 'completed') }}</span
        ><Icon name="medal" />
      </div>
      <div v-if="checks?.completion_certificate" class="course-award row">
        <Icon name="certificate" />{{
          readyForFinal
            ? t('已获结课证书', 'Certificate earned')
            : t('完成全部课节可获证书', 'Certificate on completion')
        }}
      </div>
    </template>
    <template v-if="(!final && !recording && route.params.unit && !lesson) || (final && !showFinal)">
      <h1>{{ t('课节暂不可用', 'Lesson unavailable') }}</h1>
      <router-link class="text-link" :to="'/learn/' + id"
        >{{ t('返回课程首页', 'Course overview') }}<Icon name="arrow-right"
      /></router-link>
    </template>
    <template v-else>
      <div class="row lesson-kicker" v-if="lesson || final">
        <span
          ><Icon :name="lesson ? format(lesson).icon : 'list-checks'" />
          {{ lesson ? format(lesson).text : t('测验', 'Quiz') }}</span
        ><i class="dot" />{{ currentIndex + 1 }} / {{ count }}
      </div>
      <h1>{{ title }}</h1>
      <RichText v-if="!final && (lesson?.intro || !lesson)" :body="lesson?.intro || course.intro" />
      <div v-if="materials.length" class="core-form">
        <button
          v-for="m in links"
          :key="m.id"
          class="text-link"
          :disabled="signing || busy"
          @click="openMaterial(m)"
        >
          <Icon name="download-simple" />{{ m.name }}
        </button>
        <button
          v-if="firstClip && !video && !signing"
          class="text-link play-lecture"
          @click="openMaterial(firstClip)"
        >
          <Icon name="play-circle" />{{
              t('播放本讲', 'Play lecture')
          }}
        </button>
        <div v-if="!video && signing && videos.length" class="lesson-video" role="status">
          <div class="video-message"><i class="spinner" />{{ t('正在缓冲', 'Buffering') }}</div>
        </div>
        <VideoPlayer
          v-if="video"
          streaming
          :ticket="video.ticket"
          :part="videos.length > 1"
          :resume-at="video.resumeAt"
          :record-id="video.record"
          :source="video.source"
          :title="title"
          :playback-rate="video.rate"
          :continue-playing="video.rate !== undefined"
          @ended="advance"
          @retry="(rate, second) => video && openMaterial(video.material, rate, second)"
        />
        <div v-if="video && videos.length > 1" class="lecture-parts">
          <span>{{ t('连续播放', 'Continuous playback') }} · {{ clipIndex + 1 }} / {{ videos.length }}</span>
          <div role="group" :aria-label="t('本讲进度', 'Lecture progress')">
            <button
              v-for="(clip, i) in videos"
              :key="clip.id"
              :class="{ seen: watchedAll(mediaKey(clip)) }"
              :aria-label="t('第 ' + (i + 1) + ' 段', 'Part ' + (i + 1))"
              :disabled="signing"
              :aria-current="clipIndex === i ? 'step' : undefined"
              @click="openMaterial(clip)"
            >
              <Icon v-if="watchedAll(mediaKey(clip))" name="check-circle-fill" />{{ i + 1 }}
            </button>
          </div>
        </div>
      </div>
      <div v-if="checks?.completion_certificate && readyForFinal" class="core-certificate">
        <Icon name="certificate" />
        <h2>{{ checks.completion_certificate }}</h2>
        <router-link to="/profile?tab=certificates" class="text-link"
          >{{ t('查看证书', 'View certificate') }} <Icon name="arrow-right"
        /></router-link>
      </div>
      <section v-if="(lesson || final) && (checkpoint || canEdit)" class="core-quiz">
        <header class="spread">
          <h2>{{ final ? t('完成课程', 'Finish course') : t('课节测验', 'Lesson quiz') }}</h2>
          <router-link
            class="text-link edit-quiz"
            v-if="canEdit && checkpoint"
            :to="'/studio/' + id + '?lesson=' + (final ? 'final' : lesson?.id)"
            ><Icon name="pencil-simple" />{{ t('编辑测验', 'Edit quiz') }}</router-link
          >
          <button class="text-link edit-quiz" v-else-if="canEdit" @click="edit">
            <Icon name="pencil-simple" />{{
              checkpoint ? t('编辑测验', 'Edit quiz') : t('添加测验', 'Add quiz')
            }}
          </button>
        </header>
        <template v-if="checkpoint">
          <p class="muted" v-if="!ready && !canEdit">
            {{ t('通过全部课节测验后即可参加。', 'Pass all lesson quizzes to unlock this quiz.') }}
          </p>
          <p
            v-else-if="!watched && !checkpoint.passed_on && !canEdit"
            class="muted watch-first"
            role="status"
          >
            {{ t('看完本节视频后即可答题。', 'Watch the lesson videos to unlock the quiz.') }}
          </p>
          <p v-else-if="!filesOpened && !checkpoint.passed_on && !canEdit" class="muted">
            {{ t('打开本节的全部文件资料后即可答题。', 'Open all lesson files to unlock the quiz.') }}
          </p>
          <form @submit.prevent="answer" v-else>
            <p v-if="questions.length > 1" class="quiz-target">
              {{ questions.length }} {{ t('道单选题 · 通过线', 'questions · Pass mark') }}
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
                {{ t('解析', 'Explanation') }} · {{ checkpoint.explanations[qi] }}
              </p>
            </fieldset>
            <span v-if="checkpoint.passed_on" class="core-kind approved passed"
              ><Icon name="check-circle-fill" />{{ t('已通过', 'Passed') }} ·
              {{ checkpoint.score ? checkpoint.score + '% · ' : '' }}{{ day(checkpoint.passed_on) }}</span
            >
            <button
              v-else-if="can('community.interact') && me.id !== course.teacher_id"
              :disabled="!answered || busy || !watched || !filesOpened"
              class="btn primary grade"
            >
              {{ t('提交答案', 'Submit answer') }}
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
          ><Icon name="check-circle-fill" />{{ t('本节已完成', 'Lesson completed') }}</span
        >
        <button
          v-else
          class="btn primary complete-resource"
          :disabled="busy || !watched || !filesOpened"
          @click="finishLesson"
        >
          <Icon name="check-bold" />{{ t('标记为完成', 'Mark as complete') }}
        </button>
        <small v-if="completionHint && (!isDone(lesson) || !checks?.resources)" class="muted">{{
          completionHint
        }}</small>
      </div>
      <footer v-if="previous || (!final && lesson && next)" class="lesson-actions">
        <router-link v-if="previous" class="text-link" :to="'/learn/' + id + '/' + previous.id"
          ><Icon name="arrow-left" />{{ t('上一节', 'Previous lesson') }}</router-link
        ><span v-else />
        <router-link
          v-if="!final && lesson && next"
          class="text-link next-unit"
          :to="'/learn/' + id + '/' + next"
          >{{ next === 'final' ? t('结课测验', 'Final quiz') : t('下一节', 'Next lesson') }}
          <Icon name="arrow-right"
        /></router-link>
      </footer>
    </template>
    <template #overlays>
      <Dialog v-if="notes" :title="t('课程笔记', 'Course notes')" @close="notes = false">
        <MarkdownField v-model="account.notes[noteKey]" :label="title" :rows="10" :max="16000" />
        <p class="muted">
          {{ t('笔记按课节自动保存在本机。', 'Notes for each lesson are saved on this device.') }}
        </p>
        <div class="spread" style="margin-top: 20px">
          <button class="btn soft" @click="exportNotes">
            <Icon name="download-simple" />{{ t('导出全部笔记', 'Export all notes') }}</button
          ><button class="btn" @click="notes = false">{{ t('完成', 'Done') }}</button>
        </div>
      </Dialog>
      <Dialog v-if="discussion" :title="t('课程讨论区', 'Course discussion')" @close="discussion = false"
        ><div class="class-comments">
          <h3>{{ course.title }}</h3>
          <Conversation :item="{ kind: 'course', id }" /></div
      ></Dialog>
      <Dialog
        v-if="editOpen"
        :title="final ? t('结课测验', 'Final quiz') : t('课节测验', 'Lesson quiz')"
        @close="editOpen = false"
      >
        <form @submit.prevent="save" class="core-form quiz-form">
          <label class="field"
            >{{ t('问题', 'Question')
            }}<textarea name="question" maxlength="600" required v-model="draft.question" />
          </label>
          <label class="field" v-for="(_, i) in draft.choices" :key="i"
            >{{ t('选项 ', 'Option ') }}{{ i + 1
            }}<input required name="choice" maxlength="240" v-model="draft.choices[i]"
          /></label>
          <div class="spread">
            <button
              v-if="draft.choices.length < 6"
              type="button"
              class="text-link"
              @click="draft.choices.push('')"
            >
              + {{ t('添加选项', 'Add option') }}
            </button>
            <button v-if="draft.choices.length > 2" type="button" class="text-link" @click="trimChoice">
              {{ t('删除末项', 'Remove last') }}
            </button>
          </div>
          <label class="field"
            >{{ t('正确选项', 'Correct option')
            }}<select name="solution" required v-model="draft.solution">
              <option disabled :value="0">{{ t('请选择', 'Choose') }}</option>
              <option v-for="(_, i) in draft.choices" :key="i" :value="i + 1">{{ i + 1 }}</option>
            </select></label
          >
          <template v-if="final">
            <div class="spread">
              <label class="field"
                >{{ t('测验积分', 'Quiz points')
                }}<input type="number" min="0" max="60" required v-model.number="draft.points"
              /></label>
              <label class="field"
                >{{ t('结课积分', 'Course points')
                }}<input type="number" min="0" max="100" required v-model.number="draft.bonus"
              /></label>
            </div>
            <label class="field"
              >{{ t('证书名称（选填）', 'Certificate name (optional)')
              }}<input name="certificate" maxlength="120" v-model="draft.certificate"
            /></label>
          </template>
          <small v-if="checkpoint" class="muted">{{
            t(
              '保存会更新题目版本，学员需要重新作答，积分不会重复发放。',
              'Editing requires a retake without duplicate rewards.',
            )
          }}</small>
          <button class="btn primary" :disabled="busy || !draft.solution">
            {{ t('保存测验', 'Save quiz') }}
          </button>
        </form>
      </Dialog>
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
