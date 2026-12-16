<!-- What travels with a post: one large picture and its companions, then files by name, then whatever still needs attention. -->
<template>
  <div v-if="files.length || processing" class="tray">
    <div v-if="failed" class="tray-failed" role="alert"><p>{{ t('compose.uploadFailedHint', { count: failed }) }}</p><SButton variant="gray" :disabled="busy" @click="emit('retry')">{{ t('common.retry') }}</SButton></div>
    <TransitionGroup v-if="media.length" name="list" tag="ul" class="tray-media" :data-count="media.length">
      <li v-for="file in media" :key="file.id" :class="[`is-${file.status}`, { 'is-video': isVideo(file) }]">
        <img v-if="preview(file)" :src="preview(file)" alt=""><span v-else class="tray-blank truncate">{{ file.name }}</span>
        <!-- The curtain lifts as the picture uploads. -->
        <span class="tray-curtain" :style="{ transform: `scaleY(${left(file)})` }" /><b v-if="isBusy(file)" class="tray-percent num">{{ file.percentage ?? 0 }}</b>
        <i-ph-warning-circle-fill v-if="file.status === 'error'" class="tray-bad" /><i-ph-play-fill v-else-if="isVideo(file) && !isBusy(file)" class="tray-play" />
        <button type="button" class="tray-x" :aria-label="`${t('common.delete')} ${file.name}`" @click.stop="emit('remove', file)"><i-ph-x-bold /></button>
      </li>
    </TransitionGroup>
    <TransitionGroup v-if="others.length" name="list" tag="ul" class="tray-files">
      <li v-for="file in others" :key="file.id" :class="`is-${file.status}`"><i-ph-warning-circle-fill v-if="file.status === 'error'" /><i-ph-paperclip v-else /><b class="truncate">{{ file.name }}</b><span v-if="isBusy(file)" class="num">{{ file.percentage ?? 0 }}%</span><button type="button" :aria-label="`${t('common.delete')} ${file.name}`" @click.stop="emit('remove', file)"><i-ph-x-bold /></button><i class="tray-run" :style="{ transform: `scaleX(${isBusy(file) ? (file.percentage ?? 0) / 100 : 0})` }" /></li>
    </TransitionGroup>
    <Transition name="expand">
      <div v-if="processing"><div class="tray-busy" aria-live="polite">
        <b class="num">{{ progress }}%</b>
        <p>{{ t('compose.compressionProgress') }}</p>
        <SProgress :value="progress" :label="t('compose.compressionProgress')" />
        <SButton variant="gray" @click="emit('cancel')">{{ t('common.cancel') }}</SButton>
      </div></div>
    </Transition>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { UploadFileInfo } from '@/ui';
const props = defineProps<{ files: UploadFileInfo[]; processing?: boolean; progress: number; busy?: boolean }>();
const emit = defineEmits<{ remove: [file: UploadFileInfo]; retry: []; cancel: [] }>();
const { t } = useI18n();
const isVideo = (file: UploadFileInfo) => !!file.type?.startsWith('video/');
const isMedia = (file: UploadFileInfo) => isVideo(file) || !!file.type?.startsWith('image/');
const isBusy = (file: UploadFileInfo) => file.status === 'pending' || file.status === 'uploading';
const left = (file: UploadFileInfo) => (isBusy(file) ? 1 - (file.percentage ?? 0) / 110 : 0);
const preview = (file: UploadFileInfo) => file.thumbnailUrl || (file.url && !isVideo(file) ? file.url : '');
const media = computed(() => props.files.filter(isMedia));
const others = computed(() => props.files.filter((file) => !isMedia(file)));
const failed = computed(() => props.files.filter((file) => file.status === 'error').length);
</script>
<style>
.tray { display: grid; gap: 18px; grid-template-columns: minmax(0, 1fr); }
/* The first picture leads. The rest divide six columns evenly, so no count leaves a hole. */
.tray-media { position: relative; display: grid; gap: 3px; grid-template-columns: repeat(6, minmax(0, 1fr)); } .tray-media li { position: relative; grid-column: span 2; aspect-ratio: 1; overflow: hidden; background: var(--mint-200); } .tray-media img { width: 100%; height: 100%; object-fit: cover; }
.tray-media li:first-child { grid-column: 1 / -1; aspect-ratio: 16 / 9; } .tray-media[data-count='1'] li:first-child { aspect-ratio: 1; } .tray-media[data-count='2'] li:last-child { grid-column: 1 / -1; aspect-ratio: 16 / 9; }
.tray-media:is([data-count='3'], [data-count='5']) li:nth-child(n + 2), .tray-media[data-count='6'] li:nth-child(-n + 3):not(:first-child), .tray-media[data-count='8'] li:nth-child(-n + 5):not(:first-child), .tray-media[data-count='9'] li:nth-child(-n + 3):not(:first-child) { grid-column: span 3; aspect-ratio: 4 / 3; }
.tray-curtain { position: absolute; inset: 0; background: var(--mint-200); transform-origin: 50% 0; transition: transform 620ms var(--tide); pointer-events: none; } .tray-percent { position: absolute; top: 12px; left: 14px; font: 700 1.25rem / 1.2 var(--font-display); } .tray-blank { position: absolute; right: 64px; bottom: 14px; left: 14px; font: var(--text-headline); }
.tray-media .tray-x { position: absolute; top: 0; right: 0; display: grid; place-items: center; width: 44px; height: 44px; color: var(--label); background: var(--accent); font-size: 17px; transition: color 160ms ease, background-color 160ms ease; } .tray-media .tray-x:hover { color: #fff; background: var(--label); } .tray-x:focus-visible { outline: 3px solid #fff; outline-offset: -5px; }
.tray-media li.is-error img { opacity: 0.35; filter: grayscale(1); } .tray-bad { position: absolute; bottom: 12px; left: 12px; color: var(--red); font-size: 30px; } .tray-play { position: absolute; bottom: 14px; left: 14px; color: #fff; font-size: 34px; filter: drop-shadow(0 1px 6px rgb(14 21 13 / 0.5)); }
.tray-files { position: relative; border-top: 1px solid var(--label); } .tray-files li { position: relative; display: flex; align-items: center; gap: 12px; min-height: 56px; border-bottom: 1px solid color-mix(in srgb, var(--label) 22%, transparent); font: 600 1rem / 1.4 var(--font); } .tray-files li > svg { flex: none; font-size: 22px; } .tray-files li.is-error > svg { color: var(--red); } .tray-files b { flex: 1; min-width: 0; } .tray-files button { display: grid; place-items: center; flex: none; width: 44px; height: 44px; margin-right: -12px; } .tray-run { position: absolute; right: 0; bottom: -1px; left: 0; height: 3px; background: var(--label); transform-origin: 0 50%; transition: transform 420ms var(--ease-out); }
.tray-busy { display: grid; gap: 14px; justify-items: start; } .tray-busy b { font: 700 1.75rem / 1.2 var(--font-display); letter-spacing: -0.02em; } .tray-busy p { max-width: 26em; } .tray-busy .s-progress span { background: color-mix(in srgb, var(--label) 18%, transparent); }
.tray-failed { display: flex; align-items: center; gap: 16px; padding-bottom: 12px; border-bottom: 2px solid var(--red); font: 500 0.9375rem / 1.5 var(--font); } .tray-failed p { flex: 1; } .tray .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
@media (max-width: 821px) { .compose .tray-media li:first-child { aspect-ratio: 16 / 11; } .compose :is(.tray-files, .tray-busy, .tray-failed) { margin: 0 var(--gutter); } }
</style>
