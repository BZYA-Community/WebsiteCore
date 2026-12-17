<!--
  Direct XHR uploader. Same event contract the pages already rely on:
  before-upload({file,fileList}) may return false; finish/error receive {file,event} with the XHR as event.target.
  Slot `default` gets { open }. With `list="none"` render the queue yourself via <SUploadList>.
-->
<template>
  <div class="s-upload"><input ref="input" type="file" class="sr-only" tabindex="-1" aria-hidden="true" :accept="accept" :multiple="multiple && max !== 1" @change="onPick"><slot :open="open"><button type="button" class="s-upload-drop" :class="{ 'is-over': over }" :disabled="disabled || full" @click="open" @dragover.prevent="over = true" @dragleave="over = false" @drop.prevent="onDrop"><i-ph-image-square-duotone /><span>{{ label || t('common.upload') }}</span></button></slot><SUploadList v-if="list !== 'none'" :files="files" :card="list === 'card'" :disabled="disabled" @remove="remove" /></div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import SUploadList from './SUploadList.vue';
import type { UploadFileInfo } from './types';
type Files = UploadFileInfo[];
const props = withDefaults(defineProps<{
  action?: string; headers?: Record<string, string>; data?: Record<string, string>; fileList?: Files; max?: number; multiple?: boolean; accept?: string; disabled?: boolean; list?: 'none' | 'card' | 'rows'; label?: string;
  onBeforeUpload?: (options: { file: UploadFileInfo; fileList: Files }) => unknown; onFinish?: (options: { file: UploadFileInfo; event: ProgressEvent }) => unknown; onError?: (options: { file: UploadFileInfo; event: ProgressEvent }) => unknown; onRemove?: (options: { file: UploadFileInfo; fileList: Files }) => unknown;
}>(), { action: '', headers: undefined, data: undefined, fileList: undefined, max: undefined, accept: undefined, list: 'none', label: '', onBeforeUpload: undefined, onFinish: undefined, onError: undefined, onRemove: undefined });
const emit = defineEmits<{ 'update:fileList': [files: Files] }>();
const { t } = useI18n();
const input = ref<HTMLInputElement | null>(null); const over = ref(false);
const files = ref<Files>(props.fileList ?? []);
const requests = new Map<string, XMLHttpRequest>();
const full = computed(() => props.max !== undefined && files.value.length >= props.max);
watch(() => props.fileList, (next) => { if (next) files.value = next; });
function commit(next: Files) { files.value = next; emit('update:fileList', next); }
const patch = (id: string, change: Partial<UploadFileInfo>) => commit(files.value.map((file) => (file.id === id ? { ...file, ...change } : file)));
function open() { if (!props.disabled && !full.value) input.value?.click(); }
async function add(picked: File[]) {
  const room = props.max === undefined ? picked.length : Math.max(0, props.max - files.value.length);
  for (const raw of picked.slice(0, room)) {
    const info: UploadFileInfo = { id: `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`, name: raw.name, status: 'pending', percentage: 0, file: raw, type: raw.type, thumbnailUrl: raw.type.startsWith('image/') ? URL.createObjectURL(raw) : null };
    const allowed = await Promise.resolve(props.onBeforeUpload?.({ file: info, fileList: [...files.value, info] })).catch(() => false);
    if (allowed === false) { if (info.thumbnailUrl) URL.revokeObjectURL(info.thumbnailUrl); continue; }
    commit([...files.value, info]); if (props.action) send(info);
  }
}
function send(info: UploadFileInfo) {
  const xhr = new XMLHttpRequest(); requests.set(info.id, xhr); const body = new FormData();
  for (const [key, value] of Object.entries(props.data ?? {})) body.append(key, value);
  body.append('file', info.file as File, info.name);
  const current = () => files.value.find((file) => file.id === info.id) ?? info;
  xhr.upload.onprogress = (event) => { if (event.lengthComputable) patch(info.id, { percentage: Math.round(event.loaded / event.total * 100) }); };
  const fail = (event: ProgressEvent) => { requests.delete(info.id); patch(info.id, { status: 'error' }); props.onError?.({ file: current(), event }); };
  xhr.onload = (event) => { if (xhr.status < 200 || xhr.status >= 300) { fail(event); return; } requests.delete(info.id); const result = props.onFinish?.({ file: { ...current(), status: 'finished', percentage: 100 }, event }) as UploadFileInfo | undefined; patch(info.id, { percentage: 100, status: 'finished', ...(result && typeof result === 'object' ? result : {}) }); };
  xhr.onerror = fail; xhr.open('POST', props.action); for (const [key, value] of Object.entries(props.headers ?? {})) xhr.setRequestHeader(key, value);
  xhr.send(body); patch(info.id, { status: 'uploading' });
}
async function remove(file: UploadFileInfo) { const rest = files.value.filter((item) => item.id !== file.id); if (await Promise.resolve(props.onRemove?.({ file: { ...file, status: 'removed' }, fileList: files.value })) === false) return; requests.get(file.id)?.abort(); requests.delete(file.id); if (file.thumbnailUrl?.startsWith('blob:')) URL.revokeObjectURL(file.thumbnailUrl); commit(files.value.filter((item) => item.id !== file.id && rest.some((r) => r.id === item.id))); }
function onPick(event: Event) { const node = event.target as HTMLInputElement; const picked = [...(node.files ?? [])]; node.value = ''; void add(picked); }
function onDrop(event: DragEvent) { over.value = false; if (!props.disabled) void add([...(event.dataTransfer?.files ?? [])]); }
function clear() { requests.forEach((xhr) => xhr.abort()); requests.clear(); commit([]); }
defineExpose({ open, clear, add, remove });
</script>
<style>.s-upload-drop { display: grid; place-items: center; gap: 6px; width: 100%; min-height: 108px; padding: 16px; border-radius: var(--r-md); border: 0; color: var(--label); background: var(--mint-200); font: 500 0.875rem / 1.4 var(--font); transition: background-color var(--t-fast) ease, transform 380ms var(--spring); } .s-upload-drop svg { font-size: 30px; } .s-upload-drop:hover:not(:disabled), .s-upload-drop.is-over { background: var(--accent); } .s-upload-drop.is-over { transform: scale(1.015); } .s-upload-drop:disabled { opacity: 0.5; } .s-upload > .s-uploads { margin-top: 10px; }</style>
