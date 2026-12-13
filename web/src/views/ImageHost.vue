<template>
  <div>
    <main-nav :title="t('nav.imageHost')" />
    <main class="image-host">
      <n-card>
        <form class="upload-form" @submit.prevent="submit">
          <n-upload
            v-model:file-list="files"
            :accept="acceptedTypes"
            :default-upload="false"
            :disabled="uploading"
            :max="1"
            @update:file-list="error = ''"
          >
            <n-upload-dragger>
              <n-space vertical align="center" :size="8">
                <n-icon :component="ImageOutline" :size="28" aria-hidden="true" />
                <n-button secondary :disabled="files.length !== 0 || uploading">{{ t('imageHost.choose') }}</n-button>
                <n-text depth="3">{{ t('imageHost.requirements', { limit: sizeLimitMiB }) }}</n-text>
              </n-space>
            </n-upload-dragger>
          </n-upload>
          <n-text depth="3">{{ t('imageHost.publicNotice') }}</n-text>
          <n-alert v-if="error" type="error" role="alert">{{ error }}</n-alert>
          <n-button type="primary" attr-type="submit" :disabled="files.length === 0" :loading="uploading">
            {{ t('imageHost.upload') }}
          </n-button>
        </form>
      </n-card>

      <n-card v-if="image" :title="t('imageHost.url')" aria-live="polite">
        <div class="result">
          <div class="preview">
            <img :src="image.url" :alt="t('imageHost.preview')" />
          </div>
          <n-input-group>
            <n-input :value="image.url" :input-props="{ 'aria-label': t('imageHost.url') }" readonly />
            <n-button @click="copyLink(image.url)">{{ t('imageHost.copy') }}</n-button>
          </n-input-group>
          <n-button tag="a" :href="image.url" target="_blank" rel="noopener noreferrer" text>
            {{ t('imageHost.open') }}
          </n-button>
        </div>
      </n-card>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useMessage, type UploadFileInfo } from 'naive-ui';
import { ImageOutline } from '@vicons/ionicons5';
import copy from 'copy-to-clipboard';
import { uploadImage, type HostedImage } from '@/api/image-host';
import { useStoreProfile } from '@/store/profile';

const { t } = useI18n();
const message = useMessage();
const storeProfile = useStoreProfile();
const acceptedTypes = 'image/png,image/jpeg,image/gif,image/webp,.png,.jpg,.jpeg,.gif,.webp';
const sizeLimit = computed(() => storeProfile.profile.uploadLimits.attachment_max_bytes);
const sizeLimitMiB = computed(() => sizeLimit.value / 1024 ** 2);
const files = ref<UploadFileInfo[]>([]);
const image = ref<HostedImage>();
const uploading = ref(false);
const error = ref('');

async function submit() {
  const file = files.value[0]?.file;
  if (!file || uploading.value) return;
  if (file.size === 0 || file.size > sizeLimit.value) {
    error.value = t('imageHost.sizeError', { limit: sizeLimitMiB.value });
    return;
  }

  error.value = '';
  uploading.value = true;
  try {
    image.value = await uploadImage(file);
    files.value = [];
  } catch {
    error.value = t('imageHost.uploadError');
  } finally {
    uploading.value = false;
  }
}

function copyLink(url: string) {
  if (copy(url)) message.success(t('imageHost.copied'));
  else message.error(t('imageHost.copyError'));
}
</script>

<style scoped>
.image-host {
  display: grid;
  gap: 16px;
  padding: 16px;
}

.upload-form,
.result {
  display: grid;
  gap: 12px;
  justify-items: start;
}

.preview {
  display: grid;
  width: 100%;
  place-items: center;
}

.preview img {
  display: block;
  max-width: 100%;
  max-height: 280px;
  object-fit: contain;
}
</style>
