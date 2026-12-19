import { ref, computed, onBeforeUnmount } from 'vue';
import {
  api,
  ApiError,
  can,
  courses,
  getCourses,
  me,
  problem,
  type Course,
} from './client';
import { courseFileError, courseMime } from './courseFiles';
import { sameOriginMedia } from './env';
import { user } from '../data/catalog';
import { attachments, createUnit } from '../data/editor';
import { initialCourse, clone, type Unit } from '../data/courses';
import { readAsset, saveFiles } from '../data/attachments';
import type { Asset, Edition, Quiz } from '../data/config';
import { state, words as w, type Pair } from '../store';
import { t } from '../locales';

type Group = { id: number; name: string };
export type Lesson = {
  id: number;
  title: string;
  intro: string;
  module: string;
  minutes: number;
  sort: number;
  kind: '' | Unit['kind'];
  attachments: NonNullable<Unit['materials']>;
  quiz?: Exam;
};
type Exam = {
  revision: number;
  points?: number;
  bonus?: number;
  threshold: number;
  certificate?: string;
  questions: {
    question: string;
    choices: string[];
    solution: number;
    explanation: string;
  }[];
};
type Snapshot = Pick<
  Course,
  'id' | 'title' | 'intro' | 'teacher_id' | 'teacher_intro' | 'group_id'
> & {
  version: string;
  lessons: Lesson[];
  final?: Exam;
  completion_certificate?: string;
};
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
  };
}
function encode(q?: Quiz) {
  if (!q?.enabled) return undefined;
  return {
    revision: Number(q.version),
    threshold: q.threshold,
    questions: q.questions.map((x) => ({
      question: zh(x.prompt),
      choices: x.options.map(zh),
      solution: x.answer + 1,
      explanation: zh(x.explanation),
    })),
  };
}
const pair = (s = '') => w(s, '');
const zh = (p?: Pair) => p?.[0].trim() || '';
const permitted = (item: Course) =>
  can('course.manage') ||
  (can('course.manage_own') && item.teacher_id === me.value.id);
function invalid(message: string): never {
  throw new ApiError(message, 0, 400);
}
function brief(item: Course) {
  const person = user(item.teacher);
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
  };
}
function fresh(id: number, group: number) {
  const d = initialCourse(id);
  Object.assign(d.course, {
    teacherId: me.value.id,
    teacher: pair(me.value.name),
    group,
  });
  d.quiz = {
    enabled: false,
    points: 30,
    threshold: 100,
    questions: [],
    version: '0',
  };
  d.template = {
    enabled: false,
    title: pair(),
    message: pair(),
    issuer: pair(),
    accent: 'navy',
  };
  return d;
}
function edition(c: Course, data: Snapshot) {
  const d = fresh(c.id, data.group_id);
  d.base = data.version;
  const { version: _version, lessons, final, ...fields } = data;
  d.course = brief({ ...c, ...fields });
  for (const x of lessons) {
    const files = x.attachments || [];
    const kind =
      x.kind ||
      (files.some((f) => f.mime_type.startsWith('video/'))
        ? 'video'
        : files.length
          ? 'file'
          : 'read');
    d.outline.push({
      ...createUnit(kind, String(x.id)),
      title: pair(x.title),
      module: x.module,
      body: pair(x.intro),
      minutes: x.minutes || undefined,
      materials: files,
      checkpoint: decode(x.quiz),
      sourceKind: x.kind,
    });
  }
  d.quiz = decode(final);
  d.points = final?.bonus ?? 60;
  const label = final ? final.certificate : data.completion_certificate;
  d.template.enabled = !!label;
  d.template.title = pair(label);
  return d;
}
export function validateQuiz(q?: Quiz) {
  if (!q?.enabled) return '';
  if (!Number.isInteger(q.threshold) || q.threshold < 1 || q.threshold > 100)
    return t('courseEditor.setPassMarkFrom1100');
  if (!q.questions.length || q.questions.length > 30)
    return t('courseEditor.include130Questions');
  for (const [index, item] of q.questions.entries()) {
    if (
      !zh(item.prompt) ||
      item.answer < 0 ||
      item.answer >= item.options.length ||
      item.options.length < 2 ||
      item.options.length > 6 ||
      item.options.some((x) => !zh(x)) ||
      new Set(item.options.map((x) => zh(x).toLowerCase())).size !==
        item.options.length
    )
      return t('courseEditor.checkQuestionIndexAndItsDistinctOptions', {
        index: index + 1,
      });
  }
  return '';
}
const queued = (unit: Unit) => [
  ...(unit.asset ? [unit.asset] : []),
  ...(unit.uploads || []),
];
export function courseIssue(d: Edition) {
  const issue = (tab: number, message: string, index?: number) => ({
    tab,
    message,
    index,
  });
  if (!zh(d.course.title) || !d.course.group)
    return issue(0, t('courseEditor.enterATitleAndCategory'));
  if (d.outline.length <= 1)
    return issue(1, t('courseEditor.addALessonBeforePublishing'));
  for (let i = 1; i < d.outline.length; i++) {
    const unit = d.outline[i];
    const error = (msg: string) =>
      issue(1, t('courseEditor.lessonI', { i }) + msg, i);
    if (!zh(unit.title)) return error(t('courseEditor.enterALessonTitle'));
    if (
      unit.minutes != null &&
      String(unit.minutes) !== '' &&
      (!Number.isInteger(unit.minutes) ||
        unit.minutes < 0 ||
        unit.minutes > 1440)
    )
      return error(t('courseEditor.enter01440Minutes'));
    const files = queued(unit);
    if (files.length && !can('course.upload'))
      return error(t('courseEditor.courseUploadAccessIsRequired'));
    for (const f of files) {
      const why = courseFileError(f, courseMime(f).startsWith('video/'));
      if (why) return error(why);
    }
    const kinds = [
      ...(unit.materials || []).map((x) => x.mime_type),
      ...files.map(courseMime),
    ];
    if (kinds.length > 100)
      return error(t('courseEditor.attachUp100FilesPerLesson'));
    if (unit.kind === 'video' && !kinds.some((k) => k.startsWith('video/')))
      return error(t('courseEditor.uploadVideoOrChooseOneFromLibrary'));
    if (unit.kind === 'file' && !kinds.some((k) => !k.startsWith('video/')))
      return error(t('courseEditor.attachAHandout'));
    if (
      unit.kind === 'read' &&
      !zh(unit.body) &&
      !kinds.length &&
      !unit.checkpoint?.enabled &&
      !Number.isInteger(Number(unit.id))
    )
      return error(t('courseEditor.addReadingMaterial'));
    if (
      (unit.kind === 'quiz' || unit.kind === 'lab') &&
      !unit.checkpoint?.enabled &&
      !(unit.sourceKind === 'lab' && unit.kind === 'lab')
    )
      return error(t('courseEditor.addAGradedQuestion'));
    const hint = validateQuiz(unit.checkpoint);
    if (hint) return error(hint);
  }
  if (d.template.enabled && !zh(d.template.title))
    return issue(3, t('courseEditor.enterACertificateTitle'));
  const why = validateQuiz(d.quiz);
  if (why) return issue(2, why);
  if (
    d.quiz.enabled &&
    (!Number.isInteger(d.quiz.points) ||
      d.quiz.points < 0 ||
      d.quiz.points > 60 ||
      !Number.isInteger(d.points) ||
      d.points < 0 ||
      d.points > 100)
  )
    return issue(2, t('courseEditor.quizPointsMustBe060And'));
}
async function fileFor(a: Asset) {
  const f = await readAsset(a.id);
  if (!f) invalid(t('courseEditor.reattachTheMissingLocalFile'));
  return f;
}
async function cover(a: Asset) {
  const form = new FormData();
  form.append('type', 'public/image');
  const file = await fileFor(a);
  form.append(
    'file',
    new Blob([await file.arrayBuffer()], { type: file.type }),
    a.name,
  );
  return (await api<{ content: string }>('attachment', form)).content;
}
async function resource(a: Asset) {
  const f = await fileFor(a);
  const input = {
    name: a.name,
    mime_type: courseMime(a),
    size: f.size,
    kind: courseMime(a).startsWith('video/') ? 'resource' : 'attachment',
  };
  const init = await api<{
    attachment_id: number;
    upload_url: string;
    method: string;
    fields?: Record<string, string>;
  }>('admin/course/upload/init', input);
  const url = new URL(init.upload_url, location.origin);
  const blob =
    f.type === input.mime_type ? f : f.slice(0, f.size, input.mime_type);
  let body: BodyInit = blob;
  if (
    init.method === 'POST' &&
    url.protocol === 'https:' &&
    url.hostname.endsWith('.aliyuncs.com') &&
    init.fields
  ) {
    const form = new FormData();
    for (const [k, v] of Object.entries(init.fields)) form.append(k, v);
    form.append('file', blob, a.name);
    body = form;
  } else if (init.method !== 'PUT' || url.origin !== location.origin)
    invalid(t('courseEditor.invalidUploadDestination'));
  const result = await fetch(url, {
    method: init.method,
    body,
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    redirect: 'error',
  });
  if (!result.ok) invalid(t('courseEditor.lessonUploadFailed'));
  return api<NonNullable<Unit['materials']>[number]>(
    'admin/course/upload/complete',
    {
      attachment_id: init.attachment_id,
    },
  );
}

export function useStudio(id: number) {
  const groups = ref<Group[]>([]);
  const loading = ref(true),
    failure = ref('');
  const controller = new AbortController();
  onBeforeUnmount(() => controller.abort());
  const signal = controller.signal;
  const shelf = computed(() => courses.value.filter(permitted));
  const table = computed(() => {
    const entries = new Map(shelf.value.map((c) => [c.id, brief(c)]));
    for (const draft of Object.values(state.drafts))
      if (draft.course.id === -1 || entries.has(draft.course.id))
        entries.set(draft.course.id, draft.course);
    return [...entries.values()].sort(
      (a, b) =>
        Number(!!state.drafts[b.id]) - Number(!!state.drafts[a.id]) ||
        a.id - b.id,
    );
  });
  let prior = fresh(id, 0);
  async function current(courseId: number) {
    const [detail, data] = await Promise.all([
      api<{ course: Course }>('course?id=' + courseId, undefined, signal),
      api<Snapshot>(
        'admin/course/edition?course_id=' + courseId,
        undefined,
        signal,
      ),
    ]);
    if (!permitted(detail.course))
      invalid(t('courseEditor.youCannotManageThisCourse'));
    return edition(detail.course, data);
  }
  async function load() {
    loading.value = true;
    failure.value = '';
    try {
      if (!id) {
        await getCourses();
        return;
      }
      groups.value =
        (await api<{ groups: Group[] }>('course/groups', undefined, signal))
          .groups || [];
      prior = id > 0 ? await current(id) : fresh(id, groups.value[0]?.id || 0);
      const draft = state.drafts[id];
      if (draft && id > 0 && draft.base !== prior.base)
        invalid(t('courseEditor.courseChangedSinceDraftWasSavedLocal'));
      return clone(draft || prior);
    } catch (e) {
      failure.value = problem(e);
    } finally {
      loading.value = false;
    }
  }
  const progress = ref('');
  const uploaded = new Map<string, Lesson['attachments'][number]>();
  let publishedCover: { id: string; url: string } | undefined;
  async function save(d: Edition, publish: boolean) {
    await saveFiles(attachments(d));
    if (!publish) {
      state.drafts[id] = clone({ ...d, base: prior.base });
      return;
    }
    const issue = courseIssue(d);
    if (issue) throw new ApiError(issue.message, 0, 400);
    const c = d.course;
    const existing = prior.outline.slice(1);
    const removed = existing
      .filter((x) => !d.outline.some((y) => y.id === x.id))
      .map((x) => Number(x.id));
    const remove_quizzes = existing
      .filter(
        (x) =>
          x.checkpoint?.enabled &&
          d.outline.some((y) => y.id === x.id && !y.checkpoint?.enabled),
      )
      .map((x) => Number(x.id));
    if (prior.quiz.enabled && !d.quiz.enabled) remove_quizzes.push(0);
    if (
      (removed.length || remove_quizzes.length) &&
      !window.confirm(
        t('courseEditor.confirmRemoveLessons', {
          lessons: removed.length,
          quizzes: remove_quizzes.length,
        }),
      )
    )
      throw new ApiError(t('courseEditor.publicationCancelled'), 0, 400);
    const lessons = [];
    let done = 0;
    const total = d.outline.flatMap(queued).length;
    try {
      if (c.artwork && publishedCover?.id !== c.artwork.id) {
        progress.value = t('courseEditor.uploadingCover');
        publishedCover = { id: c.artwork.id, url: await cover(c.artwork) };
      }
      for (const u of d.outline.slice(1)) {
        const files = [...(u.materials || [])];
        for (const f of queued(u)) {
          progress.value =
            t('courseEditor.uploadingMaterial') +
            ++done +
            ' / ' +
            total +
            ' · ' +
            f.name;
          if (!uploaded.has(f.id)) uploaded.set(f.id, await resource(f));
          files.push(uploaded.get(f.id)!);
        }
        const old = existing.find((x) => x.id === u.id);
        lessons.push({
          id: old ? Number(u.id) : 0,
          title: zh(u.title),
          intro: zh(u.body),
          module: u.module?.trim() || '',
          kind: old?.sourceKind === '' && old.kind === u.kind ? '' : u.kind,
          minutes: u.minutes || 0,
          quiz: encode(u.checkpoint),
          attachments: files.map(({ attachment_id, name, kind }) => ({
            attachment_id,
            name,
            kind,
          })),
        });
      }
      progress.value = t('courseEditor.publishingCourse');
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
        completion_certificate:
          !d.quiz.enabled && d.template.enabled ? zh(d.template.title) : '',
        final: d.quiz.enabled
          ? {
              ...encode(d.quiz),
              points: d.quiz.points,
              bonus: d.points,
              certificate: d.template.enabled ? zh(d.template.title) : '',
            }
          : undefined,
      };
      await api('admin/course/edition', input);
      delete state.drafts[id];
    } finally {
      progress.value = '';
    }
  }
  return { load, loading, failure, groups, table, shelf, save, progress };
}
