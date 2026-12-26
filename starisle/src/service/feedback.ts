import { reactive } from 'vue';
import { type Card, can, signed, api, problem } from './client';
import { notify } from '../store';
import { t } from '../locales';

const pending = reactive(new Set<string>());
const key = (card: Card) => card.kind + '/' + card.id;
export function blocked(card?: Card) {
  return (
    !!card &&
    (pending.has(key(card)) || (signed.value && !can('community.interact')))
  );
}
export async function feedback(
  card: Card,
  action: 'like' | 'neutral' | 'save' | 'unsave' | 'dislike' | 'share',
) {
  if (!signed.value) {
    location.hash =
      '/login?next=' + encodeURIComponent(location.hash.slice(1) || '/home');
    return;
  }
  if (blocked(card)) return;
  const k = key(card);
  pending.add(k);
  try {
    const next = await api<Card>('community/feedback', {
      action,
      id: card.id,
      kind: card.kind,
    });
    Object.assign(card, next);
    if (action === 'save' || action === 'unsave')
      notify(next.saved ? t('common.saved') : t('common.removedFromSaved'));
    if (action === 'dislike')
      notify(t('common.removedFromRecommendationsUndoInHidden'));
    return next;
  } catch (e) {
    notify(problem(e));
  } finally {
    pending.delete(k);
  }
}
