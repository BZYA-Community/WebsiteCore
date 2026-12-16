<!-- Nothing here: the number itself goes under. The tide follows the pointer. -->
<template>
  <div class="lost" @pointermove="follow" @pointerleave="level = 0.12">
    <header class="lost-top"><button type="button" class="lost-logo" :aria-label="t('auth.lost.home')" @click="goHome"><brand-mark /><brand-word /></button></header>
    <div class="lost-number"><water-word ref="word" text="404" :level="level" fill /></div>
    <div class="lost-copy">
      <div><h1 class="lift" :style="{ '--i': 4 }"><span>{{ t('auth.lost.title') }}</span></h1><p>{{ t('auth.lost.text') }}</p></div>
      <div class="lost-actions">
        <SButton variant="prominent" size="lg" @click="goHome">{{ t('auth.lost.home') }}</SButton>
        <SButton v-if="canGoBack" class="lost-back" size="lg" @click="router.back()">{{ t('auth.lost.back') }}</SButton>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import WaterWord from '@/components/water-word.vue';

const router = useRouter();
const { t } = useI18n();
const canGoBack = window.history.length > 1;
const word = ref<InstanceType<typeof WaterWord> | null>(null);
const level = ref(0.12);

// Pointing higher lifts the water; moving fast makes waves.
function follow(event: PointerEvent) {
  level.value = Math.round(Math.max(0, 0.62 * (1 - event.clientY / window.innerHeight)) * 50) / 50;
  word.value?.stir(Math.min(0.5, Math.hypot(event.movementX, event.movementY) / 60));
}
const goHome = () => router.push({
    path: '/',
  });
</script>

<style>
.lost { display: grid; grid-template-rows: auto minmax(0, 1fr) auto; gap: clamp(14px, 2vw, 28px); height: calc(100dvh - var(--credit-h)); min-height: 520px; padding: calc(18px + var(--safe-t)) var(--gutter) calc(clamp(24px, 3vw, 44px) + var(--safe-b)); overflow: clip; background: var(--accent); }
.lost-logo { display: inline-flex; align-items: center; gap: 10px; min-height: 44px; } .lost-logo .mark { font-size: 38px; } .lost-logo .word { height: 25px; }
/* The number is the only loud thing here. */
.lost-number { align-self: center; width: min(100%, 860px); height: min(100%, 560px); min-height: 0; }
.lost-copy { position: relative; display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 20px 48px; padding-top: 20px; border-top: 1px solid var(--label); } .lost-copy h1 { font: var(--text-title-2); letter-spacing: -0.02em; } .lost-copy p { margin-top: 6px; font: var(--text-body); }
.lost-actions { display: flex; flex-wrap: wrap; gap: 10px; } .lost-back.s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
@media (max-width: 821px) { .lost-actions { width: 100%; } .lost-actions .s-btn { flex: 1 1 130px; } }
</style>
