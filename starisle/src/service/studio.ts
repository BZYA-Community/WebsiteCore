import { ref, computed, onBeforeUnmount } from 'vue'
import { api, ApiError, can, courses, getCourses, me, problem, type Course } from './client'
import { courseFileError, courseMime } from './courseFiles'
import { sameOriginMedia } from './env'
import { user } from '../data/catalog'
import { attachments, createUnit } from '../data/editor'
import { initialCourse, clone, type Unit } from '../data/courses'
import { readAsset, saveFiles } from '../data/attachments'
import type { Asset, Edition, Quiz } from '../data/config'
import { state, t, words as w, type Pair } from '../state'

type Group = { id: number; name: string }
export type Lesson = {
  id: number
  title: string
  intro: string
  module: string
  minutes: number
  sort: number
  kind: '' | Unit['kind']
  attachments: NonNullable<Unit['materials']>
  quiz?: Exam
}
type Exam = {
  revision: number
  points?: number
  bonus?: number
  threshold: number
  certificate?: string
  questions: { question: string; choices: string[]; solution: number; explanation: string }[]
}
type Snapshot = Pick<Course, 'id' | 'title' | 'intro' | 'teacher_id' | 'teacher_intro' | 'group_id'> & {
  version: string
  lessons: Lesson[]
  final?: Exam
  completion_certificate?: string
}
function decode(q?: Exam): Quiz {
  return {
    enabled: !!q,
    threshold: q?.threshold || 100,
    points: q?.points ?? 30,
    version: String(q?.revision || 0),
    questions:
      q?.questions.map((x) => ({
        prompt: pair(x.question),
        options: x.choices.map(pair),
        answer: x.solution - 1,
        explanation: pair(x.explanation),
      })) || [],
  }
}
function encode(q?: Quiz) {
  if (!q?.enabled) return undefined
  return {
    revision: Number(q.version),
    threshold: q.threshold,
    questions: q.questions.map((x) => ({
      question: zh(x.prompt),
      choices: x.options.map(zh),
      solution: x.answer + 1,
      explanation: zh(x.explanation),
    })),
  }
}
const pair = (s = '') => w(s, '')
const zh = (p?: Pair) => p?.[0].trim() || ''
const permitted = (item: Course) =>
  can('course.manage') || (can('course.manage_own') && item.teacher_id === me.value.id)
function invalid(zh: string, en: string): never {
  throw new ApiError(t(zh, en), 0, 400)
}
function brief(item: Course) {
  const person = user(item.teacher)
  return {
    ...initialCourse(item.id).course,
    title: pair(item.title),
    lead: pair(item.intro),
    teacherId: item.teacher_id,
    teacher: pair(person.name),
    teacherBadge: person.badge,
    face: person.avatar,
    cover: sameOriginMedia(item.cover),
    instructorBio: item.teacher_intro,
    group: item.group_id,
    topic: pair(item.group_name),
  }
}
function fresh(id: number, group: number) {
  const d = initialCourse(id)
  Object.assign(d.course, { teacherId: me.value.id, teacher: pair(me.value.name), group })
  d.quiz = { enabled: false, points: 30, threshold: 100, questions: [], version: '0' }
  d.template = { enabled: false, title: pair(), message: pair(), issuer: pair(), accent: 'navy' }
  return d
}
function edition(c: Course, data: Snapshot) {
  const d = fresh(c.id, data.group_id)
  d.base = data.version
  const { version, lessons, final, ...fields } = data
  d.course = brief({ ...c, ...fields })
  for (const x of lessons) {
    const files = x.attachments || []
    const kind =
      x.kind ||
      (files.some((f) => f.mime_type.startsWith('video/')) ? 'video' : files.length ? 'file' : 'read')
    d.outline.push({
      ...createUnit(kind, String(x.id)),
      title: pair(x.title),
      module: x.module,
      body: pair(x.intro),
      minutes: x.minutes || undefined,
      materials: files,
      checkpoint: decode(x.quiz),
      sourceKind: x.kind,
    })
  }
  d.quiz = decode(final)
  d.points = final?.bonus ?? 60
  const label = final ? final.certificate : data.completion_certificate
  d.template.enabled = !!label
  d.template.title = pair(label)
  return d
}
export function validateQuiz(q?: Quiz) {
  if (!q?.enabled) return ''
  if (!Number.isInteger(q.threshold) || q.threshold < 1 || q.threshold > 100)
    return t('通过线应为 1–100%。', 'Set a pass mark from 1 to 100%.')
  if (!q.questions.length || q.questions.length > 30)
    return t('请设置 1–30 道题。', 'Include 1–30 questions.')
  for (const [index, item] of q.questions.entries()) {
    if (
      !zh(item.prompt) ||
      item.answer < 0 ||
      item.answer >= item.options.length ||
      item.options.length < 2 ||
      item.options.length > 6 ||
      item.options.some((x) => !zh(x)) ||
      new Set(item.options.map((x) => zh(x).toLowerCase())).size !== item.options.length
    )
      return t(
        '请检查第 ' + (index + 1) + ' 题的题干、选项和正确答案，选项不能重复。',
        'Check question ' + (index + 1) + ' and its distinct options and answer.',
      )
  }
  return ''
}
const queued = (unit: Unit) => [...(unit.asset ? [unit.asset] : []), ...(unit.uploads || [])]
export function courseIssue(d: Edition) {
  const issue = (tab: number, message: string, index?: number) => ({ tab, message, index })
  if (!zh(d.course.title) || !d.course.group)
    return issue(0, t('请填写课程名称并选择分类。', 'Enter a title and category.'))
  if (d.outline.length <= 1)
    return issue(1, t('请先添加课节，再发布课程。', 'Add a lesson before publishing.'))
  for (let i = 1; i < d.outline.length; i++) {
    const unit = d.outline[i]
    const error = (msg: string) => issue(1, t('第 ' + i + ' 节 · ', 'Lesson ' + i + ' · ') + msg, i)
    if (!zh(unit.title)) return error(t('请填写课节标题。', 'Enter a lesson title.'))
    if (
      unit.minutes != null &&
      String(unit.minutes) !== '' &&
      (!Number.isInteger(unit.minutes) || unit.minutes < 0 || unit.minutes > 1440)
    )
      return error(t('时长应为 0–1440 分钟。', 'Enter 0–1440 minutes.'))
    const files = queued(unit)
    if (files.length && !can('course.upload'))
      return error(t('没有课件上传权限。', 'Course upload access is required.'))
    for (const f of files) {
      const why = courseFileError(f, courseMime(f).startsWith('video/'))
      if (why) return error(why)
    }
    const kinds = [...(unit.materials || []).map((x) => x.mime_type), ...files.map(courseMime)]
    if (kinds.length > 100) return error(t('每节最多添加 100 个文件。', 'Attach up to 100 files per lesson.'))
    if (unit.kind === 'video' && !kinds.some((k) => k.startsWith('video/')))
      return error(t('请上传视频或从资料库选择。', 'Upload a video or choose one from your library.'))
    if (unit.kind === 'file' && !kinds.some((k) => !k.startsWith('video/')))
      return error(t('请添加文件资料。', 'Attach a handout.'))
    if (
      unit.kind === 'read' &&
      !zh(unit.body) &&
      !kinds.length &&
      !unit.checkpoint?.enabled &&
      !Number.isInteger(Number(unit.id))
    )
      return error(t('请填写阅读内容。', 'Add reading material.'))
    if (
      (unit.kind === 'quiz' || unit.kind === 'lab') &&
      !unit.checkpoint?.enabled &&
      !(unit.sourceKind === 'lab' && unit.kind === 'lab')
    )
      return error(t('请添加检查学习结果的题目。', 'Add a graded question.'))
    const hint = validateQuiz(unit.checkpoint)
    if (hint) return error(hint)
  }
  if (d.template.enabled && !zh(d.template.title))
    return issue(3, t('请填写证书标题。', 'Enter a certificate title.'))
  const why = validateQuiz(d.quiz)
  if (why) return issue(2, why)
  if (
    d.quiz.enabled &&
    (!Number.isInteger(d.quiz.points) ||
      d.quiz.points < 0 ||
      d.quiz.points > 60 ||
      !Number.isInteger(d.points) ||
      d.points < 0 ||
      d.points > 100)
  )
    return issue(
      2,
      t('测验积分应为 0–60，结课积分应为 0–100。', 'Quiz points must be 0–60 and completion points 0–100.'),
    )
}
async function fileFor(a: Asset) {
  const f = await readAsset(a.id)
  if (!f) invalid('本机没有找到文件，请重新添加。', 'Reattach the missing local file.')
  return f
}
async function cover(a: Asset) {
  const form = new FormData()
  form.append('type', 'public/image')
  const file = await fileFor(a)
  form.append('file', new Blob([await file.arrayBuffer()], { type: file.type }), a.name)
  return (await api<{ content: string }>('attachment', form)).content
}
async function resource(a: Asset) {
  const f = await fileFor(a)
  const input = {
    name: a.name,
    mime_type: courseMime(a),
    size: f.size,
    kind: courseMime(a).startsWith('video/') ? 'resource' : 'attachment',
  }
  const init = await api<{
    attachment_id: number
    upload_url: string
    method: string
    fields?: Record<string, string>
  }>('admin/course/upload/init', input)
  const url = new URL(init.upload_url, location.origin)
  const blob = f.type === input.mime_type ? f : f.slice(0, f.size, input.mime_type)
  let body: BodyInit = blob
  if (
    init.method === 'POST' &&
    url.protocol === 'https:' &&
    url.hostname.endsWith('.aliyuncs.com') &&
    init.fields
  ) {
    const form = new FormData()
    for (const [k, v] of Object.entries(init.fields)) form.append(k, v)
    form.append('file', blob, a.name)
    body = form
  } else if (init.method !== 'PUT' || url.origin !== location.origin)
    invalid('上传地址无效。', 'Invalid upload destination.')
  const result = await fetch(url, {
    method: init.method,
    body,
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    redirect: 'error',
  })
  if (!result.ok) invalid('课节文件上传失败。', 'Lesson upload failed.')
  return api<NonNullable<Unit['materials']>[number]>('admin/course/upload/complete', {
    attachment_id: init.attachment_id,
  })
}

export function useStudio(id: number) {
  const groups = ref<Group[]>([])
  const loading = ref(true),
    failure = ref('')
  const controller = new AbortController()
  onBeforeUnmount(() => controller.abort())
  const signal = controller.signal
  const shelf = computed(() => courses.value.filter(permitted))
  const table = computed(() => {
    const entries = new Map(shelf.value.map((c) => [c.id, brief(c)]))
    for (const draft of Object.values(state.drafts))
      if (draft.course.id === -1 || entries.has(draft.course.id)) entries.set(draft.course.id, draft.course)
    return [...entries.values()].sort(
      (a, b) => Number(!!state.drafts[b.id]) - Number(!!state.drafts[a.id]) || a.id - b.id,
    )
  })
  let prior = fresh(id, 0)
  async function current(courseId: number) {
    const [detail, data] = await Promise.all([
      api<{ course: Course }>('course?id=' + courseId, undefined, signal),
      api<Snapshot>('admin/course/edition?course_id=' + courseId, undefined, signal),
    ])
    if (!permitted(detail.course)) invalid('你没有这门课程的管理权限。', 'You cannot manage this course.')
    return edition(detail.course, data)
  }
  async function load() {
    loading.value = true
    failure.value = ''
    try {
      if (!id) {
        await getCourses()
        return
      }
      groups.value = (await api<{ groups: Group[] }>('course/groups', undefined, signal)).groups || []
      prior = id > 0 ? await current(id) : fresh(id, groups.value[0]?.id || 0)
      const draft = state.drafts[id]
      if (draft && id > 0 && draft.base !== prior.base)
        invalid(
          '线上课程已更新，本机草稿仍保留。请先核对版本。',
          'The course changed since this draft was saved. Your local draft is intact.',
        )
      return clone(draft || prior)
    } catch (e) {
      failure.value = problem(e)
    } finally {
      loading.value = false
    }
  }
  const progress = ref('')
  const uploaded = new Map<string, Lesson['attachments'][number]>()
  let publishedCover: { id: string; url: string } | undefined
  async function save(d: Edition, publish: boolean) {
    await saveFiles(attachments(d))
    if (!publish) {
      state.drafts[id] = clone({ ...d, base: prior.base })
      return
    }
    const issue = courseIssue(d)
    if (issue) throw new ApiError(issue.message, 0, 400)
    const c = d.course
    const existing = prior.outline.slice(1)
    const removed = existing.filter((x) => !d.outline.some((y) => y.id === x.id)).map((x) => Number(x.id))
    const remove_quizzes = existing
      .filter((x) => x.checkpoint?.enabled && d.outline.some((y) => y.id === x.id && !y.checkpoint?.enabled))
      .map((x) => Number(x.id))
    if (prior.quiz.enabled && !d.quiz.enabled) remove_quizzes.push(0)
    if (
      (removed.length || remove_quizzes.length) &&
      !window.confirm(
        t(
          '发布将移除 ' +
            removed.length +
            ' 个已上线课节、' +
            remove_quizzes.length +
            ' 个测验和对应的学习记录。确认继续？',
          'Remove ' +
            removed.length +
            ' published lessons and ' +
            remove_quizzes.length +
            ' quizzes and related progress?',
        ),
      )
    )
      throw new ApiError(t('已取消发布。', 'Publication cancelled.'), 0, 400)
    const lessons = []
    let done = 0
    const total = d.outline.flatMap(queued).length
    try {
      if (c.artwork && publishedCover?.id !== c.artwork.id) {
        progress.value = t('正在上传封面', 'Uploading cover')
        publishedCover = { id: c.artwork.id, url: await cover(c.artwork) }
      }
      for (const u of d.outline.slice(1)) {
        const files = [...(u.materials || [])]
        for (const f of queued(u)) {
          progress.value = t('正在上传课件 ', 'Uploading material ') + ++done + ' / ' + total + ' · ' + f.name
          if (!uploaded.has(f.id)) uploaded.set(f.id, await resource(f))
          files.push(uploaded.get(f.id)!)
        }
        const old = existing.find((x) => x.id === u.id)
        lessons.push({
          id: old ? Number(u.id) : 0,
          title: zh(u.title),
          intro: zh(u.body),
          module: u.module?.trim() || '',
          kind: old?.sourceKind === '' && old.kind === u.kind ? '' : u.kind,
          minutes: u.minutes || 0,
          quiz: encode(u.checkpoint),
          attachments: files.map(({ attachment_id, name, kind }) => ({ attachment_id, name, kind })),
        })
      }
      progress.value = t('正在发布整门课程…', 'Publishing course…')
      const input = {
        id: id > 0 ? id : 0,
        version: prior.base || '',
        group_id: c.group,
        teacher_id: c.teacherId,
        title: zh(c.title),
        intro: zh(c.lead),
        teacher_intro: c.instructorBio,
        cover: c.artwork ? publishedCover?.url : '',
        lessons,
        removed,
        remove_quizzes,
        completion_certificate: !d.quiz.enabled && d.template.enabled ? zh(d.template.title) : '',
        final: d.quiz.enabled
          ? {
              ...encode(d.quiz),
              points: d.quiz.points,
              bonus: d.points,
              certificate: d.template.enabled ? zh(d.template.title) : '',
            }
          : undefined,
      }
      await api('admin/course/edition', input)
      delete state.drafts[id]
    } finally {
      progress.value = ''
    }
  }
  return { load, loading, failure, groups, table, shelf, save, progress }
}
