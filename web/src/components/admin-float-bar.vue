<!-- Ink band across the foot of an admin page while there is something to act on. It rises with the water and covers nothing but the edge. -->
<template>
  <Transition name="abar">
    <div v-if="show" class="abar" role="region" :aria-label="label">
      <div class="abar-in"><slot /></div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
defineProps<{ show: boolean; label: string }>();
</script>

<style>
.abar { position: fixed; z-index: 60; right: 0; bottom: 0; left: 0; color: #fff; background: var(--label); }
.abar-in { display: flex; align-items: center; gap: 12px; width: 100%; max-width: calc(var(--appearance-max-width, var(--content-max)) + var(--gutter) * 2); min-height: 96px; margin: 0 auto; padding: 16px var(--gutter) calc(16px + var(--safe-b)); }
.abar-text { flex: 1; min-width: 0; font: 700 clamp(1.25rem, 0.9rem + 1.3vw, 2rem) / 1.2 var(--font-display); letter-spacing: -0.03em; text-align: start; }
.abar :focus-visible { outline-color: var(--accent); }
.abar .s-btn { --h: var(--control-lg); flex: none; font-size: 1rem; }
.abar .s-btn.is-plain { color: #fff; } .abar .s-btn.is-prominent { color: var(--label); background-color: var(--accent); background-image: linear-gradient(#fff, #fff); }
@media (hover: hover) { .abar .s-btn.is-plain:hover:not(:disabled) { background: rgb(255 255 255 / 0.16); } }
.abar-enter-active { transition: transform 620ms var(--tide); } .abar-enter-active .abar-in { transition: transform 700ms var(--ease-out) 260ms, opacity 200ms ease 260ms; } .abar-leave-active { transition: transform 360ms var(--tide); }
.abar-enter-from, .abar-leave-to { transform: translateY(100%); } .abar-enter-from .abar-in { opacity: 0; transform: translateY(36px); }
/* Keep the last rows and messages clear of the band. */
.s-page:has(> .abar) { padding-bottom: 190px; } body:has(.abar) .s-toasts { bottom: calc(116px + var(--safe-b)); }
@media (max-width: 821px) {
  .abar { bottom: calc(var(--tabbar-h) + var(--safe-b)); } .abar-in { gap: 4px; min-height: 72px; padding-block: 10px; } .abar .s-btn { --h: var(--tap); } .abar .s-btn.is-plain { padding: 0 10px; } .abar-text:not(button) { font-size: 1rem; letter-spacing: -0.02em; white-space: nowrap; }
  .s-page:has(> .abar) { padding-bottom: calc(var(--tabbar-h) + 150px + var(--safe-b)); } body:has(.abar) .s-toasts { bottom: calc(var(--tabbar-h) + 88px + var(--safe-b)); }
}
</style>
