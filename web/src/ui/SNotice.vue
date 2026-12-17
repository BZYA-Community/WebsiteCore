<!-- Inline notice (replaces banners/alerts). -->
<template>
  <div class="s-notice" :class="`tone-${tone}`" :role="tone === 'red' ? 'alert' : 'status'">
    <component :is="icon" class="s-notice-icon" aria-hidden="true" />
    <div class="s-notice-body"><strong v-if="title">{{ title }}</strong><div class="s-notice-text"><slot /></div></div>
    <div v-if="$slots.action" class="s-notice-action"><slot name="action" /></div>
    <SButton v-if="closable" icon size="sm" variant="plain" tone="neutral" :aria-label="t('common.close')" @click="emit('close')"><i-ph-x /></SButton>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import Info from '~icons/ph/info-fill';
import Warning from '~icons/ph/warning-fill';
import Check from '~icons/ph/check-circle-fill';
import type { Tone } from './types';
import SButton from './SButton.vue';
const props = withDefaults(defineProps<{ tone?: Tone; title?: string; closable?: boolean }>(), { tone: 'blue', title: '' });
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
const icon = computed(() => props.tone === 'red' || props.tone === 'orange' ? Warning : props.tone === 'accent' ? Check : Info);
</script>
<style>
.s-notice { display: flex; align-items: flex-start; gap: 12px; padding: 14px 16px; background: var(--surface-3); font: var(--text-callout); } .s-notice-icon { flex: none; margin-top: 2px; font-size: 1.15rem; } .s-notice-body { flex: 1; min-width: 0; align-self: center; } .s-notice-body strong { display: block; margin-bottom: 2px; } .s-notice-action { align-self: center; flex: none; }
.s-notice.tone-accent { background: var(--accent); } .s-notice.tone-red { background: var(--red-tint); } .s-notice.tone-red .s-notice-icon { color: var(--red); } .s-notice.tone-orange { background: var(--orange-tint); } .s-notice.tone-orange .s-notice-icon { color: var(--orange); } .s-notice.tone-blue { background: var(--surface-3); }
</style>
