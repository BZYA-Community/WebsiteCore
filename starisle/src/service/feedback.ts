import { reactive } from 'vue'
import { type Card, can, signed, api, problem } from './client'
import { notify, t } from '../state'

const pending = reactive(new Set<string>())
const key = (card: Card) => card.kind + '/' + card.id
export function blocked(card?: Card) {
  return !!card && (pending.has(key(card)) || (signed.value && !can('community.interact')))
}
export async function feedback(
  card: Card,
  action: 'like' | 'neutral' | 'save' | 'unsave' | 'dislike' | 'share',
) {
  if (!signed.value) {
    location.hash = '/login?next=' + encodeURIComponent(location.hash.slice(1) || '/home')
    return
  }
  if (blocked(card)) return
  const k = key(card)
  pending.add(k)
  try {
    const next = await api<Card>('community/feedback', { action, id: card.id, kind: card.kind })
    Object.assign(card, next)
    if (action === 'save' || action === 'unsave')
      notify(next.saved ? t('已加入收藏', 'Saved') : t('已移出收藏', 'Removed from saved'))
    if (action === 'dislike')
      notify(t('已从推荐中移除，可在“不感兴趣”里恢复。', 'Removed from recommendations. Undo in Hidden.'))
    return next
  } catch (e) {
    notify(problem(e))
  } finally {
    pending.delete(k)
  }
}
