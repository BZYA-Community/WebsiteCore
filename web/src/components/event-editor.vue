<!-- The form behind an event. Times are entered in the editor's own time zone. -->
<template>
  <SSheet :show="show" :title="t(event ? 'events.edit' : 'events.create')" :width="620" :mask-closable="false" :closable="!saving" @update:show="(open) => emit('update:show', open)">
    <form id="event-form" class="ev-form" @submit.prevent="save">
      <SField :label="t('events.form.kind')"><SSegmented v-model:value="draft.kind" variant="pills" :options="kinds" :label="t('events.form.kind')" /></SField>
      <SField :label="t('events.form.title')" required><SInput v-model:value="draft.title" size="lg" :maxlength="80" :input-props="{ 'aria-label': t('events.form.title') }" /></SField>
      <SField :label="t('events.form.summary')"><SInput v-model:value="draft.summary" size="lg" :maxlength="200" :input-props="{ 'aria-label': t('events.form.summary') }" /></SField>
      <div class="ev-form-two">
        <SField :label="t('events.form.starts')" required><input v-model="times.starts" type="datetime-local" required :aria-label="t('events.form.starts')" @change="follow"></SField>
        <SField :label="t('events.form.ends')" required><input v-model="times.ends" type="datetime-local" required :min="times.starts" :aria-label="t('events.form.ends')"></SField>
        <SField :label="t('events.form.until')"><input v-model="times.until" type="datetime-local" :max="times.ends" :aria-label="t('events.form.until')"></SField>
        <SField :label="t('events.form.capacity')"><SNumber v-model:value="draft.capacity" :min="0" :max="100000" :precision="0" :aria-label="t('events.form.capacity')" /></SField>
      </div>
      <SField :label="t('events.form.location')"><SInput v-model:value="draft.location" size="lg" :maxlength="120" :placeholder="t('events.form.locationHint')" :input-props="{ 'aria-label': t('events.form.location') }" /></SField>
      <SField :label="t('events.form.url')"><SInput v-model:value="draft.url" size="lg" type="url" :maxlength="500" placeholder="https://" :input-props="{ 'aria-label': t('events.form.url'), inputmode: 'url' }" /></SField>
      <SField :label="t('events.form.cover')">
        <div class="ev-form-cover"><img v-if="draft.cover" :src="draft.cover" alt=""><SUpload list="none" accept="image/png,image/jpeg,image/webp" :max="1" :action="gateway" :headers="{ Authorization: token }" :data="{ type: 'public/image' }" :file-list="files" @update:file-list="(list) => { files = list; }" @finish="uploaded" @error="uploadFailed"><template #default="{ open }"><SButton type="button" variant="gray" :loading="files.some((file) => file.status === 'uploading')" @click="pick(open)">{{ t(draft.cover ? 'events.form.replaceCover' : 'events.form.addCover') }}</SButton></template></SUpload><SButton v-if="draft.cover" type="button" variant="plain" tone="neutral" @click="draft.cover = ''">{{ t('common.delete') }}</SButton></div>
      </SField>
      <SField :label="t('events.form.body')" :hint="t('events.form.bodyHint')"><SInput v-model:value="draft.body" type="textarea" :maxlength="20000" :autosize="{ minRows: 6, maxRows: 18 }" :input-props="{ 'aria-label': t('events.form.body') }" /></SField>
    </form>
    <template #footer><SButton size="lg" :disabled="saving" @click="emit('update:show', false)">{{ t('common.cancel') }}</SButton><SButton size="lg" type="submit" form="event-form" variant="prominent" :loading="saving" :disabled="files.some((file) => file.status === 'uploading')">{{ t(event ? 'common.save' : 'events.publish') }}</SButton></template>
  </SSheet>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { EVENT_KINDS, saveEvent, type EventInput, type EventItem } from '@/api/events';
import { TOKEN_KEY } from '@/store/user';
import type { UploadFileInfo } from '@/ui';
import { fromField, toField } from '@/utils/event-time';

const props = defineProps<{ show: boolean; event?: EventItem }>();
const emit = defineEmits<{ 'update:show': [open: boolean]; saved: [event: EventItem] }>();
const { t } = useI18n();
const kinds = computed(() => EVENT_KINDS.map((kind) => ({ value: kind, label: t(`events.kind.${kind}`) })));
const draft = reactive<EventInput>({ id: 0, kind: 'talk', title: '', summary: '', body: '', cover: '', location: '', url: '', starts_on: 0, ends_on: 0, signup_until: 0, capacity: 0 });
const times = reactive({ starts: '', ends: '', until: '' });
watch(() => props.show, (open) => {
  const from = props.event;
  if (!open) return;
  if (from) for (const key of Object.keys(draft) as (keyof EventInput)[]) (draft as unknown as Record<string, unknown>)[key] = from[key];
  Object.assign(times, { starts: toField(from?.starts_on ?? 0), ends: toField(from?.ends_on ?? 0), until: toField(from?.signup_until ?? 0) });
}, { immediate: true });
// A new start without an end most likely lasts two hours.
function follow() { const start = fromField(times.starts); if (start && fromField(times.ends) <= start) times.ends = toField(start + 7200); }

const gateway = `${import.meta.env.VITE_HOST}/v1/attachment`;
const token = computed(() => `Bearer ${localStorage.getItem(TOKEN_KEY)}`);
const files = ref<UploadFileInfo[]>([]);
const pick = (open: () => void) => { files.value = []; setTimeout(open); };
const uploadFailed = () => window.$message.error(t('compose.uploadFailed'));
function uploaded({ file, event }: { file: UploadFileInfo; event?: ProgressEvent | Event }) {
  try {
    const answer = JSON.parse((event?.target as XMLHttpRequest).response);
    if (answer.code !== 0) throw new Error(answer.msg);
    draft.cover = answer.data.content;
  } catch { uploadFailed(); }
  return file;
}
const saving = ref(false);
async function save() {
  if (saving.value) return;
  Object.assign(draft, { starts_on: fromField(times.starts), ends_on: fromField(times.ends), signup_until: fromField(times.until), capacity: draft.capacity || 0 });
  if (!draft.title.trim()) return window.$message.warning(t('events.form.needTitle'));
  if (!draft.starts_on || draft.ends_on < draft.starts_on || draft.signup_until > draft.ends_on) return window.$message.warning(t('events.form.needTime'));
  saving.value = true;
  try { const { item } = await saveEvent({ ...draft }); emit('update:show', false); emit('saved', item); } catch { /* the request layer has said why */ } finally { saving.value = false; }
}
</script>

<style>
.ev-form { display: grid; grid-template-columns: minmax(0, 1fr); gap: 22px; } .ev-form-two { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 22px 24px; } .ev-form input[type='datetime-local'] { width: 100%; min-height: var(--control-lg); border: 0; border-bottom: 1px solid var(--line-strong); border-radius: 0; outline: 0; color: var(--label); background: none; font: 500 1rem / 1.4 var(--font); } .ev-form input[type='datetime-local']:focus { border-color: var(--label); } .ev-form-cover { display: flex; align-items: center; gap: 14px; } .ev-form-cover img { width: 120px; aspect-ratio: 4 / 3; object-fit: cover; }
@media (max-width: 560px) { .ev-form-two { grid-template-columns: minmax(0, 1fr); } }
</style>
