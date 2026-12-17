<template>
  <footer class="foot">
    <span class="foot-mark"><brand-mark /><brand-word /></span>
    <community-links />
    <p><span>© {{ profile.copyrightTop }}</span><template v-for="link in links" :key="link.text"><a v-if="link.href" :href="link.href" target="_blank" rel="noopener noreferrer">{{ link.text }}</a><span v-else>{{ link.text }}</span></template></p>
    <p v-if="stats" class="num">{{ t('user.siteInfo', { registered: stats.register_user_count, online: stats.online_user_count, maxOnline: stats.history_max_online, uptime: formatRelativeTime(stats.server_up_time) }) }}</p>
    <site-credit />
  </footer>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { formatRelativeTime } from '@/utils/formatTime';
import { Api } from '@/utils/request';
const { t } = useI18n();
const { profile } = storeToRefs(useStoreProfile());
const user = useStoreUser();
// Older deployments may still send the retired default slogan from their server settings.
const leftLabel = computed(() => profile.value.copyrightLeft === '为世界上所有美好而战！' ? '' : profile.value.copyrightLeft);
const links = computed(() => [{ text: leftLabel.value, href: profile.value.copyrightLeftLink }, { text: profile.value.copyrightRight, href: profile.value.copyrightRightLink }].filter((link) => link.text));
const stats = ref<{ register_user_count: number; online_user_count: number; history_max_online: number; server_up_time: number }>();
watch(() => user.hasPermission('site.manage'), (allowed) => { stats.value = undefined; if (allowed) Api.v1.admin.get.site.status().then((res) => { stats.value = res; }).catch(() => {}); }, { immediate: true });
</script>
<style>.foot-mark { display: flex; align-items: center; gap: 0.12em; font-size: clamp(5rem, 22vw, 21rem); line-height: 1; } .foot-mark .word { height: 0.72em; }
.foot { display: grid; gap: 14px; margin: 90px calc(50% - 50vw) 0; padding: 48px var(--gutter) 40px; color: var(--label); background: var(--accent); font: 500 0.9375rem / 1.5 var(--font); overflow: clip; } .foot p { display: flex; flex-wrap: wrap; gap: 4px 24px; } .foot a { color: var(--label); } .foot a:hover { text-decoration: underline; text-underline-offset: 4px; } .foot .community-links { font: inherit; }</style>
