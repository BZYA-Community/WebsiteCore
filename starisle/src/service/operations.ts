import { computed, shallowRef } from 'vue'
import { t, words as w, type Pair } from '../state'
import { api, can, identity } from './client'
import { connected } from './env'
export const labels = computed<Record<string, string>>(() => ({
  'post.view': t('浏览内容', 'Read posts'),
  'post.create': t('发布动态', 'Create posts'),
  'column.publish': t('投稿专栏', 'Write articles'),
  'comment.create': t('评论与回复', 'Comment'),
  'content.upload': t('上传内容', 'Upload'),
  'image_host.upload': t('图床上传', 'Host images'),
  'content.review': t('人工审核', 'Review content'),
  'content.manage': t('管理内容与活动', 'Manage content and programs'),
  'content.view_private': t('查看非公开内容', 'Access private content'),
  'content.publish_unreviewed': t('豁免常规人工预审', 'Exempt from routine manual review'),
  'audit.view_all': t('查看全部审核', 'View all reviews'),
  'user.manage': t('管理账号', 'Manage accounts'),
  'identity.manage': t('管理权限组', 'Manage groups'),
  'course.catalog': t('浏览课程目录', 'Course catalog'),
  'course.view': t('学习课程', 'Take courses'),
  'teacher.contact': t('教师身份与联系', 'Teacher identity and contact'),
  'course.manage_own': t('管理自己的课程', 'Manage own courses'),
  'course.manage': t('管理全部课程', 'Manage all courses'),
  'course.upload': t('上传课程资料', 'Upload course material'),
  'message.initiate': t('发起私信', 'Start messages'),
  'message.reply': t('回复私信', 'Reply to messages'),
  'community.interact': t('社区互动', 'Participate'),
  'site.manage': t('管理站点', 'Manage site'),
  'rewards.manage': t('管理兑换品与订单', 'Rewards and orders'),
  'taxonomy.manage': t('管理分类与标签', 'Categories and tags'),
  'creator.verified': t('认证创作者蓝标', 'Verified creator'),
  'profile.edit': t('修改资料', 'Edit profile'),
}))

export const supportsOps = computed(() => connected && identity.value.operations === true)
export const scopes = {
  subject: w('项目方向', 'Project fields'),
  article: w('文章分类', 'Article categories'),
  program: w('活动类型', 'Program types'),
  project_tag: w('项目标签', 'Project tags'),
  article_tag: w('文章标签', 'Article tags'),
  topic: w('话题', 'Topics'),
  skill: w('技能与工具', 'Tools and skills'),
  interest: w('兴趣方向', 'Interests'),
}
export type Scope = keyof typeof scopes
export type LabelRow = {
  id: number
  scope: Scope
  code: string
  name: string
  english: string
  sort: number
  active: boolean
  revision: number
}
export const registry = shallowRef<LabelRow[]>()
export const curated = (scope: Scope) => registry.value?.filter((r) => r.scope === scope && r.active)
export const suggestions = (scope: Scope) => curated(scope)?.map((x) => x.name) || []
export const pair = (r: LabelRow) => w(r.name, r.english || r.name)
export function named(scope: Scope, code: string | number, fallback?: Pair) {
  const row = registry.value?.find((x) => x.scope === scope && x.code === String(code))
  return row ? pair(row) : fallback || w(String(code), String(code))
}
let request = 0
export async function loadLabels() {
  const seq = ++request
  if (!supportsOps.value || !['post.view', 'taxonomy.manage', 'content.manage'].some((p) => can(p))) {
    registry.value = undefined
    return
  }
  const page = await api<{ items: LabelRow[] }>('community/labels')
  if (request === seq) registry.value = page.items
}
export const canOperate = computed(() =>
  [
    'identity.manage',
    'user.manage',
    'course.manage',
    'course.manage_own',
    'content.manage',
    'taxonomy.manage',
    'rewards.manage',
  ].some((p) => can(p)),
)
const standardGroups: Record<string,[string,string,string]> = {
 guest:['游客','访客','Guest'],member:['道友','普通成员','Member'],admin:['管理身份','管理员','Administrator'],reviewer:['审核员','审核员','Reviewer'],
 smoke_writer:['Author','投稿作者','Author'], smoke_creator:['Certified creator','认证创作者','Verified creator'],smoke_review:['Review','人工审核','Manual review'],smoke_site:['Site','站点管理','Site management'],smoke_group:['Group','权限组管理','Group management'],smoke_teacher:['Teacher','授课老师','Teacher'],smoke_exempt:['Exempt','常规人工预审豁免','Manual review exemption'],smoke_read:['Member','社区成员','Community member'],smoke_observer:['Observer','审核观察员','Review observer'],smoke_manager:['Account admin','账号管理','Account management']
}
export function groupName(group:{key:string;name:string}){
 const entry=standardGroups[group.key]
 return entry&&group.name===entry[0]?t(entry[1],entry[2]):group.name
}
