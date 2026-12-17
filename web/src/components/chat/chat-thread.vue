<!-- One open conversation: a name, the words, and a line to write on. Or the notification index. -->
<template>
  <section ref="root" class="thread" :class="{ 'is-system': system, 'is-named': named }" :aria-label="t('message.chat.threadLabel', { name })">
    <header class="thread-bar">
      <button v-if="mobile" type="button" class="thread-back" :aria-label="t('message.chat.backToList')" @click="emit('back')"><i-ph-arrow-left /></button>
      <component :is="room?.username ? 'router-link' : 'div'" class="thread-who" v-bind="room?.username ? { to: { name: 'user', query: { s: room.username } } } : {}">
        <h2 class="lift" :style="{ '--ems': Math.max(2, emsOf(name)) }"><span class="truncate">{{ name }}</span></h2>
        <span v-if="!system" class="thread-id"><small v-if="room?.username" class="truncate">@{{ room.username }}</small><SAvatar :src="room?.avatar" :name="name" :size="mobile ? 40 : 56" /></span>
      </component>
      <i class="thread-rule" aria-hidden="true" />
    </header>

    <div ref="scroller" class="thread-scroll" tabindex="-1" @scroll.passive="onScroll">
      <SEmpty v-if="!roomReady && historyError" class="thread-center" :title="t('message.chat.historyFailed')" :description="t('message.chat.failedHint')"><template #action><SButton variant="prominent" @click="reloadRoom"><i-ph-arrow-clockwise-bold />{{ t('common.retry') }}</SButton></template></SEmpty>

      <template v-else-if="system">
        <div v-if="!roomReady" class="notices" aria-busy="true"><section><SSkeleton width="60%" :height="44" /><div><div v-for="i in 4" :key="i" class="notice"><SSkeleton width="52%" :height="26" /><SSkeleton class="notice-ghost" width="76%" /></div></div></section></div>
        <div v-else-if="!thread.length" class="thread-blank"><p class="lift"><span>{{ t('message.chat.noticesEmpty') }}</span></p><small>{{ t('message.chat.noticesEmptyHint') }}</small></div>
        <div v-else class="notices">
          <section v-for="day in notices" :key="day.key"><h2>{{ day.label }}</h2><div><TransitionGroup name="list"><system-notification v-for="entry in day.items" :key="entry.key" :notice="entry.notification!" :unread="Number(entry._id) > seenUntil" /></TransitionGroup></div></section>
          <SInfinite :loading="loadingHistory" :finished="messagesLoaded" :error="historyError" :end-text="t('message.chat.noticesEnd')" @load="older" />
        </div>
      </template>

      <div v-else-if="!roomReady" class="thread-track is-loading" aria-busy="true"><SSkeleton v-for="(w, i) in [46, 30, 52, 24, 40]" :key="i" :width="`${w}%`" :height="i === 2 ? 72 : 36" :class="{ 'is-mine': i === 1 || i === 3 }" /></div>
      <div v-else ref="track" class="thread-track" role="log" aria-live="polite">
        <div v-if="messagesLoaded && !rows.length" class="thread-blank"><p class="lift"><span>{{ canSend ? t('message.chat.sayHello') : t('message.chat.noPreview') }}</span></p></div>
        <div v-else class="thread-top">
          <div v-if="messagesLoaded" ref="intro" class="thread-intro"><b :style="{ '--ems': Math.max(2, emsOf(name)) }">{{ name }}</b><p>{{ t('message.chat.conversationStarted') }}</p></div>
          <SButton v-else-if="historyError" variant="gray" @click="older"><i-ph-arrow-clockwise-bold />{{ t('common.retry') }}</SButton>
          <SSpinner v-else :class="{ 'is-idle': !loadingHistory }" :size="22" />
        </div>
        <template v-for="row in rows" :key="row.item.key">
          <p v-if="row.stamp" class="thread-stamp num"><b>{{ row.stamp.day }}</b> {{ row.stamp.time }}</p>
          <message-item :data-key="row.item.key" :item="row.item" :mine="row.mine" :first="row.first" :last="row.last" :receipt="row.receipt" :fresh="fresh.has(row.item.key)" @retry="retryMessage(row.item.key)" @discard="takeBack(row.item.key)" />
        </template>
      </div>
    </div>

    <footer v-if="!system" class="thread-foot">
      <Transition name="pop"><button v-if="roomReady && (away || unseen)" type="button" class="thread-latest" :class="{ 'has-new': unseen }" :aria-label="unseen ? t('message.chat.newCount', { n: unseen }) : t('message.chat.toLatest')" @click="toLatest"><span v-if="unseen" class="num">{{ t('message.chat.newShort', { n: unseen > 99 ? '99+' : unseen }) }}</span><i-ph-arrow-down-bold /></button></Transition>
      <p v-if="left <= 50" class="composer-left num" :class="{ 'is-over': left < 0 }" role="status">{{ left < 0 ? t('message.chat.overLimit', { n: -left }) : t('message.chat.leftCount', { n: left }) }}</p>
      <form v-if="!roomReady || canSend" class="composer" @submit.prevent="send">
        <SInput ref="field" v-model:value="text" type="textarea" :autosize="{ minRows: 1, maxRows: 6 }" :disabled="!roomReady" :placeholder="t('message.chat.writeTo', { name })" :aria-label="t('message.chat.typeMessage')" :invalid="left < 0" enterkeyhint="send" @keydown="onKey" />
        <SButton type="submit" icon class="composer-send" variant="prominent" :disabled="!ready" :aria-label="t('message.chat.send')" @pointerdown.prevent><i-ph-arrow-up-bold /></SButton>
      </form>
      <p v-else class="chat-tip" role="status"><i-ph-lock-simple aria-hidden="true" /><span>{{ canSendTip || t('message.chat.readOnly') }}</span></p>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { MAX_MESSAGE_LENGTH, SYSTEM_ROOM_ID, type ThreadMessage, type useChatRooms } from '@/composables/useChatRooms';
import { clock, dayLabel, sameDay } from './time';
import { emsOf } from './type-size';

const props = defineProps<{ roomId: string; chat: ReturnType<typeof useChatRooms>; mobile: boolean }>();
const emit = defineEmits<{ back: [] }>();
const text = defineModel<string>('draft', { default: '' });
const { t } = useI18n();
const {
  myId, rooms, thread, messagesLoaded, roomReady, loadingHistory, historyError, canSend, canSendTip,
  onFetchMessages, queueMessage, retryMessage, discardMessage, reloadRoom,
} = props.chat;

const system = props.roomId === SYSTEM_ROOM_ID;
const room = computed(() => rooms.value.find((item) => item.roomId === props.roomId));
const name = computed(() => room.value?.roomName || '');
const older = () => { if (room.value) void onFetchMessages({ room: room.value }); };

// ---- Messages: runs, time stamps, receipts ----
const GAP = 60 * 60; // a pause this long gets a new time stamp
const RUN = 5 * 60; // and one this long ends a run of joined messages
const rows = computed(() => {
  const list = system ? [] : thread.value;
  const mineLast = list.findLast((item) => item.senderId === myId.value && item.state !== 'failed');
  const joins = (a: ThreadMessage | undefined, b: ThreadMessage | undefined) => !!a && !!b
    && a.senderId === b.senderId && b.time - a.time < RUN && sameDay(a.time, b.time) && a.state !== 'failed';
  return list.map((item, i) => {
    const prev = list[i - 1];
    const stamped = !prev || item.time - prev.time >= GAP || !sameDay(item.time, prev.time);
    return {
      item,
      mine: item.senderId === myId.value,
      first: stamped || !joins(prev, item),
      last: !joins(item, list[i + 1]),
      stamp: stamped ? { day: dayLabel(item.time), time: clock(item.time) } : undefined,
      receipt: item !== mineLast ? undefined
        : item.state === 'queued' ? t('message.chat.sending') : item.seen ? t('message.chat.read') : t('message.chat.delivered'),
    };
  });
});

// ---- Notifications: newest first, by day ----
const opened = room.value?.unreadCount || 0;
const seenUntil = ref(Infinity);
watch(roomReady, (ready) => {
  if (!ready || seenUntil.value !== Infinity) return;
  // Anything newer than the last one already read stays marked while the feed is open.
  seenUntil.value = Number(thread.value[thread.value.length - 1 - opened]?._id || (opened ? 0 : thread.value[thread.value.length - 1]?._id || 0));
}, { immediate: true });
const notices = computed(() => {
  const days: { key: string; label: string; items: ThreadMessage[] }[] = [];
  let last: ThreadMessage | undefined;
  for (const item of system ? [...thread.value].reverse() : []) {
    if (!item.notification) continue;
    if (!last || !sameDay(last.time, item.time)) days.push({ key: new Date(item.time * 1000).toDateString(), label: dayLabel(item.time), items: [] });
    days[days.length - 1].items.push(item);
    last = item;
  }
  return days;
});

// ---- Scrolling ----
const root = ref<HTMLElement | null>(null);
const scroller = ref<HTMLElement | null>(null);
const track = ref<HTMLElement | null>(null);
const intro = ref<HTMLElement | null>(null);
// Phone: the bar names the person once the large name has scrolled away.
const named = ref(false);
const away = ref(false);
const unseen = ref(0);
const fresh = reactive(new Set<string>());
let pinned = true;
let smooth = false;
let lastTop = 0;
const toBottom = () => { const el = scroller.value; if (el) el.scrollTop = el.scrollHeight; };
function onScroll() {
  const el = scroller.value;
  if (!el) return;
  const room = el.scrollHeight - el.clientHeight;
  root.value?.style.setProperty('--at', room > 1 ? String(Math.min(1, el.scrollTop / room)) : '1');
  named.value = !intro.value || el.scrollTop > intro.value.offsetHeight - 24;
  if (system) return;
  const rest = el.scrollHeight - el.scrollTop - el.clientHeight;
  if (rest < 48) { smooth = false; pinned = true; }
  // Only the reader lets go of the latest message; content growing below does not.
  else if (el.scrollTop < lastTop - 1) { smooth = false; pinned = false; }
  lastTop = el.scrollTop;
  away.value = !pinned && rest > 180;
  if (pinned) unseen.value = 0;
  maybeOlder();
}
function maybeOlder() {
  const el = scroller.value;
  if (!system && el && el.scrollTop < 320 && roomReady.value && !messagesLoaded.value && !loadingHistory.value && !historyError.value) older();
}
function toLatest() {
  smooth = true; pinned = true; away.value = false; unseen.value = 0;
  const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  scroller.value?.scrollTo({ top: scroller.value.scrollHeight, behavior: calm ? 'auto' : 'smooth' });
}
// The whole conversation rides up with the new message.
function glide(distance: number) {
  if (distance < 1 || !track.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  track.value.animate([{ transform: `translateY(${distance}px)` }, { transform: 'none' }], { duration: 720, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' });
}
const messageAt = (key: string | undefined) => (key ? track.value?.querySelector<HTMLElement>(`[data-key="${key}"]`) : undefined);
watch(thread, async (next, last) => {
  if (system) return;
  const box = scroller.value;
  if (!last.length || !track.value || !box) {
    if (roomReady.value && track.value) { for (const item of next) fresh.add(item.key); }
    await nextTick();
    toBottom();
    onScroll();
    return;
  }
  const known = new Set(last.map((item) => item.key));
  const tailAt = next.findLastIndex((item) => known.has(item.key));
  const added = next.slice(tailAt + 1);
  // No overlap: the window was replaced after a long absence.
  const reset = tailAt < 0;
  if (!reset) for (const item of added) fresh.add(item.key);
  // Hold on to a row in view, not the first one: its stamp and spacing change once something lands above it.
  const edge = box.getBoundingClientRect().top + box.clientHeight / 3;
  const anchorKey = reset ? undefined : last.findLast((item) => next.some((entry) => entry.key === item.key)
    && (messageAt(item.key)?.getBoundingClientRect().top ?? Infinity) <= edge)?.key ?? last.find((item) => next.some((entry) => entry.key === item.key))?.key;
  const before = messageAt(anchorKey)?.getBoundingClientRect().top ?? 0;
  const mine = added.some((item) => item.senderId === myId.value && item.state === 'queued');
  await nextTick();
  if (reset) { toBottom(); return; }
  const anchor = messageAt(anchorKey);
  if (mine || (pinned && added.length)) {
    const far = mine && !pinned;
    pinned = true;
    toBottom();
    if (anchor && !far) glide(before - anchor.getBoundingClientRect().top);
  } else if (pinned) toBottom();
  else {
    // Earlier history landed above: hold the line being read exactly where it was.
    if (anchor) box.scrollTop += anchor.getBoundingClientRect().top - before;
    unseen.value += added.filter((item) => item.senderId !== myId.value).length;
  }
  onScroll();
});
watch(loadingHistory, (busy) => { if (!busy) requestAnimationFrame(maybeOlder); });
// Keyboard, composer growth and late fonts all change these boxes.
const resized = new ResizeObserver(() => { if (pinned && !system && !smooth) toBottom(); onScroll(); });
watch(track, (el, last) => { if (last) resized.unobserve(last); if (el) { resized.observe(el); toBottom(); onScroll(); } }, { flush: 'post' });

// ---- Composer ----
const field = ref<{ focus: () => void } | null>(null);
const left = computed(() => MAX_MESSAGE_LENGTH - [...text.value.trim()].length);
const ready = computed(() => roomReady.value && canSend.value && !!text.value.trim() && left.value >= 0);
function send() {
  if (ready.value && queueMessage(props.roomId, text.value)) text.value = '';
}
function onKey(event: KeyboardEvent) {
  // keyCode 229: Safari ends composition before the Enter that confirmed it.
  if (event.key !== 'Enter' || event.shiftKey || event.isComposing || event.keyCode === 229) return;
  event.preventDefault();
  if (!event.repeat) send();
}
function takeBack(key: string) {
  const content = discardMessage(key);
  if (!content) return;
  text.value = text.value.trim() ? `${text.value}\n${content}` : content;
  field.value?.focus();
}
watch(roomReady, async (ok) => { if (ok && !props.mobile && canSend.value) { await nextTick(); field.value?.focus(); } });

// ---- Phone: follow the visible area so the keyboard never hides the composer ----
const view = window.visualViewport;
function fitViewport() {
  if (!root.value || !view) return;
  if (view.scale > 1.01) return; // pinch zoom is not a keyboard
  root.value.style.setProperty('--view-h', `${view.height}px`);
  root.value.style.setProperty('--view-top', `${view.offsetTop}px`);
  root.value.classList.toggle('has-keyboard', window.innerHeight - view.height > 120);
}
onMounted(() => {
  if (scroller.value) resized.observe(scroller.value);
  fitViewport();
  view?.addEventListener('resize', fitViewport);
  view?.addEventListener('scroll', fitViewport);
  if (props.mobile) scroller.value?.focus({ preventScroll: true });
});
onBeforeUnmount(() => {
  resized.disconnect();
  view?.removeEventListener('resize', fitViewport);
  view?.removeEventListener('scroll', fitViewport);
});
</script>

<style>
.thread { --edge: var(--gutter); --at: 1; position: relative; display: grid; grid-template: auto minmax(0, 1fr) auto / minmax(0, 1fr); min-width: 0; min-height: 0; background: var(--surface); }
/* The name is set as large as the pane and the window allow. */
.thread-bar { container-type: inline-size; position: relative; padding: clamp(12px, 2.4vh, 28px) var(--edge) clamp(14px, 2.2vh, 24px); }
.thread-who { display: flex; align-items: flex-end; justify-content: space-between; gap: 32px; min-width: 0; min-height: calc(min(15vh, 8rem) * 1.12); color: var(--label); } .thread-who h2 { min-width: 0; font: 800 clamp(1.75rem, min(15vh, calc((100cqw - 210px) / var(--ems))), 8rem) / 1.12 var(--font-display); letter-spacing: -0.04em; } .thread-who h2 > span { max-width: 100%; vertical-align: bottom; background: linear-gradient(var(--accent), var(--accent)) 0 92% / 100% 0% no-repeat; transition: background-size 420ms var(--ease-out); }
.is-system .thread-who h2 { font-size: clamp(1.75rem, min(15vh, calc(100cqw / var(--ems))), 8rem); } .thread-id { display: flex; flex: none; align-items: center; gap: 14px; padding-bottom: 10px; } .thread-id small { max-width: 130px; font: 500 0.9375rem / 1.4 var(--font); } @media (hover: hover) { a.thread-who:hover h2 > span { background-size: 100% 34%; } }
/* One line: it draws itself when the conversation opens, then shows where in it you are. */
.thread-rule { position: absolute; right: var(--edge); bottom: 0; left: var(--edge); height: 1px; background: var(--line); } .thread-rule::after { content: ''; position: absolute; inset: -1px 0 0; background: var(--label); transform: scaleX(var(--at)); transform-origin: 0 50%; transition: transform 320ms var(--ease-out); animation: s-draw 900ms var(--tide); }
.thread-scroll { position: relative; min-height: 0; outline: none !important; overflow: hidden auto; overscroll-behavior: contain; overflow-anchor: none; scrollbar-width: none; } .thread-scroll::-webkit-scrollbar { display: none; } .thread-center { min-height: 100%; align-content: center; padding-inline: var(--edge); }
.thread-track { display: flex; flex-direction: column; min-height: 100%; padding: 0 var(--edge) 26px; } .thread-track.is-loading { justify-content: flex-end; gap: 20px; } .thread-track.is-loading > .is-mine { align-self: flex-end; margin-right: calc(var(--edge) * -1); }
.thread-top { display: grid; place-items: center start; min-height: 64px; margin-bottom: auto; } .thread-top .is-idle { opacity: 0; } .thread-intro { color: var(--label-2); font: var(--text-callout); } .thread-intro b { display: none; }
.thread-stamp { display: flex; align-items: center; gap: 8px; padding: 30px 0 0; color: var(--label-3); font: var(--text-subhead); } .thread-stamp b { color: var(--label); font-weight: 600; }
/* Nothing said yet: the whole pane is the sentence. */
.thread-blank { flex: 1; display: flex; flex-direction: column; justify-content: flex-end; gap: 14px; min-height: 100%; padding: 32px var(--edge); background: var(--accent); animation: s-unmask 820ms var(--tide) both; } .thread-track > .thread-blank { min-height: 0; margin: 0 calc(var(--edge) * -1) -26px; } .thread-blank p { font: 800 clamp(3rem, 9.4vw, 9.5rem) / 1.04 var(--font-display); letter-spacing: -0.05em; text-wrap: balance; } .thread-blank small { max-width: 34em; font: 500 1.0625rem / 1.5 var(--font); }
.thread-foot { position: relative; z-index: 2; padding: 10px var(--edge) clamp(14px, 2.6vh, 28px); background: var(--surface); }
.thread-latest { position: absolute; right: var(--edge); bottom: calc(100% + 12px); display: inline-flex; align-items: center; justify-content: center; gap: 10px; min-width: 44px; height: 44px; border-radius: var(--r-full); color: #fff; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat var(--label); font: 600 0.9375rem / 1 var(--font); transition: background-size 420ms var(--ease-out), color 200ms ease; } .thread-latest.has-new { padding: 0 18px; } .thread-latest svg { font-size: 18px; } @media (hover: hover) { .thread-latest:hover { color: var(--label); background-size: 100% 100%; } }
.composer { display: flex; align-items: flex-end; gap: 22px; } .composer .s-input { flex: 1; border-color: var(--label); } .composer .s-input textarea { padding: 14px 0; font: 500 1.375rem / 1.5 var(--font-display); letter-spacing: -0.01em; scrollbar-width: none; } .composer .composer-send { --h: 56px; font-size: 24px; } .composer .composer-send:disabled { opacity: 0.22; }
.composer-left { width: fit-content; color: var(--label-2); font: var(--text-subhead); } .composer-left.is-over { color: var(--red); font-weight: 600; }
.chat-tip { display: flex; align-items: center; gap: 12px; min-height: 56px; padding: 12px 0; border-top: 1px solid var(--label); font: 500 1.0625rem / 1.5 var(--font); } .chat-tip svg { flex: none; font-size: 20px; }
/* Notifications read like an index: the day stays in the margin, the lines run beside it. */
.notices { padding: 0 var(--edge) 24px; } .notices > section { display: grid; grid-template-columns: minmax(150px, 26%) minmax(0, 1fr); gap: 0 32px; padding-top: 34px; } .notices h2 { position: sticky; top: 24px; align-self: start; font: 800 clamp(2rem, 3.4vw, 3.5rem) / 1.08 var(--font-display); letter-spacing: -0.04em; } .notices > section > div { position: relative; min-width: 0; } .notice-ghost { margin-bottom: 26px; grid-column: 1; }
.notices .s-infinite { margin-left: calc(26% + 32px); }
@media (max-width: 821px) {
  .thread { position: fixed; z-index: calc(var(--z-nav) + 1); top: var(--view-top, 0px); right: 0; left: 0; height: var(--view-h, 100dvh); }
  .thread-bar { display: flex; align-items: center; gap: 8px; min-height: calc(60px + var(--safe-t)); padding: calc(6px + var(--safe-t)) var(--edge) 6px; } .thread-back { display: grid; flex: none; place-items: center start; width: 44px; height: 44px; font-size: 25px; } .thread-who { flex: 1; align-items: center; gap: 12px; min-height: 48px; } .thread-who h2, .is-system .thread-who h2 { font-size: 1.375rem; letter-spacing: -0.025em; transition: opacity 180ms ease, transform 460ms var(--ease-out); } .thread-id { margin-left: auto; padding: 0; } .thread-id small { display: none; }
  .thread:not(.is-named) .thread-who h2 { opacity: 0; transform: translateY(12px); }
  .thread-top:has(.thread-intro) { place-items: start stretch; } .thread-intro { margin: 0 calc(var(--edge) * -1); padding: 20px var(--edge) 22px; color: var(--label); background: var(--accent); animation: s-unmask 760ms var(--tide) both; } .thread-intro b { display: block; font: 800 clamp(2.5rem, calc((100vw - 40px) / var(--ems)), 7rem) / 1.08 var(--font-display); letter-spacing: -0.045em; } .thread-intro p { margin-top: 8px; }
  .thread-stamp { padding-top: 24px; } .thread-foot { padding: 4px var(--edge) max(12px, var(--safe-b)); } .thread.has-keyboard .thread-foot { padding-bottom: 8px; } .composer { gap: 14px; } .composer .s-input textarea { padding: 12px 0; font-size: 1.125rem; } .composer .composer-send { --h: 48px; font-size: 22px; } .thread-blank { padding-bottom: 24px; } .thread-blank p { font-size: clamp(3.5rem, 19vw, 7rem); }
  .notices > section { display: block; padding-top: 0; } .notices h2 { top: 0; z-index: 1; padding: 22px 0 12px; border-bottom: 1px solid var(--label); background: var(--surface); font-size: 2.5rem; } .notices .notice:first-of-type { border-color: transparent; } .notices { padding-bottom: calc(24px + var(--safe-b)); } .notices .s-infinite { margin-left: 0; }
}
</style>
