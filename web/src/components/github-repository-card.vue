<template>
  <div class="github-repository">
    <div class="github-icon" aria-hidden="true"><n-icon :size="23"><logo-github /></n-icon></div>
    <div class="github-identity">
      <div class="github-path"><span>{{ repository.owner }}</span><span aria-hidden="true">/</span></div>
      <strong>{{ repository.name }}</strong>
    </div>
    <span v-if="preview" class="github-source">GitHub</span>
    <n-button
      v-else
      circle
      quaternary
      tag="a"
      :href="repository.url"
      target="_blank"
      rel="noopener noreferrer"
      :title="t('project.openGitHub')"
      :aria-label="t('project.openGitHub')"
    >
      <template #icon><n-icon><open-outline /></n-icon></template>
    </n-button>
  </div>
</template>

<script setup lang="ts">
import type { GitHubRepository } from '@/utils/github-repository';
import { LogoGithub, OpenOutline } from '@vicons/ionicons5';
import { useI18n } from 'vue-i18n';

defineProps<{ repository: GitHubRepository; preview?: boolean }>();

const { t } = useI18n();
</script>

<style scoped>
.github-repository {
  --repository-surface: #eaf4ee;
  --repository-line: #c2ddce;
  --repository-ink: #185b3b;
  --repository-icon: #d6eadd;

  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  box-sizing: border-box;
  width: 100%;
  padding: 16px;
  border: 1px solid var(--repository-line);
  border-radius: 12px;
  background: var(--repository-surface);
  color: var(--repository-ink);
}

@media (prefers-color-scheme: dark) {
  .github-repository {
    --repository-surface: var(--dark-hover, #292929);
    --repository-line: var(--dark-line, #3b3b3b);
    --repository-ink: #e2e2e2;
    --repository-icon: var(--dark-raised, #303030);
  }
}

.github-icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: var(--repository-icon);
}

.github-identity { min-width: 0; overflow-wrap: anywhere; }
.github-path { display: flex; gap: 5px; font-size: 13px; line-height: 1.4; }
.github-identity strong { display: block; font-size: clamp(17px, 2.4vw, 22px); font-weight: 700; line-height: 1.25; }
.github-source { font-size: 12px; font-weight: 600; }
</style>
