<template>
  <div class="column-media">
    <SUpload v-if="user.hasPermission('content.upload') && !disabled" ref="uploader" v-slot="{ open }" v-model:file-list="queue" :action="gateway" :headers="headers" :data="{ type: uploadType }" :accept="accept[uploadType]"
      :disabled="uploading" :multiple="false" @before-upload="before" @finish="finish" @error="failed">
      <SButton v-if="imageOnly" variant="tinted" :loading="uploading" @click="open"><template #icon><i-ph-image-bold /></template>{{ modelValue.length ? t('columns.changeCover') : t('columns.chooseCover') }}</SButton>
      <div v-else class="media-kinds" role="group" :aria-label="t('columns.upload')">
        <SButton v-for="kind in types" :key="kind.value" :loading="uploading && uploadType === kind.value" :disabled="uploading" @click="choose(kind.value)"><template #icon><component :is="kind.icon" /></template>{{ kind.label }}</SButton>
      </div>
    </SUpload>
    <div v-if="processingVideo" class="media-progress" role="status"><span>{{ t('compose.compressionProgress') }} <b class="num">{{ videoProgress }}%</b></span><SProgress :value="videoProgress" :label="t('compose.compressionProgress')" /><SButton size="sm" variant="plain" @click="cancelVideo">{{ t('common.cancel') }}</SButton></div>
    <div v-else-if="uploading" class="media-progress" role="status"><span>{{ t('columns.uploading') }} <b class="num">{{ percent }}%</b></span><SProgress :value="percent" :label="t('columns.uploading')" /></div>
    <TransitionGroup v-if="modelValue.length" tag="ul" name="list" class="media-list" :class="{ 'is-cover': imageOnly }">
      <li v-for="(item, index) in modelValue" :key="item.content">
        <SImage v-if="item.type === 3" :src="item.content" :alt="fileName(item.content)" />
        <span v-else class="media-icon"><i-ph-video-camera v-if="item.type === 4" /><i-ph-paperclip v-else /></span>
        <a :href="item.content" target="_blank" rel="noopener noreferrer" class="truncate">{{ fileName(item.content) }}</a>
        <SButton v-if="!disabled" icon variant="plain" tone="neutral" :aria-label="`${t('columns.remove')} ${fileName(item.content)}`" @click="remove(index)"><i-ph-x-bold /></SButton>
      </li>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreUser, TOKEN_KEY } from '@/store/user';
import { useMediaUpload } from '@/composables/useMediaUpload';
import type { UploadFileInfo, UploadInst } from '@/ui';
import type { ColumnMedia } from '@/api/columns';
import ImageIcon from '~icons/ph/image-bold';
import VideoIcon from '~icons/ph/video-camera-bold';
import FileIcon from '~icons/ph/paperclip-bold';

const props = withDefaults(
  defineProps<{
    modelValue: ColumnMedia[];
    disabled?: boolean;
    imageOnly?: boolean;
  }>(),
  { disabled: false, imageOnly: false },
);
const emit = defineEmits<{
  (e: 'update:modelValue', items: ColumnMedia[]): void;
  (e: 'busy', busy: boolean): void;
}>();
const { t } = useI18n();
const user = useStoreUser();
const uploadType = ref('public/image');
const uploading = ref(false);
const uploader = ref<UploadInst | null>(null);
const queue = ref<UploadFileInfo[]>([]);
const percent = computed(() => queue.value.at(-1)?.percentage ?? 0);
const types = computed(() => [
  { label: t('columns.image'), value: 'public/image', icon: ImageIcon },
  { label: t('columns.video'), value: 'public/video', icon: VideoIcon },
  { label: t('columns.attachment'), value: 'attachment', icon: FileIcon },
]);
const accept: Record<string, string> = {
  'public/image': 'image/webp,image/png,image/jpeg,image/gif',
  'public/video': 'video/mp4,video/quicktime,video/webm',
  attachment: '.zip,application/zip',
};
async function choose(type: string) {
  if (uploading.value) return;
  uploadType.value = type;
  await nextTick();
  uploader.value?.open();
}
const headers = computed(() => ({
  Authorization: `Bearer ${localStorage.getItem(TOKEN_KEY) || ''}`,
}));
const gateway = import.meta.env.VITE_HOST + '/v1/attachment';
const { beforeUpload, processingVideo, videoProgress, cancelVideo } =
  useMediaUpload(uploadType);
function busy(value: boolean) {
  uploading.value = value;
  emit('busy', value);
}
async function before(data: {
  file: UploadFileInfo;
  fileList: UploadFileInfo[];
}) {
  if (props.disabled || uploading.value) return false;
  busy(true);
  try {
    const allowed = await beforeUpload(data);
    if (!allowed) busy(false);
    return allowed;
  } catch {
    busy(false);
    return false;
  }
}
function finish({ event }: { event?: ProgressEvent }) {
  try {
    const response = JSON.parse(
      (event?.target as XMLHttpRequest)?.responseText || '{}',
    );
    if (response.code !== 0 || !response.data?.content)
      throw new Error('upload');
    const item = {
      content: response.data.content,
      type:
        uploadType.value === 'public/image'
          ? 3
          : uploadType.value === 'public/video'
            ? 4
            : 7,
      sort: props.modelValue.length + 1,
    };
    emit(
      'update:modelValue',
      props.imageOnly ? [item] : [...props.modelValue, item],
    );
  } catch {
    window.$message.error(t('comment.upload.uploadFailed'));
  } finally {
    busy(false);
  }
}
function failed() {
  busy(false);
  window.$message.error(t('comment.upload.uploadFailed'));
}
function remove(index: number) {
  emit(
    'update:modelValue',
    props.modelValue.filter((_, i) => i !== index),
  );
}
function fileName(value: string) {
  try {
    return decodeURIComponent(value.split('/').pop() || value);
  } catch {
    return value;
  }
}
</script>

<style>
.column-media { display: grid; gap: 20px; min-width: 0; grid-template-columns: minmax(0, 1fr); } .media-kinds { display: flex; flex-wrap: wrap; gap: 8px; }
.media-progress { display: grid; align-items: center; gap: 8px 12px; grid-template-columns: minmax(0, 1fr) auto; } .media-progress .s-progress { grid-column: 1 / -1; }
.media-list { position: relative; border-top: 1px solid var(--label); } .media-list li { display: flex; align-items: center; gap: 18px; min-width: 0; padding: 12px 0; border-bottom: 1px solid var(--line); background: var(--surface); } .media-list a { flex: 1; min-width: 0; color: var(--label); font-weight: 600; } .media-list a:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; } .media-list .s-image, .media-icon { flex: none; width: 112px; height: 76px; } .media-icon { display: grid; place-items: center; background: var(--accent); font-size: 28px; }
</style>
