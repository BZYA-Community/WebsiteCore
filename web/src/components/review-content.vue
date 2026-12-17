<!-- Everything that was submitted, in order and uncropped: a reviewer must not have to guess. -->
<template>
  <div class="rv-content">
    <template v-for="(group, index) in groups" :key="index">
      <div v-if="group.images" class="rv-images" :class="{ 'is-single': group.images.length === 1 }"><SImage v-for="(src, n) in group.images" :key="`${src}-${n}`" :src="src" :group="group.images" fit="contain" :alt="t('adminAudit.contentType.image')" /></div>
      <h3 v-else-if="group.item.type === 1">{{ group.item.content }}</h3>
      <md-preview v-else-if="group.item.type === 9" :model-value="prepareMdRender(group.item.content)" :theme="editorTheme" no-mermaid no-echarts no-html />
      <p v-else-if="group.item.type === 2" class="rv-words" :class="scale(group.item.content)"><template v-for="(part, n) in parts(group.item.content)" :key="n"><span v-if="n % 2" class="rv-hash">{{ part }}</span><template v-else>{{ part }}</template></template></p>
      <video-player v-else-if="group.item.type === 4 && safeUrl(group.item.content)" :src="safeUrl(group.item.content)" />
      <audio v-else-if="group.item.type === 5 && safeUrl(group.item.content)" :src="safeUrl(group.item.content)" controls preload="metadata" />
      <div v-else-if="panelIn(group.item)" class="rv-panel"><b>{{ t(`panel.kind.${panelIn(group.item)!.kind}`) }}</b><ul><li v-for="word in panelWords(panelIn(group.item)!)" :key="word">{{ word }}</li></ul></div>
      <a v-else-if="safeUrl(group.item.content)" class="rv-file" :href="safeUrl(group.item.content)" target="_blank" rel="noopener noreferrer" @click="download($event, group.item)">
        <span><b>{{ group.item.type === 6 ? host(group.item.content) : t(group.item.type === 8 ? 'adminAudit.contentType.paidAttachment' : 'adminAudit.contentType.attachment') }}</b><small>{{ group.item.type === 6 ? group.item.content : fileName(group.item.content) }}</small></span>
        <i-ph-arrow-up-right v-if="group.item.type === 6" /><i-ph-download-simple v-else />
      </a>
      <p v-else class="rv-words">{{ group.item.content }}</p>
    </template>
    <p v-if="!groups.length" class="muted">{{ t('adminAudit.noContent') }}</p>
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent, computed } from 'vue';
import { useI18n } from 'vue-i18n';
import VideoPlayer from '@/components/video-player.vue';
import { PANEL_CONTENT, panelWords, parsePanel } from '@/composables/usePanels';
import { useStoreMain } from '@/store/main';
import { mdTheme, prepareMdRender } from '@/utils/md-text';
import { Api } from '@/utils/request';

const panelIn = (item: { type: number; content: string }) => (item.type === PANEL_CONTENT ? parsePanel(item.content) : undefined);
const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));
type Content = Api.Admin.NetReq.AuditPostItem['contents'][number];
const props = defineProps<{ contents: Content[]; /** Post attachments need a short-lived signed address. */ signed?: boolean }>();
const { t } = useI18n();
const storeMain = useStoreMain();
const editorTheme = computed(() => mdTheme(storeMain.theme));
const ordered = computed(() => [...props.contents].sort((a, b) => a.sort - b.sort));
// Neighbouring pictures share one gallery; everything else keeps its place.
const groups = computed(() => {
  const result: { item: Content; images?: string[] }[] = [];
  for (const item of ordered.value) {
    const image = item.type === 3 ? safeUrl(item.content) : '';
    const last = result[result.length - 1];
    if (image && last?.images) last.images.push(image);
    else result.push({ item, images: image ? [image] : undefined });
  }
  return result;
});
function safeUrl(value: string) {
  try { const url = new URL(value, window.location.origin); return ['http:', 'https:'].includes(url.protocol) ? url.href : ''; }
  catch { return ''; }
}
// The same topics and mentions a published post marks; odd parts are the marked ones.
const parts = (text: string) => text.split(/([#＃][^#＃@\s]+[#＃]?|@[a-zA-Z0-9]+(?=\s))/);
// The fewer the words, the larger they are set.
const scale = (text: string) => { const n = [...text.trim()].length; return n <= 13 ? 'is-xxl' : n <= 24 ? 'is-xl' : n <= 64 ? 'is-lg' : n <= 150 ? 'is-md' : ''; };
const host = (value: string) => new URL(safeUrl(value)).hostname.replace(/^www\./, '');
const fileName = (value: string) => { const name = new URL(safeUrl(value)).pathname.split('/').pop() || value; try { return decodeURIComponent(name); } catch { return name; } };
async function download(event: MouseEvent, item: Content) {
  if (!props.signed || !item.id || ![7, 8].includes(item.type)) return;
  event.preventDefault();
  try {
    const url = safeUrl((await Api.v1.attachment.get._self({ id: item.id })).signed_url);
    if (url) window.location.assign(url);
  } catch { /* The request interceptor explains why the file is unavailable. */ }
}
</script>

<style>
.rv-content { display: grid; gap: 28px; grid-template-columns: minmax(0, 1fr); } .rv-content > h3 { font: 800 clamp(2rem, 8cqi, 4.5rem) / 1.08 var(--font-display); letter-spacing: -0.045em; } .rv-content > p.muted { font: var(--text-title-2); } .rv-content > audio { width: 100%; }
.rv-words { max-width: 40em; white-space: pre-wrap; overflow-wrap: anywhere; font: 400 1.1875rem / 1.75 var(--font); } .rv-words.is-md { font: 600 clamp(1.375rem, 4cqi, 2rem) / 1.5 var(--font-display); letter-spacing: -0.02em; } .rv-words.is-lg { font: 750 clamp(1.75rem, 6.4cqi, 3.75rem) / 1.26 var(--font-display); letter-spacing: -0.035em; } .rv-words.is-xl { font: 800 clamp(2.5rem, 10.5cqi, 6.5rem) / 1.12 var(--font-display); letter-spacing: -0.05em; } .rv-words.is-xxl { font: 800 clamp(3.25rem, 17cqi, 10rem) / 1.08 var(--font-display); letter-spacing: -0.055em; } .rv-hash { display: inline-block; max-width: 100%; background: linear-gradient(var(--accent), var(--accent)) 0 92% / 100% 0.3em no-repeat; }
.rv-content .md-editor-preview { font-size: 1.125rem; } .rv-body .md-editor-preview h1 { margin: 0 0 0.7em; font: 800 clamp(2rem, 8cqi, 4.5rem) / 1.1 var(--font-display); letter-spacing: -0.045em; }
/* Whole pictures: the first as large as the stage, the rest in two running columns. */
.rv-images { columns: 2; column-gap: 8px; } .rv-images .s-image { break-inside: avoid; min-height: 96px; margin-bottom: 8px; } .rv-images .s-image img { height: auto; } .rv-images .s-image:is(:first-child, :nth-child(2):last-child) { column-span: all; } .rv-images .s-image:only-child { width: fit-content; max-width: 100%; } .rv-images .s-image:only-child img { width: auto; max-height: min(78dvh, 900px); }
.rv-file { display: flex; align-items: center; gap: 20px; padding: 18px 0; border-top: 1px solid var(--label); border-bottom: 1px solid var(--line); color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out); } .rv-file > span { flex: 1; min-width: 0; } .rv-file b, .rv-file small { display: block; overflow-wrap: anywhere; } .rv-file b { font: var(--text-title-2); letter-spacing: -0.02em; } .rv-file small { margin-top: 2px; color: var(--label-2); font: var(--text-subhead); } .rv-file > svg { flex: none; font-size: 28px; } @media (hover: hover) { .rv-file:hover { padding-inline: 18px; background-size: 100% 100%; } .rv-file:hover small { color: var(--label); } }
@media (max-width: 821px) { .rv-content { gap: 22px; } .rv-images { column-gap: 4px; } .rv-images .s-image { margin-bottom: 4px; } }
.rv-panel { padding-top: 12px; border-top: 1px solid var(--label); } .rv-panel b { font: var(--text-title-3); } .rv-panel ul { margin: 0; padding: 0; list-style: none; } .rv-panel li { padding: 10px 0; border-bottom: 1px solid var(--line); font: 500 1.0625rem / 1.5 var(--font); overflow-wrap: anywhere; }
</style>
