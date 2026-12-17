<!--
  The triage surface shared by every review queue: a list, the opened item and
  one decision bar. Owns selection, keyboard shortcuts, the rejection composer
  and the hand-over to the next item; the caller owns data and requests.
  Phones show the list first and push the item over it.
-->
<template>
  <section class="rv-inbox">
    <div class="rv-queue">
      <header class="rv-queue-head"><slot name="filter" /><p v-if="!$slots.filter" class="rv-queue-title">{{ t('adminAudit.status.pending') }}</p></header>
      <div ref="listEl" class="rv-list" :data-verdict="verdict" :class="{ 'is-dim': loading && items.length }" :aria-busy="loading">
        <div v-if="loading && !items.length" class="rv-skeletons"><div v-for="n in 5" :key="n"><SSkeleton /><SSkeleton width="64%" /><SSkeleton width="38%" /></div></div>
        <template v-else-if="!items.length && !wide">
          <SEmpty v-if="error" :title="t('adminAudit.inbox.loadFailed')" :description="t('adminAudit.inbox.loadFailedHint')"><template #action><SButton variant="prominent" @click="emit('reload')">{{ t('common.retry') }}</SButton></template></SEmpty>
          <slot v-else name="empty" />
        </template>
        <TransitionGroup name="rv-row" tag="ul" class="rv-rows">
          <li v-for="{ item, card } in rows" :key="card.key">
            <button type="button" class="rv-row" :class="{ 'is-on': wide && card.key === selected }" :data-key="card.key" :aria-current="wide && card.key === selected ? 'true' : undefined" @click="open(item)">
              <span class="rv-row-main">
                <span class="rv-row-text clamp-2">{{ card.text }}</span>
                <span class="rv-row-by"><b v-if="card.name !== card.text" class="truncate">{{ card.name }}</b><time :datetime="new Date(card.time * 1000).toISOString()">{{ formatRelativeTime(card.time) }}</time><span v-for="tag in card.tags" :key="tag.label" :class="`is-${tag.tone}`">{{ tag.label }}</span><span v-if="dueOf(card)" :class="`is-${dueOf(card)!.tone}`">{{ dueOf(card)!.label }}</span></span>
              </span>
              <img v-if="card.thumb" class="rv-row-thumb" :src="card.thumb" alt="" loading="lazy" decoding="async">
            </button>
          </li>
        </TransitionGroup>
        <SPagination v-if="total > pageSize" :page="page" :page-size="pageSize" :item-count="total" :disabled="loading" @update:page="emit('update:page', $event)" />
      </div>
      <p v-if="items.length > 1" class="rv-keys" aria-hidden="true"><kbd>J</kbd><kbd>K</kbd>{{ t('adminAudit.inbox.keyMove') }}</p>
    </div>

    <Teleport to="body" :disabled="wide">
      <Transition name="rv-push" @after-leave="restoreFocus">
        <div v-if="wide || (opened && current)" ref="pane" class="rv-detail" :class="{ 'is-pushed': !wide }" :role="wide ? 'region' : 'dialog'" :aria-modal="wide ? undefined : true" :aria-label="t('adminAudit.task.fullContent')" tabindex="-1" @keydown.esc="onEscape">
          <div v-if="!wide" class="rv-nav">
            <button type="button" :aria-label="t('adminAudit.inbox.backToList')" @click="close"><i-ph-arrow-left /></button>
            <p class="num">{{ position }} / {{ items.length }}</p>
            <button type="button" :disabled="position <= 1" :aria-label="t('adminAudit.inbox.previous')" @click="step(-1)"><i-ph-arrow-up /></button>
            <button type="button" :disabled="position >= items.length" :aria-label="t('adminAudit.inbox.next')" @click="step(1)"><i-ph-arrow-down /></button>
          </div>
          <div class="rv-stage" :class="{ 'is-blank': !current }">
            <Transition :name="motion" mode="out-in">
              <article v-if="current" :key="current.card.key" class="rv-item" @vue:mounted="onScreen = current.card.key">
                <div class="rv-body"><slot name="detail" :item="current.item" /></div>
                <aside class="rv-side">
                  <header class="rv-head">
                    <SAvatar :src="current.card.avatar" :name="current.card.name" :size="52" />
                    <div class="rv-head-who"><h2>{{ current.card.name }}</h2><p v-if="current.card.username">@{{ current.card.username }}</p></div>
                    <p class="rv-head-when"><time>{{ formatTime(current.card.time) }}</time><span class="num">{{ current.card.label }}</span></p>
                    <p v-if="current.card.tags?.length" class="rv-head-tags"><STag v-for="tag in current.card.tags" :key="tag.label" :tone="tag.tone">{{ tag.label }}</STag></p>
                    <nav v-if="current.card.links?.length" class="rv-head-links"><a v-for="link in current.card.links" :key="link.href" :href="link.href" target="_blank" rel="noopener noreferrer"><span class="tide-link">{{ link.label }}</span><i-ph-arrow-up-right /></a></nav>
                  </header>
                  <review-task-meta :task="current.card.task" :author="current.card.name" />
                </aside>
              </article>
              <div v-else class="rv-blank"><template v-if="!loading && !items.length">
                <SEmpty v-if="error" :title="t('adminAudit.inbox.loadFailed')" :description="t('adminAudit.inbox.loadFailedHint')"><template #action><SButton variant="prominent" @click="emit('reload')">{{ t('common.retry') }}</SButton></template></SEmpty>
                <slot v-else name="empty" />
              </template></div>
            </Transition>
            <!-- Approval floods up out of its own button; a rejection drains back down. -->
            <div v-if="tide" :key="tide.id" class="rv-tide" :class="[`is-${tide.action}`, { 'is-over': tide.over }]" aria-hidden="true"><b>{{ t(`adminAudit.action.${tide.action}`) }}</b></div>
          </div>

          <footer v-if="current" class="rv-decide">
            <SNotice v-if="failed === current.card.key" tone="orange" class="rv-failed">{{ t('adminAudit.inbox.decideFailed') }}<template #action><SButton size="sm" :loading="loading" @click="emit('reload')">{{ t('adminAudit.task.refresh') }}</SButton></template></SNotice>
            <p v-if="!decidable" class="rv-decide-note"><i-ph-lock-simple aria-hidden="true" />{{ note(current.item) }}</p>
            <template v-else>
              <Transition name="expand">
                <div v-if="rejecting"><form :id="formId" class="rv-reject" @submit.prevent="run('reject')">
                  <h3>{{ t('adminAudit.rejectTitle') }}</h3>
                  <div class="rv-reject-main">
                    <div class="rv-reasons" role="group" :aria-label="t('adminAudit.inbox.commonReasons')"><button v-for="phrase in reasons" :key="phrase" type="button" :aria-pressed="has(phrase)" @click="toggle(phrase)"><span>{{ phrase }}</span></button></div>
                    <SInput ref="reasonInput" v-model:value="reason" type="textarea" size="lg" :placeholder="t('adminAudit.rejectPlaceholder')" :aria-label="t('adminAudit.rejectTitle')" :autosize="{ minRows: 1, maxRows: 4 }" :maxlength="maxReason" show-count @keydown="submitKey" />
                  </div>
                </form></div>
              </Transition>
              <div class="rv-actions" :class="{ 'is-rejecting': rejecting }" :aria-busy="acting">
                <template v-if="rejecting">
                  <button key="cancel" type="button" class="rv-act" :disabled="acting" @click="cancelReject"><span>{{ t('common.cancel') }}</span><kbd v-if="keys" aria-hidden="true">Esc</kbd></button>
                  <button key="confirm" type="submit" class="rv-act is-ink" :form="formId" :disabled="acting || !reason.trim()"><span>{{ t('adminAudit.confirmReject') }}</span><kbd v-if="keys" aria-hidden="true">{{ mac ? '⌘' : 'Ctrl' }} ↵</kbd></button>
                </template>
                <template v-else>
                  <button key="reject" type="button" class="rv-act" :disabled="acting" aria-keyshortcuts="R" @click="startReject"><span>{{ t('adminAudit.action.reject') }}</span><kbd v-if="keys" aria-hidden="true">R</kbd></button>
                  <button key="approve" type="button" class="rv-act is-green" :disabled="acting" aria-keyshortcuts="A" @click="run('approve')"><span>{{ t('adminAudit.action.approve') }}</span><kbd v-if="keys" aria-hidden="true">A</kbd></button>
                </template>
              </div>
            </template>
          </footer>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script lang="ts">
import type { Tone } from '@/ui';
/** What the shell needs to know about one queued item. */
export interface ReviewCard {
  key: string;
  name: string;
  username?: string;
  avatar?: string;
  /** unix seconds */
  time: number;
  /** plain-text summary */
  text: string;
  label: string;
  thumb?: string;
  tags?: { label: string; tone?: Tone }[];
  links?: { label: string; href: string }[];
  task?: Api.Admin.NetReq.ReviewTask;
}
</script>

<script setup lang="ts" generic="T">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { mediaQuery, prefersReducedMotion } from '@/ui';
import { formatRelativeTime, formatTime } from '@/utils/formatTime';
import ReviewTaskMeta from './review-task-meta.vue';

const props = withDefaults(defineProps<{
  items: T[];
  present: (item: T) => ReviewCard;
  /** Performs the request and resolves to whether it was accepted. */
  decide: (item: T, action: 'approve' | 'reject', reason: string) => Promise<boolean>;
  canDecide: (item: T) => boolean;
  /** Why the current person cannot decide this item. */
  note: (item: T) => string;
  selected?: string;
  loading?: boolean; error?: boolean; acting?: boolean;
  page: number; pageSize: number; total: number;
  reasons: string[]; maxReason?: number;
}>(), { selected: '', maxReason: 120 });
const emit = defineEmits<{ 'update:selected': [key: string]; 'update:page': [page: number]; reload: [] }>();
const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const wide = mediaQuery('(min-width: 822px)');
const keys = mediaQuery('(hover: hover) and (pointer: fine)');
const mac = /Mac|iP(hone|ad)/.test(navigator.platform);
const formId = 'rv-reject-form';
const listEl = ref<HTMLElement | null>(null);
const pane = ref<HTMLElement | null>(null);
const reasonInput = ref<{ focus: () => void } | null>(null);

const rows = computed(() => props.items.map((item) => ({ item, card: props.present(item) })));
const index = computed(() => rows.value.findIndex(({ card }) => card.key === props.selected));
// Where the opened item was. For the moment between it leaving and `selected` catching up, its successor already counts as open.
let anchor = 0;
const current = computed(() => rows.value[index.value] ?? rows.value[Math.min(anchor, rows.value.length - 1)]);
const position = computed(() => index.value + 1);
// The previous item is still flying out when the next is selected; nothing may be decided before it can be seen.
const onScreen = ref('');
const decidable = computed(() => !!current.value && props.canDecide(current.value.item));

// When the opened item leaves the queue, whatever took its place opens next.
watch([() => rows.value.map(({ card }) => card.key).join('\n'), () => props.selected, () => props.loading], () => {
  if (index.value >= 0) { anchor = index.value; return; }
  const next = rows.value[Math.min(anchor, rows.value.length - 1)];
  if (next) emit('update:selected', next.card.key);
  else if (!props.loading) { anchor = 0; if (opened.value) close(); }
}, { immediate: true });

type Motion = 'rv-next' | 'rv-prev' | 'rv-approve' | 'rv-reject';
const motion = ref<Motion>('rv-next');
const verdict = ref('');
// The plane that carries a verdict across the stage: it waits at the edge while the
// server answers, then sweeps over. Nothing can be decided until it has passed.
const tide = shallowRef<{ id: number; action: 'approve' | 'reject'; over?: boolean }>();
let ebb = 0;
onBeforeUnmount(() => window.clearTimeout(ebb));
function select(to: number) {
  const row = rows.value[to];
  if (!row || to === index.value || props.acting) return;
  motion.value = to > index.value ? 'rv-next' : 'rv-prev';
  emit('update:selected', row.card.key);
  void nextTick(() => listEl.value?.querySelector('.rv-row.is-on')?.scrollIntoView({ block: 'nearest' }));
}
const step = (by: number) => select(index.value + by);

// On phones the opened item is a history entry, so the system Back gesture returns to the list.
const opened = computed(() => !wide.value && route.query.open === '1');
let pushed = false;
let returnTo = '';
function open(item: T) {
  const key = props.present(item).key;
  select(rows.value.findIndex(({ card }) => card.key === key));
  if (wide.value) return;
  returnTo = key; pushed = true;
  void router.push({ query: { ...route.query, open: '1' } }).then(() => nextTick(() => pane.value?.focus({ preventScroll: true })));
}
function close() {
  if (pushed) { pushed = false; router.back(); return; }
  const { open: _open, ...query } = route.query;
  void router.replace({ query });
}
function restoreFocus() {
  const buttons = [...(listEl.value?.querySelectorAll<HTMLElement>('.rv-row') ?? [])];
  (buttons.find((node) => node.dataset.key === props.selected || node.dataset.key === returnTo) ?? buttons[0])?.focus({ preventScroll: true });
}

// Reasons are kept per item, so a failed request or a look elsewhere loses nothing.
const drafts = reactive<Record<string, string>>({});
const reason = computed({ get: () => drafts[props.selected] ?? '', set: (value: string) => { drafts[props.selected] = value; } });
const rejecting = ref(false);
const failed = ref('');
watch(() => props.selected, () => { rejecting.value = false; });
const parts = () => reason.value.split(/[；;]/).map((part) => part.trim()).filter(Boolean);
const has = (phrase: string) => parts().includes(phrase);
function toggle(phrase: string) {
  const next = has(phrase) ? parts().filter((part) => part !== phrase) : [...parts().map((part) => part.replace(/[，,、。.\s]+$/, '')), phrase];
  const text = next.join('；');
  if ([...text].length <= props.maxReason) reason.value = text;
}
function startReject() {
  if (!decidable.value || props.acting || tide.value || onScreen.value !== props.selected) return;
  rejecting.value = true;
  // On phones the phrases come first; the keyboard would cover them.
  if (keys.value) void nextTick(() => reasonInput.value?.focus());
}
function cancelReject() { rejecting.value = false; if (wide.value) (document.activeElement as HTMLElement | null)?.blur(); else pane.value?.focus(); }
function submitKey(event: KeyboardEvent) {
  if (event.key === 'Enter' && (event.metaKey || event.ctrlKey) && !event.isComposing) { event.preventDefault(); void run('reject'); }
}
function onEscape(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (rejecting.value) { event.stopPropagation(); cancelReject(); } else if (!wide.value) close();
}

async function run(action: 'approve' | 'reject') {
  const row = current.value;
  if (!row || props.acting || tide.value || onScreen.value !== row.card.key || !props.canDecide(row.item)) return;
  const text = action === 'reject' ? reason.value.trim() : '';
  if (action === 'reject' && !text) { window.$message.warning(t('adminAudit.msg.fillRejectReason')); return; }
  const last = motion.value;
  motion.value = `rv-${action}`; verdict.value = action; failed.value = '';
  const id = Date.now();
  tide.value = { id, action };
  if (await props.decide(row.item, action, text)) {
    delete drafts[row.card.key];
    tide.value = { id, action, over: true };
    ebb = window.setTimeout(() => { tide.value = undefined; verdict.value = ''; }, prefersReducedMotion() ? 420 : 920);
    if (wide.value) (document.activeElement as HTMLElement | null)?.blur?.();
  } else {
    motion.value = last; verdict.value = ''; tide.value = undefined; failed.value = row.card.key;
  }
}

const typing = (target: EventTarget | null) => target instanceof Element && !!target.closest('input, textarea, select, [contenteditable="true"], .video-player-wrap, audio, video');
const covered = () => !!document.querySelector('.s-viewer, .s-menu, .s-popover, [role="alertdialog"], [role="dialog"]:not(.rv-detail)');
function onKey(event: KeyboardEvent) {
  if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey || event.isComposing || typing(event.target) || covered()) return;
  const inside = event.target instanceof Node && !!pane.value?.contains(event.target);
  const key = event.key.toLowerCase();
  if (key === 'j' || (key === 'arrowdown' && !inside)) step(1);
  else if (key === 'k' || (key === 'arrowup' && !inside)) step(-1);
  else if (key === 'a' && !event.repeat && !rejecting.value && !event.shiftKey) void run('approve');
  else if (key === 'r' && !event.repeat && !rejecting.value && !event.shiftKey) startReject();
  else return;
  event.preventDefault();
}
onMounted(() => window.addEventListener('keydown', onKey));
onBeforeUnmount(() => window.removeEventListener('keydown', onKey));

const now = ref(Math.floor(Date.now() / 1000));
const clock = window.setInterval(() => { now.value = Math.floor(Date.now() / 1000); }, 30000);
onBeforeUnmount(() => window.clearInterval(clock));
function dueOf(card: ReviewCard): { label: string; tone: Tone } | undefined {
  const task = card.task;
  if (!task?.deadline_on || task.state === 'completed' || task.state === 'cancelled') return undefined;
  const left = task.deadline_on - now.value;
  if (left <= 0) return { label: t('adminAudit.task.overdue'), tone: 'red' };
  return { label: t('adminAudit.task.dueIn', { time: formatRelativeTime(task.deadline_on) }), tone: left < 6 * 3600 ? 'orange' : 'neutral' };
}
</script>

<style>
/* List, work, notes. The two verdicts close the window off at the bottom, edge to edge. */
.rv-inbox { --q: clamp(290px, 27vw, 400px); display: grid; grid-template: minmax(0, 1fr) auto / var(--q) minmax(0, 1fr); min-height: 0; height: 100%; timeline-scope: --rv-read; }
.rv-queue { grid-column: 1; grid-row: 1; display: flex; flex-direction: column; min-width: 0; min-height: 0; border-right: 1px solid var(--line); }
.rv-queue-head { display: flex; align-items: center; min-height: 64px; padding: 8px 20px 8px var(--gutter); } .rv-queue-title { font: 600 1rem / 1.2 var(--font); } .rv-queue-head .s-seg { gap: clamp(14px, 1.6vw, 24px); }
.rv-list { flex: 1; min-height: 0; overflow: auto; overscroll-behavior: contain; scrollbar-width: none; transition: opacity 180ms ease 120ms; } .rv-list::-webkit-scrollbar { display: none; } .rv-list.is-dim { opacity: 0.55; } .rv-list > .s-empty { padding-inline: var(--gutter); } .rv-list .s-pages { padding-inline: var(--gutter) 20px; justify-content: flex-start; }
.rv-rows { position: relative; } .rv-rows > li { position: relative; width: 100%; background: var(--surface); } .rv-rows > li::before { content: ''; position: absolute; z-index: 1; top: 0; right: 0; left: var(--gutter); height: 1px; background: var(--line); }
.rv-row { display: flex; align-items: flex-start; gap: 16px; width: 100%; padding: 18px 20px 18px var(--gutter); text-align: start; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 560ms var(--tide); } .rv-row:focus-visible { outline-offset: -4px; } .rv-row.is-on { background-size: 100% 100%; } @media (hover: hover) { .rv-row:hover:not(.is-on) { background-size: 100% 7px; } }
.rv-row-main { flex: 1; min-width: 0; } .rv-row-text { font: 600 1.0625rem / 1.45 var(--font); letter-spacing: -0.01em; } .rv-row-by { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 12px; margin-top: 8px; color: var(--label-2); font: var(--text-footnote); } .rv-row-by b { font-weight: 600; } .rv-row-by time { flex: none; } .rv-row-by span { font-weight: 600; } .rv-row.is-on .rv-row-by { color: var(--label); }
.rv-row:not(.is-on) .is-red { color: var(--red); } .rv-row:not(.is-on) .is-orange { color: var(--orange); } .rv-row-thumb { flex: none; width: 64px; height: 64px; object-fit: cover; background: var(--mint-200); }
.rv-keys { display: none; align-items: center; gap: 6px; padding: 14px 20px 14px var(--gutter); color: var(--label-3); font: var(--text-footnote); } .rv-keys kbd { margin-right: 6px; color: var(--label); font: 700 0.8125rem / 1 var(--font); } @media (hover: hover) and (pointer: fine) { .rv-keys { display: flex; } }
.rv-skeletons { padding: 0 20px 0 var(--gutter); } .rv-skeletons > div { display: grid; gap: 9px; padding: 20px 0; border-top: 1px solid var(--line); }

.rv-detail { display: contents; } .rv-detail:focus-visible { outline: none; }
.rv-stage { grid-column: 2; grid-row: 1; position: relative; min-width: 0; min-height: 0; overflow: hidden; } .rv-item { display: grid; grid-template-columns: minmax(0, 1fr) clamp(230px, 19vw, 290px); height: 100%; }
.rv-body { min-width: 0; min-height: 0; padding: clamp(24px, 2.8vw, 44px) clamp(24px, 3.4vw, 56px) 72px; overflow: auto; overscroll-behavior: contain; container: rv-body / inline-size; scroll-timeline: --rv-read block; }
.rv-side { min-height: 0; padding: clamp(24px, 2.8vw, 44px) var(--gutter) 40px 0; overflow: auto; scrollbar-width: none; } .rv-side::-webkit-scrollbar { display: none; }
.rv-head h2 { margin-top: 12px; font: var(--text-title-2); } .rv-head p { color: var(--label-2); font: var(--text-subhead); } .rv-head .rv-head-when { display: grid; gap: 1px; margin-top: 12px; font-variant-numeric: tabular-nums; } .rv-head-tags { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 14px; }
.rv-head-links { display: flex; flex-wrap: wrap; gap: 0 20px; margin-top: 6px; } .rv-head-links a { display: inline-flex; align-items: center; gap: 5px; min-height: 44px; color: var(--label); font: 600 0.9375rem / 1.4 var(--font); } .rv-head-links svg { font-size: 15px; transition: transform 360ms var(--ease-out); } .rv-head-links a:hover svg { transform: translate(2px, -2px); } .rv-head-links a:hover .tide-link { background-size: 100% 100%; }
.rv-blank { display: grid; align-items: end; height: 100%; padding: 0 var(--gutter) clamp(28px, 5vw, 72px) clamp(24px, 3.4vw, 56px); overflow: auto; } .rv-stage.is-blank { grid-row: 1 / -1; } .rv-stage.is-blank:has(.s-empty) { background: var(--accent); } .rv-blank .s-empty { gap: 14px; padding: 32px 0 0; color: var(--label); font-size: 1.125rem; } .rv-blank .s-empty h3 { font: 800 clamp(3rem, 8.4vw, 8.5rem) / 1.02 var(--font-display); letter-spacing: -0.045em; animation: s-unmask 900ms var(--tide) both; }

/* The ink line above the verdicts is drawn by reading: it is whole once everything has been seen. */
.rv-decide { position: relative; z-index: 3; grid-column: 1 / -1; min-width: 0; background: var(--surface); } .rv-decide::before, .rv-decide::after { content: ''; position: absolute; z-index: 2; top: 0; right: 0; left: 0; height: 1px; background: var(--line); pointer-events: none; } .rv-decide::after { height: 3px; background: var(--label); transform-origin: 0 50%; }
@supports (animation-timeline: --rv-read) { .rv-decide::after { animation: s-draw linear both; animation-timeline: --rv-read; } }
.rv-actions { display: grid; grid-template-columns: var(--q) minmax(0, 1fr); }
.rv-act { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; min-width: 0; height: clamp(96px, 15dvh, 148px); padding: 0 24px 0 var(--gutter); overflow: hidden; background: linear-gradient(var(--flood, var(--label)), var(--flood, var(--label))) 0 100% / 100% 0% no-repeat; text-align: start; white-space: nowrap; transition: background-size 480ms var(--ease-out), color 200ms ease, opacity 160ms ease; } .rv-act > span { align-self: center; font: 800 clamp(2.5rem, 4.6vw, 4.5rem) / 1.1 var(--font-display); letter-spacing: -0.045em; transition: transform 480ms var(--ease-out); } .rv-act kbd { flex: none; padding-top: 18px; font: 600 1rem / 1 var(--font); }
.rv-act.is-green { --flood: var(--accent-strong); padding: 0 var(--gutter) 0 clamp(24px, 3.4vw, 56px); background-color: var(--accent); } .rv-act.is-ink { --flood: var(--accent); padding: 0 var(--gutter) 0 clamp(24px, 3.4vw, 56px); color: #fff; background-color: var(--label); } .rv-act.is-ink:disabled { color: var(--label-3); background-color: var(--surface-3); } .rv-act:focus-visible { outline-offset: -7px; } .rv-act.is-ink:focus-visible { outline-color: #fff; }
@media (hover: hover) { .rv-act:hover:not(:disabled) { color: #fff; background-size: 100% 100%; } .rv-act:is(.is-green, .is-ink):hover:not(:disabled) { color: var(--label); } .rv-act:hover:not(:disabled) > span { transform: translateX(12px); } } .rv-act:active:not(:disabled) { background-size: 100% 100%; } .rv-act:active:not(:disabled, .is-green, .is-ink) { color: #fff; }
.rv-decide-note { display: flex; align-items: center; gap: 12px; min-height: 88px; padding: 16px var(--gutter); font: 600 1.125rem / 1.5 var(--font); } .rv-decide-note svg { flex: none; font-size: 22px; } .rv-failed { padding-inline: var(--gutter); }
.rv-reject { display: grid; grid-template-columns: var(--q) minmax(0, 1fr); } .rv-reject h3 { padding: 26px 24px 0 var(--gutter); font: var(--text-title-1); } .rv-reject-main { display: grid; gap: 8px; padding: 20px var(--gutter) 22px clamp(24px, 3.4vw, 56px); }
.rv-reasons { display: flex; flex-wrap: wrap; gap: 0 28px; } .rv-reasons button { display: inline-flex; align-items: center; min-height: 44px; color: var(--label-2); font: 600 1.0625rem / 1.4 var(--font); transition: color 160ms ease; } .rv-reasons span { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 0% 0.5em no-repeat; transition: background-size 420ms var(--ease-out); } .rv-reasons button:hover, .rv-reasons button[aria-pressed='true'] { color: var(--label); } .rv-reasons button[aria-pressed='true'] > span { background-size: 100% 0.5em; }

/* The verdict. It keeps rising while the server thinks; `is-over` starts from wherever the waiting plane happens to be. */
.rv-tide { position: absolute; z-index: 2; inset: 0; overflow: hidden; pointer-events: none; transition: transform 4s cubic-bezier(0.1, 0.5, 0.2, 1); } .rv-tide b { position: absolute; left: clamp(20px, 3.2vw, 52px); font: 800 clamp(7rem, 23vw, 21rem) / 1 var(--font-display); letter-spacing: -0.06em; white-space: nowrap; }
.rv-tide.is-approve { background: var(--accent); transform: translateY(66%); } .rv-tide.is-approve b { top: 0.1em; } .rv-tide.is-reject { background: var(--surface); box-shadow: inset 0 3px var(--label), inset 0 -3px var(--label); transform: translateY(-66%); } .rv-tide.is-reject b { bottom: 0.1em; }
@starting-style { .rv-tide.is-approve { transform: translateY(100%); } .rv-tide.is-reject { transform: translateY(-100%); } }
.rv-tide.is-approve.is-over { animation: rv-flood 900ms both; } .rv-tide.is-reject.is-over { animation: rv-drain 900ms both; } @keyframes rv-flood { 0% { animation-timing-function: cubic-bezier(0.6, 0, 0.2, 1); } 46%, 52% { transform: none; animation-timing-function: cubic-bezier(0.7, 0, 0.2, 1); } to { transform: translateY(-100%); } } @keyframes rv-drain { 0% { animation-timing-function: cubic-bezier(0.6, 0, 0.2, 1); } 46%, 52% { transform: none; animation-timing-function: cubic-bezier(0.7, 0, 0.2, 1); } to { transform: translateY(100%); } }
/* What was decided leaves with the plane, what comes next is uncovered by it. */
.rv-approve-leave-active, .rv-reject-leave-active { transition: transform 420ms var(--tide); } .rv-approve-leave-to { transform: translateY(-90px); } .rv-reject-leave-to { transform: translateY(90px); }
.rv-approve-enter-active, .rv-reject-enter-active { transition: transform 720ms var(--ease-out); } .rv-approve-enter-from { transform: translateY(110px); } .rv-reject-enter-from { transform: translateY(-110px); }
.rv-next-leave-active, .rv-prev-leave-active { transition: opacity 80ms ease; } .rv-next-leave-to, .rv-prev-leave-to { opacity: 0; } .rv-next-enter-active, .rv-prev-enter-active { transition: clip-path 520ms var(--tide), transform 620ms var(--ease-out); } .rv-next-enter-from { clip-path: inset(100% 0 0); transform: translateY(40px); } .rv-prev-enter-from { clip-path: inset(0 0 100%); transform: translateY(-40px); } .rv-next-enter-to, .rv-prev-enter-to { clip-path: inset(0); }
.rv-row-move { transition: transform 620ms var(--tide); } .rv-row-enter-active, .rv-row-leave-active { transition: clip-path 460ms var(--tide); } .rv-row-enter-active { clip-path: inset(0); } .rv-rows > .rv-row-leave-active { position: absolute; z-index: 1; clip-path: inset(0); } .rv-row-enter-from { clip-path: inset(100% 0 0); } .rv-rows > .rv-row-leave-to { clip-path: inset(0 0 100%); } .rv-list[data-verdict='reject'] .rv-rows > .rv-row-leave-to { clip-path: inset(100% 0 0); }
.rv-push-enter-active { transition: clip-path 560ms var(--tide); } .rv-push-leave-active { transition: clip-path 420ms var(--tide); } .rv-push-enter-active, .rv-push-leave-active { clip-path: inset(0); } .rv-detail.rv-push-enter-from, .rv-detail.rv-push-leave-to { clip-path: inset(100% 0 0); }

/* Confirmations must not cover the verdicts. */
body:has(.rv-decide) .s-toasts { bottom: calc(clamp(96px, 15dvh, 148px) + 24px + var(--safe-b)); } body:has(.rv-failed) .s-toasts { bottom: calc(clamp(96px, 15dvh, 148px) + 84px + var(--safe-b)); }

/* Without room for a third column the notes follow the work, the author goes first. */
@media (max-width: 1180px) { .rv-item { display: flex; flex-direction: column; padding: 24px clamp(24px, 3.4vw, 56px) 56px; overflow: auto; overscroll-behavior: contain; scroll-timeline: --rv-read block; } .rv-side { display: contents; } .rv-body { flex: none; padding: 32px 0 56px; overflow: visible; scroll-timeline: none; } .rv-head { order: -1; display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 4px 14px; } .rv-head h2 { margin: 0; font: var(--text-title-3); } .rv-head .rv-head-when { margin: 0; text-align: end; } .rv-head-tags { grid-column: 1 / -1; margin-top: 8px; } .rv-head-links { grid-column: 1 / -1; margin: 0; } }
@media (max-width: 821px) {
  .rv-inbox { display: block; height: auto; } .rv-queue { border: 0; } .rv-queue-head .s-seg { gap: 26px; } .rv-list { overflow: visible; } .rv-list > .s-empty { align-content: end; min-height: calc(100dvh - 189px - var(--tabbar-h)); padding-block: 32px 92px; color: var(--label); background: var(--accent); } .rv-list > .s-empty h3 { font: 800 3.75rem / 1.04 var(--font-display); letter-spacing: -0.045em; } .rv-inbox:has(.rv-list > .s-empty) { margin-bottom: -40px; } body:has(.rv-failed) .s-toasts { bottom: calc(220px + var(--safe-b)); } .rv-row { padding-block: 20px; } .rv-row-text { font-size: 1.1875rem; line-height: 1.4; }
  .rv-detail.is-pushed { position: fixed; inset: 0; z-index: calc(var(--z-nav) + 20); display: flex; flex-direction: column; outline: none; background: var(--surface); timeline-scope: --rv-read; } .rv-stage { flex: 1; }
  .rv-nav { display: flex; flex: none; align-items: center; padding: calc(4px + var(--safe-t)) 12px 4px; } .rv-nav p { flex: 1; font: 700 1.25rem / 1.2 var(--font-display); } .rv-nav button { display: grid; place-items: center; width: 48px; height: 48px; font-size: 24px; } .rv-nav button:disabled { opacity: 0.25; }
  .rv-item { padding: 12px var(--gutter) 48px; } .rv-body { padding: 28px 0 48px; }
  .rv-actions { grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr); } .rv-act { height: calc(92px + var(--safe-b)); padding: 0 12px var(--safe-b) var(--gutter) !important; } .rv-act > span { font-size: 2.5rem; } .is-rejecting .rv-act > span { font-size: 1.75rem; }
  .rv-reject { grid-template-columns: minmax(0, 1fr); } .rv-reject h3 { padding: 20px var(--gutter) 0; } .rv-reject-main { padding: 6px var(--gutter) 16px; } .rv-reasons { gap: 0 22px; } .rv-decide-note { min-height: 72px; padding-bottom: calc(16px + var(--safe-b)); font-size: 1rem; }
}
</style>
