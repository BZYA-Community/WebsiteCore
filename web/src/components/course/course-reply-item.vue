<template>
<div :id="`reply-${props.reply.id}`" class="course-reply" :class="{ 'is-pending': props.reply.audit_status === AuditStatusEnum.PENDING }">
    <router-link :to="{ name: 'user', query: { s: props.reply.user.username } }" tabindex="-1" aria-hidden="true"><SAvatar :src="props.reply.user.avatar" :name="props.reply.user.nickname || props.reply.user.username" :size="28" /></router-link>
    <div class="cq-body">
      <header class="cq-head">
        <p class="cq-who">
          <router-link class="username-link" :to="{ name: 'user', query: { s: props.reply.user.username } }">{{ props.reply.user.nickname || props.reply.user.username }}</router-link>
          <template v-if="props.reply.at_user_id > 0"><span class="cq-handle">{{ t('course.reply.label') }}</span><router-link class="username-link" :to="{ name: 'user', query: { s: props.reply.at_user.username } }">{{ props.reply.at_user.nickname || props.reply.at_user.username }}</router-link></template>
          <STag v-if="props.reply.audit_status === AuditStatusEnum.PENDING" tone="orange">{{ t('course.comment.auditing') }}</STag>
          <STag v-else-if="props.reply.audit_status === AuditStatusEnum.REJECTED" tone="red">{{ t('course.comment.auditRejected') }}</STag>
        </p>
        <SMenu v-if="canDelete" :options="[{ key: 'delete', label: t('common.delete'), icon: Trash, danger: true }]" @select="confirmDelete"><SButton class="cq-more" icon size="sm" variant="plain" tone="neutral" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
      </header>
      <p ref="textRef" class="cq-text" :class="{ 'is-clamped': !expanded }">{{ props.reply.content }}</p>
      <button v-if="overflowing" type="button" class="cq-fold" :aria-expanded="expanded" @click="expanded = !expanded">{{ t(expanded ? 'course.reply.collapse' : 'course.reply.expand') }}</button>
      <footer class="cq-acts"><span>{{ formatPrettyTime(props.reply.created_on) }}<template v-if="props.reply.ip_loc"> · {{ props.reply.ip_loc }}</template></span><SButton v-if="userLogined && storeUser.hasPermission('comment.create')" size="sm" variant="plain" tone="neutral" @click="focusReply">{{ t('course.action.reply') }}</SButton></footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import Trash from '~icons/ph/trash';
import { useDialog } from '@/ui';
import { formatPrettyTime } from '@/utils/formatTime';
import { deleteCourseCommentReply, type CourseReply } from '@/api/course';
import { AuditStatusEnum } from '@/utils/IEnum';
import { useStoreUser } from '@/store/user';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const dialog = useDialog();

const props = withDefaults(
  defineProps<{
    reply: CourseReply;
  }>(),
  {},
);

const storeUser = useStoreUser();
const { userInfo, userLogined } = storeToRefs(storeUser);

const emit = defineEmits<{
  (e: 'focusReply', reply: CourseReply): void;
  (e: 'reload'): void;
}>();

const focusReply = () => {
  emit('focusReply', props.reply);
};
// Replies longer than five lines start folded.
const textRef = ref<HTMLElement | null>(null);
const expanded = ref(false);
const overflowing = ref(false);
onMounted(() => {
  const el = textRef.value;
  overflowing.value = !!el && el.scrollHeight > el.clientHeight + 2;
});
const canDelete = computed(() => storeUser.hasPermission('content.manage') || (storeUser.hasPermission('comment.create') && userInfo.value.id === props.reply.user.id));
const confirmDelete = () => {
  dialog.warning({
    title: t('course.reply.deleteConfirm'),
    content: t('course.deleteHint'),
    positiveText: t('common.delete'),
    negativeText: t('common.cancel'),
    onPositiveClick: execDelAction,
  });
};
const execDelAction = () =>
  deleteCourseCommentReply({
    id: props.reply.id,
  })
    .then(() => {
      window.$message.success(t('course.deleteSuccess'));

      setTimeout(() => {
        emit('reload');
      }, 50);
    })
    .catch((err) => {
      console.log(err);
    });
</script>

<style>
.course-reply { display: flex; gap: 12px; width: 100%; }
.cq-text.is-clamped { display: -webkit-box; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 5; line-clamp: 5; } .cq-fold { min-height: 44px; font: 600 0.9375rem / 1.4 var(--font); text-decoration: underline; text-underline-offset: 4px; }
</style>
