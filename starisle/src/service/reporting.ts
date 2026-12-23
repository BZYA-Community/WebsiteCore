import { t } from '../locales';
import { api } from './client';
export const reasons = () => ({
  harassment: t('adminAudit.harassmentOrBullying'),
  privacy: t('adminAudit.privacyOrContactSolicitation'),
  spam: t('adminAudit.spamFraudOrImpersonation'),
  unsafe: t('adminAudit.unsafeOrInappropriateContent'),
  plagiarism: t('adminAudit.plagiarismOrInfringement'),
  other: t('common.other'),
});
export function reportType(kind: string) {
  const labels: Record<string, string> = {
    user: t('adminAudit.user'),
    post: t('common.post'),
    project: t('common.project'),
    paper: t('common.paper'),
    article: t('adminAudit.article'),
    comment: t('common.comment'),
    reply: t('common.reply'),
    column_comment: t('adminAudit.columnComment'),
    course_question: t('adminAudit.courseQuestion'),
    course_answer: t('adminAudit.courseReply'),
  };
  return labels[kind] || t('adminAudit.content');
}
export function commentType(kind: string, reply: boolean) {
  return kind === 'article'
    ? 'column_comment'
    : kind === 'course'
      ? reply
        ? 'course_answer'
        : 'course_question'
      : reply
        ? 'reply'
        : 'comment';
}
export const reportEvent = 'starisle:moderated';

// Authorship is checked again by each resource handler. Projects and papers
// use their backing post ID, not the independent project catalog ID.
export function deleteOwn(kind: string, id: number, postId?: number) {
  switch (kind) {
    case 'article':
      return api('column/action', { id, action: 'delete' });
    case 'column_comment':
      return api('column/comment/action', { id, action: 'delete' });
    case 'paper':
    case 'project':
      if (!postId) throw new Error('Missing post ID');
      return api('post', { id: postId }, undefined, undefined, 'DELETE');
    case 'post':
      return api('post', { id }, undefined, undefined, 'DELETE');
    case 'comment':
    case 'reply':
    case 'course_question':
    case 'course_answer': {
      const paths = {
        comment: 'post/comment',
        reply: 'post/comment/reply',
        course_question: 'course/comment',
        course_answer: 'course/comment/reply',
      };
      return api(paths[kind], { id }, undefined, undefined, 'DELETE');
    }
    default:
      throw new Error('Unsupported resource');
  }
}
