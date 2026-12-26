<template>
  <div class="github-repository" :data-provider="isCodeberg ? 'codeberg' : 'github'">
    <div class="github-icon" aria-hidden="true">
      <n-icon :size="23"><git-network-outline v-if="isCodeberg" /><logo-github v-else /></n-icon>
    </div>
    <div class="github-identity">
      <div class="github-path"><span>{{ repository.owner }}</span><span aria-hidden="true">/</span></div>
      <strong>{{ repository.name }}</strong>
    </div>
    <span v-if="preview || isCodeberg" class="github-source">{{ isCodeberg ? 'Codeberg' : 'GitHub' }}</span>
    <n-button
      v-if="!preview"
      circle
      quaternary
      tag="a"
      :href="repository.url"
      target="_blank"
      rel="noopener noreferrer"
      :title="linkLabel"
      :aria-label="linkLabel"
    >
      <template #icon><n-icon><open-outline /></n-icon></template>
    </n-button>
  </div>
</template>

<script setup lang="ts">
import type { GitHubRepository, ProjectRepository } from '@/utils/github-repository';
import { GitNetworkOutline, LogoGithub, OpenOutline } from '@vicons/ionicons5';
import { useI18n } from 'vue-i18n';
import { computed } from 'vue';

const props = defineProps<{ repository: GitHubRepository | ProjectRepository; preview?: boolean }>();

const { t } = useI18n();
const isCodeberg = computed(() => 'provider' in props.repository && props.repository.provider === 'codeberg');
const linkLabel = computed(() => isCodeberg.value ? t('project.openCodeberg') : t('project.openGitHub'));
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

.github-repository[data-provider='codeberg'] {
  --repository-surface: #eef6fc;
  --repository-line: #bfdae9;
  --repository-ink: #135385;
  --repository-icon: #d9eafa;
  grid-template-columns: auto minmax(0, 1fr) auto auto;
}

@media (prefers-color-scheme: dark) {
  .github-repository {
    --repository-surface: var(--dark-hover, #292929);
    --repository-line: var(--dark-line, #3b3b3b);
    --repository-ink: #e2e2e2;
    --repository-icon: var(--dark-raised, #303030);
  }
  .github-repository[data-provider='codeberg'] {
    --repository-surface: #24292d;
    --repository-line: #465965;
    --repository-ink: #c5def0;
    --repository-icon: #303c45;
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

@media (max-width: 420px) {
  .github-repository[data-provider='codeberg'] { grid-template-columns: auto minmax(0, 1fr) auto; }
  .github-repository[data-provider='codeberg'] .github-source { grid-column: 2; grid-row: 2; }
  .github-repository[data-provider='codeberg'] :deep(.n-button) { grid-column: 3; grid-row: 1; }
}
</style>
