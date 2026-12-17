<template>
  <TransitionGroup v-if="files.length" name="list" tag="ul" class="s-uploads" :class="{ 'is-card': card }"><li v-for="file in files" :key="file.id" :class="`is-${file.status}`"><img v-if="preview(file)" :src="preview(file)" alt=""><span v-else class="s-uploads-type"><i-ph-film-strip-duotone v-if="file.type?.startsWith('video')" /><i-ph-file-zip-duotone v-else /></span><span v-if="!card" class="s-uploads-name"><b class="truncate">{{ file.name }}</b><SProgress v-if="file.status === 'uploading'" :value="file.percentage ?? 0" /></span><span v-else-if="file.status === 'uploading' || file.status === 'pending'" class="s-uploads-veil"><SProgress ring :size="34" :value="file.percentage ?? 0" /></span><i-ph-warning-circle-fill v-if="file.status === 'error'" class="s-uploads-bad" /><button v-if="!disabled" type="button" class="s-uploads-x" :aria-label="`${t('common.delete')} ${file.name}`" @click.stop="emit('remove', file)"><i-ph-x-bold /></button></li></TransitionGroup>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import SProgress from './SProgress.vue';
import type { UploadFileInfo } from './types';
defineProps<{ files: UploadFileInfo[]; card?: boolean; disabled?: boolean }>();
const emit = defineEmits<{ remove: [file: UploadFileInfo] }>();
const { t } = useI18n();
const preview = (file: UploadFileInfo) => file.thumbnailUrl || (file.url && !file.type?.startsWith('video') ? file.url : '');
</script>
<style>
.s-uploads { position: relative; display: grid; gap: 8px; grid-template-columns: minmax(0, 1fr); } .s-uploads li { position: relative; display: flex; align-items: center; gap: 12px; padding: 8px 44px 8px 8px; border-radius: var(--r-sm); background: var(--fill); } .s-uploads img, .s-uploads-type { flex: none; width: 40px; height: 40px; object-fit: cover; } .s-uploads-type { display: grid; place-items: center; color: var(--mint-700); background: var(--mint-100); font-size: 22px; } .s-uploads-name { flex: 1; min-width: 0; display: grid; gap: 6px; font: var(--text-footnote); } .s-uploads-x { position: absolute; right: 8px; display: grid; place-items: center; width: 28px; height: 28px; border-radius: 50%; color: var(--label-2); font-size: 12px; } .s-uploads-x:hover { background: var(--fill-press); } .s-uploads-bad { color: var(--red); } .s-uploads li.is-error { box-shadow: inset 0 0 0 1.5px var(--red); }
.s-uploads.is-card { grid-template-columns: repeat(auto-fill, minmax(92px, 1fr)); } .s-uploads.is-card li { aspect-ratio: 1; padding: 0; overflow: hidden; border-radius: var(--r-md); } .s-uploads.is-card img, .s-uploads.is-card .s-uploads-type { width: 100%; height: 100%; border-radius: 0; } .s-uploads.is-card .s-uploads-x { top: 6px; right: 6px; color: #fff; background: rgb(8 40 24 / 0.55); } .s-uploads.is-card .s-uploads-bad { position: absolute; bottom: 8px; left: 8px; } .s-uploads-veil { position: absolute; inset: 0; display: grid; place-items: center; background: rgb(255 255 255 / 0.66); }
</style>
