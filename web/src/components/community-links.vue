<template>
  <nav class="community-links" :aria-label="t('sidebar.communityLinks')">
    <a v-for="link in links" :key="link.id" :href="link.href" target="_blank" rel="noopener noreferrer">{{ link.label }}</a>
  </nav>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { normalizeHttpUrl } from '@/utils/external-link';

const { t } = useI18n();

function destination(configured: string | undefined, fallback: string) {
  const url = normalizeHttpUrl(configured ?? '');
  if (!url) return fallback;
  const { username, password } = new URL(url);
  return username || password ? fallback : url;
}

const links = computed(() => [
  { id: 'issues', label: t('sidebar.reportBug'), href: destination(import.meta.env.VITE_ISSUES_URL, 'https://github.com/BZYA-Community/WebsiteCore/issues') },
  { id: 'status', label: t('sidebar.serviceStatus'), href: destination(import.meta.env.VITE_STATUS_URL, 'https://status.aiyf.org.cn/') },
]);
</script>

<style>
.community-links { display: flex; flex-wrap: wrap; gap: 4px 16px; font: var(--text-footnote); } .community-links a { padding: 6px 0; color: var(--label-2); } .community-links a:hover { color: var(--accent-ink); text-decoration: underline; text-underline-offset: 3px; }
</style>
