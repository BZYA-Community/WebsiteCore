<!--
  Where a post is written: a plane of light green that rises from the bottom of
  the window and, once the post is sent, keeps rising until it has left.
-->
<template>
  <DialogRoot :open="composeShow" @update:open="(open) => { if (!open) storeMain.triggerCompose(false); }">
    <DialogPortal>
      <DialogOverlay class="pen-mask" />
      <DialogContent
        ref="panel" class="pen" :class="{ 'is-sent': sent }" :style="{ ...view, '--drag': `${drag}px`, transition: dragging ? 'none' : undefined }" :aria-describedby="undefined"
        @pointer-down-outside.prevent @focus-outside.prevent @open-auto-focus="autoFocus" @pointerdown="start"
      >
        <DialogTitle class="sr-only">{{ t('home.compose') }}</DialogTitle>
        <compose @post-success="done" />
        <DialogClose as-child><button type="button" class="pen-close" :aria-label="t('common.close')"><i-ph-x-bold /></button></DialogClose>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
<script setup lang="ts">
import { DialogClose, DialogContent, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui';
import { defineAsyncComponent, onBeforeUnmount, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreMain } from '@/store/main';
const Compose = defineAsyncComponent(() => import('@/components/compose.vue'));
const { t } = useI18n();
const router = useRouter();
const storeMain = useStoreMain();
const { composeShow } = storeToRefs(storeMain);
const panel = ref<{ $el: HTMLElement } | null>(null);
const sent = ref(false);
router.afterEach((to, from) => { if (to.path !== from.path) storeMain.triggerCompose(false); });
function done(post: Item.PostProps) {
  sent.value = true;
  storeMain.triggerCompose(false);
  storeMain.doRefresh();
  void router.push({ name: 'post', query: { id: post.id } });
}

// Phones: fill what the keyboard leaves, so the toolbar is never underneath it.
const view = ref<Record<string, string>>({});
function measure() {
  const visible = window.visualViewport;
  if (visible) view.value = { '--pen-h': `${Math.round(visible.height)}px`, '--pen-y': `${Math.round(visible.offsetTop)}px` };
}
// The focus trap listens on document and would pull focus out of a CAPTCHA field or
// its cancel button. Stop those events at <body>, only while the panel is open.
function freeChallenge(event: FocusEvent) {
  const next = (event.type === 'focusin' ? event.target : event.relatedTarget) as Element | null;
  if (next instanceof Element && next.closest('.write-captcha-host, [id^="aliyunCaptcha"]')) event.stopPropagation();
}
function listen(open: boolean) {
  const way = open ? 'addEventListener' : 'removeEventListener';
  for (const type of ['focusin', 'focusout'] as const) document.body[way](type, freeChallenge as EventListener);
  for (const type of ['resize', 'scroll'] as const) window.visualViewport?.[way](type, measure);
}
watch(composeShow, (open) => { listen(open); if (open) { sent.value = false; drag.value = 0; measure(); } });
onBeforeUnmount(() => listen(false));
// Focusing the text on phones would throw the keyboard over a panel nobody has seen yet.
const autoFocus = (event: Event) => { if (window.matchMedia('(pointer: coarse)').matches) { event.preventDefault(); panel.value?.$el?.focus?.(); } };

// Phones: pull the top of the panel down to put it away.
const drag = ref(0);
const dragging = ref(false);
function start(event: PointerEvent) {
  const target = event.target as Element;
  if (event.pointerType === 'mouse' || !target.closest('.compose-head') || target.closest('button, a')) return;
  const y = event.clientY; const t0 = event.timeStamp; dragging.value = true;
  const move = (next: PointerEvent) => { drag.value = Math.max(0, next.clientY - y); };
  const end = (next: PointerEvent) => {
    window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', end); window.removeEventListener('pointercancel', end);
    dragging.value = false;
    const fast = drag.value > 24 && drag.value / Math.max(1, next.timeStamp - t0) > 0.6;
    if (next.type === 'pointerup' && (drag.value > 140 || fast)) storeMain.triggerCompose(false); else drag.value = 0;
  };
  window.addEventListener('pointermove', move); window.addEventListener('pointerup', end); window.addEventListener('pointercancel', end);
}
</script>
<style>
.pen-mask { position: fixed; inset: 0; z-index: var(--z-overlay); background: rgb(255 255 255 / 0.84); animation: s-fade 420ms ease both; } .pen-mask[data-state='closed'] { animation: s-fade 380ms ease reverse both; }
.pen { position: fixed; z-index: var(--z-overlay); right: 0; bottom: 0; left: 0; display: flex; flex-direction: column; height: clamp(400px, 56dvh, 620px); max-height: 100dvh; outline: 0; background: var(--accent); translate: 0 var(--drag, 0); transition: translate 420ms var(--ease-out), height 720ms var(--tide); animation: pen-in 760ms var(--tide) both; }
/* Photos raise the water. */
.pen:has(.has-tray) { height: clamp(440px, 84dvh, 940px); }
.pen[data-state='closed'] { animation: pen-out 420ms var(--tide) both; } .pen.is-sent[data-state='closed'] { animation: pen-away 900ms var(--tide) both; }
/* The new page opens underneath while the panel is still on its way out. */
.pen.is-sent { view-transition-name: pen; } .pen.is-sent ::placeholder { color: transparent !important; } ::view-transition-group(pen) { z-index: 20; animation: none; } ::view-transition-old(pen) { display: none; } ::view-transition-new(pen) { animation: none; }
.pen:focus-visible { outline: none; } .pen ::selection { color: var(--accent); background: var(--label); }
@keyframes pen-in { from { clip-path: inset(100% 0 0 0); transform: translateY(80px); } to { clip-path: inset(0); } }
@keyframes pen-out { from { clip-path: inset(0); } to { clip-path: inset(100% 0 0 0); transform: translateY(40px); } }
@keyframes pen-away { from { clip-path: inset(0); } to { clip-path: inset(0 0 100% 0); transform: translateY(-120px); } }
.pen-close { position: absolute; top: 22px; right: calc(var(--gutter) - 12px); display: grid; place-items: center; width: 48px; height: 48px; font-size: 24px; transition: transform 420ms var(--ease-out); } @media (hover: hover) { .pen-close:hover { transform: rotate(90deg); } }
@media (max-width: 821px) { .pen, .pen:has(.has-tray) { top: var(--pen-y, 0); bottom: auto; height: var(--pen-h, 100dvh); transition: translate 420ms var(--ease-out); } .pen-close { top: calc(8px + var(--safe-t)); } }
.pen:has(.cpanel) { height: clamp(480px, 72dvh, 720px); }
@media (max-width: 821px) { .pen:has(.cpanel) { height: var(--pen-h, 100dvh); } }
</style>
