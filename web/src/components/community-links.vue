<template>
  <nav class="community-links" :aria-label="t('sidebar.communityLinks')">
    <a v-for="link in links" :key="link.id" :href="link.href" target="_blank" rel="noopener noreferrer">
      {{ link.label }}
    </a>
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
  { id: 'irc', label: t('sidebar.ircChannel'), href: destination(import.meta.env.VITE_IRC_URL, 'https://web.libera.chat/#starisle') },
]);
</script>

<style scoped>
.community-links {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  font-size: 12px;
}
.community-links a {
  color: inherit;
  text-decoration: underline;
  text-underline-offset: 3px;
}
.community-links a:hover,
.community-links a:focus-visible {
  text-decoration-thickness: 2px;
}
</style>
