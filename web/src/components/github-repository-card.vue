<!-- Where the code lives: one line with owner/name. `inline` is the one-line link used inside project cards. -->
<template>
  <a v-if="inline" class="repo-line" :data-provider="provider" :href="repository.url" target="_blank" rel="noopener noreferrer" :aria-label="linkLabel" :title="repository.url"><i-simple-icons-codeberg v-if="isCodeberg" /><i-ph-github-logo-fill v-else /><span class="truncate">{{ repository.owner }}/{{ repository.name }}</span><i-ph-arrow-up-right-bold /></a>
  <component
    :is="preview ? 'div' : 'a'" v-else class="repo-tile" :class="{ 'is-preview': preview }" :data-provider="provider"
    v-bind="preview ? {} : { href: repository.url, target: '_blank', rel: 'noopener noreferrer', title: linkLabel, 'aria-label': `${linkLabel} ${repository.owner}/${repository.name}` }"
  >
    <span class="repo-mark" aria-hidden="true"><i-simple-icons-codeberg v-if="isCodeberg" /><i-ph-github-logo-fill v-else /></span>
    <span class="repo-name"><small class="truncate">{{ repository.owner }}</small><strong>{{ repository.name }}</strong></span>
    <span v-if="preview || isCodeberg" class="repo-source">{{ isCodeberg ? 'Codeberg' : 'GitHub' }}</span>
    <i-ph-check-bold v-if="preview" class="repo-go" aria-hidden="true" /><i-ph-arrow-up-right v-else class="repo-go" aria-hidden="true" />
  </component>
</template>

<script setup lang="ts">
import type { GitHubRepository, ProjectRepository } from '@/utils/github-repository';
import { useI18n } from 'vue-i18n';
import { computed } from 'vue';

const props = defineProps<{ repository: GitHubRepository | ProjectRepository; preview?: boolean; inline?: boolean }>();

const { t } = useI18n();
const isCodeberg = computed(() => 'provider' in props.repository && props.repository.provider === 'codeberg');
const provider = computed(() => isCodeberg.value ? 'codeberg' : 'github');
const linkLabel = computed(() => isCodeberg.value ? t('project.openCodeberg') : t('project.openGitHub'));
</script>

<style>
.repo-tile { display: flex; align-items: center; gap: 16px; width: 100%; min-width: 0; min-height: 76px; padding: 12px 0; border-bottom: 1px solid var(--line); color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out); } .repo-mark { flex: none; font-size: 32px; } .repo-name { flex: 1; min-width: 0; } .repo-name small { display: block; color: var(--label-2); font: var(--text-subhead); } .repo-name strong { display: -webkit-box; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; font: 700 1.25rem / 1.3 var(--font-display); letter-spacing: -0.02em; overflow-wrap: anywhere; } .repo-source { flex: none; font: 500 0.9375rem / 1.4 var(--font); } .repo-go { flex: none; font-size: 24px; transition: transform 420ms var(--ease-out); }
.repo-tile.is-preview { padding-inline: 16px; border: 0; background: var(--accent); } @media (hover: hover) { a.repo-tile:hover { padding-inline: 16px; background-size: 100% 100%; } a.repo-tile:hover .repo-go { transform: translate(4px, -4px); } }
.repo-line { display: inline-flex; align-items: center; gap: 8px; max-width: 100%; min-width: 0; min-height: 44px; color: var(--label); font: 500 1rem / 1.4 var(--font); } .repo-line > svg { flex: none; font-size: 20px; } .repo-line > svg:last-child { font-size: 13px; transition: transform 420ms var(--ease-out); } .repo-line:hover > .truncate { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; } .repo-line:hover > svg:last-child { transform: translate(3px, -3px); }
</style>
