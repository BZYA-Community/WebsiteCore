<template>
  <Teleport to="body"><div v-if="viewer.images.length" ref="root" class="s-viewer" :class="{ 'is-in': inside }" role="dialog" aria-modal="true" :aria-label="t('common.viewImage')" tabindex="-1" @keydown="onKey" @click.self="close">
    <img ref="img" :key="src" :src="src" alt="" :style="{ transform: `translate(${x}px, ${y}px) scale(${scale})`, transition: active ? 'none' : undefined }" draggable="false" @load="enter" @error="enter" @pointerdown="down" @pointermove="move" @pointerup="up" @pointercancel="up" @dblclick="scale = scale > 1 ? 1 : 2.5; x = y = 0" @wheel.prevent="wheel">
    <div class="s-viewer-bar"><span v-if="viewer.images.length > 1" class="s-viewer-count glass num">{{ viewer.index + 1 }} / {{ viewer.images.length }}</span><SButton icon size="lg" variant="glass" :href="src" target="_blank" rel="noopener" :aria-label="t('common.openOriginal')"><i-ph-arrow-square-out /></SButton><SButton icon size="lg" variant="glass" :aria-label="t('common.close')" @click="close"><i-ph-x-bold /></SButton></div>
    <template v-if="viewer.images.length > 1"><SButton class="s-viewer-prev" icon size="lg" variant="glass" :aria-label="t('common.previous')" @click="step(-1)"><i-ph-caret-left-bold /></SButton><SButton class="s-viewer-next" icon size="lg" variant="glass" :aria-label="t('common.next')" @click="step(1)"><i-ph-caret-right-bold /></SButton></template>
  </div></Teleport>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue';
import { prefersReducedMotion } from './media';
import { viewer } from './viewer';
const { t } = useI18n();
const root = ref<HTMLElement | null>(null); const img = ref<HTMLImageElement | null>(null); const inside = ref(false); const scale = ref(1); const x = ref(0); const y = ref(0); const active = ref(false);
const src = computed(() => viewer.images[viewer.index] ?? '');
let first = false; let closing = false; const points = new Map<number, { x: number; y: number }>(); let spread = 0; let baseScale = 1; let moved = false;
// FLIP between the thumbnail and the full picture.
function flip(reverse: boolean) {
  const node = img.value; const from = viewer.origin?.isConnected ? viewer.origin.getBoundingClientRect() : null; if (!node || prefersReducedMotion()) return undefined; const to = node.getBoundingClientRect();
  const start = from && to.width ? { transform: `translate(${from.left + from.width / 2 - (to.left + to.width / 2)}px, ${from.top + from.height / 2 - (to.top + to.height / 2)}px) scale(${Math.max(from.width / to.width, from.height / to.height)})`, clipPath: 'inset(0)' } : { opacity: 0, transform: 'scale(0.94)' };
  const frames = [start, { transform: 'none', clipPath: 'inset(0)', opacity: 1 }];
  return node.animate(reverse ? frames.reverse() : frames, { duration: reverse ? 260 : 480, easing: reverse ? 'cubic-bezier(0.4,0,0.2,1)' : 'cubic-bezier(0.2,0.9,0.25,1.04)', fill: reverse ? 'forwards' : 'none' });
}
function enter() { if (!first) return; first = false; inside.value = true; flip(false); }
async function close() { if (closing) return; closing = true; inside.value = false; scale.value = 1; x.value = y.value = 0; const back = viewer.origin; await flip(true)?.finished.catch(() => {}); viewer.images = []; closing = false; back?.focus({ preventScroll: true }); }
function step(direction: number) { scale.value = 1; x.value = y.value = 0; viewer.index = (viewer.index + direction + viewer.images.length) % viewer.images.length; if (viewer.images.length > 1) viewer.origin = null; }
function onKey(event: KeyboardEvent) { if (event.key === 'Escape') { event.stopPropagation(); void close(); } else if (event.key === 'ArrowRight' && viewer.images.length > 1) step(1); else if (event.key === 'ArrowLeft' && viewer.images.length > 1) step(-1); else if (event.key === 'Tab') { const buttons = [...root.value!.querySelectorAll<HTMLElement>('a,button')]; const at = buttons.indexOf(document.activeElement as HTMLElement); event.preventDefault(); buttons[(at + (event.shiftKey ? -1 : 1) + buttons.length) % buttons.length]?.focus(); } }
const distance = () => { const [a, b] = [...points.values()]; return Math.hypot(a.x - b.x, a.y - b.y); };
function down(event: PointerEvent) { (event.target as Element).setPointerCapture(event.pointerId); points.set(event.pointerId, { x: event.clientX, y: event.clientY }); active.value = true; moved = false; if (points.size === 2) { spread = distance(); baseScale = scale.value; } }
function move(event: PointerEvent) { const last = points.get(event.pointerId); if (!last) return; points.set(event.pointerId, { x: event.clientX, y: event.clientY }); if (points.size === 2) { scale.value = Math.min(5, Math.max(1, baseScale * distance() / spread)); moved = true; return; } x.value += event.clientX - last.x; y.value += event.clientY - last.y; if (Math.hypot(x.value, y.value) > 6) moved = true; }
function up(event: PointerEvent) { points.delete(event.pointerId); if (points.size) return; active.value = false; if (scale.value > 1 || !moved) return; if (Math.abs(y.value) > 110) { void close(); return; } if (Math.abs(x.value) > 80 && viewer.images.length > 1) { step(x.value < 0 ? 1 : -1); return; } x.value = y.value = 0; }
function wheel(event: WheelEvent) { scale.value = Math.min(5, Math.max(1, scale.value * (1 - event.deltaY * 0.0016))); if (scale.value === 1) x.value = y.value = 0; }
watch(() => viewer.images.length > 0, async (on) => { document.documentElement.style.overflow = on ? 'hidden' : ''; if (on) { first = true; inside.value = false; scale.value = 1; x.value = y.value = 0; await nextTick(); root.value?.focus(); if (img.value?.complete) enter(); } }, { immediate: true });
onBeforeUnmount(() => { document.documentElement.style.overflow = ''; });
</script>
<style>
.s-viewer { position: fixed; inset: 0; z-index: calc(var(--z-overlay) + 60); display: grid; place-items: center; outline: 0; background: rgb(255 255 255 / 0); transition: background-color 300ms ease; touch-action: none; } .s-viewer.is-in { background: #fff; } .s-viewer > img { max-width: min(94vw, 1600px); max-height: 88dvh; object-fit: contain; border-radius: var(--r-md); cursor: grab; user-select: none; -webkit-user-select: none; touch-action: none; transition: transform 420ms var(--spring); } .s-viewer > img:active { cursor: grabbing; }
.s-viewer-bar { position: absolute; top: calc(16px + var(--safe-t)); right: 16px; display: flex; align-items: center; gap: 10px; opacity: 0; transition: opacity 240ms ease; } .s-viewer.is-in .s-viewer-bar { opacity: 1; } .s-viewer-count { padding: 10px 16px; border-radius: 30px; font: 600 0.875rem / 1.4 var(--font); } .s-viewer-prev, .s-viewer-next { position: absolute !important; top: calc(50% - 24px); } .s-viewer-prev { left: 16px; } .s-viewer-next { right: 16px; } @media (max-width: 821px) { .s-viewer-prev, .s-viewer-next { display: none; } }
</style>
