<!-- Fields shared by "publish" and "edit". The page owns the draft, uploads and submission. -->
<template>
  <form :id="formId" class="project-form" novalidate @submit.prevent="emit('submit')">
    <SField :label="t(generic ? 'project.linkLabel' : 'project.repository')" :error="linkError" :hint="repository ? '' : t(generic ? 'project.linkHint' : 'project.repositoryHint')" required>
      <SInput
        v-model:value="url" size="lg" :placeholder="generic ? 'https://' : t('project.repositoryPlaceholder')" :aria-label="t(generic ? 'project.linkLabel' : 'project.repository')" :input-props="{ inputmode: 'url', autocapitalize: 'off', autocorrect: 'off', spellcheck: false }" :disabled="submitting" :invalid="!!linkError"
        @paste="onPaste" @focusout="url.trim() && emit('validate')"
      >
        <template #prefix><i-ph-link-simple-bold v-if="generic" /><i-ph-git-branch-bold v-else /></template>
        <template v-if="canPaste && !url" #suffix><SButton size="sm" variant="tinted" :disabled="submitting" @click="pasteFromClipboard">{{ t('project.paste') }}</SButton></template>
      </SInput>
    </SField>
    <Transition name="expand"><div v-if="repository"><github-repository-card :key="repository.url" class="project-form-repo" :repository="repository" preview /></div></Transition>

    <component :is="edit ? 'div' : SDisclosure" class="project-form-more" :title="edit ? undefined : t('project.optionalDetails')">
      <div class="project-form-fields">
        <SField :label="t('project.titleLabel')" :required="edit && !repository" :hint="repository ? t('project.titleHint', { name: repository.name }) : ''"><SInput v-model:value="title" class="project-form-title" :maxlength="titleMax" show-count :disabled="submitting" :placeholder="t('project.titlePlaceholder')" :aria-label="t('project.titleLabel')" /></SField>
        <SField :label="t('project.imagesLabel')" :hint="t('project.imagesHelp')">
          <SUpload
            ref="upload" class="project-form-images" :class="{ 'has-files': fileList.length }" :file-list="fileList" list="card" :label="t('project.uploadImage')" multiple accept="image/webp,image/png,image/jpeg,image/gif" :action="uploadAction" :headers="uploadHeaders" :data="{ type: 'public/image' }" :max="6" :disabled="submitting"
            :on-before-upload="onBeforeUpload" :on-finish="onFinish" :on-error="onError" :on-remove="onRemove" @update:file-list="emit('update:fileList', $event)"
          />
          <div class="url-input-row"><SInput v-model:value="imageUrl" :disabled="submitting" type="url" :placeholder="t('project.imageUrlPlaceholder')" :aria-label="t('project.imageUrlPlaceholder')" @keydown.enter.prevent="emit('addImage')" /><SButton size="lg" :disabled="submitting || !imageUrl.trim()" @click="emit('addImage')">{{ t('project.addImageUrl') }}</SButton></div>
        </SField>
        <SField :label="t('project.tagsLabel')" :hint="t('project.tagsHelp')">
          <div class="tags-select"><STagInput :value="tags" :disabled="submitting" :placeholder="t('project.tagsPlaceholder')" :aria-label="t('project.tagsLabel')" @update:value="emit('updateTags', $event)" /></div>
          <div class="project-form-presets"><button v-for="tag in presets" :key="tag" type="button" :disabled="submitting" :aria-pressed="tags.includes(tag)" @click="toggle(tag)"><span>{{ tag }}</span></button></div>
        </SField>
        <SField :label="t('project.introLabel')">
          <md-editor :id="`${formId}-intro`" v-model="intro" class="project-markdown-editor" :theme="editorTheme" :language="locale === 'en' ? 'en-US' : 'zh-CN'" :preview="false" :max-length="introMax" :disabled="submitting" :placeholder="t('project.introPlaceholder')" :toolbars-exclude="markdownToolbarsExclude" no-mermaid no-echarts no-html />
        </SField>
      </div>
    </component>
  </form>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { MdEditor } from 'md-editor-v3';
import type { ToolbarNames } from 'md-editor-v3';
import 'md-editor-v3/lib/style.css';
import GithubRepositoryCard from '@/components/github-repository-card.vue';
import { useStoreMain } from '@/store/main';
import type { UploadFileInfo, UploadInst, UploadOnFinish } from '@/ui';
import SDisclosure from '@/ui/SDisclosure.vue';
import { parseProjectRepository, type ProjectRepository } from '@/utils/github-repository';
import { mdTheme } from '@/utils/markdown';
import { findRepository } from './find-repository';

const props = defineProps<{
  formId: string;
  edit?: boolean;
  /** an older project that links to a plain website instead of a repository */
  generic?: boolean;
  repository?: ProjectRepository;
  linkError: string;
  tags: string[];
  presets: string[];
  fileList: UploadFileInfo[];
  submitting: boolean;
  titleMax: number;
  introMax: number;
  uploadAction: string;
  uploadHeaders: Record<string, string>;
  onBeforeUpload: (options: { file: UploadFileInfo }) => unknown;
  onFinish: UploadOnFinish;
  onError: () => void;
  onRemove: (options: { file: UploadFileInfo }) => boolean;
}>();
const emit = defineEmits<{ submit: []; validate: []; addImage: []; updateTags: [tags: string[]]; 'update:fileList': [files: UploadFileInfo[]] }>();
const url = defineModel<string>('url', { required: true });
const title = defineModel<string>('title', { required: true });
const intro = defineModel<string>('intro', { required: true });
const imageUrl = defineModel<string>('imageUrl', { required: true });
const { t, locale } = useI18n();
const storeMain = useStoreMain();
const editorTheme = computed(() => mdTheme(storeMain.theme));
const markdownToolbarsExclude: ToolbarNames[] = ['mermaid', 'katex', 'image', 'github', 'htmlPreview', 'fullscreen', 'pageFullscreen', 'save', 'previewOnly', 'catalog'];
const upload = ref<UploadInst>();

/* Anything containing a repository address works: a deep link, an SSH remote, a chat message. */
const canPaste = !!navigator.clipboard?.readText;
function accept(text: string) {
  const found = findRepository(text);
  if (!found || !parseProjectRepository(found)) return false;
  url.value = found;
  return true;
}
function onPaste(event: ClipboardEvent) {
  if (accept(event.clipboardData?.getData('text') ?? '')) event.preventDefault();
}
async function pasteFromClipboard() {
  try {
    const text = await navigator.clipboard.readText();
    if (!accept(text)) { url.value = text.trim().slice(0, 230); emit('validate'); }
  } catch {
    window.$message.info(t('project.pasteDenied'));
  }
}
function toggle(tag: string) {
  emit('updateTags', props.tags.includes(tag) ? props.tags.filter((item) => item !== tag) : [...props.tags, tag]);
}
defineExpose({ open: () => upload.value?.open(), clear: () => upload.value?.clear() });
</script>
<style>
.project-form, .project-form-fields { display: grid; grid-template-columns: minmax(0, 1fr); gap: 28px; } .project-form-fields { gap: 36px; padding-top: 8px; } .project-form > .expand-enter-active, .project-form > .expand-leave-active { margin-bottom: 0; }
.project-form .s-field-label { margin-bottom: 4px; } .s-input:has(> .project-form-title) { min-height: 68px; } .s-input > .project-form-title { font: 750 clamp(1.5rem, 1.2rem + 1vw, 2rem) / 1.2 var(--font-display); letter-spacing: -0.03em; }
.project-form-images { display: grid; grid-template-columns: minmax(0, 1fr); margin-top: 6px; } .project-form-images .s-upload-drop { min-height: 132px; font: 600 1rem / 1.4 var(--font); } .project-form-images .s-uploads.is-card { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 6px; } .project-form-images .s-uploads.is-card li { aspect-ratio: 4 / 3; } .project-form-images .s-uploads.is-card li:first-child:not(:only-child) { grid-column: span 2; grid-row: span 2; } .project-form-images .s-uploads-x { width: 32px; height: 32px; } .project-form-images .s-uploads-x::after { content: ''; position: absolute; inset: -6px; } .project-form-images.has-files .s-upload-drop { min-height: 64px; grid-auto-flow: column; justify-content: center; } .project-form-images.has-files .s-upload-drop svg { font-size: 22px; }
.project-form .url-input-row { display: flex; align-items: end; gap: 16px; margin-top: 10px; } .project-form .url-input-row .s-btn { flex: none; }
/* Suggested tags are words; picking one raises the water under it. */
.project-form-presets { display: flex; flex-wrap: wrap; gap: 0 20px; margin-top: 8px; } .project-form-presets button { min-height: 44px; color: var(--label-2); font: 600 1rem / 1.3 var(--font); transition: color 160ms ease; } .project-form-presets button > span { padding: 2px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 320ms var(--ease-out); } .project-form-presets button:hover { color: var(--label); } .project-form-presets button[aria-pressed='true'] { color: var(--label); } .project-form-presets button[aria-pressed='true'] > span { background-size: 100% 100%; }
.project-form .project-markdown-editor { height: 320px; overflow: hidden; border: 0; border-block: 1px solid var(--line-strong); background: var(--surface); } .project-form .project-markdown-editor:focus-within { border-color: var(--label); } .project-form .md-editor-footer { border-color: var(--line); } .project-form :is(.cm-editor, .cm-scroller, .cm-content, .cm-line) { font-family: var(--font) !important; }
@media (pointer: coarse) { .project-form .md-editor-toolbar-wrapper, .project-form .md-editor-toolbar { height: auto; } .project-form .md-editor-toolbar-item { display: grid; place-items: center; min-width: 40px; height: 44px; margin: 0; } .project-form .md-editor-toolbar-item svg.md-editor-icon { width: 22px; height: 22px; } }
</style>
