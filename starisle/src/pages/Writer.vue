<script setup lang="ts">
import WriterToolbar from '../components/WriterToolbar.vue';
import { useWriterDraft } from '../composables/useWriterDraft';
import { useWriterFiles } from '../composables/useWriterFiles';
import { named } from '../service/operations';
import {
  computed,
  ref,
  onMounted,
  onBeforeUnmount,
  nextTick,
  watch,
  toRef,
} from 'vue';
import { useRouter } from 'vue-router';
import {
  account,
  avatar,
  name,
  notify,
  state,
  storageError,
  type StoryAsset,
  localize,
} from '../store';
import { t } from '../locales';
import { maxCopy, useWriting } from '../data/writing';
import { storySlots } from '../data/markdown';
import { readAsset } from '../data/attachments';
import { dateKey } from '../data/study';
import { excerpt } from '../data/feed';
import StoryOptions from '../components/StoryOptions.vue';
import RichText from '../components/RichText.vue';
import WorkLinkFields from '../components/WorkLinkFields.vue';
import WorkLinks from '../components/WorkLinks.vue';
import {
  githubRepository,
  safeLink,
  workTypes,
  subjects,
} from '../data/projects';
import { connected } from '../service/env';
import { submitPublication } from '../service/submit';
import { problem, me } from '../service/client';

const router = useRouter();
const {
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
} = useWriterDraft();
const paperMode = computed(() => work?.type === 'paper');
const workKinds = ['project', 'paper'] as const;
const workFields = ref<InstanceType<typeof WorkLinkFields>>();
const titleLabel = computed(() =>
  !work
    ? t('writer.title')
    : paperMode.value
      ? t('writer.paperTitle')
      : t('writer.projectName'),
);
const prompt = computed(() =>
  !work
    ? t('writer.startWriting')
    : paperMode.value
      ? t('writer.describeQuestionMethodsAndFindingsOrAttach')
      : t('writer.describeWhatYouBuiltHowWorksAnd'),
);
function setTitle(event: Event) {
  const el = event.currentTarget as HTMLTextAreaElement;
  const next = el.value.replace(/[\r\n]+/g, ' ');
  if (next !== el.value) el.value = next;
  draft.title = next;
}
const title = ref<HTMLTextAreaElement>();
const copy = ref<HTMLTextAreaElement>();
const paper = ref<HTMLElement>();
const sidebar = ref<InstanceType<typeof StoryOptions>>();
const preview = ref(false);
const size = window.matchMedia('(max-width:840px)');
const compact = ref(size.matches);
const panel = ref(!compact.value);
const panelLabel = computed(() =>
  compact.value && panel.value ? t('writer.back') : t('writer.settings'),
);
const writing = useWriting(toRef(draft, 'body'), copy);
const {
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
} = useWriterFiles(draft, writing, preview, uploading, publishing);
const length = computed(
  () => Array.from(draft.body.replace(/\s+/gu, '')).length,
);
const legacyLimit = Math.max(100, draft.title.length);
let alive = true;
let priorScroll = 0;
function resize() {
  if (
    preview.value ||
    (compact.value && panel.value) ||
    CSS.supports('field-sizing: content')
  )
    return;
  for (const el of [title.value, copy.value]) {
    if (!el) continue;
    el.style.height = 'auto';
    el.style.height = el.scrollHeight + 'px';
  }
}
function device() {
  compact.value = size.matches;
  panel.value = !size.matches;
}
function togglePanel() {
  panel.value = !panel.value;
}
function editTags() {
  panel.value = true;
  nextTick(() => sidebar.value?.openTags());
}
function jump(position: number, end?: number) {
  if (compact.value) panel.value = false;
  preview.value = false;
  writing.select(position, end);
}
function reinsert(asset: StoryAsset) {
  if (uploading.value || publishing.value) return;
  if (compact.value) panel.value = false;
  preview.value = false;
  // Preserve a selection made by locating another file.
  const position = copy.value?.selectionEnd ?? draft.body.length;
  copy.value?.setSelectionRange(position, position);
  writing.insertAssets([asset]);
}
function togglePreview() {
  if (!preview.value && !validLinks()) return;
  if (paper.value)
    priorScroll = preview.value ? priorScroll : paper.value.scrollTop;
  preview.value = !preview.value;
  if (compact.value) panel.value = false;
  nextTick(() => {
    resize();
    if (paper.value) paper.value.scrollTop = preview.value ? 0 : priorScroll;
  });
}
function validLinks() {
  if (!work || workFields.value?.commit()) return true;
  if (compact.value) panel.value = false;
  return false;
}
function esc() {
  if (compact.value && panel.value) panel.value = false;
  else if (preview.value) togglePreview();
}
watch([() => draft.title, () => draft.body, preview, panel], resize, {
  flush: 'post',
});
let observer: ResizeObserver | undefined;
onMounted(() => {
  size.addEventListener('change', device);
  observer = new ResizeObserver(resize);
  if (paper.value) observer.observe(paper.value);
  resize();
});
onBeforeUnmount(() => {
  alive = false;
  observer?.disconnect();
  size.removeEventListener('change', device);
});
function disabled(key: string) {
  if (key === 'export') return !draft.title && !draft.body;
  if (preview.value || uploading.value) return true;
  return (
    (key === 'undo' && !writing.canUndo.value) ||
    (key === 'redo' && !writing.canRedo.value)
  );
}
function tool(key: string) {
  if (compact.value && key !== 'export') panel.value = false;
  if (key === 'export') saveText();
  else if (
    key === 'import' ||
    key === 'image' ||
    key === 'file' ||
    key === 'video'
  )
    importFile(key);
  else writing.apply(key);
}
async function publish() {
  if (!valid.value || !state.role || account.value !== owner || !validLinks())
    return;
  if (!sidebar.value?.commit()) {
    editTags();
    return;
  }
  const body = draft.body.replace(/^(?:[ \t]*\r?\n)+/, '').trimEnd();
  const slots = storySlots(body);
  const assets = linkedAssets(slots);
  if (slots.size !== assets.length) {
    notify(t('writer.insertMissingAttachmentOrRemoveItsReference'));
    return;
  }
  publishing.value = true;
  // Draft text and file blobs live in separate browser stores. A restored draft can outlive a file.
  for (const asset of assets) {
    const file = await readAsset(asset.id).catch(() => undefined);
    if (!alive) return;
    if (!file || file.size !== asset.size) {
      publishing.value = false;
      record();
      notify(t('writer.reattachFileOrRemoveItsReference') + ' ' + asset.name);
      return;
    }
  }
  const id = crypto.randomUUID();
  const github = githubRepository(work?.github);
  const external = safeLink(work?.url.trim() || '');
  const intro =
    draft.summary?.trim() ||
    excerpt(body.replace(/!\[[^\]]*\]\(#asset-\d+\)/g, '')).slice(0, 145) ||
    (github && new URL(github).pathname.slice(1)) ||
    assets[0]?.name ||
    (external && external.slice(8).split(/[?#]/)[0].slice(0, 145)) ||
    draft.title.trim();
  const publication = {
    id,
    title: draft.title.trim(),
    body,
    tags: [...(draft.tags || [])],
    assets,
    date: dateKey(),
    created: Date.now(),
    shared: true,
  };
  if (connected) {
    try {
      await submitPublication(
        draft,
        body,
        intro,
        assets,
        github || '',
        external || '',
      );
      if (work) owner.workDraft = undefined;
      else owner.articleDraft = undefined;
      await nextTick();
      notify(t('writer.submittedTrackReviewSubmissions'));
      await router.replace('/profile?tab=submissions');
    } catch (e) {
      publishing.value = false;
      record();
      notify(problem(e));
    }
    return;
  }
  if ('type' in draft) {
    owner.works.unshift({
      ...publication,
      type: draft.type,
      url: external,
      github: github || undefined,
      creatorRole: draft.creatorRole,
      invites: draft.invites,
      summary: intro,
      autoSummary: !draft.summary?.trim(),
      subject: draft.subject,
      courseId: draft.courseId || undefined,
    });
    owner.workDraft = undefined;
  } else {
    owner.blogs.unshift({ ...publication, intro, category: draft.category });
    owner.articleDraft = undefined;
  }
  await nextTick();
  if (storageError.value) {
    if (work) owner.works = owner.works.filter((w) => w.id !== id);
    else owner.blogs = owner.blogs.filter((b) => b.id !== id);
    publishing.value = false;
    record();
    return;
  }
  notify(
    work
      ? t('writer.sharedLocalPortfolioAndFeed')
      : t('writer.sharedInLocalStoriesAndFeed'),
  );
  await router.replace((work ? '/projects/' : '/columns/') + id);
}
</script>
<template>
  <main
    class="writer"
    :inert="publishing"
    :aria-busy="uploading || publishing"
    :class="{ 'with-side': panel, 'is-preview': preview, 'work-writer': work }"
    @keydown="shortcuts"
    @keydown.esc="esc"
  >
    <header class="writer-top">
      <div class="writer-frame spread">
        <div class="row">
          <Brand />
          <h1>{{ work ? t('common.shareWork') : t('common.writeAStory') }}</h1>
        </div>
        <div class="row top-tools">
          <span v-if="storageError" class="save-error">{{ t('writer.notSaved') }}</span>
          <span v-else-if="uploading" class="row"
            ><i class="spinner" />{{ t('writer.attaching') }}</span
          >
          <span class="draft-state" v-else-if="hasDraft && updated"
            ><Icon name="check-circle" />{{ t('writer.savedLocally') }}
            <time>{{ time }}</time></span
          >
          <span class="draft-state" v-else>{{
            t('writer.draftsAutosaveOnThisDevice')
          }}</span>
          <router-link class="text-link back-stories" :to="work ? '/projects' : '/columns'"
            ><Icon name="arrow-left" />{{
              work ? t('writer.projects') : t('writer.stories')
            }}</router-link
          >
          <router-link to="/profile" class="writer-avatar" :aria-label="name"
            ><Art set="people" :index="connected ? me.avatar : avatar" :label="name"
          /></router-link>
        </div>
      </div>
    </header>
    <WriterToolbar :compact-work="!!work && compact" :disabled="disabled" @tool="tool">
      <input
        ref="picker"
        type="file"
        :aria-label="t('writer.insertAttachment')"
        hidden
        @change="loadSelectedFiles"
      />
    </WriterToolbar>
    <div class="write-shell writer-frame">
      <div
        class="paper-scroll"
        ref="paper"
        v-show="!compact || !panel"
        :class="{ 'is-dragging': dragging }"
        @dragover="drag"
        @dragleave.self="dragging = false"
        @drop="drop"
      >
        <div v-if="dragging" class="drop-prompt">
          <Icon name="upload-simple" />{{ t('writer.dropToInsertFiles') }}
        </div>
        <article class="write-paper">
          <div class="edit-surface" v-show="!preview">
            <div class="kind-row" v-if="work">
              <div class="work-kind" role="group" :aria-label="t('writer.workType')">
                <button
                  type="button"
                  v-for="kind of workKinds"
                  :key="kind"
                  :data-kind="kind"
                  :aria-pressed="work.type === kind"
                  @click="work.type = kind"
                >
                  <Icon :name="kind === 'paper' ? 'file-text' : 'cube'" />{{ localize(workTypes[kind]) }}
                </button>
              </div>
              <button v-if="compact" class="mobile-tags" @click="editTags">
                <Icon name="tag" />{{
                  draft.tags?.length
                    ? t('writer.countTag', draft.tags.length)
                    : t('writer.addTags')
                }}
              </button>
            </div>
            <div class="headline">
              <textarea
                ref="title"
                :value="draft.title"
                :aria-label="titleLabel"
                class="write-title"
                rows="1"
                :maxlength="legacyLimit"
                :placeholder="
                  work ? t('writer.titlelabel', { titleLabel }) : t('writer.giveYourStoryATitle')
                "
                @keydown.enter="!$event.isComposing && ($event.preventDefault(), copy?.focus())"
                @input="setTitle"
              ></textarea>
              <span :class="{ 'at-limit': draft.title.length === legacyLimit }"
                >{{ draft.title.length }} / {{ legacyLimit }}</span
              >
            </div>
            <WorkLinkFields v-if="work" ref="workFields" :draft="work" @patch="Object.assign(work, $event)" />
            <button v-if="compact && !work" class="mobile-tags" @click="editTags">
              <Icon name="tag" />{{
                draft.tags?.length ? draft.tags.map((v) => '#' + v).join('  ') : t('writer.addTags')
              }}
            </button>
            <textarea
              ref="copy"
              class="write-body"
              :value="draft.body"
              :aria-label="work ? t('writer.description') : t('writer.story')"
              :placeholder="prompt"
              :maxlength="maxCopy"
              :readOnly="uploading || publishing"
              rows="1"
              @keydown="writing.shortcut"
              @beforeinput="writing.beforeInput"
              @input="writing.sync"
              @compositionstart="writing.composition(true)"
              @compositionend="writing.composition(false)"
              @paste="paste"
            ></textarea>
          </div>
          <div v-if="preview" class="draft-preview story">
            <div v-if="work" class="row preview-type">
              <span class="tag blue">{{ localize(workTypes[work.type]) }}</span>
              <span v-if="work.subject" class="muted">{{
                localize(named('subject', work.subject, subjects[work.subject]))
              }}</span>
            </div>
            <h2>
              {{ draft.title.trim() || (work ? t('writer.untitled') : t('writer.untitledStory')) }}
            </h2>
            <div class="byline">
              <PersonLink
                ><Art set="people" :index="connected ? me.avatar : avatar" :label="name" />{{
                  name
                }}</PersonLink
              ><i class="dot" />{{ work ? t('writer.preview') : t('writer.storyPreview') }}
            </div>
            <div v-if="draft.tags?.length" class="story-tags row">
              <span v-for="tag of draft.tags" :key="tag">#{{ tag }}</span>
            </div>
            <p
              v-if="work?.summary?.trim() && work.summary.trim() !== draft.body.trim()"
              class="project-abstract"
            >
              {{ work.summary.trim() }}
            </p>
            <div class="actions preview-links" v-if="work && (work.url.trim() || work.github.trim())">
              <WorkLinks :work="work" />
            </div>
            <RichText v-if="draft.body.trim()" :body="draft.body" :assets="visibleAssets" />
            <p class="muted" v-else-if="!work || !valid">
              {{ t('writer.nothingToPreviewYet') }}
            </p>
          </div>
        </article>
      </div>
      <StoryOptions
        ref="sidebar"
        v-show="panel"
        :draft="draft"
        @patch="Object.assign(draft, $event)"
        @jump="jump"
        @insert="reinsert"
        @close="panel = false"
      />
    </div>
    <footer class="writer-bottom">
      <div class="writer-frame spread">
        <div class="row draft-count">
          <span>{{ t('writer.countChars', { count: length.toLocaleString() }) }}</span>
          <span class="format-name"><Icon name="file-md" />Markdown</span>
          <span
            class="mobile-draft"
            v-if="hasDraft && updated && !storageError"
            :aria-label="t('writer.savedLocally')"
            ><Icon name="check-circle" /> {{ time }}</span
          >
        </div>
        <div class="row publish-row">
          <button
            class="panel-toggle"
            :aria-label="panelLabel"
            :aria-pressed="panel"
            @click="togglePanel"
          >
            <Icon name="sidebar-simple" /><span>{{ panelLabel }}</span>
          </button>
          <button class="btn border preview-toggle" :disabled="uploading" @click="togglePreview">
            <Icon :name="preview ? 'pencil-simple' : 'eye'" />{{
              preview ? t('common.edit') : t('common.preview')
            }}
          </button>
          <button
            class="btn primary publish-story"
            :class="{ 'publish-work': work }"
            :disabled="!valid"
            @click="publish"
          >
            {{
              connected
                ? t('writer.submitForReview')
                : !work
                  ? t('common.publish')
                  : paperMode
                    ? t('writer.publish')
                    : t('writer.publishProject')
            }}
          </button>
        </div>
      </div>
    </footer>
  </main>
</template>
<style scoped src="../styles/writer.css"></style>
<style scoped>
.writer-top :deep(.brand .mark) {
  font-size: 34px;
}
.writer-top :deep(.brand .word) {
  height: 22px;
}
.writer-top :deep(.brand span) {
  font-size: 18px;
}
@media (max-width: 840px) {
  .writer-top :deep(.brand span) {
    display: none;
  }
  .writer-top :deep(.brand .mark) {
    font-size: 30px;
  }
  .writer-top :deep(.brand .word) {
    height: 20px;
  }
}
@media (max-width: 590px) {
  .writer-top :deep(.brand .word) {
    display: none;
  }
  .writer-top :deep(.brand) {
    gap: 0;
  }
}
@media (max-width: 365px) {
  .writer-top :deep(.brand .mark) {
    font-size: 26px;
  }
}
</style>
