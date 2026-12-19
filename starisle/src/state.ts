import { connected, workspaceId, storagePrefix } from './service/env'
import { computed, reactive, ref, watch } from 'vue'
import type { Edition, Certificate, Asset } from './data/config'

export type Pair = readonly [string, string]
export function words(zh: string, en: string): Pair {
  return [zh, en]
}
export type Role = 'student' | 'admin' | 'member'
export type Profile = {
  display?: string
  handle?: string
  photo?: Asset
  cover?: Asset
  status?: string
  interests?: string[]
  skills?: string[]
  learning?: string
  language?: string
  collaboration?: string
  github?: string
  website?: string
  other?: string
  pin?: string
  showLinks?: boolean
  showStreak?: boolean
  showCertificates?: boolean
  showLevel?: boolean
  personalized?: boolean
  quietStreak?: boolean
  studyReminder?: number
  youth?: boolean
}
export type Lab = { id: string; title: string; text: string; minutes: number }
export type Message = { id: string; body: string; created: number; topic: string; attachment?: string }
export type Comment = {
  id: string
  key: string
  body: string
  created: number
  replyTo?: string
  replyToId?: number
  parentId?: string
}
export type StoryAsset = Asset & { slot: number; kind: 'image' | 'video' | 'file' }
type WritingDraft = {
  title: string
  body: string
  tags?: string[]
  summary?: string
  assets?: StoryAsset[]
  updated?: number
}
export type StoryDraft = WritingDraft & { category?: string }
export type AuthorRole = 'first' | 'second' | 'author'
export type Invite = { user_id: number; role: AuthorRole; name: string; accepted?: boolean }
type TeamDraft = { creatorRole?: AuthorRole; invites?: Invite[] }
export type DirectMessage = {
  id: number
  sender_id: number
  to: number
  content: string
  timestamp: number
  seen: boolean
}
export type WorkDraft = WritingDraft &
  TeamDraft & {
    type: 'project' | 'paper'
    github: string
    url: string
    subject: number
    courseId: number
  }
export type Blog = StoryDraft & {
  id: string
  intro: string
  date: string
  created?: number
  shared?: boolean
}
export type Work = TeamDraft & {
  created?: number
  shared?: boolean
  id: string
  title: string
  summary: string
  body?: string
  autoSummary?: boolean
  tags?: string[]
  assets?: StoryAsset[]
  github?: string
  type: 'project' | 'paper' | 'both'
  url: string
  date: string
  subject?: number
  courseId?: number
}
export type Credit = {
  kind: 'quiz' | 'course' | 'event'
  title: Pair
  day: string
  amount: number
  path: string
}
type Learner = {
  privateMessages?: DirectMessage[]
  profile: Profile
  consent?: { version: string; at: number; action: 'signup' | 'login' }
  watched: Record<string, { ranges: [number, number][]; duration: number; ended: boolean }>
  tasks: Record<string, { text: string; submitted: number }>
  downloads: string[]
  taskDrafts: Record<string, string>
  articleDraft?: StoryDraft
  workDraft?: WorkDraft
  guideStep?: number
  guideNext?: string
  credits: Record<string, Credit>
  cards: { day: string; price: number }[]
  levelRecord: number
  streakRecord: number
  scores: Record<number, { version: string; score: number; attempts: number; passed: boolean }>
  certificates: Record<number, Certificate>
  done: string[]
  notes: Record<string, string>
  saved: string[]
  joined: string[]
  recentCourse?: number
  last: Record<number, string>
  seconds: Record<string, number>
  follows: string[]
  works: Work[]
  blogs: Blog[]
  posts: Message[]
  replies: Comment[]
  votes: Record<string, 1 | -1>
  liked: string[]
  shares: string[]
  checkins: Record<string, number>
  legacyDays: string[] | null
  days: Record<string, string[]>
  postDraft?: { body: string; topic: string; attachment: string; updated?: number }
  bio: string
}
function emptyAccount(): Learner {
  return {
    profile: {},
    watched: {},
    tasks: {},
    downloads: [],
    taskDrafts: {},
    credits: {},
    cards: [],
    scores: {},
    levelRecord: 0,
    streakRecord: 0,
    certificates: {},
    done: [],
    notes: {},
    saved: [],
    joined: [],
    last: {},
    seconds: {},
    follows: [],
    works: [],
    blogs: [],
    posts: [],
    replies: [],
    votes: {},
    liked: [],
    shares: [],
    checkins: {},
    legacyDays: [],
    days: {},
    bio: '',
  }
}
type Preview = {
  lang: 'zh' | 'en'
  role: Role | null
  motion: boolean
  labs: Record<number, Lab[]>
  editions: Record<number, Edition>
  rewardsVersion: number
  eventPoints: Record<string, number>
  drafts: Record<number, Edition>
  member: Learner
  guest: Learner
  student: Learner
  admin: Learner
}
const key = connected ? storagePrefix + 'workspace.v1.' + workspaceId : 'starisle.preview.v1'
export const storageError = ref(false)
export const storageConflict = ref(false)
let lastStored: string | null = null
let readable = true
function restoreAccount(saved?: Partial<Learner>): Learner {
  const result = { ...emptyAccount(), ...saved }
  // Only profiles that actually used the previous streak system need a one-time import.
  if (
    saved &&
    !saved.checkins &&
    (saved.streakRecord || saved.cards?.length || Object.keys(saved.days || {}).length)
  ) {
    result.legacyDays = null
  }
  return result
}
function load(): Preview {
  const initial: Preview = {
    lang: 'zh',
    role: null,
    motion: true,
    labs: {},
    editions: {},
    rewardsVersion: 2,
    eventPoints: { 'event-1': 150, 'event-2': 60, 'hackathon-review': 100 },
    member: emptyAccount(),
    drafts: {},
    guest: emptyAccount(),
    student: emptyAccount(),
    admin: emptyAccount(),
  }
  try {
    lastStored = localStorage.getItem(key)
    if (lastStored === null) return initial
    const saved = JSON.parse(lastStored)
    if (
      saved?.admin &&
      saved.student &&
      saved.labs &&
      [null, 'student', 'admin', 'member'].includes(saved.role)
    )
      return {
        ...initial,
        ...saved,
        eventPoints: Object.fromEntries(
          Object.entries({ ...initial.eventPoints, ...saved.eventPoints }).map(([id, value]) => {
            const prior: Record<string, number> = { 'event-1': 30, 'event-2': 10, 'hackathon-review': 20 }
            return [id, !saved.rewardsVersion && prior[id] === value ? initial.eventPoints[id] : value]
          }),
        ),
        rewardsVersion: 2,
        member: restoreAccount(saved.member),
        guest: restoreAccount(saved.guest),
        student: restoreAccount(saved.student),
        admin: restoreAccount(saved.admin),
      }
    throw Error('Unknown preview record')
  } catch {
    // A malformed record may still contain valuable notes. Never replace it with the empty defaults.
    storageError.value = true
    readable = false
  }
  return initial
}
export const state = reactive(load())
if (connected) state.role = null
watch(state, () => {
  if (!readable || storageConflict.value) return
  try {
    // Do not silently overwrite another tab's newer work with an older preview session.
    if (localStorage.getItem(key) !== lastStored) {
      storageConflict.value = true
      storageError.value = true
      return
    }
    const next = JSON.stringify(state)
    localStorage.setItem(key, next)
    lastStored = next
    storageError.value = false
  } catch {
    storageError.value = true
  }
})
export const account = computed(() => state[state.role || 'guest'])
export const en = computed(() => state.lang === 'en')
export function t(zh: string | Pair, english = '') {
  if (typeof zh !== 'string') return zh[en.value ? 1 : 0] || zh[en.value ? 0 : 1] || ''
  return en.value ? english : zh
}
export const profileName = (role: Role) =>
  state[role].profile.display ||
  (connected || role === 'member'
    ? t('新成员', 'Member')
    : role === 'admin'
      ? 'kiana'
      : t('沈星河', 'Xinghe Shen'))
export const profileAvatar = (role: Role) =>
  state[role].profile.photo
    ? 'upload:' + state[role].profile.photo!.id
    : !connected && role === 'student'
      ? 'avatar_xinghe.png'
      : ''
export const name = computed(() => (state.role ? profileName(state.role) : t('访客', 'Guest')))
export const avatar = computed(() => (state.role ? profileAvatar(state.role) : ''))
export const registered = computed(() => !connected && !!state.member.consent)
export const reduced = window.matchMedia('(prefers-reduced-motion: reduce)')
export const prefersReducedMotion = () => !state.motion || reduced.matches
export function toggle(list: string[], key: string) {
  const i = list.indexOf(key)
  if (i === -1) list.push(key)
  else list.splice(i, 1)
}
export const toast = ref('')
let timer: number
export function notify(message: string) {
  toast.value = message
  window.clearTimeout(timer)
  timer = window.setTimeout(() => {
    toast.value = ''
  }, 2700)
}
export function download(name: string, text: string) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
  link.download = name
  link.click()
  window.setTimeout(() => URL.revokeObjectURL(link.href), 2000)
}
export function includes(value: string, query: string) {
  return value.toLowerCase().includes(query.trim().toLowerCase())
}
export function language() {
  state.lang = en.value ? 'zh' : 'en'
}
export const paths = [
  { path: '/home', label: words('主页', 'Home'), icon: 'house' },
  { path: '/programs', label: words('活动', 'Programs'), icon: 'calendar-dots' },
  { path: '/columns', label: words('专栏', 'Stories'), icon: 'newspaper' },
  { path: '/projects', label: words('项目', 'Projects'), icon: 'stack' },
  { path: '/courses', label: words('课程', 'Courses'), icon: 'graduation-cap' },
  { path: '/messages', label: words('私聊', 'Messages'), icon: 'chats-circle' },
  { path: '/profile', label: words('个人主页', 'Profile'), icon: 'user-circle' },
  { path: '/points', label: words('积分中心', 'Points'), icon: 'coins' },
  { path: '/settings', label: words('设置', 'Settings'), icon: 'gear' },
]
