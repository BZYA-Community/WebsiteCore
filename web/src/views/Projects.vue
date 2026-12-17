<template>
  <SPage class="projects-page" :title="t('project.pageTitle')">
    <template #heading>
      <div class="projects-head">
        <h1 class="lift"><span>{{ t('project.pageTitle') }}<sup v-if="total" class="num" aria-hidden="true">{{ total }}</sup></span></h1>
        <form class="project-search" role="search" @submit.prevent="applyFilters">
          <div class="project-search-field"><SInput
            size="lg" :value="keyword" type="search" enterkeyhint="search" :placeholder="t(tagFilter ? 'project.searchWithin' : 'project.searchName')" :aria-label="t('project.searchName')"
            @update:value="typeKeyword" @compositionstart="composing = true" @compositionend="endComposing" @keydown.delete="keyword || !tagFilter || filterByTag('')" @keydown.esc="clearFilters"
          >
            <template v-if="tagFilter" #prefix><Transition name="pop" appear><button :key="tagFilter" type="button" class="project-search-token" :aria-label="t('project.removeTag', { tag: tagFilter })" @click="filterByTag('')"><span class="truncate">#{{ tagFilter }}</span><i-ph-x-bold /></button></Transition></template>
            <template #suffix><button v-if="keyword || tagFilter" type="button" class="s-input-btn" :aria-label="t('project.clearSearch')" @click="clearFilters"><i-ph-x-bold /></button><i-ph-magnifying-glass-bold v-else aria-hidden="true" /></template>
          </SInput></div>
          <SButton icon size="lg" variant="plain" tone="neutral" :loading="loading && !!projects.length" :aria-label="t('project.refresh')" @click="loadProjects"><i-ph-arrow-clockwise-bold /></SButton>
          <SButton class="project-publish" size="lg" variant="prominent" @click="startPublishing"><template #icon><i-ph-plus-bold /></template>{{ t('project.publishProject') }}</SButton>
          <div v-if="suggestions.length || customTag" class="project-search-tags" :aria-label="t('project.searchTag')" role="group">
            <button v-if="customTag" type="button" class="is-custom" @click="useCustomTag">{{ t('project.searchAsTag', { tag: customTag }) }}</button>
            <button type="button" :aria-pressed="!tagFilter" @click="tagFilter && filterByTag('')"><span>{{ t('project.allTags') }}</span></button>
            <button v-for="tag in suggestions" :key="tag" type="button" :aria-pressed="tag === tagFilter" @click="pickTag(tag)"><span>{{ tag }}</span></button>
          </div>
        </form>
      </div>
    </template>

    <div v-if="loading && projects.length === 0" class="project-wait" aria-hidden="true"><i v-for="n in 4" :key="n" /></div>

    <SEmpty v-else-if="loadFailed" :title="t('project.loadFailed')" :description="t('project.loadFailedHint')"><template #action><SButton size="lg" variant="prominent" @click="loadProjects">{{ t('project.retry') }}</SButton></template></SEmpty>

    <section v-else-if="projects.length === 0" class="projects-none" :class="{ 'is-first': !filtered }">
      <h2>{{ filtered ? t('project.noMatchFor', { word: nothingFor }) : t('project.emptyTitle') }}</h2>
      <p>{{ t(filtered ? 'project.noMatchHint' : 'project.empty') }}</p>
      <SButton v-if="filtered" size="lg" variant="prominent" @click="clearFilters">{{ t('project.showAll') }}</SButton><SButton v-else size="lg" variant="prominent" @click="startPublishing">{{ t('project.publishFirst') }}</SButton>
    </section>

    <template v-else>
      <p class="project-count" :class="{ 'sr-only': !filtered }" role="status">{{ filtered ? t('project.matchCount', total) : t('project.projectCount', total) }}</p>
      <div class="project-index" :class="{ 'is-stale': loading }">
        <template v-for="{ project, feature } in arranged" :key="project.id">
          <project-card v-if="feature" :project="project" feature tag-clickable @tag-click="filterByTag" />
          <project-card v-else v-reveal :project="project" row tag-clickable @tag-click="filterByTag" />
        </template>
      </div>
      <SPagination :page="page" :page-size="pageSize" :item-count="total" :disabled="loading" class="project-pagination" @update:page="changePage" />
      <button type="button" class="projects-add" @click="startPublishing"><span>{{ t('project.addYours') }}</span><i-ph-arrow-right-bold aria-hidden="true" /></button>
    </template>

    <SSheet v-model:show="showEditor" class="project-editor" :title="t('project.editorTitle')" :width="620" :closable="!submitting" :mask-closable="!submitting && !hasDraft">
      <SNotice v-if="teamPost" tone="accent">{{ t('project.fromTeam') }}</SNotice>
      <project-form
        ref="uploadRef" v-model:url="draft.url" v-model:title="draft.title" v-model:intro="draft.intro" v-model:image-url="imageUrlInput" form-id="project-create" :repository="repository" :link-error="linkError" :tags="draft.tags" :presets="PRESET_TAGS" :file-list="fileQueue" :submitting="submitting" :title-max="PROJECT_TITLE_MAX_LENGTH" :intro-max="PROJECT_INTRO_MAX_LENGTH" :upload-action="uploadGateway" :upload-headers="{ Authorization: uploadToken }"
        :on-before-upload="beforeUpload" :on-finish="finishUpload" :on-error="failUpload" :on-remove="removeUpload" @update:url="linkError = ''" @update:file-list="updateUpload" @update-tags="updateTags" @validate="validateLink" @add-image="addImageUrl" @submit="submitProject"
      />
      <template #footer>
        <SButton size="lg" :disabled="submitting" @click="showEditor = false">{{ t('common.cancel') }}</SButton>
        <SButton size="lg" type="submit" form="project-create" variant="prominent" :loading="submitting" :disabled="uploading">{{ t(uploading ? 'project.uploading' : 'project.publish') }}</SButton>
      </template>
    </SSheet>
  </SPage>
</template>

<script setup lang="ts">
import { createProject, getProjects } from '@/api/project';
import type { ProjectItem } from '@/api/project';
import ProjectCard from '@/components/project-card.vue';
import { projectListSnapshot } from '@/composables/useSharedProject';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { useStoreMain } from '@/store/main';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { parseProjectRepository } from '@/utils/github-repository';
import { hasUnsafeTextFormat, nameInputError } from '@/utils/text-input';
import type { UploadFileInfo, UploadInst, UploadOnFinish } from '@/ui';
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

// The Markdown editor is heavy and most visitors only browse.
const ProjectForm = defineAsyncComponent(() => import('@/components/project/project-form.vue'));

const PROJECT_TITLE_MAX_LENGTH = 30;
const PROJECT_INTRO_MAX_LENGTH = 800;
const pageSize = 12;
const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const storeUser = useStoreUser();
const storeMain = useStoreMain();
const projects = ref<ProjectItem[]>([]);
const page = ref(1);
const keyword = ref('');
const tagFilter = ref('');
const total = ref(0);
const loading = ref(false);
const loadFailed = ref(false);
let projectRequestRevision = 0;
const showEditor = ref(false);
const submitting = ref(false);
const uploadRef = ref<UploadInst>();
const fileQueue = ref<UploadFileInfo[]>([]);
const uploadedImages = ref<{ id: string; content: string }[]>([]);
const draft = reactive({ title: '', intro: '', url: '', tags: [] as string[] });
const repository = computed(() => parseProjectRepository(draft.url));
const imageUrlInput = ref('');
let nextImageID = 0;
let editorRevision = 0;

const PRESET_TAGS = [
  'AI/ML', 'Web', 'Mobile', 'Hardware', 'Data',
  'In Progress', 'Completed', 'Recruiting',
  'Beginner', 'Intermediate', 'Advanced',
];

function addImageUrl() {
  if (!showEditor.value || submitting.value || !imageUrlInput.value.trim()) return;
  const url = safeExternalURL(imageUrlInput.value);
  if (!url) return window.$message.warning(t('project.imageUrlInvalid'));
  if (fileQueue.value.length >= 6) {
    window.$message.warning(t('project.imagesMax'));
    return;
  }
  const id = `url-${++nextImageID}`;
  fileQueue.value.push({
    id,
    name: url.split('/').pop() || 'image',
    status: 'finished',
    url,
  } as UploadFileInfo);
  uploadedImages.value.push({ id, content: url });
  imageUrlInput.value = '';
}

const linkError = ref('');
const uploadType = ref('public/image');
const { beforeUpload } = useMediaUpload(uploadType);
const uploadGateway = `${import.meta.env.VITE_HOST}/v1/attachment`;
const uploadToken = computed(() =>
  storeUser.userInfo.id
    ? `Bearer ${localStorage.getItem(TOKEN_KEY) || ''}`
    : '',
);
const uploading = computed(() =>
  fileQueue.value.some(
    (file) => file.status === 'pending' || file.status === 'uploading',
  ),
);

function safeExternalURL(value: string) {
  try {
    const parsed = new URL(value.trim());
    return ['http:', 'https:'].includes(parsed.protocol) ? parsed.href : '';
  } catch {
    return '';
  }
}

async function loadProjects() {
  const revision = ++projectRequestRevision;
  const params = {
    keyword: keyword.value.trim() || undefined,
    tag: tagFilter.value.trim() || undefined,
    page: page.value,
    page_size: pageSize,
  };
  loading.value = true;
  loadFailed.value = false;
  try {
    const result = await getProjects(params);
    if (revision !== projectRequestRevision) return;
    projects.value = result.list || [];
    total.value = result.pager.total_rows;
    if (!projects.value.length && total.value && page.value > 1) {
      // A shared link or a removed project can leave us past the last page.
      changePage(Math.ceil(total.value / pageSize));
      return;
    }
    rememberTags(projects.value);
    projectListSnapshot.value = { keyword: keyword.value, tag: tagFilter.value, page: page.value, total: total.value, list: projects.value };
  } catch {
    if (revision === projectRequestRevision) loadFailed.value = true;
  } finally {
    if (revision === projectRequestRevision) loading.value = false;
  }
}

/* ---------- search: one field; a tag becomes a token inside it ---------- */
const composing = ref(false);
const filtered = computed(() => Boolean(keyword.value.trim() || tagFilter.value));
let typingTimer: ReturnType<typeof setTimeout> | undefined;

function applyFilters() {
  clearTimeout(typingTimer);
  page.value = 1;
  syncAddress();
  void loadProjects();
}
function typeKeyword(value: string) {
  keyword.value = value;
  clearTimeout(typingTimer);
  if (!composing.value) typingTimer = setTimeout(applyFilters, 320);
}
function endComposing() {
  composing.value = false;
  typeKeyword(keyword.value);
}
function clearFilters() {
  if (!keyword.value && !tagFilter.value) return;
  keyword.value = '';
  tagFilter.value = '';
  applyFilters();
}
function filterByTag(tag: string) {
  tagFilter.value = tag;
  applyFilters();
  window.scrollTo({ top: 0, behavior: 'smooth' });
}
/** From the chip row: the half-typed word was a way to find the tag, so it goes away. */
function pickTag(tag: string) {
  if (keyword.value.trim() && tag.toLowerCase().includes(keyword.value.trim().toLowerCase())) keyword.value = '';
  filterByTag(tag === tagFilter.value ? '' : tag);
}
function useCustomTag() {
  const tag = customTag.value;
  keyword.value = '';
  filterByTag(tag);
}
function changePage(next: number) {
  page.value = next;
  syncAddress();
  window.scrollTo({ top: 0, behavior: 'smooth' });
  void loadProjects();
}

const knownTags = ref<string[]>([]);
function rememberTags(list: ProjectItem[]) {
  knownTags.value = [...new Set([...knownTags.value, ...list.flatMap((project) => project.tags)])];
}
const suggestions = computed(() => {
  const text = keyword.value.trim().toLowerCase();
  const matching = text ? knownTags.value.filter((tag) => tag.toLowerCase().includes(text)) : [];
  return (matching.length ? matching : knownTags.value).slice(0, 14);
});
const customTag = computed(() => {
  const text = keyword.value.trim().replace(/^[#＃]/, '');
  return text && text !== tagFilter.value && !suggestions.value.some((tag) => tag.toLowerCase() === text.toLowerCase()) ? text : '';
});

/* The address bar carries the search, so links, reload and Back all work. */
function readAddress() {
  const text = (value: unknown) => (typeof value === 'string' ? value : '');
  return { keyword: text(route.query.q), tag: text(route.query.tag), page: Math.max(1, Math.trunc(Number(route.query.p)) || 1) };
}
function syncAddress() {
  void router.replace({ name: 'projects', query: {
    ...(keyword.value.trim() && { q: keyword.value.trim() }),
    ...(tagFilter.value && { tag: tagFilter.value }),
    ...(page.value > 1 && { p: String(page.value) }),
  } });
}
function adoptAddress() {
  const next = readAddress();
  if (next.keyword === keyword.value.trim() && next.tag === tagFilter.value && next.page === page.value) return false;
  clearTimeout(typingTimer);
  keyword.value = next.keyword;
  tagFilter.value = next.tag;
  page.value = next.page;
  return true;
}

/* ---------- layout: the most followed project opens the page, the rest are a catalogue ---------- */
const arranged = computed(() => {
  const list = projects.value.map((project) => ({ project, feature: false }));
  if (filtered.value || page.value !== 1 || !list.length) return list;
  const lead = list.reduce((best, item) => (item.project.follow_count > best.project.follow_count ? item : best));
  return [{ ...lead, feature: true }, ...list.filter((item) => item !== lead)];
});
const nothingFor = computed(() => keyword.value.trim() || `#${tagFilter.value}`);

function startPublishing() {
  if (showEditor.value || submitting.value) return;
  if (!storeUser.userLogined) {
    storeMain.triggerAuth(true);
    storeMain.triggerAuthKey('signin');
    return;
  }
  if (
    !storeUser.hasPermission('post.create') ||
    !storeUser.hasPermission('content.upload')
  ) {
    window.$message.warning(t('project.noPermission'));
    return;
  }
  resetDraft();
  showEditor.value = true;
}

function updateTags(tags: string[]) {
  if (tags.length > 8) return window.$message.warning(t('project.tagsMax'));
  draft.tags = tags;
}

const hasDraft = computed(() => Boolean(draft.url.trim() || draft.title.trim() || draft.intro.trim() || draft.tags.length || fileQueue.value.length));

function validateLink() {
  linkError.value = repository.value ? '' : t('project.repositoryInvalid');
}

function updateUpload(list: UploadFileInfo[]) {
  fileQueue.value = list;
}
const finishUpload: UploadOnFinish = ({ file, event }) => {
  if (
    !showEditor.value ||
    !fileQueue.value.some((current) => current.id === file.id)
  ) return file;
  try {
    const request = event?.target as XMLHttpRequest | null;
    const data = JSON.parse(request?.response || '{}');
    if (data.code !== 0 || !data.data?.content) throw new Error();
    uploadedImages.value = uploadedImages.value.filter((image) => image.id !== file.id);
    uploadedImages.value.push({ id: file.id, content: data.data.content });
    return file;
  } catch {
    file.status = 'error';
    window.$message.error(t('compose.uploadFailed'));
    return file;
  }
};
function failUpload() {
  window.$message.error(t('compose.uploadFailed'));
}
function removeUpload({ file }: { file: UploadFileInfo }) {
  if (submitting.value) return false;
  uploadedImages.value = uploadedImages.value.filter((item) => item.id !== file.id);
  return true;
}

/* A finished team-up hands over with ?team=<post>; its people become members. */
const teamPost = ref(0);
function adoptTeam() {
  const id = Number(route.query.team);
  if (!(id > 0)) return;
  startPublishing();
  if (showEditor.value) teamPost.value = id;
  syncAddress();
}

function resetDraft() {
  teamPost.value = 0;
  Object.assign(draft, { title: '', intro: '', url: '', tags: [] });
  linkError.value = '';
  uploadedImages.value = [];
  fileQueue.value = [];
  imageUrlInput.value = '';
  uploadRef.value?.clear();
}

async function submitProject() {
  if (submitting.value || uploading.value || !showEditor.value) return;
  const tags = [...new Set(draft.tags.map((tag) => tag.trim()).filter(Boolean))];
  if (tags.length > 8) return window.$message.warning(t('project.tagsMax'));
  const title = draft.title.trim();
  const fields = [draft.title, ...draft.tags];
  const error = hasUnsafeTextFormat(draft.intro) ? 'errors.codes.E30029' : fields.map(value => nameInputError(value, true)).find(Boolean);
  if (error) return window.$message.warning(t(error));
  const orderedImages = fileQueue.value
    .map((file) => uploadedImages.value.find((image) => image.id === file.id))
    .filter((image): image is { id: string; content: string } =>
      Boolean(image),
    )
    .map((image) => image.content);
  const url = repository.value?.url;
  if (!url) return validateLink();
  const revision = editorRevision;
  submitting.value = true;
  try {
    await createProject({
      title,
      intro: draft.intro.trim(),
      url,
      images: orderedImages,
      tags,
      ...(teamPost.value > 0 && { team_post_id: teamPost.value }),
    });
    if (revision !== editorRevision) return;
    window.$message.success(t('project.publishSuccess'));
    showEditor.value = false;
    resetDraft();
    keyword.value = '';
    tagFilter.value = '';
    page.value = 1;
    syncAddress();
    await loadProjects();
  } catch {
    // The request interceptor reports the error; keep the draft open for retry.
  } finally {
    if (revision === editorRevision) submitting.value = false;
  }
}

watch(showEditor, (show) => {
  if (!show) {
    ++editorRevision;
    submitting.value = false;
    resetDraft();
  }
}, { flush: 'sync' });
onBeforeUnmount(() => {
  clearTimeout(typingTimer);
  ++projectRequestRevision;
  ++editorRevision;
  showEditor.value = false;
  resetDraft();
});
onMounted(() => {
  adoptTeam();
  adoptAddress();
  const last = projectListSnapshot.value;
  if (last && last.keyword === keyword.value && last.tag === tagFilter.value && last.page === page.value) {
    projects.value = last.list;
    total.value = last.total;
    rememberTags(last.list);
  }
  void loadProjects();
});
watch(() => [route.query.q, route.query.tag, route.query.p], () => {
  if (route.name === 'projects' && adoptAddress()) void loadProjects();
});
</script>

<style>
/* The page is the container: --side takes a full-bleed plane back to the text margin, whatever the scrollbar takes. */
.projects-page.s-page { --side: calc(50vw - 50cqw); padding-bottom: 0; container-type: inline-size; }
.projects-head { display: grid; grid-template-columns: auto minmax(0, 760px); align-items: center; justify-content: space-between; gap: 12px clamp(32px, 6vw, 110px); padding: 14px 0 12px; } .projects-head h1 { font: var(--text-title-1); white-space: nowrap; } .projects-head sup { margin-left: 0.35em; color: var(--label-2); font-size: 1rem; font-weight: 600; letter-spacing: 0; line-height: 0; vertical-align: 0.7em; }
.project-search { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; align-items: center; gap: 0 10px; min-width: 0; } .project-search-field { min-width: 0; margin-right: 8px; } .project-search-field .s-input.is-lg { min-height: 52px; border-color: var(--label); } .project-search-field .s-input-fix:first-child { flex: 0 1 auto; min-width: 0; font-size: inherit; } .project-search-field .s-input input { min-width: 40%; } .project-search-field .s-input-btn { width: 44px; height: 44px; margin-right: -13px; color: var(--label); }
.project-search-token { display: inline-flex; align-items: center; gap: 8px; min-width: 0; max-width: min(240px, 40vw); min-height: 36px; padding: 0 10px; background: var(--accent); font: 600 1.0625rem / 1.3 var(--font); } .project-search-token svg { flex: none; font-size: 12px; }
/* Filters are words; the chosen one stands on the line. */
.project-search-tags { grid-column: 1 / -1; display: flex; gap: 24px; min-width: 0; overflow-x: auto; scrollbar-width: none; } .project-search-tags::-webkit-scrollbar { display: none; } .project-search-tags button { flex: none; min-height: 44px; color: var(--label-2); font: 600 1rem / 1.3 var(--font); transition: color 160ms ease; } .project-search-tags button > span { padding-bottom: 4px; background: linear-gradient(var(--label), var(--label)) 0 100% / 0% 3px no-repeat; transition: background-size 420ms var(--tide); } .project-search-tags button:is(:hover, [aria-pressed='true']) { color: var(--label); } .project-search-tags button[aria-pressed='true'] > span { background-size: 100% 3px; } .project-search-tags button:focus-visible { outline-offset: -3px; } .project-search-tags .is-custom { padding: 0 2px; color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 72% / 100% 0.7em no-repeat; }
.project-count { padding: 12px 0 18px; font: 600 1rem / 1.4 var(--font); } .project-index { transition: opacity 200ms ease; } .project-index.is-stale { opacity: 0.55; } .project-pagination { justify-content: flex-start; padding: 28px 0 8px; border-top: 1px solid var(--label); }
/* Lines waiting for their names. */
.project-wait { display: grid; } .project-wait i { display: grid; grid-template-columns: 200px 1fr; align-items: center; gap: 40px; height: 206px; border-top: 1px solid var(--label); } .project-wait i::before, .project-wait i::after { content: ''; height: 150px; background: var(--accent); transform-origin: 0 50%; animation: wait-tide 1500ms var(--tide) infinite alternate both; } .project-wait i::after { width: 52%; height: 34px; } .project-wait i:nth-child(2n)::after { width: 34%; } @keyframes wait-tide { from { transform: scaleX(0.06); } }
.projects-none { display: grid; justify-items: start; align-content: start; gap: 8px; min-height: calc(100svh - var(--nav-h) - 220px); padding: clamp(48px, 9vw, 128px) 0 72px; } .projects-none h2 { max-width: 100%; font: var(--text-title-1); overflow-wrap: anywhere; } .projects-none p { color: var(--label-2); font-size: 1.0625rem; } .projects-none .s-btn { margin-top: 18px; } .projects-none.is-first { align-content: end; min-height: calc(100svh - var(--nav-h) - 110px); margin: 0 calc(50% - 50vw); padding-inline: var(--side); background: var(--accent); } .projects-none.is-first p { color: var(--label); }
/* The last line of the catalogue is yours. */
.projects-add { display: flex; align-items: center; justify-content: space-between; gap: 24px; width: 100vw; min-height: clamp(128px, 14vw, 200px); margin: 0 calc(50% - 50vw); padding: 0 var(--side); background: linear-gradient(var(--label), var(--label)) 0 100% / 100% 0% no-repeat var(--accent); text-align: start; font: var(--text-title-1); letter-spacing: -0.03em; transition: background-size 620ms var(--tide), color 200ms ease 180ms; } .projects-add svg { flex: none; font-size: 0.9em; transition: transform 620ms var(--ease-out); } .projects-add:focus-visible { outline-offset: -8px; } @media (hover: hover) { .projects-add:hover { color: var(--accent); background-size: 100% 100%; } .projects-add:hover svg { transform: translateX(8px); } }
.project-index + .projects-add { margin-top: 0; } .project-pagination + .projects-add { margin-top: 40px; }
@media (max-width: 1100px) { .projects-head { grid-template-columns: minmax(0, 1fr) auto auto; gap: 4px 10px; } .project-search { display: contents; } .projects-head h1 { grid-area: 1 / 1; } .project-search > .s-btn { grid-area: 1 / 2; align-self: center; } .project-search > .project-publish { grid-column: 3; } .project-search-field, .project-search-tags { grid-column: 1 / -1; margin-right: 0; } }
@media (max-width: 821px) { .projects-page.s-page { padding-bottom: calc(var(--tabbar-h) + var(--safe-b)); } .projects-head { padding: calc(14px + var(--safe-t)) 0 6px; } .project-search-tags { margin: 0 calc(var(--gutter) * -1); padding: 0 var(--gutter); } .project-wait i { height: 190px; } .project-wait i::before { height: 60px; } .projects-none { min-height: calc(100svh - 244px); } }
</style>
