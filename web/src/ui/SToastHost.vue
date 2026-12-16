<template>
  <Teleport to="body">
    <TransitionGroup name="toast" tag="div" class="s-toasts" aria-live="polite" aria-atomic="false">
      <div v-for="item in toasts" :key="item.id" class="s-toast" :class="`is-${item.type}`" :role="item.type === 'error' ? 'alert' : 'status'"><span class="s-toast-icon"><SSpinner v-if="item.type === 'loading'" :size="18" /><component :is="icons[item.type]" v-else /></span><span>{{ item.content }}</span></div>
    </TransitionGroup>
  </Teleport>
</template>
<script setup lang="ts">
import Check from '~icons/ph/check-circle-fill'; import Info from '~icons/ph/info-fill'; import Warning from '~icons/ph/warning-fill'; import Cross from '~icons/ph/x-circle-fill';
import SSpinner from './SSpinner.vue';
import { toasts } from './feedback';
const icons = { success: Check, error: Cross, warning: Warning, info: Info, loading: Info };
</script>
<style>
.s-toasts { position: fixed; z-index: var(--z-toast); bottom: calc(24px + var(--safe-b)); left: 24px; display: grid; justify-items: start; gap: 8px; pointer-events: none; }
.s-toast { display: flex; align-items: center; gap: 12px; max-width: min(440px, calc(100vw - 48px)); min-height: 52px; padding: 13px 22px 13px 16px; color: #fff; background: var(--label); font: 500 0.9375rem / 1.45 var(--font); pointer-events: auto; } .s-toast-icon { flex: none; color: var(--mint-300); font-size: 22px; } .s-toast.is-error { background: var(--red); } .s-toast.is-error .s-toast-icon { color: #fff; } .s-toast.is-warning .s-toast-icon { color: #ffd27a; }
.toast-enter-active { transition: clip-path 520ms var(--ease-out), transform 520ms var(--ease-out); } .toast-leave-active { position: absolute; transition: clip-path 260ms ease; } .toast-move { transition: transform 420ms var(--ease-out); } .toast-enter-from { clip-path: inset(0 100% 0 0); transform: translateX(-20px); } .toast-leave-to { clip-path: inset(0 100% 0 0); } .toast-enter-to, .toast-leave-from { clip-path: inset(0); }
/* A sheet or the composer keeps its controls along the bottom. */
body:has([role='dialog'][data-state='open']) .s-toasts { top: calc(20px + var(--safe-t)); bottom: auto; }
@media (max-width: 821px) { .s-toasts { right: 16px; bottom: calc(var(--tabbar-h) + 14px + var(--safe-b)); left: 16px; } }
</style>
