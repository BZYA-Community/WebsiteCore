<!-- Renders dialogs opened through useDialog(): iOS-style alerts. -->
<template>
  <AlertDialogRoot v-for="item in dialogs" :key="item.id" :open="item.open">
    <AlertDialogPortal>
      <AlertDialogOverlay class="s-sheet-mask s-alert-mask" />
      <AlertDialogContent class="s-alert" :aria-describedby="item.content ? undefined : undefined" @escape-key-down="cancel(item)">
        <AlertDialogTitle as="h2">{{ item.title }}</AlertDialogTitle>
        <AlertDialogDescription as="div" class="s-alert-text"><component :is="item.content" v-if="typeof item.content === 'function'" /><template v-else>{{ item.content }}</template></AlertDialogDescription>
        <div class="s-alert-actions"><SButton v-if="item.negativeText" variant="gray" size="lg" :disabled="item.loading" @click="cancel(item)">{{ item.negativeText }}</SButton><SButton variant="prominent" size="lg" :tone="item.danger ?? (item.type === 'warning' || item.type === 'error') ? 'danger' : 'accent'" :loading="item.loading" @click="accept(item)">{{ item.positiveText || t('common.confirm') }}</SButton></div>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialogRoot>
</template>
<script setup lang="ts">
import { AlertDialogContent, AlertDialogDescription, AlertDialogOverlay, AlertDialogPortal, AlertDialogRoot, AlertDialogTitle } from 'reka-ui';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue';
import { closeDialog, dialogs, type DialogItem } from './feedback';
const { t } = useI18n();
function cancel(item: DialogItem) { if (item.loading) return; item.onNegativeClick?.(); item.onClose?.(); closeDialog(item); }
async function accept(item: DialogItem) { item.loading = true; try { if (await item.onPositiveClick?.() !== false) closeDialog(item); } catch { closeDialog(item); } finally { item.loading = false; } }
</script>
<style>
.s-alert-mask { z-index: calc(var(--z-overlay) + 40); } .s-alert { position: fixed; z-index: calc(var(--z-overlay) + 41); top: 50%; left: 50%; width: min(420px, calc(100vw - 48px)); padding: 30px 28px 26px; outline: 0; background: var(--surface); transform: translate(-50%, -50%); animation: sheet-in 520ms var(--ease-out) both; } .s-alert[data-state='closed'] { animation: sheet-out 160ms ease both; } @keyframes alert-in { from { opacity: 0; transform: translate(-50%, -50%) scale(1.14); } }
.s-alert h2 { font: var(--text-title-1); letter-spacing: -0.03em; } .s-alert-text { margin: 10px 0 28px; color: var(--label-2); font: var(--text-callout); } .s-alert-actions { display: grid; grid-auto-flow: column; grid-auto-columns: 1fr; gap: 10px; }
</style>
