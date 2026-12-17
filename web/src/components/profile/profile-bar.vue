<!-- Where the name docks once the page has risen over it: face, name and the one main action. -->
<template>
  <Transition name="me-bar">
    <div v-if="show" class="me-bar"><button type="button" class="me-bar-who" :aria-label="t('user.hero.toTop')" @click="toTop"><SAvatar :src="user.avatar" :name="user.nickname" :size="36" /><b class="truncate">{{ user.nickname }}</b></button><slot /></div>
  </Transition>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { prefersReducedMotion } from '@/ui';
defineProps<{ user: Item.ProfileUser; show: boolean }>();
const { t } = useI18n();
const toTop = () => window.scrollTo({ top: 0, behavior: prefersReducedMotion() ? 'auto' : 'smooth' });
</script>
<style>
/* Over the green plane the bar has no background; docked, it is white with an ink line drawn under it. */
.me-page .s-topbar { margin: 0 calc(50% - 50vw); padding-inline: calc(50vw - 50%); background: none; } .me-page .s-topbar::after { right: 0; left: 0; } .me-page.is-sunk .s-topbar { background: var(--surface); } .me-page.is-sunk .s-topbar::after { transform: none; }
.me-page .s-topbar-title { display: none; } .me-page .s-topbar-tools { flex: 1; min-width: 0; } .me-page .s-topbar:not(:has(.s-back)) { pointer-events: none; } .me-page.is-sunk .s-topbar:not(:has(.s-back)) { pointer-events: auto; }
.me-bar { display: flex; flex: 1; align-items: center; justify-content: space-between; gap: 16px; min-width: 0; } .me-bar-who { display: flex; align-items: center; gap: 12px; min-width: 0; min-height: 44px; font: 750 1.375rem / 1.2 var(--font-display); letter-spacing: -0.03em; }
.me-bar-enter-active { transition: opacity 120ms ease; } .me-bar-leave-active { transition: opacity 60ms ease; } .me-bar-enter-from, .me-bar-leave-to { opacity: 0; } .me-bar-enter-active .s-btn { animation: s-unmask 520ms var(--tide) both; }
</style>
