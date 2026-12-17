<template>
  <section class="github-public-profile" :aria-label="t('githubOAuth.publicTab')">
    <div v-if="loading" class="stack" aria-busy="true"><SSkeleton width="44%" :height="64" /><SSkeleton width="72%" /><SSkeleton width="64%" /><SSkeleton width="70%" :height="220" /></div>
    <SEmpty v-else-if="failed" :title="t('githubOAuth.profileUnavailable')" :description="t('user.hero.loadErrorHint')"><template #action><SButton variant="tinted" @click="load">{{ t('githubOAuth.retryProfile') }}</SButton></template></SEmpty>
    <template v-else-if="profile">
      <a v-if="accountUrl" class="github-account-link" :href="accountUrl" target="_blank" rel="noopener noreferrer"><span class="sr-only">{{ t('githubOAuth.viewProfile', { login: `@${profile.login}` }) }}</span><i-ph-github-logo-fill /><b aria-hidden="true">{{ profile.login }}</b><i-ph-arrow-up-right-bold /></a>
      <div v-if="profile.readme?.trim()" class="github-profile-readme" @click="jumpToHeading">
        <md-preview :editor-id="githubReadmeEditorId" :model-value="profile.readme" :theme="mdTheme(main.theme)"
          :language="locale === 'en' ? 'en-US' : 'zh-CN'" :sanitize="prepareReadme"
          :md-heading-id="headingId" no-mermaid no-echarts no-img-zoom-in />
      </div>
      <template v-else-if="repositories.length">
        <h2 class="github-repositories-title">{{ t('githubOAuth.publicRepositories') }}</h2>
        <ul class="github-profile-repositories">
          <li v-for="repo in repositories" :key="repo.repository.url" class="github-profile-repository">
            <h3><a :href="repo.repository.url" target="_blank" rel="noopener noreferrer" :title="t('project.openGitHub')">{{ repo.repository.name }}</a></h3>
            <p class="github-repo-description">{{ repo.description }}</p>
            <p class="github-repo-details"><span v-if="repo.language">{{ repo.language }}</span><span v-if="repo.stars !== undefined" class="num">{{ t('githubOAuth.repoStars', repo.stars) }}</span></p>
          </li>
        </ul>
      </template>
      <SEmpty v-else :title="t('githubOAuth.noPublicRepositories')"><template v-if="accountUrl" #action><SButton variant="tinted" :href="accountUrl" target="_blank" rel="noopener noreferrer">{{ t('githubOAuth.viewProfile', { login: `@${profile.login}` }) }}</SButton></template></SEmpty>
    </template>
  </section>
</template>

<script setup lang="ts">
import { defineAsyncComponent, computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { getGitHubPublicProfile, type GitHubPublicProfile } from '@/api/github-oauth';
import { useStoreMain } from '@/store/main';
import { githubReadmeEditorId, prepareGitHubReadmeHtml } from '@/utils/github-readme';
import { parseGitHubRepository } from '@/utils/github-repository';
import { mdTheme } from '@/utils/md-text';

const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));

const props = defineProps<{ username: string; active: boolean }>();
const { t, locale } = useI18n();
const main = useStoreMain();
const profile = ref<GitHubPublicProfile>();
const loading = ref(false);
const failed = ref(false);
let requestId = 0;

const accountUrl = computed(() => {
  const login = profile.value?.login;
  return login && login.length <= 39 && /^[a-z0-9]+(?:-[a-z0-9]+)*$/i.test(login) ? `https://github.com/${login}` : '';
});
const repositories = computed(() => (profile.value?.repositories || []).flatMap((repo) => {
  const repository = parseGitHubRepository(repo.url);
  if (!repository || repository.owner.toLowerCase() !== profile.value?.login.toLowerCase()) return [];
  return [{ repository, description: repo.description, language: repo.language, stars: repo.stars }];
}));

async function load() {
  if (loading.value) return;
  const id = ++requestId;
  failed.value = false;
  loading.value = true;
  try {
    const data = await getGitHubPublicProfile(props.username);
    if (id === requestId) profile.value = data;
  } catch {
    if (id === requestId) failed.value = true;
  } finally {
    if (id === requestId) loading.value = false;
  }
}
watch(() => props.active, (active) => { if (active && !profile.value) void load(); }, { immediate: true });
onBeforeUnmount(() => { requestId++; });

function prepareReadme(html: string) {
  return prepareGitHubReadmeHtml(html, profile.value?.readme_base);
}

const headingPrefix = 'github-readme-';
function headingId({ text }: { text: string }) {
  return headingPrefix + text.trim().toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, '').replace(/\s+/g, '-');
}

function jumpToHeading(event: MouseEvent) {
  if (!(event.target instanceof Element)) return;
  const target = event.target.closest('a')?.getAttribute('href');
  if (!target?.startsWith('#')) return;
  event.preventDefault();
  try {
    const heading = document.getElementById(headingPrefix + decodeURIComponent(target.slice(1)));
    heading?.scrollIntoView({ block: 'start' });
  } catch { /* Ignore malformed fragments. */ }
}
</script>

<style>
.github-public-profile { min-width: 0; }
.github-account-link { display: inline-flex; align-items: center; gap: 0.28em; max-width: 100%; min-height: 44px; margin: 0 0 24px; color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0.26em no-repeat; font: 700 1.75rem / 1.3 var(--font-display); letter-spacing: -0.03em; transition: background-size 420ms var(--ease-out); } .github-account-link:hover { background-size: 100% 100%; } .github-account-link b { min-width: 0; font: inherit; overflow-wrap: anywhere; } .github-account-link svg { flex: none; font-size: 1em; } .github-account-link svg:last-child { font-size: 0.6em; transition: transform 420ms var(--ease-out); } .github-account-link:hover svg:last-child { transform: translate(5px, -5px); }
.github-profile-readme { max-width: 860px; padding-top: 26px; border-top: 1px solid var(--label); } .github-profile-readme .md-editor-preview :is(h1, h2, h3, h4, h5, h6) { scroll-margin-top: calc(var(--nav-h) + 76px); } .github-profile-readme .md-editor-preview img { display: inline-block; max-width: 100%; height: auto; border-radius: 0; }
.github-repositories-title { padding-bottom: 14px; border-bottom: 1px solid var(--label); font: var(--text-title-3); }
.github-profile-repository { position: relative; display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr) 190px; align-items: center; gap: 8px 40px; padding: 18px 0; border-bottom: 1px solid var(--line); isolation: isolate; } .github-profile-repository::before { content: ''; position: absolute; z-index: -1; inset: 0 calc(50% - 50vw) -1px; background: var(--accent); transform: scaleY(0); transform-origin: 50% 100%; transition: transform 560ms var(--ease-out); pointer-events: none; } .github-profile-repository h3 { font: 700 1.375rem / 1.3 var(--font-display); letter-spacing: -0.02em; overflow-wrap: anywhere; transition: transform 620ms var(--ease-out); } .github-profile-repository a { color: var(--label); } .github-profile-repository a::after { content: ''; position: absolute; inset: 0; } .github-profile-repository a:focus-visible { outline: none; } .github-profile-repository:has(a:focus-visible) { border-color: var(--label); box-shadow: 0 2px 0 var(--label); }
.github-repo-description { color: var(--label-2); font: var(--text-body); overflow-wrap: anywhere; } .github-repo-details { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 4px 18px; font: 500 0.9375rem / 1.5 var(--font); }
@media (hover: hover) { .github-profile-repository:hover::before { transform: none; } .github-profile-repository:hover h3 { transform: translateX(clamp(0px, 1.4vw, 22px)); } .github-profile-repository:hover .github-repo-description { color: var(--label); } }
@media (max-width: 821px) { .github-account-link { margin: 4px 0 24px; } .github-profile-repository { grid-template-columns: minmax(0, 1fr); } .github-repo-description:empty { display: none; } .github-repo-details { justify-content: flex-start; } }
</style>
