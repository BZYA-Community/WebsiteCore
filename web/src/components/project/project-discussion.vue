<!-- The feed post that belongs to a project: how it was received, the latest comments, and the way in. Closes the page on green. -->
<template>
  <section class="project-talk">
    <header><h2>{{ t('project.discussionTitle') }}</h2><p v-if="post" class="num">{{ t('project.postStats', { likes: post.upvote_count, comments: post.comment_count }) }}</p></header>
    <div class="project-talk-main">
      <div v-if="loading" class="project-talk-wait" aria-hidden="true"><i /><i /></div>
      <ul v-else-if="comments.length" class="project-talk-list">
        <li v-for="comment in comments" :key="comment.id" v-reveal><p class="clamp-3">{{ summary(comment) }}</p><p class="project-talk-by"><SAvatar :src="comment.user.avatar" :name="comment.user.nickname" :size="30" /><b class="truncate">{{ comment.user.nickname }}</b><span>{{ formatPrettyTime(comment.created_on) }}</span></p></li>
      </ul>
      <p v-else class="project-talk-none">{{ t(failed ? 'project.discussionFailed' : 'project.discussionEmpty') }}</p>
      <SButton class="project-talk-go" size="lg" variant="prominent" @click="emit('open')">{{ t('project.viewDiscussion') }}<i-ph-arrow-right-bold /></SButton>
    </div>
  </section>
</template>
<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { getPost, getPostComments } from '@/api/post';
import { formatPrettyTime } from '@/utils/formatTime';
const props = defineProps<{ postId: number }>();
const emit = defineEmits<{ open: [] }>();
const { t } = useI18n();
const post = ref<Item.PostProps>();
const comments = ref<Item.CommentProps[]>([]);
const loading = ref(true);
const failed = ref(false);
let turn = 0;
const summary = (comment: Item.CommentProps) => comment.contents.filter((item) => +item.type !== 3).map((item) => item.content).join(' ') || t('project.imageComment');
async function load(id: number) {
  const mine = ++turn;
  loading.value = true; failed.value = false; post.value = undefined; comments.value = [];
  const [detail, replies] = await Promise.allSettled([getPost({ id }), getPostComments({ id, style: 'newest', page: 1, page_size: 3 })]);
  if (mine !== turn) return;
  if (detail.status === 'fulfilled') post.value = detail.value;
  if (replies.status === 'fulfilled') comments.value = replies.value.list ?? []; else failed.value = true;
  loading.value = false;
}
watch(() => props.postId, load, { immediate: true });
onBeforeUnmount(() => { turn++; });
</script>
<style>
.project-talk { margin: 0 calc(50% - 50vw); padding: clamp(36px, 4vw, 60px) var(--side) clamp(44px, 5vw, 72px); background: var(--accent); } .project-talk > header { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 8px 32px; margin-bottom: clamp(24px, 3vw, 44px); font: 500 1rem / 1.4 var(--font); } .project-talk h2 { font: var(--text-title-1); }
.project-talk-main { display: grid; justify-items: start; gap: 28px; margin-left: calc((100% + clamp(32px, 6vw, 110px)) / 3); } .project-talk-list { width: 100%; } .project-talk-list li { display: grid; gap: 14px; padding: 22px 0 26px; border-top: 1px solid var(--label); } .project-talk-list li > p:first-child { font: 600 1.25rem / 1.5 var(--font-display); letter-spacing: -0.02em; } .project-talk-by { display: flex; align-items: center; gap: 10px; min-width: 0; font: 500 0.9375rem / 1.4 var(--font); } .project-talk-by > span:last-child { flex: none; } .project-talk-none { font: 600 1.25rem / 1.5 var(--font-display); letter-spacing: -0.02em; }
.project-talk-wait { display: grid; gap: 14px; width: 100%; } .project-talk-wait i { width: 70%; height: 30px; background: var(--accent-strong); transform-origin: 0 50%; animation: detail-wait 1400ms var(--tide) infinite alternate both; } .project-talk-wait i + i { width: 40%; }
@media (max-width: 821px) { .project-talk-main { margin-left: 0; } .project-talk > header { margin-bottom: 32px; } }
</style>
