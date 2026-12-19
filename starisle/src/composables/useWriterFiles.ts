import { computed, onBeforeUnmount, ref, type Ref } from 'vue';
import {
  notify,
  type StoryAsset,
  type StoryDraft,
  type WorkDraft,
} from '../store';
import { t } from '../locales';
import { maxCopy, type useWriting } from '../data/writing';
import {
  accepted,
  abandon,
  stage,
  saveFiles,
  type FileKind,
} from '../data/attachments';
import { storySlots } from '../data/markdown';

export function useWriterFiles(
  draft: StoryDraft | WorkDraft,
  writing: ReturnType<typeof useWriting>,
  preview: Ref<boolean>,
  uploading: Ref<boolean>,
  publishing: Ref<boolean>,
) {
  const picker = ref<HTMLInputElement>();
  const dragging = ref(false);
  let alive = true;
  onBeforeUnmount(() => {
    alive = false;
  });
  const previewSlots = computed(() =>
    preview.value ? storySlots(draft.body) : new Set<number>(),
  );
  // Follow the order of the Markdown, so moving a photo above the others also changes the cover.
  function linkedAssets(slots: Set<number>) {
    const bySlot = new Map(draft.assets?.map((a) => [a.slot, a]));
    return Array.from(slots).flatMap((slot) => bySlot.get(slot) ?? []);
  }
  const visibleAssets = computed(() => linkedAssets(previewSlots.value));
  let nextSlot = Math.max(0, ...(draft.assets || []).map((a) => a.slot)) + 1;
  let pickerKind: FileKind | 'import' = 'image';
  function saveText() {
    if (!draft.title && !draft.body) return;
    const link = document.createElement('a');
    link.href = URL.createObjectURL(
      new Blob(
        [(draft.title ? '# ' + draft.title + '\n\n' : '') + draft.body],
        {
          type: 'text/markdown;charset=utf-8',
        },
      ),
    );
    link.download =
      (draft.title
        .trim()
        .slice(0, 72)
        .replace(/[\\/:*?"<>|]/g, '_') || 'Starisle') + '.md';
    link.click();
    window.setTimeout(() => URL.revokeObjectURL(link.href), 2500);
    if (draft.assets?.length)
      notify(t('writer.markdownExportedAttachmentsStayOnDevice'));
  }
  function importFile(kind: typeof pickerKind) {
    if (!picker.value || uploading.value) return;
    pickerKind = kind;
    picker.value.multiple = kind !== 'import';
    picker.value.accept =
      kind === 'import' ? '.md,.markdown,.txt' : accepted[kind];
    picker.value.click();
  }
  function fileKind(file: File): FileKind {
    if (file.type.startsWith('image/')) return 'image';
    if (file.type.startsWith('video/')) return 'video';
    return 'file';
  }
  async function loadFiles(files: File[], kind: typeof pickerKind | 'auto') {
    if (!files.length || uploading.value || publishing.value || preview.value)
      return;
    uploading.value = true;
    const pending: StoryAsset[] = [];
    try {
      if (kind === 'import') {
        const file = files[0];
        if (!/\.(md|markdown|txt)$/i.test(file.name) || file.size > maxCopy * 4)
          throw Error(t('writer.importMarkdownOrTextUp80000'));
        const text = (await file.text())
          .replace(/^\uFEFF/, '')
          .replace(/\r\n?/g, '\n');
        if (!alive) return;
        if (!text.trim() || text.length > maxCopy)
          throw Error(t('writer.fileEmptyOrExceeds80000Characters'));
        const heading =
          !draft.title && !draft.body && text.match(/^#\s+([^\n]{1,100})\n+/);
        if (heading) draft.title = heading[1].trim();
        writing.insert(
          (draft.body ? '\n\n' : '') +
            (heading ? text.slice(heading[0].length) : text),
        );
      } else {
        for (const file of files) {
          const format = kind === 'auto' ? fileKind(file) : kind;
          const asset = await stage(file, format);
          pending.push({
            ...asset,
            kind: format,
            slot: nextSlot + pending.length,
          });
          if (!alive) return;
        }
        await saveFiles(pending);
        if (!alive) return;
        if (writing.insertAssets(pending)) {
          nextSlot += pending.length;
          draft.assets = [...(draft.assets || []), ...pending];
        }
      }
    } catch (error) {
      if (alive)
        notify(
          error instanceof Error && !(error instanceof DOMException)
            ? error.message
            : t('writer.couldNotSaveFileCheckBrowserStorage'),
        );
    } finally {
      pending.forEach((asset) => abandon(asset.id));
      uploading.value = false;
      if (picker.value) picker.value.value = '';
    }
  }
  function paste(ev: ClipboardEvent) {
    const files = Array.from(ev.clipboardData?.files || []);
    if (!files.length) return;
    ev.preventDefault();
    void loadFiles(files, 'auto');
  }
  function drag(ev: DragEvent) {
    if (!ev.dataTransfer?.types.includes('Files')) return;
    ev.preventDefault();
    dragging.value = !preview.value && !uploading.value && !publishing.value;
    ev.dataTransfer.dropEffect = dragging.value ? 'copy' : 'none';
  }
  function drop(ev: DragEvent) {
    dragging.value = false;
    if (!ev.dataTransfer?.files.length) return;
    ev.preventDefault();
    void loadFiles(Array.from(ev.dataTransfer.files), 'auto');
  }

  function loadSelectedFiles() {
    return loadFiles(Array.from(picker.value?.files || []), pickerKind);
  }
  return {
    picker,
    dragging,
    visibleAssets,
    linkedAssets,
    saveText,
    importFile,
    loadSelectedFiles,
    paste,
    drag,
    drop,
  };
}
