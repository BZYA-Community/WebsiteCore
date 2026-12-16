<!-- One article in the magazine. Every layout is complete without a picture: most articles have none. -->
<template>
  <article class="story column-row" :class="[`is-${layout}`, { 'has-picture': picture }]">
    <b v-if="index" class="story-no num" aria-hidden="true">{{ index }}</b>
    <SImage v-if="picture" class="story-picture" :src="picture" plain @error="broken = true" />
    <component :is="heading" class="story-title"><router-link :to="readLink(item.id, from)" @click="sharedColumn = item"><column-type v-if="layout === 'lead' || layout === 'feature'" :text="item.title" v-bind="fits" /><template v-else>{{ item.title }}</template></router-link></component>
    <p v-if="item.summary" class="story-summary">{{ summaryText(item.summary) }}</p>
    <div class="story-by">
      <SAvatar :src="item.user?.avatar" :name="item.user?.nickname || item.user?.username" :size="layout === 'lead' ? 52 : 40" />
      <p><b>{{ item.user?.nickname || item.user?.username }}</b><span><time>{{ formatPrettyDate(item.published_on) }}</time><span v-if="item.official" class="story-mark"><i-ph-seal-check-fill aria-hidden="true" />{{ t('columns.official') }}</span></span></p>
    </div>
  </article>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { ColumnItem } from '@/api/columns';
import { formatPrettyDate } from '@/utils/formatTime';
import { useStoreMain } from '@/store/main';
import ColumnType from './column-type.vue';
import { pictureOf, readLink, readQuietly, sharedColumn, type StoryLayout, summaryText } from './shared';
const props = withDefaults(defineProps<{ item: ColumnItem; layout: StoryLayout; index?: number; from?: number; heading?: string }>(), { index: 0, from: 0, heading: 'h2' });
const { t } = useI18n();
const main = useStoreMain();
const broken = ref(false);
const found = ref('');
const picture = computed(() => (broken.value || props.layout === 'feature' ? '' : props.item.cover || found.value));
const fits = computed(() => {
  const wide = main.desktopModelShow;
  if (props.layout === 'lead') return { min: wide ? 36 : 28, max: wide ? (picture.value ? 60 : 80) : 40, maxLines: picture.value ? 4 : 3 };
  return { min: 26, max: wide ? 56 : 36, maxLines: 4 };
});
// Only the lead is worth a request of its own to look for a picture inside the article.
watch(() => [props.item.id, props.layout] as const, async ([id, layout]) => {
  broken.value = false;
  found.value = '';
  if (layout !== 'lead' || props.item.cover) return;
  try {
    const src = pictureOf((await readQuietly<{ item: ColumnItem }>('/v1/column', { id })).item);
    if (!src) return;
    const image = new Image();
    image.src = src;
    await image.decode();
    if (id === props.item.id) found.value = src;
  } catch { /* The lead is complete without one. */ }
}, { immediate: true });
</script>
<style>
.story { position: relative; min-width: 0; } .story-title { min-width: 0; letter-spacing: -0.025em; overflow-wrap: anywhere; text-wrap: pretty; } .story-title a { color: inherit; } .story-title a::after { content: ''; position: absolute; z-index: 2; inset: 0; } .story-title a:focus-visible { outline: none; } .story-title a:focus-visible::after { outline: 3px solid var(--label); outline-offset: 4px; }
.story-summary { display: -webkit-box; min-width: 0; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 3; line-clamp: 3; overflow-wrap: anywhere; line-height: 1.7; }
.story-by { display: flex; align-items: center; gap: 12px; min-width: 0; font: 500 0.9375rem / 1.45 var(--font); } .story-by > p { min-width: 0; } .story-by b { display: block; font-weight: 600; overflow-wrap: anywhere; } .story-by p > span { display: flex; flex-wrap: wrap; gap: 0 12px; } .story-mark { display: inline-flex; align-items: center; gap: 4px; font-weight: 600; } .story .s-avatar { flex: none; }

/* The opening. With a picture, the picture has the larger share; without one, the author's own words do. */
.is-lead { display: grid; flex: 1; min-height: 0; grid-template: 'title summary' 1fr 'by summary' auto / minmax(0, 8fr) minmax(0, 4fr); gap: clamp(24px, 3vw, 44px) clamp(40px, 6vw, 104px); } .is-lead > .story-title { grid-area: title; } .is-lead > .story-by { grid-area: by; font-size: 1rem; } .is-lead > .story-summary { grid-area: summary; align-self: end; padding-top: 18px; border-top: 1.5px solid var(--label); -webkit-line-clamp: 6; line-clamp: 6; font: 500 clamp(1.0625rem, 0.95rem + 0.4vw, 1.25rem) / 1.75 var(--font); }
.is-lead.has-picture { grid-template: 'title picture' auto 'summary picture' 1fr 'by picture' auto / minmax(300px, 5fr) minmax(0, 8fr); gap: clamp(18px, 2vw, 28px) clamp(32px, 4.4vw, 72px); } .is-lead.has-picture > .story-summary { align-self: start; padding: 0; border: 0; -webkit-line-clamp: 4; line-clamp: 4; font: var(--text-body); font-size: 1.0625rem; } .s-image.story-picture { background: var(--accent-strong); } .is-lead > .s-image.story-picture { grid-area: picture; width: auto; height: 0; min-height: 100%; margin-right: var(--out); }
.is-lead > :is(.story-summary, .story-by) { animation: s-rise 800ms var(--ease-out) 320ms both; } @media (hover: hover) { .story:hover .story-picture.is-ready img { transform: scale(1.03); } }

/* A line in the contents: who, what, and a picture when there is one. Light green rises through it. */
.is-row { display: grid; align-items: center; gap: 6px clamp(20px, 2.4vw, 40px); padding: 24px 0; border-bottom: 1px solid var(--line); grid-template: 'by title picture' auto 'by summary picture' auto / minmax(0, 3fr) minmax(0, 7fr) minmax(0, 2fr); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 460ms var(--ease-out); } .is-row > * { transition: transform 520ms var(--ease-out); }
.is-row > .story-title { grid-area: title; align-self: end; font: 700 clamp(1.375rem, 1.1rem + 0.8vw, 1.75rem) / 1.3 var(--font-display); letter-spacing: -0.025em; } .is-row > .story-summary { grid-area: summary; align-self: start; color: var(--label-2); -webkit-line-clamp: 1; line-clamp: 1; } .is-row > .story-by { grid-area: by; } .is-row .story-by p > span { color: var(--label-2); } .is-row > .story-picture { grid-area: picture; aspect-ratio: 3 / 2; } .is-row:not(.has-picture) > .story-summary { grid-column: summary / -1; }
.is-row:has(> .story-no) { padding-left: 56px; } .story-no { position: absolute; left: 0; font: 600 1.125rem / 1 var(--font); }
@media (hover: hover) { .is-row:hover { background-size: 100% 100%; } .is-row:hover > :is(.story-by, .story-no) { transform: translateX(16px); } .is-row:hover :is(.story-summary, .story-by p > span) { color: var(--label); } } .is-row:focus-within { background-size: 100% 100%; }

/* One ink plane on a page, next to a quiet neighbour. */
.is-feature { display: grid; gap: 20px; align-content: start; grid-template-rows: auto auto 1fr; padding: clamp(24px, 2.6vw, 40px); min-height: clamp(340px, 30vw, 440px); color: #fff; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat var(--label); transition: background-size 620ms var(--ease-out), color 260ms ease; } .is-feature .story-summary { max-width: 36em; } .is-feature .story-by { align-self: end; } .is-feature:focus-within { color: var(--label); background-size: 100% 100%; } @media (hover: hover) { .is-feature:hover { color: var(--label); background-size: 100% 100%; } }
.is-brief { display: flex; flex-direction: column; gap: 14px; } .is-brief > .story-title, .is-band > .story-title { font: 700 clamp(1.375rem, 1.1rem + 0.8vw, 1.75rem) / 1.3 var(--font-display); letter-spacing: -0.025em; } .is-brief:not(.has-picture) { padding-top: 22px; border-top: 1.5px solid var(--label); } .is-brief:not(.has-picture) > .story-summary { -webkit-line-clamp: 6; line-clamp: 6; } .is-brief.has-picture > .story-summary { display: none; } .is-brief > .story-picture { flex: 1 1 0; min-height: 220px; } .is-brief:not(.has-picture) > .story-by { margin-top: auto; } .is-brief .story-title a, .is-band .story-title a { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 420ms var(--ease-out); } @media (hover: hover) { .is-brief:hover .story-title a, .is-band:hover .story-title a { background-size: 100% 100%; } }
.is-band { display: grid; grid-template: 'picture title' auto 'picture summary' 1fr 'picture by' auto / minmax(0, 8fr) minmax(0, 4fr); gap: 14px clamp(20px, 2.4vw, 40px); } .is-band > .story-picture { grid-area: picture; aspect-ratio: 16 / 9; } .is-band > .story-title { padding-top: 18px; border-top: 1.5px solid var(--label); } .is-band > .story-summary { align-self: start; color: var(--label-2); -webkit-line-clamp: 5; line-clamp: 5; }
@media (max-width: 1100px) and (min-width: 822px) { .is-row { grid-template-columns: minmax(0, 2.6fr) minmax(0, 6fr) minmax(0, 2fr); } .is-lead { grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); } }
@media (max-width: 821px) {
  .is-lead { display: flex; flex-direction: column; gap: 16px; } .is-lead.has-picture { gap: 14px; } .is-lead > .s-image.story-picture { flex: none; width: auto; height: auto; min-height: 0; max-height: 46svh; margin: 0 calc(var(--gutter) * -1) 6px; aspect-ratio: 5 / 4; } .is-lead > .story-summary { align-self: stretch; padding-top: 14px; -webkit-line-clamp: 5; line-clamp: 5; } .is-lead.has-picture > .story-summary { -webkit-line-clamp: 2; line-clamp: 2; }
  .is-row { gap: 8px 16px; padding: 20px 0; grid-template: 'title picture' auto 'summary summary' auto 'by by' auto / minmax(0, 1fr) 104px; } .is-row > .story-title { align-self: start; font-size: 1.25rem; } .is-row:not(.has-picture) > .story-title { grid-column: 1 / -1; } .is-row > .story-summary { font: var(--text-callout); -webkit-line-clamp: 2; line-clamp: 2; } .is-row > .story-picture { align-self: start; aspect-ratio: 4 / 3; } .is-row .story-by { margin-top: 4px; } .is-row .story-by > p, .is-row .story-by p > span { display: flex; gap: 10px; } .is-row .story-by .s-avatar { scale: 0.7; transform-origin: 0 50%; margin: -8px -12px -8px 0; } .is-row:has(> .story-no) { padding-left: 34px; } .story-no { top: 25px; }
  .is-feature { min-height: 0; padding: 22px 20px; } .is-band { display: flex; flex-direction: column; } .is-band > .story-title { padding: 0; border: 0; }
}
</style>
