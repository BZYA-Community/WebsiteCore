import { account, state, notify, name } from '../store';
import { t } from '../locales';
import {
  type Course,
  type Unit,
  activityKey,
  canFinish,
  evidenceKey,
  unitDone,
  progress,
  certificateFor,
  quizFor,
  clone,
  scoreFor,
} from './courses';
import { today, markStudy, refreshDay } from './study';
import { creditOnce } from './points';
import type { Certificate } from './config';

export function issue(c: Course) {
  if (!state.role) return '';
  const { count, total } = progress(c);
  if (!total || count !== total) return '';
  refreshDay();
  const learner = account.value;
  const awarded = creditOnce('course/' + c.id, {
    title: clone(c.title),
    kind: 'course',
    day: today.value,
    amount: state.editions[c.id]?.points ?? 60,
    path: '/learn/' + c.id + '/intro',
  });
  const template = certificateFor(c);
  if (template.enabled && !learner.certificates[c.id]) {
    const cert: Certificate = {
      course: clone(c.title),
      courseId: c.id,
      template: clone(template),
      code: 'SI-' + c.id + '-' + crypto.randomUUID().slice(0, 8).toUpperCase(),
      date: today.value,
      holder: [name.value, name.value],
      score: quizFor(c).enabled ? scoreFor(c)?.score : undefined,
    };
    learner.certificates[c.id] = cert;
    return t('course.completedCertificateOnProfile');
  }
  return awarded ? t('course.courseCompleteWellDone') : '';
}
export function finishUnit(c: Course, u: Unit) {
  if (u.kind === 'quiz' || !canFinish(c, u) || unitDone(c, u)) return;
  const evidence = evidenceKey(c, u);
  if (!account.value.done.includes(evidence)) account.value.done.push(evidence);
  markStudy(activityKey(c, u), true);
  notify(issue(c) || t('course.completed'));
}
export function undoUnit(c: Course, u: Unit) {
  if (u.kind === 'quiz' || !unitDone(c, u)) return;
  const index = account.value.done.indexOf(evidenceKey(c, u));
  if (index >= 0) account.value.done.splice(index, 1);
  markStudy(activityKey(c, u), false);
  notify(t('course.markedIncomplete'));
}
export function grade(c: Course, answers: number[]) {
  const quiz = quizFor(c);
  if (
    !quiz.enabled ||
    !quiz.questions.length ||
    quiz.questions.some(
      (q, i) =>
        !Number.isInteger(answers[i]) ||
        answers[i] < 0 ||
        answers[i] >= q.options.length,
    )
  )
    return;
  refreshDay();
  const correct = quiz.questions.filter(
    (q, i) => q.answer === answers[i],
  ).length;
  const count = quiz.questions.length;
  const passed = 100 * correct >= count * quiz.threshold;
  const score = Math.floor((100 * correct) / count);
  const prior = scoreFor(c);
  account.value.scores[c.id] = {
    version: quiz.version,
    score: Math.max(prior?.score || 0, score),
    attempts: (prior?.attempts || 0) + 1,
    passed: passed || !!prior?.passed,
  };
  if (passed) {
    const first = creditOnce('quiz/' + c.id, {
      kind: 'quiz',
      amount: quiz.points,
      title: clone(c.title),
      day: today.value,
      path: '/learn/' + c.id + '/quiz',
    });
    const completed = issue(c);
    if (completed) notify(completed);
    else if (first && quiz.points)
      notify(t('course.quizPassedPointsPoints', { points: quiz.points }));
  }
  return { correct, count, score, passed };
}
export function downloaded(c: Course, u: Unit, index: number) {
  const key = evidenceKey(c, u) + '/' + index;
  if (!account.value.downloads.includes(key)) account.value.downloads.push(key);
}
