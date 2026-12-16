<!--
  The green half of signing in, and the layout it shares with the provider
  callback: a plane of light green with one enormous word in water, and a sheet
  of white paper beside it. `is-open` lets the plane take the whole window.
-->
<template>
  <div class="auth-plane" aria-hidden="true">
    <brand-mark v-if="text" live />
    <span class="auth-plane-word"><water-word :key="text ? 'text' : 'brand'" ref="word" pale :text="text" :level="level"><brand-word v-if="!text" /></water-word></span>
    <i class="auth-plane-line" :class="{ 'is-busy': busy }" />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import WaterWord from './water-word.vue';

withDefaults(defineProps<{ text?: string; level?: number; busy?: boolean }>(), { text: '', level: 0 });
const word = ref<InstanceType<typeof WaterWord> | null>(null);
defineExpose({ stir: (force?: number) => word.value?.stir(force) });
</script>

<style>
.auth-split { display: grid; grid-template-columns: minmax(0, 1.32fr) minmax(440px, 1fr); background: var(--accent); }
.auth-plane { position: relative; display: flex; min-width: 0; min-height: 0; align-items: center; justify-content: center; padding: var(--gutter); overflow: clip; background: var(--accent); } .auth-plane > .mark { position: absolute; top: 28px; left: var(--gutter); font-size: 38px; }
/* One large word with room around it; everything on the paper is quiet. */
.auth-plane-word { width: min(70%, 620px); height: min(56dvh, 520px); }
/* While something is on its way a line of ink crosses the plane. */
.auth-plane-line { position: absolute; right: 0; bottom: 0; left: 0; height: 4px; overflow: clip; opacity: 0; transition: opacity 200ms ease; } .auth-plane-line::before { content: ''; display: block; width: 40%; height: 100%; background: var(--label); } .auth-plane-line.is-busy { opacity: 1; } .auth-plane-line.is-busy::before { animation: auth-run 1.5s var(--tide) infinite; }
@keyframes auth-run { from { transform: translateX(-100%); } to { transform: translateX(250%); } }

.auth-paper { position: relative; container-type: inline-size; min-width: 0; overflow: clip; }
.auth-sheet { --pad: clamp(28px, 3.6vw, 60px); display: flex; flex-direction: column; justify-content: center; width: 100%; min-height: 100%; padding: 88px max(var(--pad), calc((100% - 420px) / 2)) 48px; background: var(--surface); }
.auth-title.lift { font: 700 clamp(2rem, 1.6rem + 1vw, 2.5rem) / 1.15 var(--font-display); letter-spacing: -0.03em; } .auth-lead { max-width: 30em; margin-top: 10px; color: var(--label-2); font: var(--text-body); text-wrap: pretty; }
.auth-fill { margin-top: 32px; } .auth-sheet .s-form { gap: 22px; }
/* Two lines to write on. */
.auth-sheet .s-field-label { margin-bottom: 0; } .auth-sheet .s-input { min-height: 52px; } .auth-sheet .s-field.is-invalid .s-input { border-color: var(--red); } .auth-sheet .s-input input { height: auto; padding: 12px 0; font: 500 1.125rem / 1.4 var(--font); } .auth-sheet .s-input-btn { width: 44px; height: 44px; margin-right: -10px; font-size: 22px; } .auth-sheet .s-field-label em { display: none; } .auth-sheet :is(.s-field-hint, .s-field-error) { margin-inline: 0; }
.auth-row { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px; margin-top: 6px; }
.auth-sheet .auth-go { --h: 52px; min-width: 160px; padding: 0 32px; font-size: 1.0625rem; }
.auth-link { display: inline-flex; align-items: center; min-height: 44px; font: 600 1rem / 1.4 var(--font); text-align: start; } .auth-link:disabled { color: var(--label-3); } .auth-link:disabled > span { background-size: 0 0; }
.auth-back { display: inline-flex; align-items: center; gap: 10px; min-height: 54px; margin-top: 30px; border-top: 1px solid var(--line); font: 600 1rem / 1.4 var(--font); } .auth-back svg { font-size: 21px; transition: transform 420ms var(--ease-out); } .auth-back:hover svg { transform: translateX(-5px); } .auth-back:disabled { color: var(--label-3); }
@media (max-width: 821px) {
  .auth-split { grid-template-columns: minmax(0, 1fr); grid-template-rows: clamp(170px, 27svh, 250px) auto; } .auth-plane { padding: calc(20px + var(--safe-t)) var(--gutter) 16px; } .auth-plane > .mark { display: none; } .auth-plane-word { width: 56%; height: 100%; }
  .auth-sheet { justify-content: flex-start; padding: 28px var(--gutter) calc(28px + var(--safe-b)); } .auth-fill { margin-top: 22px; } .auth-sheet .auth-go { flex: 1 1 100%; }
}
</style>
