<template>
  <component
    :is="to ? 'router-link' : href ? 'a' : 'button'"
    ref="el"
    class="s-btn"
    :class="[`is-${variant}`, `is-${size}`, `tone-${tone}`, { 'is-icon': icon, 'is-block': block, 'is-loading': loading }]"
    v-bind="to ? { to } : href ? { href } : { type, disabled: disabled || loading }"
    :aria-busy="loading || undefined"
  >
    <span v-if="loading" class="s-btn-spin"><SSpinner :size="size === 'sm' ? 14 : 18" /></span>
    <span class="s-btn-body"><slot name="icon" /><slot /></span>
  </component>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import type { RouteLocationRaw } from 'vue-router';
import SSpinner from './SSpinner.vue';

withDefaults(defineProps<{
  /** prominent: the one main action; tinted/gray: supporting; plain: text only; glass: over media */
  variant?: 'prominent' | 'tinted' | 'gray' | 'plain' | 'glass';
  tone?: 'accent' | 'neutral' | 'danger';
  size?: 'sm' | 'md' | 'lg';
  icon?: boolean;
  block?: boolean;
  loading?: boolean;
  disabled?: boolean;
  type?: 'button' | 'submit' | 'reset';
  to?: RouteLocationRaw;
  href?: string;
}>(), { variant: 'gray', tone: 'accent', size: 'md', type: 'button', to: undefined, href: undefined });

const el = ref<HTMLElement | { $el: HTMLElement } | null>(null);
defineExpose({
  focus: () => { const node = el.value; (node && '$el' in node ? node.$el : node as HTMLElement | null)?.focus(); },
});
</script>

<style>
.s-btn { --h: var(--control); position: relative; display: inline-flex; align-items: center; justify-content: center; min-height: var(--h); padding: 0 calc(var(--h) * 0.5); border-radius: var(--r-full); color: var(--label); font: 600 0.9375rem / 1.2 var(--font); white-space: nowrap; user-select: none; -webkit-user-select: none; transition: background-size 420ms var(--ease-out), background-color 200ms ease, color 200ms ease, box-shadow 200ms ease, opacity 160ms ease, transform 360ms var(--ease-out); }
/* 44pt touch target without inflating the visual. */
@media (pointer: coarse) { .s-btn::after { content: ''; position: absolute; inset: min(0px, calc((var(--h) - var(--tap)) / 2)) 0; } }
.s-btn.is-sm { --h: var(--control-sm); font-size: 0.8125rem; } .s-btn.is-lg { --h: var(--control-lg); font-size: 1rem; } .s-btn.is-block { display: flex; width: 100%; }
.s-btn.is-icon { width: var(--h); min-width: var(--h); padding: 0; font-size: calc(var(--h) * 0.52); }
.s-btn-body { display: inline-flex; align-items: center; justify-content: center; gap: 0.5em; min-width: 0; } .s-btn-body > svg { flex: none; font-size: 1.2em; } .s-btn.is-icon .s-btn-body > svg { font-size: 1em; }
.s-btn:active:not(:disabled) { transform: scale(0.96); transition-duration: 420ms, 200ms, 200ms, 200ms, 160ms, 80ms; } .s-btn:disabled { opacity: 0.35; } .s-btn.is-loading { opacity: 1; } .s-btn.is-loading .s-btn-body { opacity: 0; } .s-btn-spin { position: absolute; inset: 0; display: grid; place-items: center; }
/* The main action is ink; on hover light green floods it from below. */
.s-btn.is-prominent { color: #fff; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat var(--label); } .s-btn.is-prominent.tone-danger { background-color: var(--red); background-image: linear-gradient(#a51f1f, #a51f1f); }
.s-btn.is-tinted { background: linear-gradient(var(--accent-strong), var(--accent-strong)) 0 100% / 100% 0% no-repeat var(--accent); } .s-btn.is-gray, .s-btn.is-glass { background: none; box-shadow: inset 0 0 0 1.5px var(--line-strong); } .s-btn.is-glass { background: var(--surface); } .s-btn.is-icon.is-gray { box-shadow: none; background: var(--fill); } .s-btn.is-plain.tone-neutral { color: var(--label-2); }
.s-btn.tone-danger { color: var(--red); } .s-btn.is-prominent.tone-danger { color: #fff; } .s-btn.is-tinted.tone-danger { background: var(--red-tint); }
@media (hover: hover) { .s-btn:is(.is-prominent, .is-tinted):hover:not(:disabled) { background-size: 100% 100%; } .s-btn.is-prominent:not(.tone-danger):hover:not(:disabled) { color: var(--label); } .s-btn:is(.is-gray, .is-glass):hover:not(:disabled) { box-shadow: inset 0 0 0 1.5px var(--label); } .s-btn.is-icon.is-gray:hover:not(:disabled) { box-shadow: none; background: var(--accent); } .s-btn.is-plain:hover:not(:disabled) { background: var(--fill-hover); } .s-btn.is-gray.tone-danger:hover:not(:disabled) { box-shadow: inset 0 0 0 1.5px var(--red); } }
</style>
