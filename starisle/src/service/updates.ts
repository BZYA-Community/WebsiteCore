import { computed, ref, shallowRef, watch } from 'vue'
import { api, can, getWallet, readIdentity, signed } from './client'
import { notify, t } from '../state'

type Updates = {
  whispers: number
  reviews: Record<string, number>
  my_reports: number
  pending: number
  decision_id: number
  decision: string
  decision_kind: string
  queue_version: string
}
const info = shallowRef<Updates>()
export const unreadMessages = computed(() => info.value?.whispers || 0)
export const reviews = computed(() => info.value?.reviews || {})
export const reviewCount = computed(() => Object.values(reviews.value).reduce((n, x) => n + x, 0))
export const manualCount = computed(() => reviewCount.value - (reviews.value.reports || 0))
export const myReports = computed(() => info.value?.my_reports || 0)
export const queueChange = ref(0)
export const submissionChange = ref(0)
export const reviewLink = computed(() => {
  if (reviews.value.reports) return '/review?tab=reports'
  if (manualCount.value) return '/review?tab=manual'
  return myReports.value ? '/review?tab=reports' : '/review'
})

// One same-origin poll for the whole session. Ignore superseded sessions,
// back off after errors and never poll a background tab.
let running = false,
  again = false,
  retry = 0,
  timer = 0,
  generation = 0,
  fastUntil = 0
function schedule(ms: number) {
  window.clearTimeout(timer)
  if (signed.value && can('post.view') && !document.hidden) timer = window.setTimeout(pull, ms)
}
async function pull() {
  if (running) {
    again = true
    return
  }
  if (!signed.value || !can('post.view') || document.hidden) return
  running = true
  const version = generation
  try {
    const next = await api<Updates>('community/updates')
    if (version !== generation || !signed.value) return
    retry = 0
    const prev = info.value
    info.value = next
    if (prev && prev.queue_version !== next.queue_version) ++queueChange.value
    if (prev && (prev.decision_id !== next.decision_id || prev.pending > next.pending)) {
      ++submissionChange.value
      if (prev.decision_id !== next.decision_id) {
        notify(
          next.decision === 'approve'
            ? t('审核已通过', 'Approved')
            : next.decision === 'reject'
              ? t('内容已退回，请查看审核结果', 'Returned. Check the review result.')
              : t('已转人工审核', 'Sent for manual review'),
        )
        if (['nickname', 'avatar', 'about'].includes(next.decision_kind)) void readIdentity()
        void getWallet()
      }
    }
  } catch {
    // A failed background check must not replace a valid unread count with zero.
    retry = Math.min(60000, Math.max(5000, retry * 2))
  } finally {
    running = false
    const delay = again ? 150 : retry || (info.value?.pending || Date.now() < fastUntil ? 1700 : 6500)
    again = false
    schedule(delay)
  }
}
export function refreshUpdates() {
  fastUntil = Date.now() + 10000
  if (running) again = true
  else schedule(120)
}
export function startUpdates() {
  watch(
    () => signed.value && can('post.view'),
    () => {
      generation++
      retry = 0
      fastUntil = 0
      info.value = undefined
      schedule(0)
    },
    { immediate: true },
  )
  document.addEventListener('visibilitychange', () => schedule(0))
  window.addEventListener('focus', () => schedule(100))
  window.addEventListener('online', () => schedule(0))
  window.addEventListener('starisle:change', refreshUpdates)
}
