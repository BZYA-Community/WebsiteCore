import { api, can, me, type PublicUser } from './client';
import { t } from '../locales';
type Task = {
  id: number;
  kind: string;
  author_id: number;
  target_id: number;
  revision: number;
  state: string;
  ai_required?: boolean;
  handoff_reason?: string;
  assignee_id: number;
  created_on: number;
};
export type Row = {
  model?: string;
  attempts?: number;
  task: Task;
  category: string;
  author: PublicUser;
  title?: string;
  body?: string;
  text: string;
  images: string[];
  image_slots?: Record<string, number>;
  tags?: string[];
  other_media?: boolean;
  can_decide: boolean;
  feedback?: string;
  outcome?: string;
  reference_id?: number;
  reference_kind?: string;
  unavailable?: boolean;
};

export function category(kind: string) {
  return (
    (
      {
        post: t('common.post'),
        project: t('common.project'),
        paper: t('common.paper'),
        column: t('adminAudit.column'),
        comment: t('common.comment'),
        reply: t('common.reply'),
        column_comment: t('adminAudit.articleComment'),
        course_question: t('adminAudit.courseDiscussion'),
        course_answer: t('adminAudit.courseReply'),
        nickname: t('adminAudit.name'),
        avatar: t('adminAudit.avatar'),
        profile: t('adminAudit.profile'),
        about: t('adminAudit.profile'),
      } as Record<string, string>
    )[kind] || t('common.other')
  );
}
export function mayReview(row: Row) {
  return (
    row.task.state === 'pending' &&
    !row.task.ai_required &&
    !row.unavailable &&
    row.can_decide &&
    can('content.review') &&
    row.task.author_id !== me.value.id
  );
}
export function reviewStatus(row: Row) {
  const task = row.task;
  if (task.state !== 'pending')
    return row.outcome === 'approve'
      ? t('common.approved')
      : row.outcome === 'reject'
        ? t('adminAudit.rejected')
        : t('adminAudit.closed');
  if (task.ai_required) return t('common.aiReview');
  if (mayReview(row))
    return task.assignee_id === me.value.id
      ? t('adminAudit.assignedToMe')
      : t('adminAudit.operatorReview');
  return t('common.readOnly');
}
export function viewReason(row: Row) {
  if (row.task.state !== 'pending')
    return t('adminAudit.thisReviewHasAlreadyClosed');
  if (row.task.ai_required)
    return t('adminAudit.aiReviewProgressUncertainDecisionsWillGo');
  if (row.task.author_id === me.value.id)
    return t('adminAudit.differentReviewerMustDecideOwnSubmission');
  if (!can('content.review'))
    return t('adminAudit.accountCanViewReviewsAssignedReviewerOr');
  if (!row.task.assignee_id)
    return t('adminAudit.taskUnassignedOperatorCanReview');
  if (row.task.assignee_id !== me.value.id)
    return t('adminAudit.anotherReviewerAssignedTask');
  return t('adminAudit.assignmentHasExpiredOrChangedRefreshQueue');
}
export function taskText(row: Row) {
  switch (row.task.kind) {
    case 'nickname':
      return t('adminAudit.proposedName') + ' · ' + row.text;
    case 'avatar':
      return t('adminAudit.avatarChangeRequest');
    default:
      return row.text;
  }
}
export async function decideReview(row: Row, approve: boolean, reason: string) {
  const r = row.task;
  // Each task keeps its original decision endpoint and revision guard even
  // when different kinds of submissions share one page.
  const commentType = [
    'comment',
    'reply',
    'course_question',
    'course_answer',
  ].indexOf(r.kind);
  const endpoint =
    commentType >= 0
      ? 'comment'
      : r.kind === 'column_comment'
        ? 'column'
        : r.kind === 'about'
          ? 'profile'
          : r.kind;
  const payload =
    endpoint === 'post'
      ? { post_id: r.target_id }
      : commentType >= 0
        ? { id: r.target_id, comment_type: commentType }
        : endpoint === 'column'
          ? { target_id: r.target_id, kind: r.kind }
          : { user_id: r.target_id };
  await api('admin/audit/' + endpoint, {
    ...payload,
    task_id: r.id,
    revision: r.revision,
    action: approve ? 'approve' : 'reject',
    reason: reason.trim(),
  });
}
