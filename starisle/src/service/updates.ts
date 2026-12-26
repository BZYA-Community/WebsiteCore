import { watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useMessageStreamStore, type Updates } from '../store/messageStream';
import { api, can, getWallet, identity, readIdentity, signed } from './client';
import { notify, pinia } from '../store';
import { t } from '../locales';

const stream = useMessageStreamStore(pinia);
export const {
  unreadMessages,
  reviews,
  reviewCount,
  manualCount,
  myReports,
  queueChange,
  submissionChange,
  reviewLink,
} = storeToRefs(stream);

// One same-origin poll for the whole session. Ignore superseded sessions,
// back off after errors and never poll a background tab.
let running = false,
  again = false,
  retry = 0,
  timer = 0,
  generation = 0,
  fastUntil = 0;
function schedule(ms: number) {
  window.clearTimeout(timer);
  if (
    signed.value &&
    !identity.value.oauth_phone_pending &&
    can('post.view') &&
    !document.hidden
  )
    timer = window.setTimeout(pull, ms);
}
async function pull() {
  if (running) {
    again = true;
    return;
  }
  if (
    !signed.value ||
    identity.value.oauth_phone_pending ||
    !can('post.view') ||
    document.hidden
  )
    return;
  running = true;
  const version = generation;
  try {
    const next = await api<Updates>('community/updates');
    if (version !== generation || !signed.value) return;
    retry = 0;
    if (stream.apply(next)) {
      notify(
        next.decision === 'approve'
          ? t('adminAudit.approved')
          : next.decision === 'reject'
            ? t('adminAudit.returnedCheckTheReviewResult')
            : t('adminAudit.sentForManualReview'),
      );
      if (['nickname', 'avatar', 'about'].includes(next.decision_kind))
        void readIdentity();
      void getWallet();
    }
  } catch {
    // A failed background check must not replace a valid unread count with zero.
    retry = Math.min(60000, Math.max(5000, retry * 2));
  } finally {
    running = false;
    const delay = again
      ? 150
      : retry || (stream.info?.pending || Date.now() < fastUntil ? 1700 : 6500);
    again = false;
    schedule(delay);
  }
}
export function refreshUpdates() {
  fastUntil = Date.now() + 10000;
  if (running) again = true;
  else schedule(120);
}
export function startUpdates() {
  watch(
    () =>
      signed.value && !identity.value.oauth_phone_pending && can('post.view'),
    () => {
      generation++;
      retry = 0;
      fastUntil = 0;
      stream.reset();
      schedule(0);
    },
    { immediate: true },
  );
  document.addEventListener('visibilitychange', () => schedule(0));
  window.addEventListener('focus', () => schedule(100));
  window.addEventListener('online', () => schedule(0));
  window.addEventListener('starisle:change', refreshUpdates);
}
