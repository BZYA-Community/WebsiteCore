<template>
<div class="cq-compose">
    <div class="cq-acts">
      <span>{{ formatPrettyTime(comment.created_on) }}<template v-if="comment.ip_loc"> · {{ comment.ip_loc }}</template></span>
      <SButton v-if="storeUser.hasPermission('comment.create') && userLogined" size="sm" variant="plain" tone="neutral" :aria-expanded="showReply" @click="switchReply(!showReply)">{{ showReply ? t('common.cancel') : t('course.action.reply') }}</SButton>
    </div>
    <Transition name="expand">
      <div v-if="showReply && storeUser.hasPermission('comment.create')">
        <form class="cq-compose-row" @submit.prevent="submitReply">
          <SInput ref="inputInstRef" v-model:value="replyContent" :placeholder="props.atUsername ? '@' + props.atUsername : t('course.reply.placeholder')" :aria-label="t('course.reply.placeholder')" :maxlength="defaultReplyMaxLength" show-count clearable />
          <SButton type="submit" variant="tinted" size="lg" :loading="submitting">{{ t('course.action.reply') }}</SButton>
        </form>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useStoreUser } from '@/store/user';
import { formatPrettyTime } from '@/utils/formatTime';
import { textInputError } from '@/utils/text-input';
import { createCourseCommentReply, type CourseComment } from '@/api/course';
import type { Focusable } from '@/ui';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const props = withDefaults(
  defineProps<{
    comment: CourseComment;
    atUserid: number;
    atUsername: string;
  }>(),
  {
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
  createCourseCommentReply({
    comment_id: props.comment.id,
    at_user_id: props.atUserid,
    content: replyContent.value,
  })
    .then((res) => {
      switchReply(false);
      if (res.audit_status === 0) {
        window.$message.success(t('course.reply.auditSubmitted'));
      } else {
        window.$message.success(t('course.reply.commentSuccess'));
      }
      emit('reload');
    })
    .catch(() => {
      submitting.value = false;
    });
};
defineExpose({ switchReply });
</script>

<style>
.cq-compose-row { display: flex; align-items: center; gap: 14px; padding: 2px 0 14px; } .cq-compose-row .s-input { flex: 1; } .cq-compose-row .s-btn { flex: none; }
</style>
