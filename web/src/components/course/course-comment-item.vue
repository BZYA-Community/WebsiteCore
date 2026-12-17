<template>
<div :id="`comment-${comment.id}`" class="course-comment" :class="{ 'is-pending': comment.audit_status === AuditStatusEnum.PENDING }">
    <router-link :to="{ name: 'user', query: { s: comment.user.username } }" tabindex="-1" aria-hidden="true"><SAvatar :src="comment.user.avatar" :name="comment.user.nickname" :size="40" /></router-link>
    <div class="cq-body">
      <header class="cq-head">
        <p class="cq-who">
          <router-link class="username-link" :to="{ name: 'user', query: { s: comment.user.username } }" @click.stop>{{ comment.user.nickname }}</router-link>
          <span class="cq-handle truncate">@{{ comment.user.username }}</span>
          <STag v-if="comment.audit_status === AuditStatusEnum.PENDING" tone="orange">{{ t('course.comment.auditing') }}</STag>
          <STag v-else-if="comment.audit_status === AuditStatusEnum.REJECTED" tone="red">{{ t('course.comment.auditRejected') }}</STag>
        </p>
        <SMenu v-if="canDelete" :options="[{ key: 'delete', label: t('common.delete'), icon: Trash, danger: true }]" @select="confirmDelete"><SButton class="cq-more" icon size="sm" variant="plain" tone="neutral" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
      </header>
      <!-- eslint-disable-next-line vue/no-v-html -- parsePostTag escapes the text and only adds its own links -->
      <p v-for="content in comment.texts" :key="content.id" class="cq-text" @click.stop="doClickText($event)" v-html="parsePostTag(content.content).content" />
      <div v-if="comment.imgs.length > 0" class="cq-imgs" :class="{ 'is-one': comment.imgs.length === 1 }"><post-image :imgs="(comment.imgs as Item.PostItemProps[])" /></div>
      <course-compose-reply ref="replyComposeRef" :comment="comment" :at-userid="replyAtUserID" :at-username="replyAtUsername" @reload="reload" @reset="resetReply" />
      <div v-if="comment.replies?.length" class="cq-replies">
        <course-reply-item v-for="reply in comment.replies" :key="reply.id" :reply="reply" @focus-reply="focusReply" @reload="reload" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { useStoreUser } from '@/store/user';
import { useRouter } from 'vue-router';
import { parsePostTag } from '@/utils/content';
import Trash from '~icons/ph/trash';
import { useDialog } from '@/ui';
import { deleteCourseComment, type CourseComment, type CourseReply, type CourseCommentContent } from '@/api/course';
import { AuditStatusEnum } from '@/utils/IEnum';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const dialog = useDialog();

const router = useRouter();
const replyAtUserID = ref(0);
const replyAtUsername = ref('');
const replyComposeRef = ref();

const storeUser = useStoreUser();
const { userInfo } = storeToRefs(storeUser);

const emit = defineEmits<{
  (e: 'reload'): void;
}>();
const props = withDefaults(
  defineProps<{
    comment: CourseComment;
  }>(),
  {},
);

type CommentView = CourseComment & {
  texts: CourseCommentContent[];
  imgs: { id: number; content: string }[];
};

const comment = computed<CommentView>(() => {
  let view = Object.assign(
    {
      texts: [],
      imgs: [],
    },
    props.comment,
  ) as CommentView;
  (props.comment.contents || []).map((content) => {
    if (+content.type === 1 || +content.type === 2) {
      view.texts.push(content);
    }
    if (+content.type === 3) {
      view.imgs.push({ id: content.id, content: content.content });
    }
  });
  return view;
});

const doClickText = (e: MouseEvent) => {
  let _target = e.target as any;
  if (_target.dataset.detail) {
    const d = _target.dataset.detail.split(':');
    if (d.length === 2) {
      if (d[0] === 'tag') {
        window.$message.warning(t('course.comment.invalidTag'));
      } else {
        router.push({
          name: 'user',
          query: {
            s: d[1],
          },
        });
      }
    }
  }
};

const focusReply = (reply: CourseReply) => {
  replyAtUserID.value = reply.user_id;
  replyAtUsername.value = reply.user?.username || '';
  replyComposeRef.value?.switchReply(true);
};
const reload = () => {
  emit('reload');
};
const resetReply = () => {
  replyAtUserID.value = 0;
  replyAtUsername.value = '';
};

const canDelete = computed(() => storeUser.hasPermission('content.manage') || (storeUser.hasPermission('comment.create') && userInfo.value.id === comment.value.user.id));
const confirmDelete = () => {
  dialog.warning({
    title: t('course.comment.deleteConfirm'),
    content: t('course.deleteHint'),
    positiveText: t('common.delete'),
    negativeText: t('common.cancel'),
    onPositiveClick: execDelAction,
  });
};
const execDelAction = () =>
  deleteCourseComment({
    id: comment.value.id,
  })
    .then(() => {
      window.$message.success(t('course.deleteSuccess'));
      setTimeout(() => {
        reload();
      }, 50);
    })
    .catch(() => {});
</script>

<style>
.course-comment { display: flex; gap: 16px; width: 100%; padding: 24px 0 14px; border-bottom: 1px solid var(--line); }
.cq-body { flex: 1; min-width: 0; } .cq-head { display: flex; align-items: flex-start; gap: 8px; min-height: 26px; } .cq-who { display: flex; flex: 1; flex-wrap: wrap; align-items: center; gap: 2px 8px; min-width: 0; } .cq-handle { min-width: 0; max-width: 100%; color: var(--label-3); font: var(--text-subhead); } .s-btn.cq-more { margin: -4px -6px -3px 0; font-size: 20px; }
.cq-text { white-space: pre-wrap; overflow-wrap: anywhere; } .course-comment > .cq-body > .cq-text { margin-top: 4px; font: 400 1.0625rem / 1.65 var(--font); } .cq-imgs { max-width: 480px; margin: 12px 0 6px; } .cq-imgs.is-one { max-width: 360px; } .cq-replies { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; margin-top: 4px; padding: 16px 0 8px; border-top: 1px solid var(--line); }
.cq-acts { display: flex; align-items: center; gap: 8px; min-height: 44px; color: var(--label-3); font: var(--text-subhead); } .cq-acts .s-btn { margin: 0 -10px 0 auto; }
@media (max-width: 821px) { .course-comment { gap: 12px; } }
</style>
