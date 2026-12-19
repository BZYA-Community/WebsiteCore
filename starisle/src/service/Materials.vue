<script setup lang="ts">
import { ref, computed } from 'vue';
import { api, problem } from './client';
import { t } from '../locales';
import type { Unit } from '../data/courses';
import { sizeLabel } from '../data/attachments';
import Dialog from '../components/Dialog.vue';
type Asset = NonNullable<Unit['materials']>[number] & { file_size: number };
const props = defineProps<{ unit: Unit }>();
const emit = defineEmits<{
  attach: [materials: NonNullable<Unit['materials']>];
}>();
const show = ref(false),
  busy = ref(false),
  error = ref(''),
  query = ref(''),
  more = ref(false),
  rows = ref<Asset[]>([]);
const included = (a: Asset) =>
  props.unit.materials?.some((m) => m.attachment_id === a.attachment_id);
const film = (a: Asset) => a.mime_type.startsWith('video/');
const visible = computed(() =>
  rows.value.filter((x) => film(x) === (props.unit.kind === 'video')),
);
async function load(append = false) {
  if (busy.value) return;
  busy.value = true;
  error.value = '';
  show.value = true;
  try {
    const result = await api<{ items: Asset[]; has_more: boolean }>(
      'admin/course/materials?q=' +
        encodeURIComponent(query.value) +
        '&offset=' +
        (append ? rows.value.length : 0),
    );
    rows.value = append ? [...rows.value, ...result.items] : result.items;
    more.value = result.has_more;
  } catch (e) {
    error.value = problem(e);
  } finally {
    busy.value = false;
  }
}
function attach(asset: Asset) {
  if (!included(asset))
    emit('attach', [...(props.unit.materials || []), asset]);
  show.value = false;
}
</script>
<template>
  <button type="button" class="btn soft asset-select" @click="load()">
    <Icon name="folder-open" />{{ t('courseWatch.chooseAnExistingUpload') }}
  </button>
  <Dialog
    v-if="show"
    :title="unit.kind === 'video' ? t('courseWatch.myVideos') : t('courseWatch.myFiles')"
    @close="show = false"
  >
    <form class="row asset-select" @submit.prevent="load()">
      <input
        type="search"
        v-model.trim="query"
        :placeholder="t('courseWatch.searchFiles')"
        maxlength="100"
      /><button class="btn border">{{ t('courseWatch.search') }}</button>
    </form>
    <p role="alert" v-if="error">{{ error }}</p>
    <p class="empty" v-else-if="!busy && !visible.length">
      {{ t('courseWatch.noMatchingVerifiedUploads') }}
    </p>
    <div v-for="a of visible" :key="a.attachment_id" class="admin-row resource-line">
      <div>
        <strong>{{ a.name }}</strong>
        <p>{{ sizeLabel(a.file_size) }}</p>
      </div>
      <button type="button" class="btn border" @click="attach(a)" :disabled="included(a)">
        {{ included(a) ? t('courseWatch.added') : t('common.add') }}
      </button>
    </div>
    <button type="button" v-if="more" :disabled="busy" class="btn soft" @click="load(true)">
      {{ t('courseWatch.more') }}
    </button>
  </Dialog>
</template>
<style>
.asset-select input {
  flex: 1;
}
.asset-select {
  gap: 8px;
}
</style>
