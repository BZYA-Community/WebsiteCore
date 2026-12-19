<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { t, account, state, toggle } from '../state'
import { type FeedItem, countLikes } from '../data/feed'
import { blocked, feedback } from '../service/feedback'
const props = defineProps<{ item: FeedItem; compact?: boolean }>()
const liked = computed(() =>
  props.item.remote ? props.item.remote.preference === 1 : account.value.liked.includes(props.item.key),
)
const router = useRouter()
const route = useRoute()
function like() {
  if (props.item.remote) return feedback(props.item.remote, liked.value ? 'neutral' : 'like')
  if (!state.role) router.push({ path: '/login', query: { next: route.fullPath } })
  else toggle(account.value.liked, props.item.key)
}
</script>
<template>
  <button
    :disabled="blocked(item.remote)"
    :class="compact ? 'entry-action entry-like' : 'btn border detail-like'"
    :aria-label="t('点赞', 'Like') + ' ' + item.title + ' · ' + countLikes(item)"
    :title="liked ? t('取消点赞', 'Unlike') : t('点赞', 'Like')"
    :aria-pressed="liked"
    @click="like"
  >
    <Icon :name="liked ? 'heart-fill' : 'heart'" />{{ countLikes(item) || (compact ? 0 : t('点赞', 'Like')) }}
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
