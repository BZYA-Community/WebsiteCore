<template>
  <div class="column-content">
    <md-preview v-if="body" :model-value="body" :theme="mdTheme(main.theme)" :language="locale === 'en' ? 'en-US' : 'zh-CN'" no-mermaid no-echarts no-html @on-html-changed="emit('rendered')" />
    <div v-if="images.length" class="column-images" :class="{ 'is-single': images.length === 1 }"><SImage v-for="(item, i) in images" :key="item.content" :class="{ 'is-wide': i === 0 && images.length % 2 === 1 }" :src="item.content" :group="images.map((image) => image.content)" :alt="t('columns.image')" /></div>
    <video-player v-for="item in videos" :key="item.content" :src="item.content" />
    <ul v-if="files.length" class="column-files">
      <li v-for="item in files" :key="item.content"><button type="button" :disabled="opening === item.index" @click="download(item.index)"><i-ph-file-zip aria-hidden="true" /><span>{{ t('post.attachment') }} {{ item.index + 1 }}</span><i-ph-arrow-down-bold aria-hidden="true" /></button></li>
    </ul>
  </div>
</template>
<script setup lang="ts">
import { defineAsyncComponent, computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { mdTheme } from '@/utils/md-text';
import { useStoreMain } from '@/store/main';
import { request } from '@/utils/request';
import type { ColumnMedia } from '@/api/columns';
import VideoPlayer from '@/components/video-player.vue';

const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));
const props = withDefaults(
  defineProps<{
    body: string;
    attachments?: ColumnMedia[];
    columnId?: number;
    submissionId?: number;
    returned?: boolean;
  }>(),
  { attachments: () => [], columnId: 0, submissionId: 0, returned: false },
);
const emit = defineEmits<{ rendered: [] }>();
const { t, locale } = useI18n();
const main = useStoreMain();
const images = computed(() =>
  props.attachments.filter((item) => item.type === 3),
);
const videos = computed(() =>
  props.attachments.filter((item) => item.type === 4),
);
const files = computed(() =>
  props.attachments
    .map((item, index) => ({ ...item, index }))
    .filter((item) => item.type === 7),
);
const opening = ref(-1);
async function download(index: number) {
  if (opening.value >= 0) return;
  opening.value = index;
  try {
    const result = await request<unknown, { signed_url: string }>({
      method: 'get',
      url: props.returned ? '/v1/column/returned/attachment' : '/v1/column/attachment',
      params: { id: props.columnId, index, submission_id: props.submissionId },
    });
    window.open(result.signed_url, '_blank', 'noopener,noreferrer');
  } catch {
    /* The request layer reports the failure; the button stays available. */
  } finally {
    opening.value = -1;
  }
}
</script>
<style>
.column-content { display: grid; gap: 40px; min-width: 0; overflow-wrap: anywhere; grid-template-columns: minmax(0, 1fr); }
/* One picture leads, the rest follow in pairs. */
.column-images { display: grid; gap: 4px; grid-template-columns: repeat(2, minmax(0, 1fr)); } .column-images .s-image { aspect-ratio: 4 / 3; } .column-images .s-image.is-wide { grid-column: 1 / -1; aspect-ratio: 16 / 10; } .column-images.is-single .s-image.is-wide { aspect-ratio: auto; max-height: 80vh; }
.column-files { border-top: 1px solid var(--label); } .column-files button { display: flex; align-items: center; gap: 16px; width: 100%; min-height: 64px; border-bottom: 1px solid var(--line); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; text-align: start; font: 600 1.0625rem / 1.4 var(--font); transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out); } .column-files button:hover:not(:disabled) { padding-inline: 16px; background-size: 100% 100%; } .column-files button:disabled { opacity: 0.5; } .column-files span { flex: 1; } .column-files svg { flex: none; font-size: 20px; } .column-files svg:first-child { font-size: 26px; }
</style>
