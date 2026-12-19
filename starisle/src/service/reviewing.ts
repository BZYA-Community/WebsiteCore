import { api, can, me, type PublicUser } from './client'
import { t } from '../state'
type Task = {
  id: number
  kind: string
  author_id: number
  target_id: number
  revision: number
  state: string
  ai_required?: boolean
  handoff_reason?: string
  assignee_id: number
  created_on: number
}
export type Row = {
  model?: string
  attempts?: number
  task: Task
  category: string
  author: PublicUser
  title?: string
  body?: string
  text: string
  images: string[]
  image_slots?: Record<string, number>
  tags?: string[]
  other_media?: boolean
  can_decide: boolean
  feedback?: string
  outcome?: string
  reference_id?: number
  reference_kind?: string
  unavailable?: boolean
}

export function category(kind: string) {
  return (
    (
      {
        post: t('动态', 'Post'),
        project: t('项目', 'Project'),
        paper: t('论文', 'Paper'),
        column: t('专栏', 'Article'),
        comment: t('评论', 'Comment'),
        reply: t('回复', 'Reply'),
        column_comment: t('文章评论', 'Article comment'),
        course_question: t('课程讨论', 'Course question'),
        course_answer: t('课程回复', 'Course reply'),
        nickname: t('昵称', 'Name'),
        avatar: t('头像', 'Avatar'),
        profile: t('个人资料', 'Profile'),
        about: t('个人资料', 'Profile'),
      } as Record<string, string>
    )[kind] || t('其他', 'Other')
  )
}
export function mayReview(row: Row) {
  return (
    row.task.state === 'pending' &&
    !row.task.ai_required &&
    !row.unavailable &&
    row.can_decide &&
    can('content.review') &&
    row.task.author_id !== me.value.id
  )
}
export function reviewStatus(row: Row) {
  const task = row.task
  if (task.state !== 'pending')
    return row.outcome === 'approve'
      ? t('已通过', 'Approved')
      : row.outcome === 'reject'
        ? t('已拒绝', 'Rejected')
        : t('已结束', 'Closed')
  if (task.ai_required) return t('AI 审核中', 'AI review')
  if (mayReview(row))
    return task.assignee_id === me.value.id
      ? t('分配给我', 'Assigned to me')
      : t('运维复核', 'Operator review')
  return t('仅查看', 'Read only')
}
export function viewReason(row: Row) {
  if (row.task.state !== 'pending') return t('审核已结束，不能重复处理。', 'This review has already closed.')
  if (row.task.ai_required)
    return t(
      'AI 正在审核。如果需要人工判断，任务会转入人工待审。',
      'AI review is in progress. Uncertain decisions will go to the manual queue.',
    )
  if (row.task.author_id === me.value.id)
    return t(
      '这是你提交的内容，须由其他审核人员处理。',
      'A different reviewer must decide your own submission.',
    )
  if (!can('content.review'))
    return t(
      '当前账号有查阅权限。只有获分配的审核员或运维账号可以处理。',
      'This account can view reviews. An assigned reviewer or operator must decide.',
    )
  if (!row.task.assignee_id)
    return t('尚未分配审核员，可由运维账号复核。', 'This task is unassigned. An operator can review it.')
  if (row.task.assignee_id !== me.value.id)
    return t('这条任务已分配给其他审核员。', 'Another reviewer is assigned to this task.')
  return t(
    '处理时限或权限已变更，请返回队列刷新。',
    'Your assignment has expired or changed. Refresh the queue.',
  )
}
export function taskText(row: Row) {
  switch (row.task.kind) {
    case 'nickname':
      return t('申请昵称', 'Proposed name') + ' · ' + row.text
    case 'avatar':
      return t('申请更换头像', 'Avatar change request')
    default:
      return row.text
  }
}
export async function decideReview(row: Row, approve: boolean, reason: string) {
  const r = row.task
  // Each task keeps its original decision endpoint and revision guard even
  // when different kinds of submissions share one page.
  const commentType = ['comment', 'reply', 'course_question', 'course_answer'].indexOf(r.kind)
  const endpoint =
    commentType >= 0
      ? 'comment'
      : r.kind === 'column_comment'
        ? 'column'
        : r.kind === 'about'
          ? 'profile'
          : r.kind
  const payload =
    endpoint === 'post'
      ? { post_id: r.target_id }
      : commentType >= 0
        ? { id: r.target_id, comment_type: commentType }
        : endpoint === 'column'
          ? { target_id: r.target_id, kind: r.kind }
          : { user_id: r.target_id }
  await api('admin/audit/' + endpoint, {
    ...payload,
    task_id: r.id,
    revision: r.revision,
    action: approve ? 'approve' : 'reject',
    reason: reason.trim(),
  })
}
