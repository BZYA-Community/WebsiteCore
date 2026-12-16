<template>
  <SPage class="columns-page col-write" :large="false" back :back-to="backTo" :back-label="t('columns.back')" :title="id ? t(kind === 'article' ? 'columns.editArticle' : 'columns.editCollection') : t(kind === 'article' ? 'columns.newArticle' : 'columns.newCollection')">
    <template v-if="!loading && !error" #toolbar>
      <SConfirm v-if="!pending && canPublish" :positive-text="t('columns.discardLocal')" @positive-click="discard"><template #trigger><SButton icon size="lg" variant="plain" :disabled="saving" :aria-label="t('columns.discardLocal')"><i-ph-trash /></SButton></template>{{ t('columns.confirmDiscard') }}</SConfirm>
      <SButton v-if="pending && canPublish" key="withdraw" size="lg" variant="tinted" :loading="saving" @click="withdraw">{{ t('columns.withdraw') }}</SButton>
      <SButton v-if="!pending && canPublish && !row?.blocked" key="submit" size="lg" variant="prominent" :loading="saving" :disabled="loading || uploading || !!draftConflict || !valid" @click="submit">{{ t('columns.submit') }}</SButton>
    </template>
    <section class="column-editor-wrap">
      <div v-if="loading" class="col-wait" aria-busy="true"><SSkeleton width="64%" :height="84" /><SSkeleton v-for="n in 6" :key="n" :height="16" :width="`${100 - n * 8}%`" /></div>
      <SEmpty v-else-if="error" :title="t('columns.listFailedTitle')" :description="t('columns.loadFailed')"><template #action><SButton variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SEmpty>
      <template v-else>
        <div v-if="!canPublish || pending || row?.submission?.reason || draftConflict || storageError || sourceId" class="write-notes">
          <SNotice v-if="!canPublish" tone="blue">{{ t('identity.accessDenied') }}</SNotice>
          <SNotice v-if="pending" tone="orange">{{ t('columns.pendingHint') }}</SNotice>
          <SNotice v-if="row?.submission?.reason" :tone="row.submission.audit_status === 2 ? 'red' : 'blue'" :title="t('columns.reviewNote')"><span class="write-reason">{{ row.submission.reason }}</span></SNotice>
          <SNotice v-if="draftConflict" tone="orange">{{ t('columns.draftConflict') }}<div class="row wrap write-choice"><SButton size="sm" variant="tinted" @click="restoreConflict">{{ t('columns.restoreLocal') }}</SButton><SButton size="sm" @click="discard">{{ t('columns.discardLocal') }}</SButton></div></SNotice>
          <SNotice v-if="storageError" tone="orange">{{ t('columns.storageFailed') }}</SNotice>
          <SNotice v-if="sourceId" tone="blue">{{ t('columns.recreateHint') }}</SNotice>
        </div>
        <div v-if="kind === 'article'" class="column-form write-paper">
          <SInput bare class="write-title" type="textarea" :autosize="{ minRows: 1, maxRows: 5 }" :value="draft.title" :maxlength="200" :disabled="readonly || saving" :placeholder="t('columns.articleTitlePlaceholder')" :aria-label="t('columns.titleLabel')" @update:value="(value) => { draft.title = value.replace(/[\r\n]+/g, ' ') }" @keydown.enter.prevent="markdownEditor?.focus()" />
          <div class="write-tools">
            <SSegmented v-if="narrowEditor" class="editor-mode" :value="mobilePreview ? 'preview' : 'edit'" :options="[{ value: 'edit', label: t('columns.editBody') }, { value: 'preview', label: t('columns.previewBody') }]" :label="t('columns.editorMode')" @update:value="(value) => { mobilePreview = value === 'preview' }" />
            <label v-if="!readonly" class="import-label" :class="{ 'is-off': saving }"><i-ph-file-arrow-up aria-hidden="true" /><span>{{ t('columns.import') }}</span><input type="file" class="sr-only" accept=".md,text/markdown,text/plain" :disabled="readonly || saving" @change="importFile"></label>
          </div>
          <md-editor v-show="!showMobilePreview" ref="markdownEditor" v-model="draft.body" :preview="!narrowEditor"
            :theme="mdTheme(main.theme)" :language="locale === 'en' ? 'en-US' : 'zh-CN'"
            :disabled="readonly || saving" :placeholder="t('columns.bodyPlaceholder')" :toolbars-exclude="editorExcluded" no-mermaid no-echarts no-html />
          <md-preview v-if="showMobilePreview" class="mobile-body-preview" :model-value="draft.body"
            :theme="mdTheme(main.theme)" :language="locale === 'en' ? 'en-US' : 'zh-CN'" no-mermaid no-echarts no-html />
          <footer class="write-foot"><span v-if="!readonly" class="write-saved"><template v-if="draftSaved && !storageError"><i-ph-check-circle-fill aria-hidden="true" />{{ t('columns.draftSaved') }}</template><template v-else>{{ t('columns.localDraftHint') }}</template></span><span class="num" :class="{ 'length-error': length > MD_MAX_LENGTH }">{{ length > MD_MAX_LENGTH ? t('columns.tooLong', { n: length - MD_MAX_LENGTH }) : t('columns.wordCount', { n: length, max: MD_MAX_LENGTH }) }}</span></footer>
        </div>
        <section v-if="kind === 'article' && (!readonly || draft.attachments.length)" class="write-media">
          <div><h2>{{ t('columns.media') }}</h2><p v-if="!readonly">{{ t('columns.mediaHint') }}</p></div>
          <column-media v-model="draft.attachments" :disabled="readonly || saving" @busy="uploading = $event" />
        </section>
        <div v-if="kind === 'collection'" class="column-form write-book">
          <div class="write-cover" aria-hidden="true"><img v-if="draft.cover" :key="draft.cover" :src="draft.cover" alt=""><column-type v-else :text="draft.title.trim() || t('columns.collectionTitlePlaceholder')" fill :max="80" :max-lines="draft.title.trim() ? 7 : 2" :class="{ 'is-blank': !draft.title.trim() }" /></div>
          <div class="write-fields">
            <SInput bare class="write-title" type="textarea" :autosize="{ minRows: 1, maxRows: 5 }" :value="draft.title" :maxlength="200" :disabled="readonly || saving" :placeholder="t('columns.collectionTitlePlaceholder')" :aria-label="t('columns.titleLabel')" @update:value="(value) => { draft.title = value.replace(/[\r\n]+/g, ' ') }" @keydown.enter.prevent />
            <SField :label="t('columns.introduction')"><SInput v-model:value="draft.summary" type="textarea" :autosize="{ minRows: 4, maxRows: 14 }" :maxlength="2000" show-count :disabled="readonly || saving" :placeholder="t('columns.introductionPlaceholder')" :aria-label="t('columns.introduction')" /></SField>
            <SField :label="t('columns.cover')" :hint="readonly ? '' : t('columns.coverHint')"><column-media v-model="coverMedia" image-only :disabled="readonly || saving" @busy="uploading = $event" /></SField>
            <p v-if="!readonly" class="draft-tip write-saved"><template v-if="draftSaved && !storageError"><i-ph-check-circle-fill aria-hidden="true" />{{ t('columns.draftSaved') }}</template><template v-else>{{ t('columns.localDraftHint') }}</template></p>
          </div>
        </div>
      </template>
    </section>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { MdEditor, MdPreview, type ExposeParam, type ToolbarNames } from 'md-editor-v3';
import '@/design/editor.css';
import { MD_MAX_LENGTH, mdTheme } from '@/utils/markdown';
import { hasUnsafeTextFormat, nameInputError, textInputError } from '@/utils/text-input';
import { useStoreUser } from '@/store/user';
import { useStoreMain } from '@/store/main';
import {
  columnAction,
  getColumn,
  getReturnedColumn,
  submitColumn,
  type ColumnItem,
  type ColumnDraft,
  type ColumnMedia,
} from '@/api/columns';
import ColumnMediaInput from './column-media.vue';
import ColumnType from './column-type.vue';

const ColumnMedia = ColumnMediaInput;
const props = defineProps<{
  id: number;
  kind: 'article' | 'collection';
  draftId: string;
  sourceId?: number;
  backTo?: RouteLocationRaw;
}>();
const { t, locale } = useI18n();
const user = useStoreUser();
const main = useStoreMain();
const router = useRouter();
const route = useRoute();
const markdownEditor = ref<ExposeParam>();
const narrowEditor = ref(false);
const mobilePreview = ref(false);
const showMobilePreview = computed(() => narrowEditor.value && mobilePreview.value);
let editorMediaQuery: MediaQueryList | undefined;
function updateEditorWidth() {
  narrowEditor.value = editorMediaQuery?.matches ?? false;
}
// MdEditor reads its preview prop only at creation; use its public API when
// the viewport changes without remounting the editor or losing undo history.
watch([narrowEditor, markdownEditor], ([narrow, editor]) => {
  editor?.togglePreview(!narrow);
}, { flush: 'post' });
const draft = ref<ColumnDraft>({
  title: '',
  summary: '',
  body: '',
  cover: '',
  attachments: [],
});
const row = ref<ColumnItem>();
const draftConflict = ref<ColumnDraft>();
const loading = ref(true),
  error = ref(false),
  saving = ref(false),
  uploading = ref(false),
  storageError = ref(false),
  draftSaved = ref(false);
let active = true;
const key = computed(
  () =>
    `columns:draft:${user.userInfo.id}:${props.kind}:${props.id || props.draftId}`,
);
const pending = computed(() => row.value?.submission?.audit_status === 0);
const canPublish = computed(
  () =>
    user.userLogined &&
    user.hasPermission('column.publish') &&
    (!row.value?.curated || user.hasPermission('content.manage')),
);
const readonly = computed(
  () => !canPublish.value || pending.value || !!row.value?.blocked,
);
const length = computed(() => [...draft.value.body].length);
const valid = computed(
  () =>
    draft.value.title.trim() &&
    (props.kind === 'collection' || draft.value.body.trim()) &&
    length.value <= MD_MAX_LENGTH,
);
const excluded: ToolbarNames[] = [
  'mermaid',
  'katex',
  'image',
  'github',
  'htmlPreview',
  'fullscreen',
];
const editorExcluded = computed<ToolbarNames[]>(() => narrowEditor.value
  ? [...excluded, 'preview', 'previewOnly']
  : excluded);
const coverMedia = computed<ColumnMedia[]>({
  get: () =>
    draft.value.cover ? [{ content: draft.value.cover, type: 3, sort: 1 }] : [],
  set: (items) => {
    draft.value.cover = items[0]?.content || '';
  },
});
function serverDraft(item?: ColumnItem): ColumnDraft {
  const source = item?.submission || item;
  return {
    title: source?.title || '',
    summary: source?.summary || '',
    body: source?.body || '',
    cover: source?.cover || '',
    attachments: source?.attachments || [],
  };
}
// Opening the editor is not an edit: an untouched page must not leave a draft behind.
let pristine = '';
async function load() {
  loading.value = true;
  error.value = false;
  try {
    row.value = props.id ? (await getColumn(props.id, true)).item : undefined;
    if (row.value && row.value.kind !== props.kind) {
      await router.replace({ name: 'columns', query: { ...route.query, kind: row.value.kind } });
      return;
    }
    const source = !props.id && props.sourceId ? (await getReturnedColumn(props.sourceId)).item : row.value;
    draft.value = serverDraft(source);
    pristine = JSON.stringify(draft.value);
    if (!active) return;
    try {
      const local = localStorage.getItem(key.value);
      if (local && !pending.value) {
        const saved = JSON.parse(local);
        if (saved.draft && typeof saved.draft.body === 'string') {
          if (saved.expectedSubmission === (row.value?.submission_id || 0))
            draft.value = saved.draft;
          else draftConflict.value = saved.draft;
        }
      }
    } catch {
      storageError.value = true;
    }
  } catch {
    error.value = true;
  } finally {
    loading.value = false;
  }
}
watch(
  draft,
  () => {
    if (loading.value || readonly.value || error.value || draftConflict.value)
      return;
    try {
      if (JSON.stringify(draft.value) === pristine && !localStorage.getItem(key.value)) return;
      localStorage.setItem(
        key.value,
        JSON.stringify({
          id: props.id,
          kind: props.kind,
          draftId: props.draftId,
          sourceId: props.sourceId || 0,
          expectedSubmission: row.value?.submission_id || 0,
          draft: draft.value,
        }),
      );
      storageError.value = false;
      draftSaved.value = true;
    } catch {
      storageError.value = true;
    }
  },
  { deep: true },
);
async function importFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  try {
    if (
      !file.name.toLowerCase().endsWith('.md') ||
      file.size > 4 * MD_MAX_LENGTH
    )
      throw new Error('size');
    const body = await file.text();
    if ([...body].length > MD_MAX_LENGTH) throw new Error('size');
    draft.value.body = body;
    if (!draft.value.title.trim())
      draft.value.title = file.name.slice(0, -3).slice(0, 200);
  } catch {
    window.$message.warning(t('columns.importFailed'));
  } finally {
    input.value = '';
  }
}
async function submit() {
  if (
    saving.value ||
    uploading.value ||
    readonly.value ||
    !!draftConflict.value ||
    !valid.value
  )
    return;
  const textError = nameInputError(draft.value.title)
    || (hasUnsafeTextFormat(draft.value.body) || hasUnsafeTextFormat(draft.value.summary) ? 'errors.codes.E30029' : undefined)
    || (props.kind === 'article' ? textInputError(draft.value.body) : undefined);
  if (textError) return window.$message.warning(t(textError));
  saving.value = true;
  const submittedKey = key.value;
  try {
    const payload = {
      ...draft.value,
      summary: props.kind === 'article' ? '' : draft.value.summary.trim(),
      id: props.id,
      kind: props.kind,
      expected_submission: row.value?.submission_id || 0,
      recreated_from_id: !props.id ? props.sourceId || 0 : 0,
    };
    const result = await submitColumn(payload);
    try {
      localStorage.removeItem(submittedKey);
    } catch {
      /* Publication already succeeded; storage cannot undo it. */
    }
    if (!active) return;
    window.$message.success(
      result.item.submission?.audit_status === 0
        ? t('columns.submitted')
        : t('columns.published'),
    );
    await router.push({
      name: 'columns',
      query: { tab: 'mine', kind: props.kind },
    });
  } catch {
    // Keep the editor and local changes available for retry.
  } finally {
    saving.value = false;
  }
}
async function withdraw() {
  if (saving.value || !canPublish.value) return;
  saving.value = true;
  try {
    await columnAction(props.id, 'withdraw');
    await load();
  } catch {
    // Keep the editor and local changes available for retry.
  } finally {
    saving.value = false;
  }
}
function restoreConflict() {
  if (!draftConflict.value || readonly.value) return;
  draft.value = draftConflict.value;
  draftConflict.value = undefined;
}
function discard() {
  draftSaved.value = false;
  draftConflict.value = undefined;
  try {
    localStorage.removeItem(key.value);
  } catch {
    storageError.value = true;
  }
  loading.value = true;
  if (!props.id && props.sourceId) {
    void load();
    return;
  }
  draft.value = serverDraft(row.value);
  queueMicrotask(() => {
    loading.value = false;
  });
}
onMounted(() => {
  editorMediaQuery = window.matchMedia('(max-width: 760px)');
  updateEditorWidth();
  editorMediaQuery.addEventListener('change', updateEditorWidth);
  void load();
});
onBeforeUnmount(() => {
  active = false;
  editorMediaQuery?.removeEventListener('change', updateEditorWidth);
});
</script>

<style>
.col-write.s-page { padding-bottom: 96px; } .column-editor-wrap { display: grid; gap: 28px; padding-top: clamp(28px, 4vw, 64px); grid-template-columns: minmax(0, 1fr); } .write-notes { display: grid; gap: 10px; } .write-reason { white-space: pre-wrap; overflow-wrap: anywhere; } .write-choice { margin-top: 10px; }
/* White paper and one very large line to write on. */
.s-input:has(> .write-title) { min-height: 0; } .s-input > textarea.write-title { padding: 0; font: 750 clamp(2rem, 1.3rem + 2.8vw, 4rem) / 1.18 var(--font-display); letter-spacing: -0.035em; caret-color: var(--mint-500); } .s-input > textarea.write-title::placeholder { color: var(--label-4); }
.write-tools { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; margin: clamp(20px, 2.4vw, 36px) 0 8px; } .import-label { position: relative; display: inline-flex; align-items: center; gap: 9px; min-height: 44px; cursor: pointer; font: 600 1rem / 1.2 var(--font); } .import-label > span { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0.28em no-repeat; transition: background-size 320ms var(--ease-out); } .import-label svg { font-size: 22px; } .import-label:hover > span { background-size: 100% 100%; } .import-label:focus-within { outline: 2px solid var(--label); outline-offset: 3px; } .import-label.is-off { opacity: 0.45; }
.write-paper .md-editor:not(.md-editor-previewOnly) { height: max(520px, calc(var(--view-h-full) - 130px)); border: 0; border-radius: 0; } .write-paper .md-editor .md-editor-toolbar-wrapper { height: auto; padding: 6px 0; border: 0; border-block: 1px solid var(--label); } .write-paper .md-editor-toolbar-item.md-editor-toolbar-item { border-radius: 0; } .write-paper .md-editor-toolbar-item:not([disabled]):hover { background: var(--accent); } .write-paper .md-editor-footer { display: none; } .write-paper .cm-editor { font-size: 1.125rem; line-height: 1.9; } .write-paper .cm-scroller { font-family: var(--font) !important; line-height: 1.9 !important; } .write-paper .md-editor .cm-scroller .cm-content[contenteditable] { padding: 28px 32px 80px 0 !important; } .write-paper .cm-scroller .cm-content .cm-line.cm-line { padding-left: 0; } .write-paper .md-editor .md-editor-content .md-editor-preview-wrapper { padding: 28px 0 80px 32px; } .write-paper .cm-placeholder { color: var(--label-3); }
.write-paper .md-editor { --md-scrollbar-bg-color: transparent; --md-scrollbar-thumb-color: var(--line-strong); } .write-paper .md-editor-resize-operate { width: 1px; background: var(--line); }
.write-foot { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 6px 20px; padding-top: 16px; border-top: 1px solid var(--label); color: var(--label-2); font: var(--text-subhead); } .write-saved { display: inline-flex; align-items: center; gap: 7px; color: var(--label-2); font: var(--text-subhead); } .write-saved svg { flex: none; color: var(--label); font-size: 17px; } .length-error { color: var(--red); font-weight: 600; }
.write-media { display: grid; align-items: start; gap: 20px clamp(24px, 4vw, 64px); margin-top: clamp(28px, 4vw, 64px); padding-top: 24px; border-top: 1px solid var(--label); grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); } .write-media h2 { font: var(--text-title-1); letter-spacing: -0.03em; } .write-media p { margin-top: 6px; color: var(--label-2); }
.mobile-body-preview { min-height: 320px; padding: 16px 0 32px; }
/* A collection: its cover on the left is set live while the name is being typed. */
.col-write:has(.write-book) .column-editor-wrap { padding-top: 0; } .write-notes + .write-book { margin-top: 0; } .col-write:has(.write-book) .write-notes { padding-top: 24px; } .write-book { display: grid; align-items: start; gap: clamp(32px, 5vw, 80px); grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); } .write-cover { position: sticky; top: calc(var(--nav-h) + 60px); display: flex; height: calc(var(--view-h-full) - 60px); min-height: 460px; margin-left: calc(50% - 50vw); margin-left: calc(var(--gutter) * -1); padding: clamp(20px, 2.6vw, 40px) clamp(20px, 2.6vw, 40px) clamp(20px, 2.6vw, 40px) var(--gutter); overflow: hidden; background: var(--accent); } .write-cover .is-blank { opacity: 0.25; } .write-cover img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; animation: s-unmask 760ms var(--tide) both; } .write-fields { display: grid; gap: 36px; padding: clamp(28px, 4vw, 64px) 0; grid-template-columns: minmax(0, 1fr); } .write-fields textarea.write-title.write-title { font-size: clamp(1.625rem, 1.3rem + 1vw, 2.25rem); }
@media (max-width: 760px) { .write-paper .md-editor-resize-operate { display: none; } }
@media (max-width: 821px) { .write-book { gap: 0; grid-template-columns: minmax(0, 1fr); } .write-cover { position: relative; top: auto; height: 72vw; min-height: 0; margin-right: calc(var(--gutter) * -1); } .write-media { grid-template-columns: minmax(0, 1fr); } .write-paper .md-editor:not(.md-editor-previewOnly) { height: max(400px, calc(100dvh - 340px)); } .write-paper .md-editor-toolbar-wrapper { overflow-x: auto; scrollbar-width: none; } .write-paper .md-editor .cm-scroller .cm-content[contenteditable] { padding-right: 0 !important; } .write-paper .md-editor .md-editor-content .md-editor-preview-wrapper { padding-left: 0; } .col-write .s-topbar-title { display: none; } .col-write .s-topbar-tools { margin-left: auto; } }
</style>
