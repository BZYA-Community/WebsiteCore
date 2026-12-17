<!-- Vote row of a comment, plus the inline reply field it opens. -->
<template>
  <div class="reply-compose-wrap">
    <div class="cm-acts">
      <span v-if="!userLogined" class="cm-act is-static"><i-ph-thumbs-up />{{ thumbsUpCount }}</span>
      <template v-else-if="storeUser.hasPermission('community.interact')">
        <button type="button" class="cm-act" :class="{ 'is-on': hasThumbsUp }" :aria-pressed="hasThumbsUp" :aria-label="`${t('comment.label.like')} ${thumbsUpCount}`" @click.stop="handleThumbsUp"><span class="cm-act-icon"><i-ph-thumbs-up-fill v-if="hasThumbsUp" /><i-ph-thumbs-up v-else /><svg v-if="burst" :key="burst" class="cm-burst" viewBox="-20 -20 40 40" aria-hidden="true"><line v-for="n in 8" :key="n" x1="10" x2="17" pathLength="1" :transform="`rotate(${n * 45})`" /></svg></span><SCount v-if="thumbsUpCount > 0" :value="thumbsUpCount" /></button>
        <button type="button" class="cm-act" :class="{ 'is-on': hasThumbsDown }" :aria-pressed="hasThumbsDown" :aria-label="t('comment.action.dislike')" @click.stop="handleThumbsDown"><span class="cm-act-icon"><i-ph-thumbs-down-fill v-if="hasThumbsDown" /><i-ph-thumbs-down v-else /></span></button>
      </template>
      <button v-if="!props.locked && storeUser.hasPermission('comment.create') && userLogined" type="button" class="cm-act reply-btn" :aria-expanded="showReply" @click="switchReply(!showReply)">{{ showReply ? t('common.cancel') : t('comment.action.reply') }}</button>
    </div>

    <Transition name="expand">
      <div v-if="!props.locked && showReply && storeUser.hasPermission('comment.create')" class="reply-input-wrap">
        <form class="reply-input-row" @submit.prevent="submitReply" @keydown.esc.stop="switchReply(false)">
          <SInput
            ref="inputInstRef" v-model:value="replyContent" :maxlength="defaultReplyMaxLength" :show-count="replyContent.length > defaultReplyMaxLength * 0.8" size="lg" clearable enterkeyhint="send"
            :placeholder="props.atUsername ? t('comment.reply.to', { user: props.atUsername }) : t('comment.reply.placeholder')" :aria-label="props.atUsername ? t('comment.reply.to', { user: props.atUsername }) : t('comment.reply.placeholder')"
          />
          <SButton type="submit" variant="prominent" :loading="submitting">{{ t('comment.action.reply') }}</SButton>
        </form>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useStoreUser } from '@/store/user';
import { textInputError } from '@/utils/text-input';
import {
  createCommentReply,
  thumbsUpTweetComment,
  thumbsDownTweetComment,
} from '@/api/post';
import { createColumnComment, columnCommentAction } from '@/api/columns';
import type { Focusable } from '@/ui';
import { YesNoEnum } from '@/utils/IEnum';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const props = withDefaults(
  defineProps<{
    comment: Item.CommentProps;
    columnId?: number;
    locked?: boolean;
    atUserid: number;
    atUsername: string;
  }>(),
  {
    columnId: 0,
    locked: false,
    atUserid: 0,
    atUsername: '',
  },
);

const storeUser = useStoreUser();
const { userLogined } = storeToRefs(storeUser);

const emit = defineEmits<{
  (e: 'reload'): void;
  (e: 'reset'): void;
}>();
const inputInstRef = ref<Focusable>();
const showReply = ref(false);
const replyContent = ref('');
const submitting = ref(false);

const defaultReplyMaxLength = Number(
  import.meta.env.VITE_DEFAULT_REPLY_MAX_LENGTH,
);
const hasThumbsUp = ref(props.comment.is_thumbs_up == YesNoEnum.YES);
const hasThumbsDown = ref(props.comment.is_thumbs_down == YesNoEnum.YES);
const thumbsUpCount = ref(props.comment.thumbs_up_count);
const burst = ref(0);

const handleThumbsUp = () => {
  (props.columnId ? columnCommentAction(props.comment.id, 'up') : thumbsUpTweetComment({ tweet_id: props.comment.post_id, comment_id: props.comment.id }))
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
  (props.columnId ? columnCommentAction(props.comment.id, 'down') : thumbsDownTweetComment({ tweet_id: props.comment.post_id, comment_id: props.comment.id }))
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
const switchReply = (status: boolean) => {
  showReply.value = status;

  if (status) {
    setTimeout(() => {
      inputInstRef.value?.focus();
    }, 10);
  } else {
    submitting.value = false;
    replyContent.value = '';
    emit('reset');
  }
};
const submitReply = () => {
  if (submitting.value) return;
  const error = textInputError(replyContent.value);
  if (error) return window.$message.warning(t(error));
  submitting.value = true;
  (props.columnId ? createColumnComment({ column_id: props.columnId, parent_id: props.comment.id, at_user_id: props.atUserid, content: replyContent.value }) : createCommentReply({ comment_id: props.comment.id, at_user_id: props.atUserid, content: replyContent.value }))
    .then((res) => {
      switchReply(false);
      if (res.audit_status === 0) {
        window.$message.success(t('comment.msg.replyPendingAudit'));
      } else {
        window.$message.success(t('comment.msg.replySuccess'));
      }
      emit('reload');
    })
    .catch((_err) => {
      submitting.value = false;
    });
};
defineExpose({ switchReply });
</script>

<style>
.reply-input-row { display: flex; align-items: flex-end; gap: 16px; min-width: 0; max-width: var(--reading-max); padding: 4px 0 18px; } .reply-input-wrap .s-input { flex: 1; } .reply-input-wrap .s-input input { height: auto; min-height: 56px; } .reply-input-row > .s-btn { margin-bottom: 8px; }
</style>
