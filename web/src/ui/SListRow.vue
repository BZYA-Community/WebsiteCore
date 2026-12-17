<template>
  <component :is="to ? 'router-link' : button ? 'button' : 'div'" class="s-row" :class="{ 'is-tappable': to || button, 'is-danger': danger }" v-bind="to ? { to } : button ? { type: 'button', disabled } : {}">
    <span v-if="$slots.icon" class="s-row-icon"><slot name="icon" /></span>
    <span class="s-row-main"><span class="s-row-title"><slot name="title">{{ title }}</slot></span><span v-if="subtitle || $slots.subtitle" class="s-row-sub"><slot name="subtitle">{{ subtitle }}</slot></span><slot /></span>
    <span v-if="value || $slots.value" class="s-row-value"><slot name="value">{{ value }}</slot></span>
    <i-ph-caret-right-bold v-if="chevron ?? !!(to || button)" class="s-row-chevron" aria-hidden="true" />
  </component>
</template>
<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router';
withDefaults(defineProps<{ title?: string; subtitle?: string; value?: string; to?: RouteLocationRaw; button?: boolean; disabled?: boolean; danger?: boolean; chevron?: boolean }>(), { title: '', subtitle: '', value: '', to: undefined, chevron: undefined });
</script>
<style>
.s-row { position: relative; display: flex; align-items: center; gap: 14px; width: 100%; min-height: 60px; padding: 12px 0; border-bottom: 1px solid var(--line); color: var(--label); text-align: start; font: 500 1rem / 1.45 var(--font); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 320ms var(--ease-out), padding 420ms var(--ease-out); }
.s-row-icon { display: grid; flex: none; place-items: center; width: 24px; font-size: 22px; } .s-row-main { flex: 1; min-width: 0; } .s-row-title { display: block; } .s-row-sub { display: block; margin-top: 2px; color: var(--label-3); font: var(--text-footnote); } .s-row-value { max-width: 55%; color: var(--label-3); text-align: end; font: var(--text-callout); } .s-row-chevron { flex: none; color: var(--label-3); font-size: 14px; transition: transform 420ms var(--ease-out); }
.s-row.is-danger { color: var(--red); } .s-row:focus-visible { outline-offset: -2px; } .s-row:disabled { opacity: 0.5; }
@media (hover: hover) { .s-row.is-tappable:hover { padding-inline: 14px; background-size: 100% 100%; } .s-row.is-tappable:hover :is(.s-row-sub, .s-row-value, .s-row-chevron) { color: var(--label); } .s-row.is-tappable:hover .s-row-chevron { transform: translateX(4px); } } .s-row.is-tappable:active { background-size: 100% 100%; }
</style>
