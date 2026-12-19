<script setup lang="ts">
import { courseFileError, handouts } from '../service/courseFiles';
import { computed, ref, onBeforeUnmount } from 'vue';
import type { Asset } from '../data/config';
import {
  accepted,
  sizeLabel,
  stage,
  abandon,
  type FileKind,
} from '../data/attachments';
import { t } from '../locales';
const asset = defineModel<Asset>();
const props = defineProps<{
  kind: FileKind;
  label: string;
  course?: boolean;
}>();
const extensions = computed(() =>
  props.course && props.kind === 'file' ? handouts : accepted[props.kind],
);
const emit = defineEmits<{ pending: [value: boolean] }>();
const input = ref<HTMLInputElement>();
const busy = ref(false);
const error = ref('');
let disposed = false;
onBeforeUnmount(() => {
  disposed = true;
  if (busy.value) emit('pending', false);
});
async function select() {
  const file = input.value?.files?.[0];
  if (!file) return;
  busy.value = true;
  emit('pending', true);
  error.value = '';
  try {
    if (props.course) {
      const why = courseFileError(file, props.kind === 'video');
      if (why) throw new Error(why);
    }
    const chosen = await stage(file, props.kind);
    if (disposed) {
      abandon(chosen.id);
      return;
    }
    abandon(asset.value?.id);
    asset.value = chosen;
  } catch (e) {
    error.value =
      e instanceof Error ? e.message : t('common.couldNotReadTheFile');
  } finally {
    if (input.value) input.value.value = '';
    busy.value = false;
    if (!disposed) emit('pending', false);
  }
}
function clear() {
  abandon(asset.value?.id);
  asset.value = undefined;
  error.value = '';
}
</script>
<template>
  <div class="upload-field">
    <input type="file" ref="input" hidden :aria-label="label" :accept="extensions" @change="select" />
    <div class="actions">
      <button type="button" class="btn border" :disabled="busy" @click="input?.click()">
        <i v-if="busy" class="spinner" /><Icon v-else name="upload-simple" />{{ label }}
      </button>
      <button v-if="asset" type="button" class="text-link" :disabled="busy" @click="clear">
        {{ t('common.remove') }}
      </button>
    </div>
    <p v-if="asset">{{ asset.name }} · {{ sizeLabel(asset.size) }}</p>
    <p v-else>
      {{ extensions.split(',').join(' / ')
      }}
    </p>
    <p v-if="error" role="alert">{{ error }}</p>
  </div>
</template>
<style scoped>
.upload-field {
  min-width: 0;
}
.upload-field p {
  color: var(--muted);
  font-size: 12px;
  line-height: 1.6;
  overflow-wrap: anywhere;
  margin-top: 8px;
}
.upload-field p[role='alert'] {
  color: #913528;
}
.upload-field .btn {
  min-height: 37px;
  font-size: 13px;
  padding-inline: 15px;
}
</style>
