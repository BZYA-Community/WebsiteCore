<script setup lang="ts">
import { computed, ref } from 'vue';
import { state } from '../store';
import { t } from '../locales';
import { countShares, recordShare, type FeedItem } from '../data/feed';
import Dialog from './Dialog.vue';
import { blocked, feedback } from '../service/feedback';
import { signed } from '../service/client';
const props = defineProps<{ item: FeedItem; compact?: boolean }>();
const panel = ref(false);
const field = ref<HTMLInputElement>();
const result = ref<'ready' | 'copying' | 'copied' | 'manual'>('ready');
const local = location.protocol === 'file:';
const link = computed(() => {
  const url = new URL(location.href);
  url.search = '';
  url.hash = props.item.url || '/';
  return url.href;
});
const open = () => {
  result.value = 'ready';
  panel.value = true;
};
function success() {
  if (props.item.remote) {
    if (signed.value && !blocked(props.item.remote))
      void feedback(props.item.remote, 'share');
  } else recordShare(props.item);
  result.value = 'copied';
}
async function copy() {
  if (result.value === 'copying') return;
  const actor = state.role;
  result.value = 'copying';
  try {
    await navigator.clipboard.writeText(link.value);
    if (actor === state.role) success();
  } catch {
    result.value = 'manual';
    field.value?.focus();
    field.value?.select();
  }
}
function manualCopy(event: ClipboardEvent) {
  const input = field.value;
  if (
    !input ||
    !event.isTrusted ||
    event.defaultPrevented ||
    input.selectionStart !== 0 ||
    input.selectionEnd !== input.value.length
  )
    return;
  success();
}
</script>
<template>
  <button
    v-if="item.url"
    type="button"
    :class="compact ? 'entry-action entry-share' : 'btn border detail-share'"
    aria-haspopup="dialog"
    :aria-label="t('common.share') + ' ' + item.title"
    :title="t('common.share')"
    @click="open"
  >
    <Icon name="share-network" />{{ countShares(item) || t('common.share') }}
  </button>
  <Teleport to="body">
    <Dialog
      v-if="panel"
      class="share-panel"
      :title="
        item.kind === 'post'
          ? t('common.sharePost')
          : item.kind === 'story'
            ? t('common.shareStory')
            : t('common.shareProject')
      "
      @close="panel = false"
    >
      <p class="share-title">{{ item.title || item.body.slice(0, 80) }}</p>
      <div class="copy-line">
        <input
          ref="field"
          readonly
          type="text"
          :aria-label="t('common.shareLink')"
          :value="link"
          @focus="field?.select()"
          @click="field?.select()"
          @copy="manualCopy"
        />
        <button class="btn primary copy-link" :disabled="result === 'copying'" @click="copy">
          <Icon :name="result === 'copied' ? 'check-bold' : 'copy'" />
          {{ result === 'copied' ? t('common.copied') : t('common.copyLink') }}
        </button>
      </div>
      <p class="share-tip" aria-live="polite">
        <template v-if="result === 'manual'">{{
          t('common.selectFullLinkAndCopyManually')
        }}</template>
        <template v-else-if="result === 'copied'">{{ t('common.linkCopied') }}</template>
        {{
          local || item.local
            ? t('common.previewLinksWorkOnlyOnDevice')
            : ''
        }}
      </p>
    </Dialog>
  </Teleport>
</template>
<style>
.share-panel .share-title {
  margin: 12px 0 18px;
  font-size: 16px;
  font-weight: 590;
  overflow-wrap: anywhere;
}
.share-panel .copy-line {
  display: flex;
  gap: 10px;
  align-items: center;
}
.share-panel .copy-line input {
  min-width: 0;
  flex: 1;
  font-size: 14px;
  padding: 10px 13px;
}
.share-panel .share-tip {
  color: var(--muted);
  margin-top: 12px;
  font-size: 13px;
  line-height: 1.7;
}
@media (max-width: 520px) {
  .share-panel .copy-line {
    align-items: stretch;
    flex-direction: column;
  }
}
</style>
