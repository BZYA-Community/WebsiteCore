<script setup lang="ts">
import {
  curated,
  named,
  suggestions as commonTags,
} from '../service/operations';
import { connected } from '../service/env';
import { computed, ref, nextTick } from 'vue';
import {
  type StoryDraft,
  type WorkDraft,
  type StoryAsset,
  localize,
} from '../store';
import { t } from '../locales';
import CreditEditor from './CreditEditor.vue';
import { sizeLabel } from '../data/attachments';
import { storySlots } from '../data/markdown';
import { categoryIds, storyCategories, storyTags } from '../data/stories';
import { tagKey } from '../data/tags';
import { projectTags, subjects } from '../data/projects';
import { courses } from '../data/courses';
import { maxTags, maxTagLength, outline } from '../data/writing';

const props = defineProps<{ draft: StoryDraft | WorkDraft }>();
const work = computed(() => ('type' in props.draft ? props.draft : undefined));
const visibilityNote = computed(() => {
  if (connected)
    return work.value
      ? t('writer.workAfterReview')
      : t('writer.storyAfterReview');
  return work.value
    ? t('writer.workWillAppearProjectsProfileAndFeed')
    : t('writer.publishingAddsStoryStoriesAndCommunityFeed');
});
const pool = computed(() =>
  connected
    ? commonTags(work.value ? 'project_tag' : 'article_tag').map((text) => ({
        text,
      }))
    : work.value
      ? projectTags.value
      : storyTags.value,
);
const fields = computed(
  () =>
    curated('subject')?.map((r) => Number(r.code)) ||
    subjects.slice(1).map((_, i) => i + 1),
);
const cats = computed(
  () => curated('article')?.map((r) => r.code) || categoryIds,
);
const emit = defineEmits<{
  patch: [fields: Partial<StoryDraft & WorkDraft>];
  close: [];
  jump: [position: number, end?: number];
  insert: [asset: StoryAsset];
}>();
const summary = computed({
  get: () => props.draft.summary,
  set: (value) => emit('patch', { summary: value }),
});
const category = computed({
  get: () => ('type' in props.draft ? undefined : props.draft.category),
  set: (value) => emit('patch', { category: value }),
});
const subject = computed({
  get: () => work.value?.subject,
  set: (value) => emit('patch', { subject: value }),
});
const courseId = computed({
  get: () => work.value?.courseId,
  set: (value) => emit('patch', { courseId: value }),
});
const mode = ref<'settings' | 'outline' | 'files'>('settings');
const chapters = computed(() => outline(props.draft.body));
const slots = computed(() => storySlots(props.draft.body));
const cover = computed(() => {
  const images = new Set(
    props.draft.assets
      ?.filter((asset) => asset.kind === 'image')
      .map((asset) => asset.slot),
  );
  return Array.from(slots.value).find((slot) => images.has(slot));
});
function locate(file: StoryAsset) {
  const ref = '(#asset-' + file.slot + ')';
  const at = props.draft.body.indexOf(ref);
  if (!slots.value.has(file.slot) || at < 0) return emit('insert', file);
  const start = props.draft.body.lastIndexOf('![', at);
  emit('jump', start < 0 ? at : start, at + ref.length);
}
const tags = computed(() => props.draft.tags || []);
const input = ref<HTMLInputElement>();
const typing = ref('');
const issue = ref('');
const hasTag = (s: string) => tags.value.some((v) => tagKey(v) === tagKey(s));
const suggestions = computed(() =>
  pool.value
    .filter(
      ({ text }) =>
        !hasTag(text) &&
        tagKey(text).includes(tagKey(typing.value.replace(/^[#＃]+/, ''))),
    )
    .slice(0, 5),
);

function remove(idx: number) {
  emit('patch', { tags: tags.value.filter((_, i) => i !== idx) });
  issue.value = '';
}
function commit(raw = typing.value) {
  const entries = raw
    .split(/[，,、\n;；#＃]+/)
    .map((s) => s.trim().replace(/\s+/g, ' '))
    .filter(Boolean);
  const values = [...tags.value];
  issue.value = '';
  for (const word of entries) {
    if (values.some((v) => tagKey(v) === tagKey(word))) continue;
    if (values.length >= maxTags) issue.value = t('writer.addUpToFiveTags');
    else if (Array.from(word).length > maxTagLength)
      issue.value = t('writer.keepEachTagWithin24Characters');
    else if (!/[\p{L}\p{N}]/u.test(word))
      issue.value = t('writer.includeLetterOrNumberEachTag');
    if (issue.value) {
      mode.value = 'settings';
      return false;
    }
    const found = pool.value.find((v) => tagKey(v.text) === tagKey(word));
    values.push(found?.text || word);
  }
  typing.value = '';
  if (values.length !== tags.value.length) emit('patch', { tags: values });
  return true;
}
function key(ev: KeyboardEvent) {
  if (ev.isComposing) return;
  if (['Enter', ',', '，', ';', '；', '、'].includes(ev.key)) {
    ev.preventDefault();
    commit();
  } else if (ev.key === 'Backspace' && !typing.value && tags.value.length)
    remove(tags.value.length - 1);
  else if (ev.key === 'Escape') {
    typing.value = '';
    issue.value = '';
  }
}
function openTags() {
  mode.value = 'settings';
  nextTick(() => input.value?.focus());
}
function pasted(ev: ClipboardEvent) {
  const copy = ev.clipboardData?.getData('text');
  if (!copy || !/[，,、\n;；]/.test(copy)) return;
  ev.preventDefault();
  typing.value += copy;
  commit();
}
defineExpose({ commit, openTags });
</script>
<template>
  <aside
    class="story-options"
    :class="{ 'work-options': work }"
    :aria-label="work ? t('writer.workOptions') : t('writer.storyOptions')"
  >
    <header class="spread">
      <div class="row">
        <button :aria-pressed="mode === 'settings'" @click="mode = 'settings'">
          {{ t('writer.settings') }}
        </button>
        <button :aria-pressed="mode === 'outline'" @click="mode = 'outline'">
          {{ t('writer.outline') }}
        </button>
        <button
          class="files-tab"
          v-if="work && draft.assets?.length"
          :aria-pressed="mode === 'files'"
          @click="mode = 'files'"
        >
          {{ t('writer.files') }} <small>{{ draft.assets.length }}</small>
        </button>
      </div>
      <button class="icon-btn" :aria-label="t('writer.closePanel')" @click="emit('close')">
        <Icon name="x" />
      </button>
    </header>
    <div v-if="mode === 'settings'" class="settings-copy">
      <label v-if="'type' in draft" class="field">
        {{ t('writer.topic') }}
        <select v-model.number="subject" name="subject">
          <option :value="0">{{ t('writer.uncategorized') }}</option>
          <option v-for="i in fields" :key="i" :value="i">{{ localize(named('subject', i, subjects[i])) }}</option>
        </select>
      </label>
      <label class="field" v-else
        >{{ t('common.category') }}
        <select v-model="category">
          <option v-for="id in cats" :key="id" :value="id">
            {{ localize(named('article', id, storyCategories[id])) }}
          </option>
        </select>
      </label>
      <section class="tag-box">
        <div class="spread">
          <label for="tag-draft">{{ work ? t('writer.tags') : t('writer.storyTags') }}</label
          ><span class="muted">{{ tags.length }} / {{ maxTags }}</span>
        </div>
        <div class="tag-editor">
          <button
            v-for="(tag, i) in tags"
            :key="tag"
            :aria-label="t('writer.removeTag') + tag"
            @click="remove(i)"
          >
            <span>#{{ tag }}</span
            ><Icon name="x" />
          </button>
          <input
            id="tag-draft"
            ref="input"
            v-model="typing"
            :placeholder="
              tags.length === maxTags
                ? t('common.limitReached')
                : tags.length
                  ? t('writer.addTag')
                  : t('writer.typeATagAndPressEnter')
            "
            :maxlength="150"
            :aria-invalid="!!issue"
            @keydown="key"
            @paste="pasted"
            @blur="commit()"
            @input="issue = ''"
          />
          <button
            v-if="typing"
            class="commit-tag"
            @mousedown.prevent
            @click="commit()"
            :aria-label="t('writer.addTag')"
          >
            <Icon name="plus" />
          </button>
        </div>
        <p class="tag-warning" v-if="issue" role="alert">{{ issue }}</p>
        <div v-if="tags.length < maxTags && suggestions.length" class="suggestions">
          <span>{{ t('writer.popularTags') }}</span>
          <div class="row">
            <button
              v-for="item in suggestions"
              :key="item.text"
              @mousedown.prevent
              @click="commit(item.text)"
            >
              #{{ item.text }}
            </button>
          </div>
        </div>
      </section>
      <CreditEditor v-if="work" :draft="work" @patch="emit('patch', $event)" />
      <label v-if="work" class="field">
        {{ t('writer.relatedCourse') }}
        <select v-model.number="courseId" name="course">
          <option :value="0">{{ t('writer.noCourse') }}</option>
          <option v-for="c in courses" :key="c.id" :value="c.id">{{ localize(c.title) }}</option>
        </select>
      </label>
      <label class="field"
        ><span class="spread"
          >{{ t('common.summary') }}<span class="muted">{{ draft.summary?.length || 0 }} / 160</span></span
        >
        <textarea
          v-model="summary"
          :rows="work ? 3 : 4"
          maxlength="160"
          :placeholder="t('writer.optionalLeaveBlankUseExcerpt')"
        ></textarea>
      </label>
      <p class="share-note">
        <Icon name="globe" />{{ visibilityNote }}
      </p>
    </div>
    <div v-else-if="mode === 'files'" class="file-list">
      <button class="asset-row" v-for="file in draft.assets" :key="file.id" @click="locate(file)">
        <Art v-if="file.kind === 'image'" set="community" :index="'upload:' + file.id" />
        <span v-else class="file-icon"
          ><Icon :name="file.kind === 'video' ? 'video-camera' : 'paperclip'"
        /></span>
        <span class="asset-text">
          <strong class="truncate" :title="file.name">{{ file.name }}</strong>
          <small
            >{{ sizeLabel(file.size)
            }}<span v-if="file.slot === cover"> · {{ t('writer.cover') }}</span></small
          >
        </span>
        <span>{{ slots.has(file.slot) ? t('writer.find') : t('writer.insert') }}</span>
      </button>
      <p class="share-note">
        {{
          t('writer.onlyFilesReferencedTextArePublishedFirst')
        }}
      </p>
    </div>
    <div v-else class="writing-outline">
      <strong>{{ draft.title || (work ? t('writer.untitled') : t('writer.untitledStory')) }}</strong>
      <button
        v-for="c of chapters"
        :key="c.position"
        :style="{ paddingLeft: Math.max(0, c.level - 2) * 12 + 6 + 'px' }"
        @click="emit('jump', c.position)"
      >
        {{ c.title }}
      </button>
      <p v-if="!chapters.length">
        {{
          t('writer.insertHeadingsFromToolbarNavigateDraftHere')
        }}
      </p>
    </div>
  </aside>
</template>
<style scoped>
.story-options {
  min-width: 0;
  overflow: auto;
  background: white;
  border: 1px solid var(--edge);
  border-radius: 5px;
  color: var(--ink);
  overflow-wrap: anywhere;
  scrollbar-width: thin;
}
.story-options header {
  padding: 9px 13px 9px 20px;
  border-bottom: 1px solid var(--edge);
  position: sticky;
  top: 0;
  background: white;
  z-index: 2;
}
header .row {
  gap: 21px;
}
.work-options header .row {
  gap: 14px;
}
.work-options header .row button {
  font-size: 14px;
}
.files-tab small {
  color: var(--link);
  font-size: 12px;
}
.file-list {
  margin: 6px auto 0;
  padding: 0 16px;
  max-width: 600px;
}
.asset-row {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr) auto;
  align-items: center;
  text-align: left;
  gap: 10px;
  width: 100%;
  padding: 13px 0;
  font-size: 13px;
  color: var(--link);
}
.asset-row + .asset-row {
  border-top: 1px solid var(--edge);
}
.asset-row .file-icon,
.asset-row :deep(.art) {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  font-size: 18px;
  border-radius: 6px;
  background: var(--wash);
}
.asset-text {
  display: grid;
  gap: 3px;
  color: var(--muted);
}
.asset-text strong {
  font-weight: 550;
  color: var(--ink);
}
.asset-text small {
  font-size: 12px;
}
.asset-row:hover .asset-text strong {
  color: var(--link);
}
.asset-text small span {
  color: var(--link);
  font-weight: 530;
}
header .row button {
  font-weight: 590;
  color: var(--muted);
  font-size: 15px;
  position: relative;
  line-height: 38px;
}
header .row button[aria-pressed='true'] {
  font-weight: 680;
  color: var(--ink);
}
header .row button[aria-pressed='true']::after {
  content: '';
  position: absolute;
  bottom: -10px;
  height: 2px;
  left: 0;
  right: 0;
  background: var(--action);
}
header .icon-btn {
  min-height: 32px;
  width: 32px;
  color: var(--muted);
}
.settings-copy,
.writing-outline {
  padding: 22px 20px;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 24px;
}
.settings-copy .field {
  margin: 0;
  gap: 9px;
  display: grid;
  font-weight: 600;
  font-size: 14px;
  grid-template-columns: minmax(0, 1fr);
}
.work-options .settings-copy {
  gap: 16px;
  padding-block: 16px;
}
.work-options .share-note {
  padding-top: 13px;
}
.work-options select {
  text-overflow: ellipsis;
}
.work-options .suggestions {
  margin-top: 10px;
}
.work-options .suggestions .row {
  margin-top: 4px;
}
.settings-copy .muted {
  font-weight: 450;
  font-size: 12px;
}
.settings-copy .field select,
.settings-copy .field textarea,
.tag-editor {
  border: 1px solid #dce1e7;
  border-radius: 6px;
  padding: 10px 11px;
  font-size: 14px;
  font-weight: 450;
  line-height: 1.65;
  display: block;
  width: 100%;
}
.settings-copy .field textarea {
  min-height: 86px;
}
.tag-box label {
  font-weight: 600;
  font-size: 14px;
}
.tag-box .tag-editor {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  margin-top: 9px;
  padding: 7px 9px;
}
.tag-editor input {
  border: 0;
  min-width: 96px;
  flex: 1;
  padding: 2px 0;
  outline: none;
  background: transparent;
}
.tag-editor:focus-within {
  box-shadow: 0 0 0 2px #365b8050;
  border-color: var(--link);
}
.tag-editor button {
  font-size: 13px;
  max-width: 100%;
  color: var(--action);
  background: var(--accent);
  padding: 3px 8px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  text-align: left;
}
.tag-editor .icon {
  flex: none;
}
.tag-editor button:hover {
  background: var(--accent-strong);
}
.tag-editor .commit-tag {
  padding: 5px;
}
.tag-warning {
  color: #993c34;
  font-size: 13px;
  margin-top: 8px;
}
.suggestions {
  margin-top: 14px;
  font-size: 13px;
  color: var(--muted);
}
.suggestions .row {
  margin-top: 6px;
  flex-wrap: wrap;
  gap: 3px 12px;
}
.suggestions button {
  color: var(--link);
  font-size: 13px;
  line-height: 1.9;
  text-align: left;
}
.suggestions button:hover {
  text-decoration: underline;
  text-underline-offset: 4px;
}
.share-note {
  padding-top: 18px;
  border-top: 1px solid var(--edge);
  font-weight: 410;
  font-size: 13px;
  line-height: 1.8;
  color: var(--muted);
}
.share-note .icon {
  vertical-align: -2px;
  margin-right: 7px;
}
.writing-outline {
  gap: 5px;
}
.writing-outline strong {
  font-size: 17px;
  margin-bottom: 12px;
}
.writing-outline button {
  font-size: 14px;
  text-align: left;
  padding: 6px;
  color: var(--link);
  border-radius: 5px;
}
.writing-outline button:hover {
  background: var(--wash);
}
.writing-outline p {
  font-size: 14px;
  line-height: 1.75;
  color: var(--muted);
}
@media (max-width: 840px) {
  .story-options {
    border: none;
    border-radius: 0;
  }
  .settings-copy,
  .writing-outline {
    max-width: 600px;
    width: 100%;
    margin: auto;
  }
  .tag-editor input {
    font-size: 16px;
  }
}
</style>
