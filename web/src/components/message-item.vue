<!--
  One message, set as type. Theirs is ink on the page; mine lies on a plane of
  light green that runs off the right edge, and a run of mine is one plane.
  The plane is also the delivery state: a waterline while sending, full once sent.
-->
<template>
  <div class="say" :class="[`is-${scale}`, { 'is-mine': mine, 'is-first': first, 'is-last': last, 'is-fresh': fresh, 'is-queued': item.state === 'queued', 'is-failed': item.state === 'failed' }]">
    <div class="say-line">
      <p class="say-plane"><span class="say-text"><template v-for="(part, i) in parts" :key="i"><a v-if="part.href" :href="part.href" target="_blank" rel="noopener noreferrer">{{ part.text }}</a><template v-else>{{ part.text }}</template></template></span></p>
      <time class="say-time num" :datetime="isoTime(item.time)">{{ clock(item.time) }}</time>
    </div>
    <div v-if="item.state === 'failed'" class="say-failed" role="alert">
      <span><i-ph-warning-circle-fill />{{ t('message.chat.sendFailed') }}</span>
      <SButton size="sm" variant="plain" tone="neutral" @click="emit('discard')">{{ t('message.chat.takeBack') }}</SButton>
      <SButton size="sm" variant="prominent" @click="emit('retry')"><i-ph-arrow-clockwise-bold />{{ t('message.chat.resend') }}</SButton>
    </div>
    <Transition name="receipt" mode="out-in"><p v-if="receipt" :key="receipt" class="say-receipt">{{ receipt }}</p></Transition>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { ThreadMessage } from '@/composables/useChatRooms';
import { clock, isoTime } from '@/components/chat/time';
import { scaleOf } from '@/components/chat/type-size';

const props = defineProps<{ item: ThreadMessage; mine: boolean; first: boolean; last: boolean; fresh: boolean; receipt?: string }>();
const emit = defineEmits<{ retry: []; discard: [] }>();
const { t } = useI18n();
const scale = computed(() => scaleOf(props.item.content));

// Plain text only: message content is never interpreted as HTML.
const url = /(?:https?:\/\/|www\.)[^\s<>"'，。！？；：、（）【】《》「」]+/gi;
const parts = computed(() => {
  const text = props.item.content;
  const out: { text: string; href?: string }[] = [];
  let at = 0;
  for (const match of text.matchAll(url)) {
    const link = match[0].replace(/[.,!?;:)\]]+$/, '');
    if (match.index > at) out.push({ text: text.slice(at, match.index) });
    out.push({ text: link, href: /^www\./i.test(link) ? `https://${link}` : link });
    at = match.index + link.length;
  }
  if (at < text.length) out.push({ text: text.slice(at) });
  return out;
});
</script>

<style>
.say { display: grid; justify-items: start; } .say.is-first { padding-top: 22px; } .say.is-mine { justify-items: end; }
.say-line { display: flex; align-items: baseline; gap: 16px; min-width: 0; max-width: min(84%, 760px); } .is-mine > .say-line { flex-direction: row-reverse; }
.say-plane { min-width: 0; padding: 5px 0; overflow: clip; font: 400 1.1875rem / 1.6 var(--font); white-space: pre-wrap; overflow-wrap: anywhere; } .say-text { display: block; }
.say.is-line .say-plane { font: 500 1.5rem / 1.42 var(--font-display); letter-spacing: -0.015em; } .say.is-short .say-plane { font: 700 2.125rem / 1.28 var(--font-display); letter-spacing: -0.03em; } .say.is-emoji .say-plane { font-size: 4.5rem; line-height: 1.2; }
/* Stepped widths inside one run read as a shoreline, so planes touch without a seam. */
.is-mine .say-plane { margin: -1px calc(var(--edge) * -1) 0 0; padding: 6px var(--edge) 5px 26px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 100% no-repeat; transition: background-size 620ms var(--tide); animation: say-tide 760ms var(--tide); } .is-mine.is-first .say-plane { padding-top: 16px; } .is-mine.is-last .say-plane { padding-bottom: 16px; }
.is-mine.is-queued .say-plane { background-size: 100% 14%; } .is-mine.is-failed .say-plane { background-image: linear-gradient(var(--red), var(--red)); background-size: 100% 2px; }
@keyframes say-tide { from { background-size: 100% 0%; } }
.say-text a { color: inherit; text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 4px; } .say-text a:hover { text-decoration-thickness: 2px; }
.say-time { flex: none; color: var(--label-3); font: var(--text-footnote); opacity: 0; transition: opacity var(--t-fast) ease; } .say:hover .say-time { opacity: 1; }
.say-receipt { padding-top: 8px; color: var(--label-3); font: var(--text-footnote); } .receipt-enter-active, .receipt-leave-active { transition: opacity var(--t-fast) ease; } .receipt-enter-from, .receipt-leave-to { opacity: 0; }
.say-failed { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 8px; padding-top: 10px; } .say-failed > span { display: inline-flex; align-items: center; gap: 6px; margin-right: 4px; color: var(--red); font: 500 0.9375rem / 1.4 var(--font); }
/* A new message comes up through the line it stands on. */
.is-fresh .say-text { animation: s-lift 720ms var(--ease-out) both; }
@media (max-width: 821px) { .say-line { max-width: 90%; } .say-plane { font-size: 1.0625rem; } .say.is-line .say-plane { font-size: 1.25rem; } .say.is-short .say-plane { font-size: 1.75rem; } .say.is-emoji .say-plane { font-size: 3.75rem; } .is-mine .say-plane { padding-left: 18px; } }
</style>
