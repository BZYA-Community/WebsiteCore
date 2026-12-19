<script setup lang="ts">
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { account, state, toggle } from '../store';
import { t } from '../locales';
import { type FeedItem, countLikes } from '../data/feed';
import { blocked, feedback } from '../service/feedback';
const props = defineProps<{ item: FeedItem; compact?: boolean }>();
const liked = computed(() =>
  props.item.remote
    ? props.item.remote.preference === 1
    : account.value.liked.includes(props.item.key),
);
const router = useRouter();
const route = useRoute();
function like() {
  if (props.item.remote)
    return feedback(props.item.remote, liked.value ? 'neutral' : 'like');
  if (!state.role)
    router.push({ path: '/login', query: { next: route.fullPath } });
  else toggle(account.value.liked, props.item.key);
}
</script>
<template>
  <button
    :disabled="blocked(item.remote)"
    :class="compact ? 'entry-action entry-like' : 'btn border detail-like'"
    :aria-label="t('common.upvote') + ' ' + item.title + ' · ' + countLikes(item)"
    :title="liked ? t('common.unlike') : t('common.upvote')"
    :aria-pressed="liked"
    @click="like"
  >
    <Icon :name="liked ? 'heart-fill' : 'heart'" />{{ countLikes(item) || (compact ? 0 : t('common.upvote')) }}
  </button>
</template>
<style>
.detail-like[aria-pressed='true'] {
  color: #964636;
}
@media (max-width: 480px) {
  .story header .btn {
    padding-inline: 12px;
  }
  .story header .row {
    gap: 6px;
  }
}
</style>
