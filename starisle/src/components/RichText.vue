<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue';
import { type StoryAsset } from '../store';
import { t } from '../locales';
import { readAsset } from '../data/attachments';
import { renderMarkdown, type RenderedFile } from '../data/markdown';
import { sameOriginMedia } from '../service/env';
const props = defineProps<{
  body: string;
  assets?: StoryAsset[];
  images?: { slot: number; url: string }[];
}>();
const images = computed(() =>
  Object.fromEntries(
    (props.images || []).map((i) => [i.slot, sameOriginMedia(i.url)]),
  ),
);
const media = shallowRef<Record<number, RenderedFile>>({});
const missing = shallowRef(false);
watch(
  () => props.assets,
  async (assets, _, cleanup) => {
    if (!assets?.length) {
      media.value = {};
      missing.value = false;
      return;
    }
    const urls: string[] = [];
    let alive = true;
    cleanup(() => {
      alive = false;
      urls.forEach((url) => URL.revokeObjectURL(url));
    });
    const files: Record<number, RenderedFile> = {};
    await Promise.all(
      assets.map(async (asset) => {
        const file = await readAsset(asset.id).catch(() => undefined);
        if (!alive || !(file instanceof Blob)) return;
        const url = URL.createObjectURL(file);
        urls.push(url);
        files[asset.slot] = { ...asset, url };
      }),
    );
    if (alive) {
      media.value = files;
      missing.value = Object.keys(files).length < assets.length;
    }
  },
  { immediate: true },
);
const MarkdownBody = () =>
  renderMarkdown(props.body, media.value, images.value);
</script>
<template>
  <div class="rich-copy prose"><MarkdownBody /></div>
  <p class="muted" v-if="missing" role="status">
    {{ t('common.someAttachmentsAreUnavailableOnDevice') }}
  </p>
</template>
<style>
.rich-copy :is(.attached-image, .attached-video) {
  display: block;
  margin: 18px auto;
  max-width: 100%;
  max-height: 75vh;
  border-radius: 7px;
}
.rich-copy .attached-file {
  display: inline-block;
  padding: 10px 14px;
  max-width: 100%;
  background: var(--wash);
  border-radius: 8px;
  text-decoration: none;
}
.rich-copy hr {
  border: none;
  border-top: 1px solid var(--edge);
  margin: 1.6em 0;
}
.rich-copy {
  min-width: 0;
  overflow-wrap: anywhere;
}
.rich-copy a {
  color: var(--link);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.rich-copy h3,
.rich-copy h4,
.rich-copy h5,
.rich-copy h6 {
  margin: 20px 0 10px;
  line-height: 1.45;
}
.rich-copy table {
  display: block;
  width: max-content;
  max-width: 100%;
  overflow-x: auto;
  border-collapse: collapse;
  margin: 20px 0;
  font-size: 15px;
}
.rich-copy th,
.rich-copy td {
  border: 1px solid #d7dce4;
  padding: 7px 12px;
}
.rich-copy th {
  background: var(--wash);
}
.rich-copy .katex-display {
  padding-block: 4px;
  overflow-x: auto;
  overflow-y: hidden;
}
.rich-copy .katex {
  font-size: 1.08em;
}

.rich-copy h2 {
  font-size: 22px;
  color: var(--ink);
  margin: 30px 0 12px;
}
.rich-copy ul,
.rich-copy ol {
  margin: 12px 0;
  padding-left: 1.4em;
}
.rich-copy ul {
  list-style: disc;
}
.rich-copy ol {
  list-style: decimal;
}
.rich-copy li + li {
  margin-top: 6px;
}
.rich-copy p {
  margin: 12px 0;
}
.rich-copy blockquote {
  background: var(--wash);
  padding: 14px 22px;
  border-left: 3px solid #97aebe;
  margin: 18px 0;
}
.rich-copy pre {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  background: var(--wash);
  border-radius: 12px;
  padding: 18px;
}
.rich-copy code {
  background: #f0f3f6;
  font-size: 0.89em;
  border-radius: 3px;
  padding: 2px 4px;
}
</style>
