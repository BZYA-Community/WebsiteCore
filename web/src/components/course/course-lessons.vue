<template>
<section class="lesson-section" :aria-label="t('courseEditor.directory')">
    <div v-if="!canView" class="lesson-access">
      <p>{{ accessMessage }}</p>
      <SButton v-if="!storeUser.userLogined" variant="prominent" @click="signIn">{{ t('course.action.login') }}</SButton>
      <SButton v-else-if="!storeUser.userInfo.contact_verified" variant="prominent" :to="{ name: 'setting' }">{{ t('courseEditor.verifyContact') }}</SButton>
    </div>
    <template v-else>
      <div class="lesson-heading">
        <span>{{ t('courseEditor.lessonCount', { count: lessons.length }) }}</span>
        <SButton v-if="canManage" size="sm" variant="tinted" :disabled="busy" @click="editLesson()"><template #icon><i-ph-plus-bold /></template>{{ t('course.lesson.create') }}</SButton>
      </div>
      <div v-if="loading && !lessons.length" class="lesson-status" role="status"><span class="sr-only">{{ t('courseEditor.loading') }}</span><SSkeleton v-for="n in 3" :key="n" :height="64" /></div>
      <div v-else-if="loadFailed" class="lesson-status" role="alert">
        <p>{{ t('courseEditor.loadFailed') }}</p>
        <SButton size="sm" @click="loadLessons">{{ t('courseEditor.retry') }}</SButton>
      </div>
      <p v-else-if="!lessons.length" class="lesson-status">{{ canManage ? t('courseEditor.emptyManaged') : t('course.lesson.empty') }}</p>
      <ol v-else class="lesson-list">
        <li v-for="(lesson, index) in lessons" :key="lesson.id" class="lesson-row">
          <router-link class="lesson-link" :to="{ name: 'course', query: { id: course.id, lesson: lesson.id } }">
            <span class="lesson-number num" aria-hidden="true">{{ index + 1 }}</span>
            <span class="lesson-description">
              <span class="lesson-title">{{ lesson.title }}</span>
              <span class="lesson-meta">{{ lesson.attachments.some(isVideo) ? t('courseEditor.videoLesson') : t('courseEditor.readingLesson') }}</span>
            </span>
            <span class="lesson-watch"><i-ph-play-fill v-if="lesson.attachments.some(isVideo)" aria-hidden="true" /><i-ph-book-open-text-fill v-else aria-hidden="true" /><span class="sr-only">{{ t('courseEditor.startLesson') }}</span></span>
          </router-link>
          <div v-if="canManage" class="lesson-controls">
            <SButton icon variant="plain" tone="neutral" :disabled="busy" :aria-label="t('courseEditor.editNamedLesson', { title: lesson.title })" @click="editLesson(lesson)"><i-ph-pencil-simple-bold /></SButton>
            <SConfirm :positive-text="t('common.delete')" :negative-text="t('common.cancel')" @positive-click="removeLesson(lesson)">
              <template #trigger><SButton icon variant="plain" tone="danger" :disabled="busy" :aria-label="t('courseEditor.deleteNamedLesson', { title: lesson.title })"><i-ph-trash-bold /></SButton></template>
              {{ t('course.lesson.deleteConfirm', { title: lesson.title }) }}
            </SConfirm>
          </div>
        </li>
      </ol>
    </template>

    <SSheet v-model:show="editor" class="course-lesson-editor" :title="draft.id ? t('course.lesson.edit') : t('course.lesson.create')" :width="680" :closable="!busy" :mask-closable="!busy">
      <SForm :id="formId" @submit.prevent="saveLesson">
        <fieldset class="editor-section video-section">
          <legend>{{ t('courseEditor.lessonVideo') }}</legend>
          <div v-if="primaryVideo" class="editor-file">
            <span class="editor-file-icon" aria-hidden="true"><i-ph-film-strip-duotone /></span>
            <div class="material-name"><SInput v-model:value="primaryVideo.name" size="sm" :input-props="{ 'aria-label': t('courseEditor.videoName') }" :maxlength="255" :disabled="busy" /><span class="file-size num">{{ formatSize(primaryVideo.file_size) }}</span></div>
            <div class="editor-file-actions">
              <SButton v-if="canUpload" size="sm" :loading="uploading && uploadTarget === 'video'" :disabled="busy" @click="chooseFiles('video')">{{ t('courseEditor.replaceVideo') }}</SButton>
              <SButton size="sm" variant="plain" tone="danger" :disabled="busy" @click="removeFile(primaryVideo)">{{ t('courseEditor.removeVideo') }}</SButton>
            </div>
          </div>
          <button v-else-if="canUpload && !uploading" type="button" class="s-upload-drop video-empty" :disabled="busy" @click="chooseFiles('video')"><i-ph-film-strip-duotone aria-hidden="true" /><span>{{ t('courseEditor.uploadVideo') }}</span></button>
          <p v-else-if="!uploading || uploadTarget !== 'video'" class="editor-help">{{ t('courseEditor.noVideo') }}</p>
          <div v-if="uploading && uploadTarget === 'video'" class="upload-progress" role="status" aria-live="polite">
            <div><b class="truncate">{{ t('courseEditor.uploading', { name: uploadingName }) }}</b><span class="num">{{ uploadProgress }}%</span></div>
            <SProgress :value="uploadProgress" :label="t('courseEditor.uploading', { name: uploadingName })" />
            <SButton size="sm" variant="gray" @click="controller?.abort()">{{ t('courseEditor.cancelUpload') }}</SButton>
          </div>
          <p class="editor-help">{{ t('courseEditor.videoHelp', { limit: formatSize(uploadLimits.course_resource_max_bytes) }) }}</p>
        </fieldset>

        <SField :label="t('course.lesson.name')" required><SInput v-model:value="draft.title" :input-props="{ 'aria-label': t('course.lesson.name') }" :placeholder="t('courseEditor.titlePlaceholder')" :maxlength="128" :disabled="busy" /></SField>
        <SField :label="t('course.lesson.intro')"><SInput v-model:value="draft.intro" :input-props="{ 'aria-label': t('course.lesson.intro') }" :placeholder="t('courseEditor.introPlaceholder')" type="textarea" :autosize="{ minRows: 4, maxRows: 10 }" :maxlength="2000" :disabled="busy" /></SField>

        <fieldset class="editor-section materials-section">
          <legend>{{ t('courseEditor.materials') }}</legend>
          <p class="editor-help">{{ t('courseEditor.materialsHelp') }}</p>
          <div v-for="file in materials" :key="file.attachment_id" class="editor-file material-row">
            <span class="editor-file-icon" aria-hidden="true"><i-ph-film-strip-duotone v-if="isVideo(file)" /><i-ph-file-text-duotone v-else /></span>
            <div class="material-name"><SInput v-model:value="file.name" size="sm" :input-props="{ 'aria-label': t('course.lesson.fileName') }" :maxlength="255" :disabled="busy" /><span class="file-size num">{{ formatSize(file.file_size) }}</span></div>
            <div class="editor-file-actions">
              <SButton v-if="isVideo(file)" size="sm" :disabled="busy" @click="setPrimaryVideo(file)">{{ t('courseEditor.useAsVideo') }}</SButton>
              <SButton size="sm" variant="plain" tone="danger" :disabled="busy" :aria-label="t('courseEditor.removeNamedFile', { name: file.name })" @click="removeFile(file)">{{ t('courseEditor.removeFile') }}</SButton>
            </div>
          </div>
          <p v-if="!materials.length" class="empty-materials">{{ t('courseEditor.noMaterials') }}</p>
          <div v-if="uploading && uploadTarget !== 'video'" class="upload-progress" role="status" aria-live="polite">
            <div><b class="truncate">{{ t('courseEditor.uploading', { name: uploadingName }) }}</b><span class="num">{{ uploadProgress }}%</span></div>
            <SProgress :value="uploadProgress" :label="t('courseEditor.uploading', { name: uploadingName })" />
            <SButton size="sm" variant="gray" @click="controller?.abort()">{{ t('courseEditor.cancelUpload') }}</SButton>
          </div>
          <div v-if="canUpload" class="material-upload-actions">
            <SButton size="sm" variant="tinted" :disabled="busy" @click="chooseFiles('attachment')">{{ t('courseEditor.uploadMaterial', { limit: formatSize(uploadLimits.course_attachment_max_bytes) }) }}</SButton>
            <SButton size="sm" variant="plain" :disabled="busy" @click="chooseFiles('resource')">{{ t('courseEditor.uploadResource', { limit: formatSize(uploadLimits.course_resource_max_bytes) }) }}</SButton>
          </div>
          <p v-else class="editor-help">{{ t('courseEditor.uploadPermission') }}</p>
        </fieldset>
        <input ref="videoPicker" type="file" accept="video/*" hidden @change="uploadFiles($event, 'video')">
        <input ref="materialPicker" type="file" multiple hidden @change="uploadFiles($event, materialKind)">
        <SField class="lesson-order" :label="t('courseEditor.order')" :hint="t('courseEditor.orderHelp')"><SNumber v-model:value="draft.sort" :min="0" :precision="0" :disabled="busy" :aria-label="t('course.list.sortOrder')" /></SField>
      </SForm>
      <template #footer>
        <SNotice v-if="error" tone="red" class="editor-error">{{ error }}</SNotice>
        <p class="editor-publish">{{ t('courseEditor.publishHelp') }}</p>
        <SButton :disabled="busy" @click="editor = false">{{ t('common.cancel') }}</SButton>
        <SButton type="submit" :form="formId" variant="prominent" :loading="saving" :disabled="uploading || deleting">{{ t('courseEditor.saveLesson') }}</SButton>
      </template>
    </SSheet>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreUser } from '@/store/user';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { hasUnsafeTextFormat, nameInputError } from '@/utils/text-input';
import { getCourseLessons, createCourseLesson, updateCourseLesson, deleteCourseLesson, uploadCourseFile, type CourseItem, type CourseLesson, type UploadedCourseFile } from '@/api/course';

const props = withDefaults(defineProps<{ course: CourseItem; managing?: boolean }>(), { managing: false });
const emit = defineEmits<{ changed: [] }>();
const { t } = useI18n();
const storeUser = useStoreUser();
const storeMain = useStoreMain();
const storeProfile = useStoreProfile();
const uploadLimits = computed(() => storeProfile.profile.uploadLimits);
const canView = computed(() => storeUser.hasPermission('course.view'));
const canManage = computed(() => props.managing && (storeUser.hasPermission('course.manage') || (storeUser.hasPermission('course.manage_own') && props.course.teacher_id === storeUser.userInfo.id)));
const canUpload = computed(() => canManage.value && storeUser.hasPermission('course.upload'));
const accessMessage = computed(() => !storeUser.userLogined ? t('courseEditor.signInHelp') : !storeUser.userInfo.contact_verified ? t('courseEditor.verifyHelp') : t('courseEditor.accessHelp'));
function signIn() { storeMain.triggerAuthKey('signin'); storeMain.triggerAuth(true); }

const lessons = ref<CourseLesson[]>([]);
const loading = ref(false);
const loadFailed = ref(false);
let loadRevision = 0;
async function loadLessons() {
  const revision = ++loadRevision;
  if (!canView.value) { lessons.value = []; loading.value = false; return; }
  loading.value = true; loadFailed.value = false;
  try {
    const result = await getCourseLessons(props.course.id);
    if (revision === loadRevision) lessons.value = result.lessons || [];
  } catch { if (revision === loadRevision) loadFailed.value = true; }
  finally { if (revision === loadRevision) loading.value = false; }
}
watch([() => props.course.id, canView], () => { lessons.value = []; void loadLessons(); }, { immediate: true });

const formatSize = (size: number) => size >= 1024 ** 3 ? `${(size / 1024 ** 3).toFixed(1)} GB` : size >= 1024 ** 2 ? `${(size / 1024 ** 2).toFixed(1)} MB` : size >= 1024 ? `${(size / 1024).toFixed(1)} KB` : `${size} B`;
const isVideo = (file: UploadedCourseFile) => file.mime_type.startsWith('video/');
const editor = ref(false);
// Several courses can be listed at once; the footer button needs to find its own form.
const formId = computed(() => `lesson-form-${props.course.id}`);
const saving = ref(false);
const uploading = ref(false);
const deleting = ref(false);
const busy = computed(() => saving.value || uploading.value || deleting.value);
const error = ref('');
const draft = reactive({ id: 0, title: '', intro: '', sort: 0, attachments: [] as UploadedCourseFile[] });
const primaryVideo = computed(() => draft.attachments.find(isVideo));
const materials = computed(() => draft.attachments.filter((file) => file !== primaryVideo.value));
function editLesson(lesson?: CourseLesson) {
  if (!canManage.value || busy.value) return;
  Object.assign(draft, { id: lesson?.id || 0, title: lesson?.title || '', intro: lesson?.intro || '', sort: lesson?.sort ?? (lessons.value.length ? Math.max(...lessons.value.map((item) => item.sort)) + 1 : 0), attachments: (lesson?.attachments || []).map((file) => ({ ...file })) });
  error.value = ''; editor.value = true;
}
async function saveLesson() {
  if (!canManage.value || busy.value) return;
  const textError = nameInputError(draft.title)
    || draft.attachments.map(file => nameInputError(file.name)).find(Boolean)
    || (hasUnsafeTextFormat(draft.intro) ? 'errors.codes.E30029' : undefined);
  if (textError) { error.value = t(textError); return; }
  saving.value = true; error.value = '';
  try {
    const data = { course_id: props.course.id, title: draft.title.trim(), intro: draft.intro, sort: draft.sort || 0, attachments: draft.attachments.map((file) => ({ attachment_id: file.attachment_id, name: file.name.trim(), kind: file.kind })) };
    if (draft.id) await updateCourseLesson({ ...data, id: draft.id }); else await createCourseLesson(data);
    editor.value = false; await loadLessons(); emit('changed'); window.$message.success(t('common.operationSuccess'));
  } catch { error.value = t('course.lesson.saveFailed'); }
  finally { saving.value = false; }
}
async function removeLesson(lesson: CourseLesson) {
  if (!canManage.value || busy.value) return false;
  deleting.value = true;
  try { await deleteCourseLesson(lesson.id); await loadLessons(); emit('changed'); window.$message.success(t('course.deleteSuccess')); }
  catch { return false; }
  finally { deleting.value = false; }
}
function removeFile(file: UploadedCourseFile) {
  if (busy.value) return;
  const index = draft.attachments.indexOf(file);
  if (index >= 0) draft.attachments.splice(index, 1);
}
function setPrimaryVideo(file: UploadedCourseFile) {
  if (busy.value || !isVideo(file)) return;
  removeFile(file); draft.attachments.unshift(file);
}

type UploadTarget = 'video' | 'attachment' | 'resource';
const videoPicker = ref<HTMLInputElement>();
const materialPicker = ref<HTMLInputElement>();
const materialKind = ref<'attachment' | 'resource'>('attachment');
const uploadTarget = ref<UploadTarget>('video');
const uploadingName = ref('');
const uploadProgress = ref(0);
let controller: AbortController | undefined;
function chooseFiles(target: UploadTarget) {
  if (!canUpload.value || busy.value) return;
  if (target === 'video') videoPicker.value?.click();
  else { materialKind.value = target; materialPicker.value?.click(); }
}
async function uploadFiles(event: Event, target: UploadTarget) {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files || []); input.value = '';
  if (!files.length || !canUpload.value || busy.value) return;
  const kind = target === 'attachment' ? 'attachment' : 'resource';
  const limit = kind === 'resource' ? uploadLimits.value.course_resource_max_bytes : uploadLimits.value.course_attachment_max_bytes;
  if (files.some((file) => file.size === 0 || file.size > limit)) { error.value = t('course.lesson.sizeError', { limit: formatSize(limit) }); return; }
  if (target === 'video' && (files.length !== 1 || !files[0].type.startsWith('video/'))) { error.value = t('courseEditor.videoOnly'); return; }
  uploadTarget.value = target; uploading.value = true; error.value = '';
  const uploadController = new AbortController(); controller = uploadController;
  try {
    for (const file of files) {
      uploadingName.value = file.name; uploadProgress.value = 0;
      const uploaded = await uploadCourseFile(file, kind, uploadController.signal, (progress) => { uploadProgress.value = progress; });
      if (uploadController.signal.aborted) break;
      if (target === 'video') {
        if (!isVideo(uploaded)) throw new Error(t('courseEditor.videoOnly'));
        const previous = draft.attachments.findIndex(isVideo);
        if (previous >= 0) draft.attachments.splice(previous, 1, uploaded);
        else draft.attachments.unshift(uploaded);
      } else draft.attachments.push(uploaded);
    }
  } catch (failure) { if (!uploadController.signal.aborted) error.value = failure instanceof Error ? failure.message : t('course.upload.failed'); }
  finally { uploading.value = false; controller = undefined; }
}
watch([() => props.course.id, canManage], () => { controller?.abort(); editor.value = false; });
onBeforeUnmount(() => { loadRevision++; controller?.abort(); });
</script>

<style>
.lesson-section { min-width: 0; margin-top: 28px; } .lesson-heading { display: flex; align-items: center; justify-content: space-between; gap: 16px; min-height: 44px; font: 600 1rem / 1.5 var(--font); }
ol.lesson-list { border-top: 1px solid var(--label); } .lesson-row { display: flex; align-items: center; gap: 4px; border-bottom: 1px solid var(--line); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 460ms var(--ease-out), padding 460ms var(--ease-out); }
.lesson-link { display: flex; flex: 1; align-items: center; gap: 18px; min-width: 0; min-height: 68px; padding: 11px 0; color: var(--label); } .lesson-number, .lesson-title { font: 600 1.1875rem / 1.35 var(--font-display); letter-spacing: -0.015em; } .lesson-number { flex: none; min-width: 1.3em; }
.lesson-description { display: grid; flex: 1; min-width: 0; gap: 2px; } .lesson-meta { color: var(--label-2); font: 500 0.9375rem / 1.4 var(--font); } .lesson-watch { flex: none; font-size: 18px; transition: transform 460ms var(--ease-out); }
@media (hover: hover) { .lesson-row:hover { padding-inline: 16px; background-size: 100% 100%; } .lesson-row:hover .lesson-watch { transform: scale(1.25); } } .lesson-controls { display: flex; flex: none; margin-left: 12px; }
.lesson-status { display: grid; gap: 12px; justify-items: start; padding: 16px 0; border-top: 1px solid var(--line); color: var(--label-2); }
.lesson-access { display: flex; flex-wrap: wrap; align-items: center; gap: 16px 24px; padding: 20px 24px; background: var(--accent); } .lesson-access p { flex: 1 1 200px; min-width: 0; font: 650 1.1875rem / 1.45 var(--font-display); letter-spacing: -0.015em; }

/* Editor: sections divided by lines, files as rows. */
.course-lesson-editor .s-form { gap: 32px; } .editor-section { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; min-width: 0; margin: 0; padding: 0; border: 0; } .editor-section legend { width: 100%; margin: 0 0 4px; padding: 14px 0 0; border-top: 1px solid var(--label); font: var(--text-title-3); } .editor-help, .empty-materials { margin: 0; color: var(--label-3); font: var(--text-subhead); }
.editor-file { display: flex; align-items: flex-start; gap: 14px; padding: 6px 0 14px; border-bottom: 1px solid var(--line); } .editor-file-icon { flex: none; padding-top: 10px; font-size: 24px; } .material-name { display: grid; flex: 1; min-width: 0; gap: 6px; } .file-size { color: var(--label-3); font: var(--text-footnote); } .editor-file-actions { display: flex; flex: none; align-items: center; gap: 4px; min-height: 44px; } .material-upload-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.s-upload-drop.video-empty { display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; width: 100%; min-height: 128px; padding: 16px 20px; border: 0; color: var(--label); background: linear-gradient(var(--accent-strong), var(--accent-strong)) 0 100% / 100% 0% no-repeat var(--accent); text-align: start; font: 700 1.5rem / 1.2 var(--font-display); letter-spacing: -0.025em; transition: background-size 520ms var(--ease-out); } .video-empty > svg { order: 1; flex: none; font-size: 32px; } @media (hover: hover) { .s-upload-drop.video-empty:hover:not(:disabled) { background-size: 100% 100%; } }
.upload-progress { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 12px 16px; padding: 18px 20px; background: var(--accent); } .upload-progress > div:first-child { display: flex; align-items: flex-end; grid-column: 1 / -1; justify-content: space-between; gap: 16px; min-width: 0; } .upload-progress b { font-weight: 600; } .upload-progress .num { flex: none; font: 750 1.75rem / 1 var(--font-display); letter-spacing: -0.04em; }
.editor-error { flex: 1 0 100%; } .editor-publish { flex: 1 1 200px; align-self: center; color: var(--label-3); font: var(--text-footnote); }
@media (max-width: 600px) { .editor-file { flex-wrap: wrap; } .editor-file-actions { width: 100%; min-height: 0; padding-left: 38px; } .editor-publish { flex-basis: 100%; } .lesson-controls { margin-left: 4px; } .lesson-number { min-width: 1em; } .lesson-link { gap: 12px; } }
</style>
