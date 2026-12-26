<template>
  <section class="github-public-profile" :aria-label="t('githubOAuth.publicTab')">
    <n-skeleton v-if="loading" height="140px" aria-busy="true" />
    <n-empty v-else-if="failed" :description="t('githubOAuth.profileUnavailable')">
      <template #extra><n-button size="small" @click="load">{{ t('githubOAuth.retryProfile') }}</n-button></template>
    </n-empty>
    <template v-else-if="profile">
      <a v-if="accountUrl" class="github-account-link" :href="accountUrl" target="_blank" rel="noopener noreferrer">
        <n-icon :component="LogoGithub" size="20" />
        <span>{{ t('githubOAuth.viewProfile', { login: `@${profile.login}` }) }}</span>
      </a>
      <div v-if="profile.readme?.trim()" class="github-profile-readme" @click="jumpToHeading">
        <md-preview :editor-id="githubReadmeEditorId" :model-value="profile.readme" :theme="mdTheme(main.theme)"
          :language="locale === 'en' ? 'en-US' : 'zh-CN'" :sanitize="prepareReadme"
          :md-heading-id="headingId" no-mermaid no-img-zoom-in />
      </div>
      <template v-else-if="repositories.length">
        <h2 class="github-repositories-title">{{ t('githubOAuth.publicRepositories') }}</h2>
        <ul class="github-profile-repositories">
          <li v-for="repo in repositories" :key="repo.repository.url" class="github-profile-repository">
            <github-repository-card :repository="repo.repository" />
            <p v-if="repo.description" class="github-repo-description">{{ repo.description }}</p>
            <div v-if="repo.language || repo.stars !== undefined" class="github-repo-details">
              <span v-if="repo.language">{{ repo.language }}</span>
              <span v-if="repo.stars !== undefined">{{ t('githubOAuth.repoStars', repo.stars) }}</span>
            </div>
          </li>
        </ul>
      </template>
      <n-empty v-else :description="t('githubOAuth.noPublicRepositories')" />
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { LogoGithub } from '@vicons/ionicons5';
import { MdPreview } from 'md-editor-v3';
import { getGitHubPublicProfile, type GitHubPublicProfile } from '@/api/github-oauth';
import GithubRepositoryCard from '@/components/github-repository-card.vue';
import { useStoreMain } from '@/store/main';
import { githubReadmeEditorId, prepareGitHubReadmeHtml } from '@/utils/github-readme';
import { parseGitHubRepository } from '@/utils/github-repository';
import { mdTheme } from '@/utils/markdown';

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

<style scoped>
.github-public-profile { padding: 16px; min-width: 0; }
.github-account-link { display: inline-flex; align-items: center; gap: 8px; margin-bottom: 12px; color: inherit; overflow-wrap: anywhere; }
.github-profile-readme { min-width: 0; overflow-wrap: anywhere; }
.github-profile-readme :deep(.md-editor) { --md-bk-color: transparent; }
.github-profile-readme :deep(.md-editor-preview-wrapper) { padding: 0; }
.github-profile-readme :deep(.md-editor-preview :is(p, li, h1, h2, h3, h4, h5, h6)) { word-break: normal; overflow-wrap: anywhere; }
.github-profile-readme :deep(.md-editor-preview :is(h1, h2, h3, h4, h5, h6)) { scroll-margin-top: 68px; }
.github-profile-readme :deep(img) { max-width: 100%; height: auto; }
.github-repositories-title { margin: 4px 0 12px; font-size: 16px; font-weight: 600; }
.github-profile-repositories { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr)); gap: 12px; margin: 0; padding: 0; list-style: none; }
.github-profile-repository { min-width: 0; border: 1px solid var(--dark-line, rgba(128, 128, 128, .25)); border-radius: 12px; }
.github-repo-description, .github-repo-details { margin: 12px; overflow-wrap: anywhere; }
.github-repo-details { display: flex; flex-wrap: wrap; gap: 12px; font-size: .875rem; opacity: .75; }
</style>
