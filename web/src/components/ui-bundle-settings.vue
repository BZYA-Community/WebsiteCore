<template>
  <div class="bundle-settings">
    <p class="bundle-description">{{ t('uiBundle.description') }}</p>
    <div class="bundle-actions">
      <n-button quaternary size="small" @click="copyPrompt">{{ t('uiBundle.copyPrompt') }}</n-button>
      <n-button quaternary size="small" tag="a" :href="frontendGuide" target="_blank" rel="noopener noreferrer">
        {{ t('uiBundle.guide') }}
      </n-button>
      <n-button quaternary size="small" tag="a" :href="exampleURL" download="bengtie.zip">
        {{ t('uiBundle.downloadExample') }}
      </n-button>
    </div>

    <n-alert v-if="store.unavailable" type="warning">
      {{ t('uiBundle.unavailable') }}
      <n-button text :disabled="store.loading" class="bundle-retry" @click="store.ensureLoaded()">
        {{ t('uiBundle.retry') }}
      </n-button>
    </n-alert>
    <n-spin v-else-if="store.loading" :aria-label="t('uiBundle.loading')" />
    <section v-else-if="store.bundle" class="bundle-current" :aria-label="t('uiBundle.current')">
      <div>
        <strong>{{ t('uiBundle.current') }}</strong>
        <n-text tag="p" depth="3">{{ t('uiBundle.summary', { files: store.bundle.files, size: bundleSize }) }}</n-text>
      </div>
      <div class="bundle-preference">
        <span>{{ t('uiBundle.defaultHome') }}</span>
        <n-switch
          :value="store.bundle.default_home"
          :round="false"
          :aria-label="t('uiBundle.defaultHome')"
          :loading="pendingAction === 'preference'"
          :disabled="working"
          @update:value="setDefault"
        />
      </div>
      <div class="bundle-actions">
        <n-button size="small" secondary type="primary" :disabled="working" @click="preview">
          {{ t('uiBundle.preview') }}
        </n-button>
        <n-popconfirm
          :positive-text="t('uiBundle.remove')"
          :negative-text="t('common.cancel')"
          @positive-click="removeBundle"
        >
          <template #trigger>
            <n-button size="small" quaternary type="error" :loading="pendingAction === 'remove'" :disabled="working">
              {{ t('uiBundle.remove') }}
            </n-button>
          </template>
          {{ t('uiBundle.removeConfirm') }}
        </n-popconfirm>
      </div>
    </section>

    <p class="bundle-requirements">{{ t('uiBundle.requirements', { limit: uiBundleMaxMiB }) }}</p>
    <div class="bundle-file">
      <input ref="fileInput" type="file" hidden accept=".zip,application/zip,application/x-zip-compressed" @change="chooseFile" />
      <n-button :disabled="working" @click="fileInput?.click()">{{ t('uiBundle.chooseZip') }}</n-button>
      <n-text v-if="selected" depth="3" class="bundle-filename">{{ selected.name }}</n-text>
    </div>
    <n-alert v-if="fileError" type="error">{{ fileError }}</n-alert>
    <div class="bundle-actions">
      <n-button
        type="primary"
        :loading="pendingAction === 'upload'"
        :disabled="!selected || store.loading || working"
        @click="uploadBundle"
      >
        {{ t(store.bundle ? 'uiBundle.replace' : 'uiBundle.upload') }}
      </n-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useMessage } from 'naive-ui';
import copy from 'copy-to-clipboard';
import { uiBundleMaxBytes, uiBundleMaxMiB } from '@/api/ui-bundle';
import exampleURL from '@/assets/ui-examples/bengtie.zip?url';
import { useStoreUIBundle } from '@/store/uiBundle';

const frontendGuide = 'https://github.com/BZYA-Community/WebsiteCore/blob/main/docs/deploy/custom-frontend.md';
const frontendAIGuide = 'https://github.com/BZYA-Community/WebsiteCore/blob/main/docs/deploy/custom-frontend-ai.md';
const emit = defineEmits<{ working: [value: boolean] }>();
const { t, locale } = useI18n();
const router = useRouter();
const message = useMessage();
const store = useStoreUIBundle();
const fileInput = ref<HTMLInputElement>();
const selected = ref<File>();
const fileError = ref('');
const pendingAction = ref<'upload' | 'preference' | 'remove'>();
const working = computed(() => !!pendingAction.value || store.saving);
const bundleSize = computed(() => {
  const bytes = store.bundle?.bytes ?? 0;
  const large = bytes >= 1024 * 1024;
  const size = bytes / (large ? 1024 * 1024 : 1024);
  const formatted = new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 }).format(size);
  return `${formatted} ${large ? 'MiB' : 'KiB'}`;
});

watch(working, value => emit('working', value));
onMounted(() => { void store.ensureLoaded(); });

function copyPrompt() {
  if (copy(t('uiBundle.prompt', { guide: frontendAIGuide }))) message.success(t('uiBundle.promptCopied'));
}

function chooseFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;

  selected.value = undefined;
  fileError.value = '';
  if (!file.name.toLowerCase().endsWith('.zip') || !file.size) {
    fileError.value = t('uiBundle.invalidZip');
  } else if (file.size > uiBundleMaxBytes) {
    fileError.value = t('uiBundle.tooLarge', { limit: uiBundleMaxMiB });
  } else {
    selected.value = file;
  }
}

async function uploadBundle() {
  const file = selected.value;
  if (!file || working.value) return;
  pendingAction.value = 'upload';
  try {
    if (await store.upload(file)) {
      selected.value = undefined;
      message.success(t('uiBundle.uploaded'));
    }
  } catch { /* The request layer reports errors. */ }
  finally { pendingAction.value = undefined; }
}

async function setDefault(enabled: boolean) {
  if (working.value || !store.bundle || enabled === store.bundle.default_home) return;
  pendingAction.value = 'preference';
  try {
    if (await store.setDefaultHome(enabled)) message.success(t('common.operationSuccess'));
  } catch { /* The request layer reports errors. */ }
  finally { pendingAction.value = undefined; }
}

async function removeBundle() {
  if (working.value) return;
  pendingAction.value = 'remove';
  try {
    if (await store.remove()) message.success(t('uiBundle.removed'));
  } catch { /* The request layer reports errors. */ }
  finally { pendingAction.value = undefined; }
}

function preview() {
  void router.push({ name: 'personal-frontend' });
}
</script>

<style scoped>
.bundle-settings, .bundle-current { display: grid; gap: 12px; }
.bundle-description, .bundle-requirements, .bundle-current p { margin: 0; line-height: 1.6; }
.bundle-current p { margin-block-start: 4px; }
.bundle-current { border: 1px solid var(--n-border-color); padding: 12px; }
.bundle-preference, .bundle-actions, .bundle-file { align-items: center; display: flex; flex-wrap: wrap; gap: 8px; }
.bundle-preference { justify-content: space-between; }
.bundle-filename { min-width: 0; overflow-wrap: anywhere; }
.bundle-retry { margin-inline-start: 8px; }
</style>
