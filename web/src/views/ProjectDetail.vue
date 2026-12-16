<template>
  <SPage class="project-detail" :class="{ 'is-open': shown && !notFound && !loadFailed }" :title="shown?.title || t('project.detailPageTitle')" :large="!shown && !loading" back :back-to="backTo" :back-label="t('project.backToProjects')">
    <template v-if="canEdit" #toolbar><SButton variant="prominent" :disabled="following" @click="openEditor"><template #icon><i-ph-pencil-simple-bold /></template>{{ t('project.edit') }}</SButton></template>

    <template v-if="shown && !notFound && !loadFailed" #heading>
      <div :key="shown.id" class="detail-launch" :class="{ 'is-plain': !shown.images.length }">
        <div ref="plane" class="detail-header" :style="{ '--plane': `${planeHeight}px` }">
          <div class="detail-heading">
            <h1 class="lift" :style="titleSize(shown.title)"><span>{{ shown.title }}</span></h1>
            <p v-if="tagline" class="detail-tagline">{{ tagline }}</p>
            <router-link class="creator" :to="{ name: 'user', query: { s: shown.creator.username } }"><SAvatar :size="36" :src="shown.creator.avatar" :name="shown.creator.nickname" /><span class="truncate">{{ shown.creator.nickname }}</span></router-link>
          </div>
          <div class="project-actions">
            <SButton class="detail-follow" size="lg" :variant="shown.followed ? 'gray' : 'prominent'" :loading="following" :aria-pressed="shown.followed" :aria-disabled="!project || undefined" @click="toggleFollow"><template #icon><Transition name="pop" mode="out-in"><i-ph-heart-fill v-if="shown.followed" /><i-ph-heart-bold v-else /></Transition></template>{{ shown.followed ? t('project.following') : t('project.follow') }}</SButton>
            <SButton v-if="repository" size="lg" :href="repository.url" target="_blank" rel="noopener noreferrer"><template #icon><i-simple-icons-codeberg v-if="repository.provider === 'codeberg'" /><i-ph-github-logo-fill v-else /></template>{{ t('project.viewCode') }}</SButton>
            <SButton v-else-if="shown.url" size="lg" :href="shown.url" target="_blank" rel="noopener noreferrer"><template #icon><i-ph-arrow-up-right-bold /></template>{{ t('project.visitProject') }}</SButton>
          </div>
        </div>
        <project-cover v-if="shown.images.length" class="detail-cover" :src="shown.images[0]" :alt="shown.title" :group="shown.images" />
      </div>
    </template>

    <SEmpty v-if="notFound" :title="t('project.notFound')" :description="t('project.notFoundHint')"><template #action><SButton size="lg" variant="prominent" :to="{ name: 'projects' }">{{ t('project.browseAll') }}</SButton></template></SEmpty>
    <SEmpty v-else-if="loadFailed" :title="t('project.loadFailed')" :description="t('project.loadFailedHint')"><template #action><SButton size="lg" variant="prominent" @click="loadProject">{{ t('project.retry') }}</SButton></template></SEmpty>
    <div v-else-if="!shown" class="detail-wait" aria-busy="true" aria-hidden="true"><i /><i /></div>

    <template v-else>
      <dl class="detail-facts">
        <div><dt>{{ t('project.followers') }}</dt><dd><SCount :value="shown.follow_count" /></dd></div>
        <div><dt>{{ t('project.members') }}</dt><dd class="num">{{ shown.members.length }}</dd></div>
        <div v-if="repository"><dt>{{ t('project.hostedOn') }}</dt><dd>{{ repository.provider === 'codeberg' ? 'Codeberg' : 'GitHub' }}</dd></div>
        <div><dt>{{ t('project.publishedOn') }}</dt><dd>{{ formatPrettyDate(shown.created_on) }}</dd></div>
      </dl>

      <section v-if="shown.images.length > 1" class="detail-shots">
        <header><h2>{{ t('project.screenshots') }}</h2><div v-if="scrollable" class="detail-shots-nav"><SButton icon size="lg" variant="plain" tone="neutral" :disabled="atStart" :aria-label="t('common.previous')" @click="slide(-1)"><i-ph-arrow-left /></SButton><SButton icon size="lg" variant="plain" tone="neutral" :disabled="atEnd" :aria-label="t('common.next')" @click="slide(1)"><i-ph-arrow-right /></SButton></div></header>
        <div ref="gallery" class="detail-gallery" @scroll.passive="measure" @load.capture="measure"><SImage v-for="(image, index) in shown.images" :key="image + index" :src="image" :alt="t('project.screenshotAlt', { title: shown.title, n: index + 1 })" :group="shown.images" /></div>
        <div v-if="scrollable" class="detail-shots-line" aria-hidden="true"><i :style="{ transform: `scaleX(${progress})` }" /></div>
      </section>

      <div class="detail-columns">
        <article v-if="!introIsTagline" class="detail-part">
          <h2>{{ t('project.detailKicker') }}</h2>
          <div class="project-readme">
            <div v-if="shown.intro" @click="handleIntroClick"><md-preview :id="`project-readme-${shown.id}`" :model-value="prepareMdRender(shown.intro)" :theme="editorTheme" no-mermaid no-echarts no-html /></div>
            <p v-else>{{ t(canEdit ? 'project.noIntroOwner' : 'project.noIntro') }}</p>
          </div>
        </article>
        <section v-if="repository" class="detail-part"><h2>{{ t('project.source') }}</h2><div><github-repository-card :repository="repository" class="repository-detail" /></div></section>
        <section class="detail-part side-card">
          <h2>{{ t('project.members') }}</h2>
          <div>
            <router-link v-for="member in shown.members" :key="member.user.id" class="member-row" :to="{ name: 'user', query: { s: member.user.username } }"><SAvatar :size="44" :src="member.user.avatar" :name="member.user.nickname" /><span class="truncate">{{ member.user.nickname }}</span><small>{{ member.role === 'owner' ? t('project.owner') : t('project.member') }}</small></router-link>
            <SButton class="detail-join" disabled><template #icon><i-ph-user-plus-bold /></template>{{ t('project.joinComingSoon') }}</SButton>
          </div>
        </section>
        <section v-if="shown.tags.length" class="detail-part"><h2>{{ t('project.tagsLabel') }}</h2><div class="detail-tags"><router-link v-for="tag in shown.tags" :key="tag" :to="{ name: 'projects', query: { tag } }"><span>{{ tag }}</span></router-link></div></section>
      </div>
      <project-timeline :project="shown" :can-write="isMember" />
      <project-discussion v-if="shown.post_id" :post-id="shown.post_id" @open="openDiscussion" />
    </template>

    <SSheet v-model:show="showEditor" class="project-editor-modal" :title="t('project.editTitle')" :width="620" :closable="!submitting" :mask-closable="false">
      <project-form
        ref="uploadRef" v-model:url="editDraft.url" v-model:title="editDraft.title" v-model:intro="editDraft.intro" v-model:image-url="imageUrlInput" v-model:file-list="fileQueue" form-id="project-edit" edit :generic="!repository" :repository="editRepository" :link-error="linkError" :tags="editDraft.tags" :presets="PRESET_TAGS" :submitting="submitting" :title-max="30" :intro-max="800" :upload-action="uploadGateway" :upload-headers="{ Authorization: uploadToken }"
        :on-before-upload="beforeUpload" :on-finish="finishUpload" :on-error="failUpload" :on-remove="removeUpload" @update:url="linkError = ''" @update-tags="updateTags" @validate="validateLink" @add-image="addImageUrl" @submit="submitEdit"
      />
      <template #footer>
        <SButton size="lg" :disabled="submitting" @click="showEditor = false">{{ t('common.cancel') }}</SButton>
        <SButton size="lg" type="submit" form="project-edit" variant="prominent" :loading="submitting" :disabled="uploading">{{ t(uploading ? 'project.uploading' : 'project.saveChanges') }}</SButton>
      </template>
    </SSheet>
  </SPage>
</template>

<script setup lang="ts">
import { followProject, getProject, unfollowProject, updateProject } from '@/api/project';
import type { ProjectItem } from '@/api/project';
import GithubRepositoryCard from '@/components/github-repository-card.vue';
import ProjectCover from '@/components/project/project-cover.vue';
import ProjectTimeline from '@/components/project/project-timeline.vue';
import ProjectDiscussion from '@/components/project/project-discussion.vue';
import { titleSize } from '@/components/project/title-size';
import { useMediaUpload } from '@/composables/useMediaUpload';
import { takeSharedProject } from '@/composables/useSharedProject';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { TOKEN_KEY, useStoreUser } from '@/store/user';
import { openExternalLink } from '@/utils/external-link';
import { formatPrettyDate } from '@/utils/formatTime';
import { parseProjectRepository } from '@/utils/github-repository';
import { hasUnsafeTextFormat, nameInputError } from '@/utils/text-input';
import { mdPlainText, mdTheme, prepareMdRender } from '@/utils/md-text';
import type { UploadFileInfo, UploadInst, UploadOnFinish } from '@/ui';
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));

const ProjectForm = defineAsyncComponent(() => import('@/components/project/project-form.vue'));

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
// Opened from the list: go back to it as it was. Opened directly: go up to the list.
const backTo = window.history.state?.back ? undefined : { name: 'projects' };
const editorTheme = computed(() => mdTheme(storeMain.theme));
const project = ref<ProjectItem>();
const loading = ref(false);
const following = ref(false);
const loadFailed = ref(false);
const notFound = ref(false);
const projectID = computed(() => Number(route.query.id));
// The card that was tapped paints the page while the real record loads; every action waits for `project`.
const shown = computed(() => project.value ?? takeSharedProject(projectID.value));
const repository = computed(() => shown.value ? parseProjectRepository(shown.value.url) : undefined);
const tagline = computed(() => {
  // Formulas and code make poor subtitles, and a long first paragraph is the introduction's job.
  const line = (shown.value?.intro ?? '').split('\n').find((text) => text.trim() && !/^\s*(#|```|\$\$|[-*+>|]|\d+\.)/.test(text)) ?? '';
  const plain = mdPlainText(line);
  return plain.includes('$') || plain.length > 90 ? '' : plain;
});
// A one-sentence introduction is already under the title; don't say it twice.
const introIsTagline = computed(() => Boolean(tagline.value) && shown.value?.intro.trim() === tagline.value);
let loadRequestRevision = 0;
let followRequestRevision = 0;

function hasErrorCode(error: unknown, code: number) {
  return typeof error === 'object' && error !== null
    && Number((error as { code?: unknown }).code) === code;
}

async function loadProject() {
  const revision = ++loadRequestRevision;
  showEditor.value = false;
  const id = projectID.value;
  ++followRequestRevision;
  project.value = undefined;
  following.value = false;
  loadFailed.value = false;
  notFound.value = false;
  if (!Number.isInteger(id) || id <= 0) {
    notFound.value = true;
    loading.value = false;
    return;
  }
  loading.value = true;
  try {
    const result = await getProject(id);
    if (revision !== loadRequestRevision) return;
    project.value = result.project;
  } catch (error) {
    if (revision !== loadRequestRevision) return;
    if (hasErrorCode(error, 30021)) notFound.value = true;
    else loadFailed.value = true;
  } finally {
    if (revision === loadRequestRevision) loading.value = false;
  }
}

async function toggleFollow() {
  if (!project.value || following.value || showEditor.value) return;
  if (!storeUser.userLogined) {
    storeMain.triggerAuth(true);
    storeMain.triggerAuthKey('signin');
    return;
  }
  if (!storeUser.hasPermission('community.interact')) {
    window.$message.warning(t('project.followNoPermission'));
    return;
  }
  const id = project.value.id;
  const followed = project.value.followed;
  const revision = ++followRequestRevision;
  following.value = true;
  try {
    const result = followed ? await unfollowProject(id) : await followProject(id);
    if (revision !== followRequestRevision || project.value?.id !== id) return;
    project.value.followed = result.status;
    project.value.follow_count = result.follow_count;
  } finally {
    if (revision === followRequestRevision) following.value = false;
  }
}

function openDiscussion() {
  if (project.value?.post_id) void router.push({ name: 'post', query: { id: project.value.post_id } });
}

function handleIntroClick(event: MouseEvent) {
  const anchor = (event.target as HTMLElement).closest('a');
  const href = anchor?.getAttribute('href') || '';
  const topic = href === '#' && /^[#＃](.+?)[#＃]?$/.exec(anchor?.textContent || '')?.[1];
  if (href === '#') event.preventDefault();
  if (topic) void router.push({ name: 'home', query: { q: topic, t: 'tag' } });
  else if (/^https?:\/\//.test(href) && openExternalLink(router, href, { trustedDomains: storeProfile.profile.trustedExternalDomains })) event.preventDefault();
}

// --- The opening plane stays put while the picture rises over it; a tall one scrolls to its end first. ---
const plane = ref<HTMLElement>();
const planeHeight = ref(0);
watch(plane, (el, _last, done) => {
  if (!el) return;
  const sized = new ResizeObserver(() => { planeHeight.value = el.offsetHeight; });
  sized.observe(el);
  done(() => sized.disconnect());
});

// --- Screenshots ---
const gallery = ref<HTMLElement>();
const scrollable = ref(false);
const atStart = ref(true);
const atEnd = ref(false);
const progress = ref(0);
function measure() {
  const el = gallery.value;
  if (!el) return;
  scrollable.value = el.scrollWidth > el.clientWidth + 4;
  atStart.value = el.scrollLeft < 8;
  atEnd.value = el.scrollLeft + el.clientWidth > el.scrollWidth - 8;
  progress.value = Math.min(1, (el.scrollLeft + el.clientWidth) / el.scrollWidth);
}
function slide(direction: number) {
  gallery.value?.scrollBy({ left: direction * gallery.value.clientWidth * 0.8, behavior: 'smooth' });
}
watch(() => shown.value?.images, () => void nextTick(measure));
onMounted(() => {
  measure();
  window.addEventListener('resize', measure, { passive: true });
});

// --- Edit ---
const isOwner = computed(() =>
  project.value && storeUser.userLogined && storeUser.userInfo.id
    ? project.value.creator_id === storeUser.userInfo.id
    : false,
);
const isMember = computed(() => !!project.value && storeUser.hasPermission('post.create') && project.value.members.some((member) => member.user.id === storeUser.userInfo.id));
const canEdit = computed(() => isOwner.value && storeUser.hasPermission('post.create') && storeUser.hasPermission('content.upload'));
const showEditor = ref(false);
const submitting = ref(false);
const linkError = ref('');
const editDraft = reactive({ title: '', intro: '', url: '', tags: [] as string[] });
const editRepository = computed(() => parseProjectRepository(editDraft.url));

// Upload state for edit dialog
const uploadRef = ref<UploadInst>();
const fileQueue = ref<UploadFileInfo[]>([]);
const uploadedImages = ref<{ id: string; content: string }[]>([]);
const imageUrlInput = ref('');
let nextImageID = 0;
let editorRevision = 0;
const uploadType = ref('public/image');
const { beforeUpload } = useMediaUpload(uploadType);
const uploading = computed(() => fileQueue.value.some((file) => file.status === 'pending' || file.status === 'uploading'));
const uploadGateway = `${import.meta.env.VITE_HOST}/v1/attachment`;
const uploadToken = computed(() =>
  storeUser.userInfo.id
    ? `Bearer ${localStorage.getItem(TOKEN_KEY) || ''}`
    : '',
);

const PRESET_TAGS = [
  'AI/ML', 'Web', 'Mobile', 'Hardware', 'Data',
  'In Progress', 'Completed', 'Recruiting',
  'Beginner', 'Intermediate', 'Advanced',
];

function openEditor() {
  if (!project.value || !canEdit.value || showEditor.value || submitting.value || following.value) return;
  ++editorRevision;
  const generatedTitle = repository.value?.name.slice(0, 30);
  editDraft.title = project.value.title === generatedTitle ? '' : project.value.title;
  editDraft.intro = project.value.intro;
  editDraft.url = project.value.url;
  editDraft.tags = [...project.value.tags];
  // Pre-fill images into upload state
  fileQueue.value = project.value.images.map((url, i) => ({
    id: `existing-${i}`,
    name: url.split('/').pop() || 'image',
    status: 'finished',
    url,
  } as UploadFileInfo));
  uploadedImages.value = project.value.images.map((url, i) => ({
    id: `existing-${i}`,
    content: url,
  }));
  imageUrlInput.value = '';
  linkError.value = '';
  showEditor.value = true;
}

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

function updateTags(tags: string[]) {
  if (tags.length > 8) return window.$message.warning(t('project.tagsMax'));
  editDraft.tags = tags;
}

function safeExternalURL(value: string) {
  try {
    const parsed = new URL(value.trim());
    return ['http:', 'https:'].includes(parsed.protocol) ? parsed.href : '';
  } catch {
    return '';
  }
}

function validateLink() {
  const externalURL = safeExternalURL(editDraft.url);
  const isCodeberg = externalURL && new URL(externalURL).hostname.replace(/\.$/, '') === 'codeberg.org';
  const url = editRepository.value?.url || (!repository.value && !isCodeberg && externalURL);
  linkError.value = url ? '' : repository.value || isCodeberg ? t('project.repositoryInvalid') : t('project.linkInvalid');
  return url;
}

function resetEditor() {
  ++editorRevision;
  submitting.value = false;
  Object.assign(editDraft, { title: '', intro: '', url: '', tags: [] });
  fileQueue.value = [];
  uploadedImages.value = [];
  imageUrlInput.value = '';
  linkError.value = '';
  uploadRef.value?.clear();
}

async function submitEdit() {
  if (submitting.value || uploading.value || !project.value || !showEditor.value || !canEdit.value) return;
  const url = validateLink();
  if (!url) return;
  const title = editDraft.title.trim();
  const tags = [...new Set(editDraft.tags.map((tag) => tag.trim()).filter(Boolean))];
  if (tags.length > 8) return window.$message.warning(t('project.tagsMax'));
  const fields = [editDraft.title, ...editDraft.tags];
  const error = hasUnsafeTextFormat(editDraft.intro) ? 'errors.codes.E30029' : fields.map(value => nameInputError(value, true)).find(Boolean);
  if (error) return window.$message.warning(t(error));
  if (!editRepository.value && !title) return window.$message.warning(t('project.titleRequired'));
  const orderedImages = fileQueue.value
    .map((file) => uploadedImages.value.find((image) => image.id === file.id))
    .filter((image): image is { id: string; content: string } => Boolean(image))
    .map((image) => image.content);
  const revision = editorRevision;
  const id = project.value.id;
  submitting.value = true;
  try {
    const result = await updateProject({
      id,
      title,
      intro: editDraft.intro.trim(),
      url,
      images: orderedImages,
      tags,
    });
    if (revision !== editorRevision || projectID.value !== id || project.value?.id !== id) return;
    project.value = result;
    showEditor.value = false;
    window.$message.success(t('project.saveSuccess'));
  } catch {
    // The request interceptor reports the error; keep the draft open for retry.
  } finally {
    if (revision === editorRevision) submitting.value = false;
  }
}

watch(showEditor, (show) => {
  if (!show) resetEditor();
}, { flush: 'sync' });
onBeforeUnmount(() => {
  window.removeEventListener('resize', measure);
  ++loadRequestRevision;
  ++followRequestRevision;
  showEditor.value = false;
  resetEditor();
});

watch(projectID, () => void loadProject(), { immediate: true });
</script>

<style>
.project-detail.s-page { padding-bottom: 0; } .project-detail:not(.is-open).s-page { padding-bottom: 120px; }
.project-detail { --side: calc(50vw - 50cqw); --full: calc(100cqw - 8px); container-type: inline-size; } .project-detail.is-open .s-topbar { margin-inline: calc(50% - 50vw); padding-inline: var(--side); transition: background-color 260ms ease; } .project-detail.is-open .s-topbar::after { right: var(--side); left: var(--side); } .project-detail.is-open .s-topbar:not(.is-stuck) { background: var(--accent); }
.detail-launch { margin: 0 calc(50% - 50vw); }
.detail-header { position: sticky; top: min(var(--nav-h) + 60px, 100svh - var(--plane, 0px)); display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: 0 48px; padding: clamp(8px, 1.4vw, 20px) var(--side) clamp(22px, 2.2vw, 32px); background: var(--accent); } .detail-heading { display: contents; }
.detail-heading h1 { grid-column: 1 / -1; max-width: 100%; padding-bottom: 0.14em; margin-bottom: 6px; font: 800 min(clamp(2.75rem, 1.4rem + 4.5vw, 5.5rem), calc(var(--full) / var(--word))) / 1.1 var(--font-display); letter-spacing: -0.045em; view-transition-name: project-name; } .detail-heading h1 > span { max-width: 100%; }
.detail-tagline { grid-column: 1; max-width: 32em; font: 500 clamp(1.125rem, 1rem + 0.4vw, 1.375rem) / 1.5 var(--font-display); letter-spacing: -0.01em; } .creator { grid-column: 1; justify-self: start; display: inline-flex; align-items: center; gap: 12px; max-width: 100%; min-height: 44px; margin-top: 8px; color: var(--label); font: 600 1rem / 1.4 var(--font); } .creator:hover span:last-child { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; }
.detail-header .project-actions { grid-column: 2; grid-row: 2 / span 2; display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 10px; } .detail-header .project-actions .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); } .detail-follow { min-width: 128px; } .detail-follow[aria-pressed='true'] svg { color: var(--heart); }
.detail-cover { position: relative; z-index: 1; height: min(62vw, 100svh - var(--nav-h)); min-height: 320px; view-transition-name: project-hero; } .detail-cover button.s-image { cursor: zoom-in; }
/* The picture starts on the text's own margins and fills the window as it comes up. */
@media (prefers-reduced-motion: no-preference) { @supports (animation-timeline: view()) { .detail-cover { animation: detail-open linear both; animation-timeline: view(); animation-range: cover 20% cover 52%; } } } @keyframes detail-open { from { clip-path: inset(0 var(--side)); } to { clip-path: inset(0); } }
.detail-facts { display: grid; grid-auto-columns: minmax(0, 1fr); grid-auto-flow: column; gap: 0 clamp(20px, 3vw, 48px); padding: clamp(32px, 4vw, 56px) 0 clamp(48px, 6vw, 88px); }
.detail-facts > div { min-width: 0; padding-top: 14px; border-top: 1px solid var(--label); } .detail-facts dt { color: var(--label-2); font: 500 0.9375rem / 1.4 var(--font); } .detail-facts dd { margin-top: 2px; font: 700 1.75rem / 1.35 var(--font-display); letter-spacing: -0.025em; }
.detail-shots { margin-bottom: clamp(48px, 7vw, 110px); } .detail-shots > header { display: flex; align-items: end; justify-content: space-between; min-height: 48px; margin-bottom: 18px; } .detail-shots h2, .detail-part > h2 { font: 700 1.75rem / 1.25 var(--font-display); letter-spacing: -0.025em; } .detail-shots-nav { display: flex; gap: 4px; margin-right: -12px; }
.detail-gallery { display: flex; gap: clamp(8px, 1.2vw, 20px); margin: 0 calc(50% - 50vw); padding: 0 var(--side); overflow-x: auto; overscroll-behavior-x: contain; scroll-padding-inline: var(--side); scroll-snap-type: x proximity; scrollbar-width: none; } .detail-gallery::-webkit-scrollbar { display: none; } .detail-gallery .s-image { flex: none; width: auto; min-width: 220px; max-width: 84vw; height: clamp(260px, 46vw, 74svh); scroll-snap-align: start; } .detail-gallery .s-image img { width: auto; max-width: 100%; min-width: 100%; }
.detail-shots-line { height: 3px; margin-top: 22px; background: linear-gradient(var(--line), var(--line)) 0 100% / 100% 1px no-repeat; } .detail-shots-line i { display: block; height: 3px; background: var(--label); transform-origin: 0 50%; }
.detail-part { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 20px clamp(32px, 6vw, 110px); padding: 24px 0 clamp(48px, 5vw, 80px); border-top: 1px solid var(--label); } .detail-part > h2 { position: sticky; top: calc(var(--nav-h) + 84px); align-self: start; } .detail-part > div { min-width: 0; } .project-readme { max-width: 46rem; font-size: 1.125rem; } .project-readme .md-editor-preview { font-size: 1.125rem !important; } .detail-part > div:not(.project-readme) { margin-top: -18px; } .detail-part > .detail-tags:not(.project-readme) { margin-top: -5px; }
.member-row { display: flex; align-items: center; gap: 16px; min-height: 76px; padding: 12px 0; border-bottom: 1px solid var(--line); color: var(--label); font: 700 1.25rem / 1.3 var(--font-display); letter-spacing: -0.02em; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out); } .member-row > .truncate { flex: 1; min-width: 0; } .member-row small { flex: none; font: 500 1rem / 1.4 var(--font); letter-spacing: 0; } @media (hover: hover) { .member-row:hover { padding-inline: 16px; background-size: 100% 100%; } } .detail-join { margin-top: 20px; }
.detail-tags { display: flex; flex-wrap: wrap; gap: 2px 24px; font: 650 1.25rem / 1.35 var(--font-display); letter-spacing: -0.015em; } .detail-tags a { display: inline-flex; align-items: center; max-width: 100%; min-height: 44px; color: var(--label); } .detail-tags a > span { min-width: 0; background: linear-gradient(var(--accent), var(--accent)) 0 92% / 100% 0.28em no-repeat; transition: background-size 320ms var(--ease-out); } .detail-tags a:hover > span { background-size: 100% 92%; }
.detail-wait { display: grid; align-content: end; gap: 18px; height: 300px; margin: 0 calc(50% - 50vw); padding: 0 var(--side) 48px; background: var(--accent); } .detail-wait i { height: clamp(44px, 6vw, 88px); width: 52%; background: var(--accent-strong); transform-origin: 0 50%; animation: detail-wait 1400ms var(--tide) infinite alternate both; } .detail-wait i + i { width: 34%; height: 28px; animation-delay: 160ms; } @keyframes detail-wait { from { transform: scaleX(0.1); } }
@media (max-width: 821px) { .detail-header { grid-template-columns: minmax(0, 1fr); padding: 12px var(--side) 28px; top: min(var(--nav-h) + 56px + var(--safe-t), 100svh - var(--tabbar-h) - var(--plane, 0px)); } .detail-header .project-actions { grid-column: 1; grid-row: auto; justify-content: stretch; margin-top: 12px; } .detail-header .project-actions .s-btn { flex: 1; } .detail-cover { height: 118vw; max-height: 78svh; } .detail-facts { grid-auto-flow: row; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 22px 20px; } .detail-facts dd { font-size: 1.5rem; } .detail-part { grid-template-columns: minmax(0, 1fr); gap: 14px; padding: 20px 0 52px; } .detail-part > h2 { position: static; } .detail-part > div:not(.project-readme), .detail-part > .detail-tags:not(.project-readme) { margin-top: 0; } .detail-gallery .s-image { height: 66vw; max-width: 86vw; } .detail-shots-nav { display: none; } .project-detail.s-page { padding-bottom: calc(var(--tabbar-h) + var(--safe-b)); } }
</style>
