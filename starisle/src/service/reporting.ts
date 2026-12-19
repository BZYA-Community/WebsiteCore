import { t } from '../locales';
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
