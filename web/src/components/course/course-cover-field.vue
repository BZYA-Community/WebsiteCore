<!-- Cover picker for the course editor. Uploads to the public image store and hands back its URL. -->
<template>
  <SUpload ref="uploader" class="course-cover-field" accept="image/webp,image/png,image/jpeg,image/gif" :max="1" :action="gateway" :headers="{ Authorization: token }" :data="{ type: 'public/image' }" :file-list="queue" :disabled="disabled || busy" @before-upload="beforeUpload" @finish="finish" @error="fail" @update:file-list="track">
    <template #default="{ open }">
      <div class="course-cover-preview"><course-cover :src="value" :title="title || t('course.list.courseTitle')" /><div v-if="busy" class="course-cover-busy"><SProgress ring :size="44" :value="queue[0].percentage ?? 0" :label="t('courseCatalog.uploadCover')" /></div></div>
      <div class="course-cover-tools"><SButton v-if="canUpload" size="sm" variant="tinted" :loading="busy" :disabled="disabled" @click="open"><template #icon><i-ph-image-bold /></template>{{ value ? t('courseCatalog.replaceCover') : t('courseCatalog.uploadCover') }}</SButton><SButton v-if="busy" size="sm" variant="plain" tone="neutral" @click="uploader?.clear()">{{ t('courseEditor.cancelUpload') }}</SButton><SButton v-else-if="value" size="sm" variant="plain" tone="danger" :disabled="disabled" @click="emit('update:value', '')">{{ t('courseCatalog.removeCover') }}</SButton><p>{{ t('courseCatalog.coverHelp') }}</p></div>
    </template>
  </SUpload>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { UploadFileInfo, UploadInst } from '@/ui';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
defineProps<{ value: string; title?: string; disabled?: boolean }>();
const emit = defineEmits<{ 'update:value': [value: string]; 'update:busy': [busy: boolean] }>();
const { t } = useI18n();
const storeUser = useStoreUser();
const canUpload = computed(() => storeUser.hasPermission('content.upload'));
const { beforeUpload } = useMediaUpload(ref('public/image'));
const uploader = ref<UploadInst>();
const queue = ref<UploadFileInfo[]>([]);
const busy = computed(() => queue.value.length > 0);
const gateway = import.meta.env.VITE_HOST + '/v1/attachment';
const token = computed(() => (storeUser.userInfo.id ? `Bearer ${localStorage.getItem(TOKEN_KEY)}` : ''));
watch(busy, (on) => emit('update:busy', on));
onBeforeUnmount(() => { uploader.value?.clear(); emit('update:busy', false); });
// A finished or failed file leaves the queue, so the next pick always has room.
function track(list: UploadFileInfo[]) { queue.value = list.filter((file) => file.status === 'pending' || file.status === 'uploading'); }
function finish({ event }: { event: ProgressEvent }) {
  try {
    const reply = JSON.parse((event.target as XMLHttpRequest).response);
    if (reply.code === 0 && reply.data?.content) emit('update:value', reply.data.content);
    else window.$message.error(reply.msg || t('courseCatalog.coverFailed'));
  } catch { window.$message.error(t('courseCatalog.coverFailed')); }
}
function fail({ event }: { event: ProgressEvent }) {
  let message = '';
  try { message = JSON.parse((event.target as XMLHttpRequest).response).msg; } catch { /* Not a JSON reply. */ }
  window.$message.error(message || t('courseCatalog.coverFailed'));
}
</script>
<style>
.course-cover-field { display: grid; gap: 14px; } .course-cover-preview { position: relative; } .course-cover-busy { position: absolute; inset: 0; display: grid; place-items: center; background: var(--accent); }
.course-cover-tools { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; min-width: 0; } .course-cover-tools p { flex: 1 1 220px; color: var(--label-3); font: var(--text-footnote); }
</style>
