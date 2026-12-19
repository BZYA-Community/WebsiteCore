import { state, words as w, type Pair } from '../store';
import { t } from '../locales';
import {
  type Unit,
  clone,
  editionFor,
  courses,
  initialCourse,
  taskFor,
  type Course,
} from './courses';
import type { Edition } from './config';
import { saveFiles } from './attachments';

export function newId() {
  return (
    Math.max(
      1000,
      ...courses.map((c) => c.id),
      ...Object.keys(state.drafts).map(Number),
    ) + 1
  );
}
export function draft(id: number) {
  if (state.drafts[id]) return clone(state.drafts[id]);
  const live = courses.find((c) => c.id === id);
  return live ? editionFor(live) : initialCourse(id);
}
export const blank = (): Pair => w('', '');
const has = (value?: Pair) => value?.some((row) => !!row.trim());
const range = (n: number, min: number, max: number) =>
  Number.isInteger(n) && n >= min && n <= max;
export function createUnit(
  kind: Unit['kind'] = 'read',
  id: string = crypto.randomUUID(),
): Unit {
  return {
    id,
    kind,
    title: blank(),
    body: blank(),
    duration: w('5 分钟', '5 min'),
    minutes: 5,
    custom: true,
  };
}
export function validate(
  d: Edition,
): { tab: number; index?: number; message: string } | undefined {
  const c = d.course;
  if (
    !has(c.title) ||
    !has(c.teacher) ||
    !has(c.lead) ||
    !has(c.topic) ||
    !has(c.level) ||
    !range(d.points, 0, 100)
  )
    return {
      tab: 0,
      message: t(
        'courseEditor.provideTitleInstructorTopicLevelAndIntroduction',
      ),
    };
  if (d.outline.length < 2)
    return {
      tab: 1,
      message: t('courseEditor.addAtLeastOneLessonAfterIntroduction'),
    };
  for (const [i, u] of d.outline.entries()) {
    const message = (text: string) => ({
      tab: 1,
      index: i,
      message: t('courseEditor.itemIndex', { index: i + 1 }) + ' · ' + text,
    });
    if (!has(u.title)) return message(t('courseEditor.addALessonTitle'));
    if (u.minutes !== undefined && !range(u.minutes, 1, 1440))
      return message(t('courseEditor.durationMustBe11440Minutes'));
    if (
      (u.kind === 'video' || u.kind === 'file') &&
      !u.asset &&
      (u.custom || u.id !== u.kind)
    )
      return message(t('courseEditor.chooseAVideoOrResourceFile'));
    if (
      (u.custom && (u.kind === 'read' || u.kind === 'lab') && !has(u.body)) ||
      (u.lesson && !has(u.lesson.text)) ||
      (u.kind === 'lab' && !has(taskFor(c, u)))
    )
      return message(t('courseEditor.enterLessonContentOrLabInstructions'));
    if (
      (u.task && !has(u.task)) ||
      (u.lesson?.task && !has(u.lesson.task)) ||
      (u.id === 'review' && !u.custom && !has(c.task))
    )
      return message(t('courseEditor.addTaskOrTurnOff'));
  }
  const quiz = d.quiz;
  if (quiz.enabled) {
    if (
      !range(quiz.threshold, 1, 100) ||
      !range(quiz.points, 0, 100) ||
      !quiz.questions.length
    )
      return {
        tab: 2,
        message: t('courseEditor.setPassMark1100PointsFrom'),
      };
    for (const [index, q] of quiz.questions.entries()) {
      const repeated = [0, 1].some(
        (locale) =>
          new Set(
            q.options.map((o) =>
              (o[locale] || o[1 - locale]).trim().toLowerCase(),
            ),
          ).size < q.options.length,
      );
      if (
        !has(q.prompt) ||
        q.options.length < 2 ||
        q.options.some((x) => !has(x)) ||
        repeated ||
        !range(q.answer, 0, q.options.length - 1)
      )
        return {
          tab: 2,
          message: t(
            'courseEditor.reviewQuestionIndexAddPromptDistinctOptions',
            { index: index + 1 },
          ),
        };
    }
  }
  if (
    d.template.enabled &&
    (!has(d.template.title) ||
      !has(d.template.issuer) ||
      !has(d.template.message))
  )
    return {
      tab: 3,
      message: t('courseEditor.fillCredentialTitleIssuerAndMessage'),
    };
}
function material(c: Course, u: Unit) {
  if (u.kind === 'video' || u.kind === 'file') return [u.kind, u.asset?.id];
  return [u.kind, taskFor(c, u)];
}
export function attachments(d: Edition) {
  return [
    d.course.artwork,
    d.template.background,
    ...d.outline.flatMap((u) => [u.asset, ...(u.uploads || [])]),
  ];
}
export async function saveEdition(source: Edition, publish: boolean) {
  if (state.role !== 'admin') throw Error('Permission denied');
  const d = clone(source);
  const c = d.course;
  await saveFiles(attachments(d));
  if (state.role !== 'admin') throw Error('Permission denied');
  if (!publish) {
    state.drafts[c.id] = d;
    return;
  }
  const current = courses.find((x) => x.id === c.id);
  const previous = current ? editionFor(current) : undefined;
  const { quiz } = d;
  if (
    !previous ||
    JSON.stringify([quiz.enabled, quiz.threshold, quiz.questions]) !==
      JSON.stringify([
        previous.quiz.enabled,
        previous.quiz.threshold,
        previous.quiz.questions,
      ])
  )
    quiz.version = crypto.randomUUID();
  else quiz.version = previous.quiz.version;
  c.cover = c.artwork
    ? 'upload:' + c.artwork.id
    : c.cover.startsWith('upload:')
      ? ''
      : c.cover;
  if (
    !current ||
    JSON.stringify(c.teacher) !== JSON.stringify(current.teacher)
  ) {
    c.teacherBadge = '';
    c.face = '';
    c.instructorBio = '';
  }
  for (const u of d.outline) {
    if (u.minutes) u.duration = w(u.minutes + ' 分钟', u.minutes + ' min');
    if (u.lesson) u.lesson.title = u.title;
    if (u.body && !has(u.body)) delete u.body;
    const before = previous?.outline.find((x) => x.id === u.id);
    if (
      before &&
      previous &&
      JSON.stringify(material(c, u)) !==
        JSON.stringify(material(previous.course, before))
    )
      u.revision = crypto.randomUUID();
  }
  c.lessons = d.outline
    .filter((u) => u.lesson || (u.custom && u.kind === 'read'))
    .map(
      (u) =>
        u.lesson || {
          id: u.id,
          title: u.title,
          text: u.body || blank(),
          demo: false,
          task: u.task,
        },
    );
  state.editions[c.id] = d;
  delete state.drafts[c.id];
}
