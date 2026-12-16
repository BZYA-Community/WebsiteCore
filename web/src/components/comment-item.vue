<template>
  <div :id="`comment-${comment.id}`" class="comment-item" :class="{ 'comment-pending': comment.audit_status === AuditStatusEnum.PENDING, 'is-answer': isAnswer }">
    <router-link :to="{ name: 'user', query: { s: comment.user.username } }" tabindex="-1" aria-hidden="true" @click.stop><SAvatar :src="comment.user.avatar" :name="comment.user.nickname" :size="48" /></router-link>
    <div class="cm-body">
      <header class="cm-head">
        <p class="cm-who">
          <router-link class="username-link" :to="{ name: 'user', query: { s: comment.user.username } }" @click.stop>{{ comment.user.nickname }}</router-link>
          <span class="cm-handle truncate">@{{ comment.user.username }}</span>
          <STag v-if="isAnswer" class="cm-answer"><template #icon><i-ph-check-bold /></template>{{ t('panel.accepted') }}</STag>
          <STag v-if="comment.is_essence == YesNoEnum.YES" tone="accent"><template #icon><i-ph-star-fill /></template>{{ t('comment.tag.featured') }}</STag>
          <STag v-if="comment.audit_status === AuditStatusEnum.PENDING" tone="orange">{{ t('comment.tag.pending') }}</STag>
          <STag v-else-if="comment.audit_status === AuditStatusEnum.REJECTED" tone="red">{{ t('comment.tag.rejected') }}</STag>
          <span class="cm-time">{{ formatPrettyTime(comment.created_on) }}<template v-if="comment.ip_loc"> · {{ comment.ip_loc }}</template></span>
        </p>
        <SButton v-if="canAccept && !isAnswer" class="cm-accept" size="sm" variant="tinted" :loading="accepting" @click="accept(comment.id)"><i-ph-check-bold />{{ t('panel.acceptAnswer') }}</SButton>
        <SMenu v-if="manageOptions.length" :options="manageOptions" @select="onManage"><SButton class="cm-more" icon size="sm" variant="plain" tone="neutral" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
      </header>
      <!-- eslint-disable-next-line vue/no-v-html -- parsePostTag escapes the text and only adds its own links -->
      <p v-for="content in comment.texts" :key="content.id" class="cm-text" @click.stop="doClickText($event, comment.id)" v-html="parsePostTag(content.content).content" />
      <div v-if="comment.imgs.length > 0" class="cm-imgs" :class="{ 'is-one': comment.imgs.length === 1 }"><post-image :imgs="comment.imgs" /></div>
      <compose-reply
        ref="replyComposeRef" :comment="comment" :column-id="props.columnId" :locked="props.locked" :at-userid="replyAtUserID" :at-username="replyAtUsername"
        @reload="reload" @reset="resetReply"
      />
      <div v-if="comment.replies?.length" class="reply-wrap">
        <reply-item v-for="reply in comment.replies" :key="reply.id" :reply="reply" :tweet-id="comment.post_id" :column-id="props.columnId" :locked="props.locked" @focus-reply="focusReply" @reload="reload" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, inject } from 'vue';
import { questionKey } from '@/composables/usePanels';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { useRouter } from 'vue-router';
import { formatPrettyTime } from '@/utils/formatTime';
import { parsePostTag } from '@/utils/content';
import Trash from '~icons/ph/trash';
import Undo from '~icons/ph/arrow-counter-clockwise';
import Star from '~icons/ph/star';
import Unstar from '~icons/ph/star-fill';
import { useDialog, type MenuOption } from '@/ui';
import { deleteComment, highlightComment } from '@/api/post';
import { columnCommentAction } from '@/api/columns';
import { YesNoEnum } from '@/utils/IEnum';
import { AuditStatusEnum } from '@/utils/IEnum';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const dialog = useDialog();

const router = useRouter();
const replyAtUserID = ref(0);
const replyAtUsername = ref('');
const replyComposeRef = ref();

const storeMain = useStoreMain();
const storeUser = useStoreUser();
const { userInfo } = storeToRefs(storeUser);

const emit = defineEmits<{
  (e: 'reload'): void;
}>();
const props = withDefaults(
  defineProps<{
    comment: Item.CommentProps;
    postUserId: number;
    columnId?: number;
    locked?: boolean;
  }>(),
  { columnId: 0, locked: false },
);

const comment = computed(() => {
  let comment: Item.CommentComponentProps = Object.assign(
    {
      texts: [],
      imgs: [],
    },
    props.comment,
  );
  comment.contents.map((content: any) => {
    if (+content.type === 1 || +content.type === 2) {
      comment.texts.push(content);
    }
    if (+content.type === 3) {
      comment.imgs.push(content);
    }
  });
  return comment;
});

// 求助: 提问者可以采纳一条已过审的评论
const question = inject(questionKey, undefined);
const isAnswer = computed(() => !!question?.answerId.value && question.answerId.value === comment.value.id);
const canAccept = computed(() => !!question?.canAccept.value && comment.value.audit_status === AuditStatusEnum.APPROVED);
const accepting = ref(false);
const accept = async (id: number) => {
  accepting.value = true;
  try { await question?.accept(id); } catch { /* 请求层已提示 */ } finally { accepting.value = false; }
};

const manageOptions = computed(() => {
  const options: MenuOption[] = [];
  if (isAnswer.value && canAccept.value) options.push({ key: 'unaccept', label: t('panel.unaccept'), icon: Undo });
  // 动态评论只有动态作者能精选(服务端限制); 专栏评论管理员也可以
  const isAuthor = userInfo.value.id === props.postUserId;
  const manager = storeUser.hasPermission('content.manage');
  if (props.columnId ? manager || (storeUser.hasPermission('column.publish') && isAuthor) : isAuthor && (manager || storeUser.hasPermission('post.create'))) {
    const featured = comment.value.is_essence == YesNoEnum.YES;
    options.push({ key: 'feature', label: t(featured ? 'comment.action.unfeature' : 'comment.action.feature'), icon: featured ? Unstar : Star });
  }
  if (storeUser.hasPermission('content.manage') || (storeUser.hasPermission('comment.create') && userInfo.value.id === comment.value.user.id)) {
    options.push({ key: 'delete', label: t('common.delete'), icon: Trash, danger: true });
  }
  return options;
});
const onManage = (key: string) => {
  if (key === 'unaccept') { void accept(0); return; }
  if (key === 'delete') {
    dialog.warning({
      title: t('comment.confirm.deleteComment'),
      content: t('comment.confirm.deleteCommentHint'),
      positiveText: t('common.delete'),
      negativeText: t('common.cancel'),
      onPositiveClick: execDelAction,
    });
    return;
  }
  const featured = comment.value.is_essence == YesNoEnum.YES;
  dialog.info({
    title: t(featured ? 'comment.confirm.unhighlightComment' : 'comment.confirm.highlightComment'),
    content: t(featured ? 'comment.confirm.unhighlightHint' : 'comment.confirm.highlightHint'),
    positiveText: t(featured ? 'comment.action.unfeature' : 'comment.action.feature'),
    negativeText: t('common.cancel'),
    onPositiveClick: execHightlightAction,
  });
};

const doClickText = (e: MouseEvent, _id: number | string) => {
  let _target = e.target as any;
  if (_target.dataset.detail) {
    const d = _target.dataset.detail.split(':');
    if (d.length === 2) {
      storeMain.doRefresh();
      if (d[0] === 'tag') {
        window.$message.warning(t('comment.msg.invalidTopic'));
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

const focusReply = (reply: Item.ReplyProps) => {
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

const execDelAction = () =>
  (props.columnId ? columnCommentAction(comment.value.id, 'delete') : deleteComment({ id: comment.value.id }))
    .then((_res) => {
      window.$message.success(t('comment.msg.deleteSuccess'));
      setTimeout(() => {
        reload();
      }, 50);
    })
    .catch((_err) => {});

const execHightlightAction = () =>
  (props.columnId ? columnCommentAction(comment.value.id, comment.value.is_essence ? 'unfeature' : 'feature').then(() => ({ highlight_status: comment.value.is_essence ? 0 : 1 })) : highlightComment({ id: comment.value.id }))
    .then((res) => {
      comment.value.is_essence = res.highlight_status;
      window.$message.success(t('comment.msg.operateSuccess'));
      setTimeout(() => {
        reload();
      }, 50);
    })
    .catch((_err) => {});
</script>

<style>
/* No boxes: a portrait, the words, a hairline. Replies are only indented, and reuse every .cm-* part. */
.comment-item { display: flex; gap: 18px; width: 100%; padding: 28px 0 20px; border-top: 1px solid var(--line); }
.cm-body { flex: 1; min-width: 0; }
.cm-head { display: flex; align-items: flex-start; gap: 8px; min-height: 26px; } .cm-who { display: flex; flex: 1; flex-wrap: wrap; align-items: baseline; gap: 2px 10px; min-width: 0; font: var(--text-callout); } .cm-who .username-link { font-weight: 650; } .cm-who .s-tag { align-self: center; } .cm-handle { min-width: 0; max-width: 100%; } .cm-handle, .cm-to, .cm-time { color: var(--label-3); font: var(--text-subhead); } .cm-time { white-space: nowrap; } .s-btn.cm-more { margin: -4px -6px -4px 0; color: var(--label-3); font-size: 22px; } .s-btn.cm-more:hover { color: var(--label); }
.cm-text { max-width: 38em; margin-top: 4px; font-size: 1.25rem; line-height: 1.6; letter-spacing: -0.005em; white-space: pre-wrap; overflow-wrap: anywhere; text-autospace: normal; }
.cm-imgs { max-width: 460px; margin: 14px 0 6px; } .cm-imgs.is-one { max-width: 340px; }
.cm-acts { display: flex; align-items: center; gap: 6px; min-height: 44px; margin-left: -10px; } .cm-act { display: inline-flex; align-items: center; gap: 6px; min-width: 40px; min-height: 44px; padding: 0 10px; color: var(--label-2); font: 600 0.9375rem / 1 var(--font); white-space: nowrap; transition: color 160ms ease; } .cm-act svg { flex: none; font-size: 20px; } .cm-act-icon { position: relative; transition: transform 420ms var(--ease-out); } button.cm-act:active .cm-act-icon { transform: scale(0.8); }
@media (hover: hover) { button.cm-act:hover { color: var(--label); } button.cm-act:hover .cm-act-icon { transform: translateY(-2px); } } .cm-act.is-on { color: var(--label); } .cm-act.is-on .cm-act-icon > svg:first-child { animation: cm-pop 560ms var(--spring-bouncy); } @keyframes cm-pop { from { transform: scale(0.3); } }
.cm-act.reply-btn { background: linear-gradient(var(--accent), var(--accent)) 10px calc(50% + 0.6em) / 0% 0.4em no-repeat; transition: background-size 360ms var(--ease-out), color 160ms ease; } .cm-act.reply-btn:is(:hover, [aria-expanded='true']) { background-size: calc(100% - 20px) 0.4em; }
.cm-burst { position: absolute; inset: -12px; width: calc(100% + 24px); height: calc(100% + 24px); max-width: none; overflow: visible; pointer-events: none; } .cm-burst line { stroke: var(--label); stroke-width: 2; stroke-dasharray: 1; animation: cm-burst 560ms var(--ease-out) both; } @keyframes cm-burst { from { stroke-dashoffset: 1; } 55% { stroke-dashoffset: 0; } to { stroke-dashoffset: -1; } }
.reply-wrap { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; padding-top: 16px; }
@media (max-width: 821px) { .comment-item { gap: 12px; padding: 22px 0 12px; } .comment-item > a .s-avatar { --size: 40px !important; } .cm-text { font-size: 1.125rem; } .cm-handle { display: none; } }
/* The accepted answer stands on green. */
.comment-item.is-answer { position: relative; isolation: isolate; } .comment-item.is-answer::before { content: ''; position: absolute; z-index: -1; inset: 0 calc(var(--gutter) * -0.5); background: var(--accent); animation: answer 760ms var(--tide); } @keyframes answer { from { clip-path: inset(100% 0 0); } to { clip-path: inset(0); } } .cm-answer.s-tag { color: #fff; background: var(--label); } .cm-accept { flex: none; }
</style>
