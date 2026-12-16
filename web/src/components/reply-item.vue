<template>
  <div :id="`reply-${props.reply.id}`" class="reply-item" :class="{ 'reply-pending': props.reply.audit_status === AuditStatusEnum.PENDING }">
    <router-link :to="{ name: 'user', query: { s: props.reply.user.username } }" tabindex="-1" aria-hidden="true"><SAvatar :src="props.reply.user.avatar" :name="props.reply.user.nickname || props.reply.user.username" :size="32" /></router-link>
    <div class="cm-body">
      <header class="cm-head">
        <p class="cm-who">
          <router-link class="username-link" :to="{ name: 'user', query: { s: props.reply.user.username } }">{{ props.reply.user.nickname || props.reply.user.username }}</router-link>
          <template v-if="props.reply.at_user_id > 0"><span class="cm-to">{{ t('comment.action.reply') }}</span><router-link class="username-link" :to="{ name: 'user', query: { s: props.reply.at_user.username } }">{{ props.reply.at_user.nickname || props.reply.at_user.username }}</router-link></template>
          <STag v-if="props.reply.audit_status === AuditStatusEnum.PENDING" tone="orange">{{ t('comment.tag.pending') }}</STag>
          <STag v-else-if="props.reply.audit_status === AuditStatusEnum.REJECTED" tone="red">{{ t('comment.tag.rejected') }}</STag>
          <span class="cm-time">{{ formatPrettyTime(props.reply.created_on) }}<template v-if="props.reply.ip_loc"> · {{ props.reply.ip_loc }}</template></span>
        </p>
        <SMenu v-if="canDelete" :options="[{ key: 'delete', label: t('common.delete'), icon: Trash, danger: true }]" @select="confirmDelete"><SButton class="cm-more" icon size="sm" variant="plain" tone="neutral" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
      </header>
      <p ref="textRef" class="cm-text" :class="{ 'is-clamped': !expanded }">{{ props.reply.content }}</p>
      <button v-if="overflowing" type="button" class="cm-fold" :aria-expanded="expanded" @click="expanded = !expanded">{{ t(expanded ? 'post.action.collapse' : 'post.action.expand') }}</button>
      <footer class="cm-acts">
        <span v-if="!userLogined" class="cm-act is-static"><i-ph-thumbs-up />{{ thumbsUpCount }}</span>
        <template v-else-if="canVote">
          <button type="button" class="cm-act" :class="{ 'is-on': hasThumbsUp }" :aria-pressed="hasThumbsUp" :aria-label="`${t('comment.label.like')} ${thumbsUpCount}`" @click.stop="handleThumbsUp"><span class="cm-act-icon"><i-ph-thumbs-up-fill v-if="hasThumbsUp" /><i-ph-thumbs-up v-else /><svg v-if="burst" :key="burst" class="cm-burst" viewBox="-20 -20 40 40" aria-hidden="true"><line v-for="n in 8" :key="n" x1="10" x2="17" pathLength="1" :transform="`rotate(${n * 45})`" /></svg></span><SCount v-if="thumbsUpCount > 0" :value="thumbsUpCount" /></button>
          <button type="button" class="cm-act" :class="{ 'is-on': hasThumbsDown }" :aria-pressed="hasThumbsDown" :aria-label="t('comment.action.dislike')" @click.stop="handleThumbsDown"><span class="cm-act-icon"><i-ph-thumbs-down-fill v-if="hasThumbsDown" /><i-ph-thumbs-down v-else /></span></button>
        </template>
        <button v-if="userLogined && !props.locked && (!props.columnId || storeUser.hasPermission('comment.create'))" type="button" class="cm-act reply-btn" @click="focusReply">{{ t('comment.action.reply') }}</button>
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { columnCommentAction } from '@/api/columns';
import Trash from '~icons/ph/trash';
import { useDialog } from '@/ui';
import { formatPrettyTime } from '@/utils/formatTime';
import {
  deleteCommentReply,
  thumbsUpTweetReply,
  thumbsDownTweetReply,
} from '@/api/post';
import { YesNoEnum, AuditStatusEnum } from '@/utils/IEnum';
import { useStoreUser } from '@/store/user';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const dialog = useDialog();

const props = withDefaults(
  defineProps<{
    tweetId: number;
    columnId?: number;
    locked?: boolean;
    reply: Item.ReplyProps;
  }>(),
  { columnId: 0, locked: false },
);

const storeUser = useStoreUser();
const { userInfo, userLogined } = storeToRefs(storeUser);

const emit = defineEmits<{
  (e: 'focusReply', reply: Item.ReplyProps): void;
  (e: 'reload'): void;
}>();

const canDelete = computed(() => storeUser.hasPermission('content.manage') || (storeUser.hasPermission('comment.create') && userInfo.value.id === props.reply.user.id));
const canVote = computed(() => !props.columnId || storeUser.hasPermission('community.interact'));
const hasThumbsUp = ref(props.reply.is_thumbs_up == YesNoEnum.YES);
const hasThumbsDown = ref(props.reply.is_thumbs_down == YesNoEnum.YES);
const thumbsUpCount = ref(props.reply.thumbs_up_count);
const burst = ref(0);

// 超过五行的回复先收起
const textRef = ref<HTMLElement | null>(null);
const expanded = ref(false);
const overflowing = ref(false);
onMounted(() => {
  const el = textRef.value;
  overflowing.value = !!el && el.scrollHeight > el.clientHeight + 2;
});

const handleThumbsUp = () => {
  (props.columnId ? columnCommentAction(props.reply.id, 'up') : thumbsUpTweetReply({ tweet_id: props.tweetId, comment_id: props.reply.comment_id, reply_id: props.reply.id }))
    .then((_res) => {
      hasThumbsUp.value = !hasThumbsUp.value;
      if (hasThumbsUp.value) {
        burst.value++;
        thumbsUpCount.value++;
        hasThumbsDown.value = false;
      } else {
        thumbsUpCount.value--;
      }
    })
    .catch((err) => {
      console.log(err);
    });
};
const handleThumbsDown = () => {
  (props.columnId ? columnCommentAction(props.reply.id, 'down') : thumbsDownTweetReply({ tweet_id: props.tweetId, comment_id: props.reply.comment_id, reply_id: props.reply.id }))
    .then((_res) => {
      hasThumbsDown.value = !hasThumbsDown.value;
      if (hasThumbsDown.value) {
        if (hasThumbsUp.value) {
          thumbsUpCount.value--;
          hasThumbsUp.value = false;
        }
      }
    })
    .catch((err) => {
      console.log(err);
    });
};
const focusReply = () => {
  emit('focusReply', props.reply);
};
const confirmDelete = () => {
  dialog.warning({
    title: t('comment.confirm.deleteReply'),
    content: t('comment.confirm.deleteReplyHint'),
    positiveText: t('common.delete'),
    negativeText: t('common.cancel'),
    onPositiveClick: execDelAction,
  });
};
const execDelAction = () =>
  (props.columnId ? columnCommentAction(props.reply.id, 'delete') : deleteCommentReply({ id: props.reply.id }))
    .then((_res) => {
      window.$message.success(t('comment.msg.deleteSuccess'));

      setTimeout(() => {
        emit('reload');
      }, 50);
    })
    .catch((err) => {
      console.log(err);
    });
</script>

<style>
.reply-item { display: flex; gap: 12px; width: 100%; } .reply-item .cm-text { margin-top: 2px; font-size: 1.0625rem; }
.cm-text.is-clamped { display: -webkit-box; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 5; line-clamp: 5; }
.cm-fold { min-height: 44px; color: var(--label); font: 600 0.9375rem / 1.4 var(--font); text-decoration: underline; text-decoration-color: var(--accent-strong); text-decoration-thickness: 3px; text-underline-offset: 5px; }
</style>
