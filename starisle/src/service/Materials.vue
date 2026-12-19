<script setup lang="ts">
import { ref, computed } from 'vue'
import { api, problem } from './client'
import { t } from '../state'
import type { Unit } from '../data/courses'
import { sizeLabel } from '../data/attachments'
import Dialog from '../components/Dialog.vue'
type Asset = NonNullable<Unit['materials']>[number] & { file_size: number }
const props = defineProps<{ unit: Unit }>()
const show = ref(false),
  busy = ref(false),
  error = ref(''),
  query = ref(''),
  more = ref(false),
  rows = ref<Asset[]>([])
const included = (a: Asset) => props.unit.materials?.some((m) => m.attachment_id === a.attachment_id)
const film = (a: Asset) => a.mime_type.startsWith('video/')
const visible = computed(() => rows.value.filter((x) => film(x) === (props.unit.kind === 'video')))
async function load(append = false) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  show.value = true
  try {
    const result = await api<{ items: Asset[]; has_more: boolean }>(
      'admin/course/materials?q=' +
        encodeURIComponent(query.value) +
        '&offset=' +
        (append ? rows.value.length : 0),
    )
    rows.value = append ? [...rows.value, ...result.items] : result.items
    more.value = result.has_more
  } catch (e) {
    error.value = problem(e)
  } finally {
    busy.value = false
  }
}
function attach(asset: Asset) {
  if (!included(asset)) props.unit.materials = [...(props.unit.materials || []), asset]
  show.value = false
}
</script>
<template>
  <button type="button" class="btn soft asset-select" @click="load()">
    <Icon name="folder-open" />{{ t('从我的资料库选择', 'Choose an existing upload') }}
  </button>
  <Dialog
    v-if="show"
    :title="unit.kind === 'video' ? t('我的视频', 'My videos') : t('我的文件', 'My files')"
    @close="show = false"
  >
    <form class="row asset-select" @submit.prevent="load()">
      <input
        type="search"
        v-model.trim="query"
        :placeholder="t('搜索文件名', 'Search files')"
        maxlength="100"
      /><button class="btn border">{{ t('搜索', 'Search') }}</button>
    </form>
    <p role="alert" v-if="error">{{ error }}</p>
    <p class="empty" v-else-if="!busy && !visible.length">
      {{ t('没有匹配的已校验资料', 'No matching verified uploads') }}
    </p>
    <div v-for="a of visible" :key="a.attachment_id" class="admin-row resource-line">
      <div>
        <strong>{{ a.name }}</strong>
        <p>{{ sizeLabel(a.file_size) }}</p>
      </div>
      <button type="button" class="btn border" @click="attach(a)" :disabled="included(a)">
        {{ included(a) ? t('已添加', 'Added') : t('添加', 'Add') }}
      </button>
    </div>
    <button type="button" v-if="more" :disabled="busy" class="btn soft" @click="load(true)">
      {{ t('加载更多', 'More') }}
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
