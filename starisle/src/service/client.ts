import { shallowRef, computed, ref } from 'vue'
import { state, t, notify } from '../state'
import { user, type Person } from '../data/catalog'
import { connected, accountKey, tokenKey, stored, workspaceId } from './env'

export type PublicUser = NonNullable<Parameters<typeof user>[0]>
export type Identity = { operations?: boolean; user?: PublicUser; permissions: string[] }
export const identity = shallowRef<Identity>({ permissions: [] })
export const me = computed<Person>(() => user(identity.value.user))
export const can = (...grants: string[]) => grants.every((g) => identity.value.permissions.includes(g))
export const signed = computed(() => !!me.value.id && me.value.id === workspaceId)
export const offline = ref(false)
export const canReview = computed(
  () => can('audit.view_all') || can('content.review') || can('content.manage'),
)
export const canCreateWork = computed(() => can('post.create', 'content.upload'))
export function label(kind: string) {
  return kind === 'paper'
    ? t('论文', 'Paper')
    : kind === 'article'
      ? t('专栏', 'Story')
      : kind === 'post'
        ? t('动态', 'Post')
        : t('项目', 'Project')
}
export function routeFor(kind: string, id: number) {
  return (kind === 'article' ? '/columns/' : kind === 'post' ? '/posts/' : '/projects/') + id
}
export function day(seconds: number) {
  return new Intl.DateTimeFormat(state.lang === 'zh' ? 'zh-CN' : 'en-GB', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'Asia/Shanghai',
  }).format(new Date(seconds * 1000))
}
export class ApiError extends Error {
  constructor(
    message: string,
    public code: number,
    public status: number,
  ) {
    super(message)
  }
}
export function problem(e: unknown) {
  if (e instanceof ApiError) return e.message
  if (e instanceof Error && e.name === 'AbortError')
    return t('请求超时，请重试。', 'Request timed out. Try again.')
  return t('暂时无法连接社区，请稍后重试。', 'Cannot reach the community. Try again later.')
}
export function leaveSession() {
  sessionStorage.removeItem(tokenKey)
  sessionStorage.removeItem(accountKey)
  identity.value = { permissions: [] }
  state.role = null
}
export function signOut() {
  leaveSession()
  history.replaceState(null, '', location.pathname + '#/login')
  location.reload()
}
export async function api<T>(
  path: string,
  body?: object,
  signal?: AbortSignal,
  token = stored(tokenKey),
  method?: 'DELETE',
): Promise<T> {
  if (!connected || !/^https?:$/.test(location.protocol) || !/^[a-z0-9][a-z0-9/-]*(?:\?[^#]*)?$/i.test(path))
    throw new Error('Service URL required')
  const form = body instanceof FormData
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (token) headers.Authorization = 'Bearer ' + token
  if (body && !form) headers['Content-Type'] = 'application/json'
  const controller = new AbortController()
  const abort = () => controller.abort()
  if (signal?.aborted) abort()
  signal?.addEventListener('abort', abort, { once: true })
  const timer = window.setTimeout(abort, form ? 90000 : 20000)
  try {
    const res = await fetch('/v1/' + path, {
      method: method || (body ? 'POST' : 'GET'),
      body: form ? body : body ? JSON.stringify(body) : undefined,
      headers,
      credentials: 'same-origin',
      mode: 'same-origin',
      cache: 'no-store',
      redirect: 'error',
      referrerPolicy: 'same-origin',
      signal: controller.signal,
    })
    const payload = await res.json()
    if (!res.ok || payload.code !== 0) {
      if (
        res.status === 401 &&
        token &&
        token === stored(tokenKey) &&
        path !== 'identity' &&
        !path.startsWith('auth/')
      ) {
        signOut()
      }
      const fallback =
        res.status === 403
          ? t('当前账号没有这项权限。', 'Permission denied.')
          : t('操作未成功，请检查输入或稍后再试。', 'This request was not successful.')
      const msg =
        res.status >= 500
          ? fallback
          : String(payload.msg || '')
              .replace(/^错误码.*?错误信息\s*[:：]\s*/, '')
              .trim()
              .slice(0, 180) || fallback
      throw new ApiError(msg, Number(payload.code), res.status)
    }
    if (
      token &&
      ((body &&
        /^(?:admin\/audit|admin\/community\/report|community\/report|user\/(?:chat|avatar|nickname)|community\/profile|post|column|project|course\/comment)(?:[/?]|$)/.test(
          path,
        )) ||
        path.startsWith('user/chat/history?'))
    )
      window.dispatchEvent(new Event('starisle:change'))
    return payload.data as T
  } finally {
    window.clearTimeout(timer)
    signal?.removeEventListener('abort', abort)
  }
}
export async function readIdentity() {
  try {
    const info = await api<Identity>('identity')
    if (info.user?.id && info.user.id !== workspaceId) {
      leaveSession()
      return
    }
    if (!info.user?.id && workspaceId) leaveSession()
    identity.value = info
    state.role = signed.value ? 'member' : null
    if (state.role) state.member.profile.display = me.value.name
    offline.value = false
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) leaveSession()
    offline.value = true
    state.role = null
    identity.value = { permissions: [] }
  }
}
export async function enter(token: string, next: string) {
  const info = await api<Identity>('identity', undefined, undefined, token)
  if (!info.user?.id || !token)
    throw new ApiError(t('无法确认账号，请重新登录。', 'Could not verify your account.'), 0, 401)
  sessionStorage.setItem(tokenKey, token)
  sessionStorage.setItem(accountKey, String(info.user.id))
  const path =
    /^\/(?:home|messages|posts|courses|studio|learn|projects|write|columns|programs|profile|settings|members|points|review|manage)(?:[/?]|$)/.test(
      next,
    )
      ? next
      : '/home'
  // Reload to switch the local draft namespace before mounting an authenticated screen.
  history.replaceState(null, '', location.pathname + '#' + path)
  location.reload()
}

export type Points = {
  balance: number
  earned: number
  level: number
  thresholds: number[]
  record: number
  checked: boolean
  streak: number
  freezes: number
  longest: number
  total_checkins?: number
  personalized: boolean
  activity: { day_no: number; frozen: boolean; streak: number }[]
  entries: {
    kind: string
    reason: string
    source_id: number
    title: string
    amount: number
    created_on: number
  }[]
}
export const wallet = shallowRef<Points>()
export const paying = ref(false)
let walletSequence = 0
export async function getWallet(action?: 'checkin' | 'personalize' | 'unpersonalize' | 'freeze') {
  if (!signed.value || !can('post.view') || paying.value) return
  if (action) paying.value = true
  const sequence = ++walletSequence
  try {
    const next = await api<Points>('community/wallet', action ? { action } : undefined)
    if (sequence === walletSequence) wallet.value = next
    return next
  } catch (e) {
    notify(problem(e))
  } finally {
    if (action) paying.value = false
  }
}
export type Card = {
  id: number
  post_id: number
  kind: 'project' | 'paper' | 'article' | 'post'
  subject?: number
  category?: string
  linked_url?: string
  project_url?: string
  following?: boolean
  author_id: number
  author: PublicUser
  title: string
  summary: string
  cover: string
  created_on: number
  tags: string[]
  preference: number
  likes: number
  shares: number
  comments: number
  saved: boolean
  shared: boolean
  reason: string
}
export type Feed = { items: Card[]; has_more: boolean; personalized: boolean }
export type Page<T> = { items: T[]; has_more: boolean }
export type ProgramSlot = { time: string; title: string; speaker: string; detail: string }
export type ProgramImage = { slot: number; url: string }
export type Program = {
  mode: '' | 'online' | 'onsite' | 'hybrid'
  organizer: string
  audience: string
  summary: string
  cover: string
  images: ProgramImage[]
  agenda: ProgramSlot[]
  more_url: string
  capacity: number
  participants: number
  opens_on: number
  closes_on: number
  id: number
  title: string
  description: string
  location: string
  category: string
  starts_on: number
  ends_on: number
  points: number
  attended: boolean
  joined: boolean
  revision: number
}
export type Shelf = {
  lessons: number
  started: boolean
  saved: boolean
  last_lesson_id: number
  passed: number
  has_final: boolean
  completed: boolean
  certificate: boolean
}
export type Course = {
  has_course_video?: boolean
  shelf?: Shelf
  id: number
  title: string
  teacher: PublicUser
  teacher_id: number
  intro: string
  teacher_intro: string
  group_id: number
  group_name: string
  cover: string
}
export const courses = shallowRef<Course[]>([])
export async function getCourses() {
  const list: Course[] = []
  for (let page = 1; ; page++) {
    const data = await api<{ list: Course[]; pager: { total_rows: number } }>(
      'course/list?page_size=30&page=' + page,
    )
    list.push(...(data.list || []))
    if (!data.list?.length || list.length >= data.pager.total_rows || page >= 40) break
  }
  courses.value = list
}
