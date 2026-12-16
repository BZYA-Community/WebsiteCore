<!-- One line of the notification index: who did what, what it says, where it leads. -->
<template>
  <article class="notice" :class="{ 'is-unread': unread }">
    <h3><span><template v-if="named"><a v-if="notice.profilePath" :href="notice.profilePath">{{ senderName }}</a><template v-else>{{ senderName }}</template>{{ ' ' }}</template>{{ headline }}</span><span v-if="unread" class="sr-only">{{ t('message.chat.newNotice') }}</span></h3>
    <time class="num" :datetime="isoTime(notice.timestamp)">{{ clock(notice.timestamp) }}</time>
    <p v-if="notice.content">{{ notice.content }}</p>
    <nav v-if="links.length" :aria-label="t('message.chat.notificationActions')"><a v-for="link in links" :key="link.href" :href="link.href"><span>{{ link.label }}</span></a></nav>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { SystemNotification } from '@/utils/systemNotification';
import { clock, isoTime } from '@/components/chat/time';

const props = defineProps<{ notice: SystemNotification; unread?: boolean }>();
const { t } = useI18n();
const senderName = computed(() => props.notice.senderName || t('message.chat.systemUser'));
// System notices speak for themselves; briefs about people read as "who did what".
const named = computed(() => (!!props.notice.profilePath && !props.notice.brief.startsWith('你的')) || !props.notice.brief);
const headline = computed(() => (named.value && props.notice.brief.startsWith(senderName.value)
  ? props.notice.brief.slice(senderName.value.length).trimStart() : props.notice.brief));
const links = computed(() => [
  { href: props.notice.columnPath, label: t('message.chat.viewColumn') },
  { href: props.notice.linkPath, label: t('message.chat.open') },
  { href: props.notice.postPath, label: t('message.chat.viewPost') },
  { href: props.notice.profilePath, label: t('message.chat.viewProfile') },
].filter((link): link is { href: string; label: string } => !!link.href));
</script>

<style>
.notice { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 4px 28px; padding: 22px 0 12px; border-top: 1px solid var(--line); } .notice:first-of-type { border-color: var(--label); }
.notice h3 { font: 650 1.5rem / 1.36 var(--font-display); letter-spacing: -0.02em; text-wrap: pretty; } .notice h3 > span:first-child { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 0% 0.34em no-repeat; -webkit-box-decoration-break: clone; box-decoration-break: clone; transition: background-size 620ms var(--tide); } .notice.is-unread h3 > span:first-child { background-size: 100% 0.34em; }
.notice h3 a { color: inherit; } .notice h3 a:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 5px; } .notice > time { padding-top: 0.6em; color: var(--label-3); font: var(--text-subhead); }
.notice > p { grid-column: 1; max-width: 42em; color: var(--label-2); font: 400 1.0625rem / 1.6 var(--font); white-space: pre-wrap; overflow-wrap: anywhere; }
.notice > nav { grid-column: 1; display: flex; flex-wrap: wrap; gap: 0 26px; } .notice > nav a { display: inline-flex; align-items: center; min-width: 44px; min-height: 44px; color: var(--label); font: 600 0.9375rem / 1.5 var(--font); } .notice > nav span { border-bottom: 1px solid var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 320ms var(--ease-out); } @media (hover: hover) { .notice > nav a:hover span { background-size: 100% 100%; } }
@media (max-width: 821px) { .notice { gap: 4px 16px; padding-top: 18px; } .notice h3 { font-size: 1.25rem; } .notice > time { padding-top: 0.4em; } .notice > p { font-size: 1rem; } }
</style>
