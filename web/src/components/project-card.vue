<!--
  One project. `feature`: its picture opens the page and the name rises over it on green.
  `row`: a line of the catalogue, with its picture always in view. Otherwise picture over name.
-->
<template>
  <article class="project-card s-card is-flush is-interactive" :class="{ 'is-feature': feature, 'is-row': row, 'is-plain': !project.images.length }" :style="titleSize(project.title)" @click="onCardClick">
    <div class="project-head">
      <h3 class="project-name lift" :class="{ 'is-shared': shared }"><span><a :href="detailHref" @click="onTitleClick">{{ project.title }}</a></span></h3>
      <project-cover class="project-gallery" :class="{ 'is-shared': shared }" :src="project.images[0]" :alt="project.title" />
    </div>
    <div class="project-body">
      <div v-if="project.intro" class="project-intro" @click="handleMarkdownClick"><rich-excerpt :id="`project-intro-${project.id}`" :source="prepareMdRender(project.intro)" /></div>
      <div v-if="project.tags.length" class="project-tags">
        <template v-for="tag in project.tags" :key="tag"><button v-if="tagClickable" type="button" class="project-tag" @click.stop="handleTagClick(tag)"><span>{{ tag }}</span></button><span v-else class="project-tag"><span>{{ tag }}</span></span></template>
      </div>
      <div class="project-actions">
        <span class="project-author"><SAvatar :size="30" :src="project.creator.avatar" :name="project.creator.nickname" /><span class="truncate">{{ project.creator.nickname }}</span></span>
        <github-repository-card v-if="repository" class="project-repository" inline :repository="repository" />
        <a v-else-if="project.url" class="repo-line" :href="project.url" target="_blank" rel="noopener noreferrer"><i-ph-link-simple-bold /><span class="truncate">{{ t('project.visitProject') }}</span><i-ph-arrow-up-right-bold /></a>
        <span v-if="project.follow_count" role="img" class="project-followers num" :aria-label="t('project.followerCount', { count: project.follow_count })"><i-ph-heart-fill v-if="project.followed" class="is-on" /><i-ph-heart v-else />{{ prettyQuoteNum(project.follow_count) }}</span>
        <SButton v-if="feature" class="project-open" size="lg" variant="prominent" @click.stop="openProject">{{ t('project.viewDetails') }}<i-ph-arrow-right-bold /></SButton>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import type { ProjectItem } from '@/api/project';
import GithubRepositoryCard from '@/components/github-repository-card.vue';
import ProjectCover from '@/components/project/project-cover.vue';
import { titleSize } from '@/components/project/title-size';
import { sharedProject } from '@/composables/useSharedProject';
import { useStoreProfile } from '@/store/profile';
import { prettyQuoteNum } from '@/utils/count';
import { openExternalLink } from '@/utils/external-link';
import { parseProjectRepository } from '@/utils/github-repository';
import { prepareMdRender } from '@/utils/md-text';
import { computed, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';


const props = withDefaults(defineProps<{
  project: ProjectItem;
  tagClickable?: boolean;
  /** the one project that opens the page */
  feature?: boolean;
  /** a full-width line of the catalogue */
  row?: boolean;
}>(), {
  tagClickable: false,
  feature: false,
  row: false,
});
const emit = defineEmits<{
  tagClick: [tag: string];
}>();
const { t } = useI18n();
const router = useRouter();
const storeProfile = useStoreProfile();
const repository = computed(() => parseProjectRepository(props.project.url));
const detailHref = computed(() => router.resolve({ name: 'project', query: { id: props.project.id } }).href);
const shared = computed(() => sharedProject.value?.id === props.project.id);

function handleTagClick(tag: string) {
  if (props.tagClickable) emit('tagClick', tag);
}

function handleMarkdownClick(event: MouseEvent) {
  const anchor = (event.target as HTMLElement).closest('a');
  const href = anchor?.getAttribute('href') || '';
  if (!anchor) return;
  event.stopPropagation();
  if (!href.startsWith('http://') && !href.startsWith('https://')) {
    // Topic links render as "#"; inside a project card they lead nowhere.
    event.preventDefault();
    return;
  }
  if (openExternalLink(router, href, {
    trustedDomains: storeProfile.profile.trustedExternalDomains,
  })) event.preventDefault();
}

// Let the browser handle "open in a new tab"; everything else morphs into the detail page.
function onTitleClick(event: MouseEvent) {
  event.stopPropagation();
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  event.preventDefault();
  void openProject();
}

function onCardClick(event: MouseEvent) {
  if ((event.target as HTMLElement).closest('a, button') || window.getSelection()?.toString()) return;
  void openProject();
}

async function openProject() {
  sharedProject.value = props.project;
  // The cover needs its transition name before the old page is captured.
  await nextTick();
  void router.push({ name: 'project', query: { id: props.project.id } });
}
</script>

<style>
/* --full is the width a name may fill, --cap its size; titleSize() keeps its longest word whole. */
.project-card { --full: 100cqw; --cap: 1.75rem; border-top: 0; container-type: inline-size; }
.project-head { position: relative; display: flex; flex-direction: column; } .project-gallery { order: -1; width: 100%; aspect-ratio: 4 / 3; } .project-gallery.is-shared { view-transition-name: project-hero; } .project-name.is-shared { view-transition-name: project-name; }
.project-name { padding: 0.06em 0 0.14em; margin: 0; font: 750 min(var(--cap), calc(var(--full) / var(--word))) / 1.2 var(--font-display); letter-spacing: -0.03em; } .project-name > span { max-width: 100%; animation: none; } .project-name a { color: inherit; } .project-name a:focus-visible { outline: none; } .project-card:has(.project-name a:focus-visible) { outline: 3px solid var(--label); outline-offset: -3px; }
/* The introduction is full Markdown; here it reads as one plain paragraph. */
.project-intro { min-width: 0; overflow: hidden; } .project-intro .md-editor-preview-wrapper { overflow: hidden; } .project-intro .md-editor-preview { display: -webkit-box !important; max-height: 3.3rem; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; color: var(--label) !important; font: 400 1.0625rem / 1.65rem var(--font) !important; } .project-intro .md-editor-preview :is(p, h1, h2, h3, h4, h5, h6, ul, ol, li, blockquote, pre, table, .md-editor-code) { margin: 0; padding: 0; border: 0; background: none; box-shadow: none; color: inherit; font: inherit; } .project-intro .md-editor-code-head { display: none !important; } .project-intro img { display: none; } .project-intro a { position: relative; } .project-intro .katex-display { margin: 0; text-align: start; }
.project-body { display: grid; gap: 10px; } .project-tags { display: flex; flex-wrap: wrap; gap: 0 18px; } .project-tag { display: inline-flex; align-items: center; max-width: 100%; min-height: 32px; font: 600 1rem / 1.4 var(--font); } .project-tag > span { padding: 0 1px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0.3em no-repeat; transition: background-size 320ms var(--ease-out); } button.project-tag { min-height: 44px; margin: -6px 0; } button.project-tag:hover > span { background-size: 100% 100%; }
.project-card .project-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 22px; min-width: 0; } .project-author { display: inline-flex; align-items: center; gap: 10px; min-width: 0; max-width: 100%; min-height: 44px; font: 600 1rem / 1.4 var(--font); } .project-followers { display: inline-flex; align-items: center; gap: 6px; font: 600 1rem / 1.4 var(--font); } .project-followers svg { font-size: 20px; } .project-followers svg.is-on { color: var(--heart); }

/* Full-bleed shapes. Their inset (--side) comes from the page, so the names line up with everything else on it. */
.project-card:is(.is-row, .is-feature) { --full: calc(100cqw - 8px); container-type: normal; margin: 0 calc(50% - 50vw); }
.project-card.is-row { --cap: clamp(1.75rem, 1.2rem + 1.2vw, 2.25rem); --grow: 36px; display: grid; grid-template-columns: 200px minmax(0, 1fr) minmax(0, 1fr); grid-template-rows: auto auto 1fr; gap: 0 clamp(24px, 3vw, 48px); padding: 28px var(--side); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 560ms var(--ease-out); } .project-card.is-row::before { content: ''; position: absolute; top: 0; right: var(--side); left: var(--side); height: 1px; background: var(--label); transform-origin: 0 50%; }
.project-card.is-row.reveal-wait { opacity: 1; } .project-card.is-row.reveal { animation: none; } .reveal-wait .project-name > span { transform: translateY(125%); } .reveal-wait::before { transform: scaleX(0); } .project-card.is-row.reveal::before { animation: s-draw 1100ms var(--tide) calc(var(--i, 0) * 80ms) both; } .project-card.is-row.reveal .project-name > span { animation: s-lift 1000ms var(--ease-out) calc(var(--i, 0) * 80ms) both; }
.is-row :is(.project-head, .project-body) { display: contents; } .is-row .project-gallery { grid-area: 1 / 1 / 4 / 2; align-self: start; transform-origin: 0 50%; } .is-row .project-name { grid-area: 1 / 2; } .is-row .project-intro { grid-area: 2 / 2; max-width: 36em; } .is-row .project-tags { grid-area: 3 / 2; align-self: end; padding-top: 8px; } .is-row .project-tag { min-height: 32px; margin: 0; } .is-row .project-actions { grid-area: 1 / 3 / 4 / 4; align-self: end; justify-content: flex-end; }
.is-row :is(.project-gallery, .project-name, .project-intro, .project-tags) { transition: transform 620ms var(--ease-out); }
/* Pointing at a line floods it and brings its picture closer; the words make room. */
@media (min-width: 822px) and (hover: hover) {
  .is-row:is(:hover, :has(.project-name a:focus-visible)) { background-size: 100% 100%; } .is-row:is(:hover, :has(.project-name a:focus-visible)) .project-gallery { transform: scale(1.18); } .is-row:is(:hover, :has(.project-name a:focus-visible)) :is(.project-name, .project-intro, .project-tags) { transform: translateX(var(--grow)); } .is-row:hover .project-tag > span { background-image: linear-gradient(var(--label), var(--label)); background-size: 100% 2px; } .is-row:hover button.project-tag:hover > span { background-size: 0% 2px; } .is-row.is-plain:hover .project-art { background: var(--accent-strong); }
}
/* The lead: the picture stays where it is while the green, with the name on it, rises over it. */
.project-card.is-feature { --cap: clamp(2.5rem, 1.4rem + 4vw, 5rem); overflow: clip; background: var(--accent); } .is-feature .project-head { display: contents; } .is-feature .project-gallery { position: sticky; top: var(--nav-h); height: clamp(320px, 100svh - 430px, 680px); aspect-ratio: auto; } .is-feature.is-plain .project-gallery { display: none; } .project-card.is-feature { display: flex; flex-direction: column; } .is-feature .project-name { position: relative; z-index: 1; padding: 24px var(--side) 6px; line-height: 1.12; letter-spacing: -0.04em; background: var(--accent); } .is-feature .project-name > span { animation: s-lift 1100ms var(--ease-out) 200ms both; }
.is-feature .project-body { position: relative; z-index: 1; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); align-items: start; gap: 0 clamp(20px, 3vw, 48px); padding: 6px var(--side) clamp(28px, 3vw, 44px); background: var(--accent); } .is-feature .project-intro { grid-row: 1 / 3; } .is-feature .project-intro .md-editor-preview { font-size: 1.125rem !important; line-height: 1.75rem !important; max-height: 3.5rem; } .is-feature .project-tags { grid-column: 2; } .is-feature .project-actions { grid-column: 2; } .is-feature .project-tag > span { background-image: linear-gradient(var(--label), var(--label)); background-size: 100% 2px; } .is-feature button.project-tag:hover > span { background-size: 0% 2px; } .project-open { margin-left: auto; }
@media (max-width: 1100px) { .project-card.is-row { grid-template-columns: 180px minmax(0, 1fr); grid-template-rows: auto auto auto auto; } .is-row .project-gallery { grid-row-end: 5; } .is-row .project-actions { grid-area: 4 / 2; justify-content: flex-start; transition: transform 620ms var(--ease-out); } }
@media (min-width: 822px) and (max-width: 1100px) and (hover: hover) { .is-row:is(:hover, :has(.project-name a:focus-visible)) .project-actions { transform: translateX(var(--grow)); } }
@media (max-width: 821px) {
  .project-card.is-row { --cap: 1.625rem; display: block; padding: 0 var(--side) 44px; } .project-card.is-row::before { display: none; } .is-row .project-head { display: flex; } .is-row .project-body { display: grid; gap: 6px; } .is-row .project-gallery { width: auto; align-self: stretch; margin: 0 calc(var(--side) * -1) 12px; aspect-ratio: 3 / 2; } .is-row.is-plain .project-gallery { aspect-ratio: 5 / 2; } .is-row .project-tags { padding: 0; } .is-row button.project-tag { min-height: 44px; margin: -4px 0; } .is-row :is(.project-intro, .project-tags, .project-actions) { grid-area: auto; }
  .is-feature .project-gallery { height: min(112vw, 56svh); } .is-feature .project-name { padding-top: 18px; } .is-feature .project-body { grid-template-columns: minmax(0, 1fr); gap: 8px; padding-bottom: 28px; } .is-feature :is(.project-intro, .project-tags, .project-actions) { grid-column: 1; grid-row: auto; } .is-feature .project-intro .md-editor-preview { font-size: 1.0625rem !important; line-height: 1.65rem !important; } .project-open { display: none; } .project-card.is-feature { margin-bottom: 28px; }
}
</style>
