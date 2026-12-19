import { t } from '../state'
export const reasons = () => ({
 harassment:t('骚扰或欺凌','Harassment or bullying'), privacy:t('暴露隐私或索取联系方式','Privacy or contact solicitation'),
 spam:t('广告、诈骗或冒充他人','Spam, fraud or impersonation'), unsafe:t('危险或不适宜的内容','Unsafe or inappropriate content'),
 plagiarism:t('抄袭或侵权','Plagiarism or infringement'), other:t('其他','Other'),
})
export function reportType(kind:string){
 const labels: Record<string,string> = {
 user:t('用户','User'),post:t('动态','Post'),project:t('项目','Project'),paper:t('论文','Paper'),article:t('专栏文章','Article'),comment:t('评论','Comment'),reply:t('回复','Reply'),
 column_comment:t('专栏评论','Column comment'),course_question:t('课程提问','Course question'),course_answer:t('课程回复','Course reply')}
 return labels[kind]||t('内容','Content')
}
export function commentType(kind:string,reply:boolean) {
 return kind==='article'?'column_comment':kind==='course'?(reply?'course_answer':'course_question'):(reply?'reply':'comment')
}
export const reportEvent='starisle:moderated'
