<!--
  The one modal surface. Centred panel on wide screens; on phones it becomes a
  bottom sheet with a grabber that can be dragged away.
-->
<template>
  <DialogRoot :open="show" @update:open="setOpen">
    <DialogPortal>
      <DialogOverlay class="s-sheet-mask" />
      <DialogContent
        ref="panel" class="s-sheet" :class="[`is-${placement}`, { 'is-flush': flush }]" :style="{ '--w': typeof width === 'number' ? `${width}px` : width, '--drag': `${drag}px`, transition: dragging ? 'none' : undefined }" v-bind="$attrs"
        :aria-describedby="undefined" @escape-key-down="guard" @pointer-down-outside="outside" @focus-outside.prevent @open-auto-focus="autoFocus" @close-auto-focus="emit('after-leave')"
      >
        <div class="s-sheet-grab" aria-hidden="true" @pointerdown="start"><i /></div>
        <header v-if="title || $slots.header || closable" class="s-sheet-head" @pointerdown="start">
          <DialogTitle as="h2" class="s-sheet-title"><slot name="header">{{ title }}</slot></DialogTitle>
          <slot name="header-extra" />
          <DialogClose v-if="closable" as-child><SButton icon size="sm" variant="gray" tone="neutral" :aria-label="t('common.close')"><i-ph-x-bold /></SButton></DialogClose>
        </header>
        <DialogTitle v-else class="sr-only">{{ label || ' ' }}</DialogTitle>
        <div class="s-sheet-body"><slot /></div>
        <footer v-if="$slots.footer" class="s-sheet-foot"><slot name="footer" /></footer>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
<script setup lang="ts">
import { DialogClose, DialogContent, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui';
import { onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue';
defineOptions({ inheritAttrs: false });
const props = withDefaults(defineProps<{
  show?: boolean; title?: string; label?: string; width?: number | string; closable?: boolean; maskClosable?: boolean; flush?: boolean;
  /** center: modal; side: trailing inspector panel */
  placement?: 'center' | 'side';
}>(), { title: '', label: '', width: 480, closable: true, maskClosable: true, placement: 'center' });
const emit = defineEmits<{ 'update:show': [value: boolean]; close: []; 'after-leave': [] }>();
const { t } = useI18n();
const drag = ref(0);
const dragging = ref(false);
const panel = ref<{ $el: HTMLElement } | null>(null);
watch(() => props.show, (open) => { if (open) drag.value = 0; });
function setOpen(open: boolean) { if (!open) { emit('update:show', false); emit('close'); } }
// Escape inside a code editor belongs to the editor (it closes completions first).
const guard = (event: Event) => { if ((event.target as Element | null)?.closest?.('.cm-editor') || (!props.closable && !props.maskClosable)) event.preventDefault(); };
function outside(event: Event) {
  const target = (event as CustomEvent<{ originalEvent: PointerEvent }>).detail?.originalEvent?.target as Element | null;
  // Toasts, CAPTCHA frames and nested floating layers are not "outside".
  if (!props.maskClosable || target?.closest(`.s-toasts, ${CHALLENGE}, .s-viewer`)) event.preventDefault();
}
// The focus trap listens on document and would pull focus out of a CAPTCHA field or
// its cancel button. Stop those events at <body>, only while a sheet is open.
const CHALLENGE = '.write-captcha-host, [id^="aliyunCaptcha"]';
function freeChallenge(event: FocusEvent) {
  const next = (event.type === 'focusin' ? event.target : event.relatedTarget) as Element | null;
  if (next instanceof Element && next.closest(CHALLENGE)) event.stopPropagation();
}
function listen(open: boolean) {
  for (const type of ['focusin', 'focusout'] as const) document.body[open ? 'addEventListener' : 'removeEventListener'](type, freeChallenge as EventListener);
}
watch(() => props.show, (open) => listen(!!open), { immediate: true });
onBeforeUnmount(() => listen(false));
// Focusing a text field on phones would throw the keyboard over a sheet nobody has read yet.
const autoFocus = (event: Event) => { if (window.matchMedia('(pointer: coarse)').matches) { event.preventDefault(); panel.value?.$el?.focus?.(); } };
function start(event: PointerEvent) {
  if (!window.matchMedia('(max-width: 821px)').matches || (!props.closable && !props.maskClosable) || (event.target as Element).closest('button, a, input')) return;
  const y = event.clientY; const t0 = event.timeStamp; dragging.value = true;
  const move = (next: PointerEvent) => { const d = next.clientY - y; drag.value = d > 0 ? d : d / 6; };
  const end = (next: PointerEvent) => {
    window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', end); window.removeEventListener('pointercancel', end);
    dragging.value = false;
    const velocity = drag.value / Math.max(1, next.timeStamp - t0);
    if (next.type === 'pointerup' && (drag.value > 140 || (velocity > 0.6 && drag.value > 24))) setOpen(false); else drag.value = 0;
  };
  window.addEventListener('pointermove', move); window.addEventListener('pointerup', end); window.addEventListener('pointercancel', end);
}
</script>
<style>
.s-sheet { position: fixed; z-index: var(--z-overlay); display: flex; flex-direction: column; outline: 0; background: var(--surface); translate: 0 var(--drag, 0); transition: translate 460ms var(--spring); }
.s-sheet.is-center { top: 50%; left: 50%; width: min(var(--w), calc(100vw - 40px)); max-height: min(90dvh, 940px); transform: translate(-50%, -50%); animation: sheet-in 620ms var(--ease-out) both; } .s-sheet.is-center[data-state='closed'] { animation: sheet-out 180ms ease both; }
.s-sheet.is-side { top: 0; right: 0; bottom: 0; width: min(var(--w), 100vw); animation: side-in 560ms var(--ease-out) both; } .s-sheet.is-side[data-state='closed'] { animation: side-out 220ms var(--ease-in-out) both; }
@keyframes side-in { from { transform: translateX(calc(100% + 24px)); } } @keyframes side-out { to { transform: translateX(calc(100% + 24px)); } }
.s-sheet:focus-visible { outline: none; } .s-sheet-grab { display: none; } .s-sheet-head { display: flex; align-items: center; gap: 12px; padding: 28px 32px 16px; } .s-sheet-title { flex: 1; min-width: 0; font: var(--text-title-1); letter-spacing: -0.03em; }
.s-sheet-body { flex: 1; min-height: 0; padding: 6px 32px 32px; overflow: auto; overscroll-behavior: contain; } .s-sheet.is-flush .s-sheet-body { padding: 0; } .s-sheet:has(.s-sheet-foot) .s-sheet-body { padding-bottom: 16px; }
.s-sheet-foot { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 10px; padding: 16px 32px 28px; border-top: 1px solid var(--line); }
@media (max-width: 821px) {
  .s-sheet.is-center, .s-sheet.is-side { top: auto; right: 0; bottom: 0; left: 0; width: 100%; max-height: calc(100dvh - 24px - var(--safe-t)); padding-bottom: var(--safe-b); transform: none; animation: up-in 560ms var(--ease-out) both; }
  .s-sheet.is-side { height: calc(100dvh - 24px - var(--safe-t)); } .s-sheet.is-center[data-state='closed'], .s-sheet.is-side[data-state='closed'] { animation: up-out 240ms var(--ease-in-out) both; }
  /* The spring overshoots; keep paper under it. */
  .s-sheet::after { content: ''; position: absolute; top: calc(100% - 1px); right: 0; left: 0; height: 60px; background: inherit; }
  .s-sheet-grab { display: grid; flex: none; place-items: center; height: 22px; margin-bottom: -10px; touch-action: none; cursor: grab; } .s-sheet-grab i { width: 38px; height: 5px; border-radius: 5px; background: rgb(16 66 42 / 0.2); }
  .s-sheet-head { padding: 14px 20px 10px; touch-action: none; } .s-sheet-body { padding: 6px 20px 24px; } .s-sheet-foot { padding: 12px 20px 14px; } .s-sheet-foot > .s-btn { flex: 1; }
}
@keyframes up-in { from { transform: translateY(100%); } } @keyframes up-out { to { transform: translateY(100%); } }
</style>
