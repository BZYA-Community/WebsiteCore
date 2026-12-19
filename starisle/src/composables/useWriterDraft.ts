import { computed, reactive, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import {
  account,
  notify,
  state,
  storageError,
  type StoryDraft,
  type WorkDraft,
} from '../store';
import { t } from '../locales';
import { courses } from '../data/courses';
import { curated } from '../service/operations';
import { warnOnUnload } from '../data/unsaved';

export function useWriterDraft() {
  const route = useRoute();
  const owner = account.value;
  const isWork = route.name === 'new-work';
  const saved = isWork ? owner.workDraft : owner.articleDraft;
  const common = {
    title: saved?.title || '',
    body: saved?.body || '',
    tags: [...(saved?.tags || [])],
    assets: [...(saved?.assets || [])],
    summary: saved?.summary || '',
  };
  const draft = reactive<StoryDraft | WorkDraft>(
    isWork
      ? {
          ...common,
          type:
            owner.workDraft?.type ??
            (route.query.type === 'paper' ? 'paper' : 'project'),
          creatorRole: owner.workDraft?.creatorRole || 'first',
          invites: (owner.workDraft?.invites || []).map((x) => ({ ...x })),
          github: owner.workDraft?.github || '',
          url: owner.workDraft?.url || '',
          subject: owner.workDraft?.subject || 0,
          courseId:
            owner.workDraft?.courseId ??
            courses.find((c) => c.id === Number(route.query.course))?.id ??
            0,
        }
      : {
          ...common,
          category:
            owner.articleDraft?.category ||
            (curated('article')?.[0]?.code ?? 'note'),
        },
  );
  const work = 'type' in draft ? draft : undefined;

  const uploading = ref(false);
  const publishing = ref(false);
  const updated = ref(saved?.updated || 0);
  const valid = computed(
    () =>
      !!draft.title.trim() &&
      !!(
        draft.body.trim() ||
        work?.summary?.trim() ||
        work?.github.trim() ||
        work?.url.trim()
      ) &&
      !uploading.value &&
      !publishing.value &&
      !storageError.value,
  );
  const hasDraft = computed(
    () =>
      !!(
        draft.title ||
        draft.body ||
        draft.tags?.length ||
        draft.summary ||
        ('type' in draft
          ? draft.invites?.length ||
            draft.creatorRole !== 'first' ||
            draft.github ||
            draft.url ||
            draft.subject ||
            draft.courseId ||
            draft.type === 'paper'
          : draft.category !== 'note')
      ),
  );
  const time = computed(() =>
    updated.value
      ? new Date(updated.value).toLocaleTimeString(
          state.lang === 'zh' ? 'zh-CN' : 'en-GB',
          {
            hour: '2-digit',
            minute: '2-digit',
            hour12: false,
          },
        )
      : '',
  );
  function record() {
    if (publishing.value) return;
    updated.value = hasDraft.value ? Date.now() : 0;
    const snapshot = {
      ...draft,
      tags: [...(draft.tags || [])],
      assets: draft.assets?.map((a) => ({ ...a })),
      updated: updated.value,
    };
    if ('type' in snapshot)
      owner.workDraft = hasDraft.value ? snapshot : undefined;
    else owner.articleDraft = hasDraft.value ? snapshot : undefined;
  }
  watch(draft, record);
  function shortcuts(ev: KeyboardEvent) {
    if (
      !ev.isComposing &&
      (ev.ctrlKey || ev.metaKey) &&
      ev.key.toLowerCase() === 's'
    ) {
      ev.preventDefault();
      record();
      if (!storageError.value && hasDraft.value)
        notify(t('writer.draftSavedOnThisDevice'));
    }
  }

  warnOnUnload(() => uploading.value || (storageError.value && hasDraft.value));
  return {
    owner,
    draft,
    work,
    valid,
    publishing,
    uploading,
    updated,
    hasDraft,
    time,
    record,
    shortcuts,
  };
}
