<template>
    <div class="comment-item" :id="`comment-${comment.id}`" :class="{ 'comment-pending': comment.audit_status === AuditStatusEnum.PENDING }">
        <n-thing content-indented>
            <template #avatar>
                <n-avatar round :size="30" :src="comment.user.avatar" />
            </template>
            <template #header>
                <span class="nickname-wrap">
                    <router-link
                        @click.stop
                        class="username-link"
                        :to="{
                            name: 'user',
                            query: { s: comment.user.username },
                        }"
                    >
                        {{ comment.user.nickname }}
                    </router-link>
                </span>
                <span class="username-wrap">
                    @{{ comment.user.username }}
                </span>
                <n-tag
                    v-if="comment.is_essence == YesNoEnum.YES"
                    class="top-tag"
                    type="warning"
                    size="small"
                    round
                >
                    {{ t('comment.tag.featured') }}
                </n-tag>
                <n-tag
                    v-if="comment.audit_status === AuditStatusEnum.PENDING"
                    class="top-tag"
                    type="warning"
                    size="small"
                    round
                >
                    {{ t('comment.tag.pending') }}
                </n-tag>
                <n-tag
                    v-else-if="comment.audit_status === AuditStatusEnum.REJECTED"
                    class="top-tag"
                    type="error"
                    size="small"
                    round
                >
                    {{ t('comment.tag.rejected') }}
                </n-tag>
            </template>
            <template #header-extra>
                <div class="opt-wrap">
                    <span class="timestamp">
                        {{  comment.ip_loc}}
                    </span>
                    <n-popconfirm
                        v-if="storeUser.hasPermission('content.manage') || (storeUser.hasPermission(props.columnId ? 'column.publish' : 'post.create') && userInfo.id === postUserId)"
                        :negative-text="t('common.cancel')"
                        :positive-text="t('common.confirm')"
                        @positive-click="execHightlightAction"
                    >
                        <template #trigger>
                            <n-button
                                quaternary
                                circle
                                size="tiny"
                                class="action-btn"
                            >
                                <template #icon>
                                    <n-icon v-if="comment.is_essence == YesNoEnum.NO">
                                        <ArrowBarToUp />
                                    </n-icon>
                                    <n-icon v-else>
                                        <ArrowBarDown />
                                    </n-icon>
                                </template>
                            </n-button>
                        </template>
                        {{ comment.is_essence == YesNoEnum.NO ? t('comment.confirm.highlightComment') : t('comment.confirm.unhighlightComment')}}
                    </n-popconfirm>
                    <n-popconfirm
                        v-if="
                            storeUser.hasPermission('content.manage') ||
                            (storeUser.hasPermission('comment.create') && userInfo.id === comment.user.id)
                        "
                        :negative-text="t('common.cancel')"
                        :positive-text="t('common.confirm')"
                        @positive-click="execDelAction"
                    >
                        <template #trigger>
                            <n-button
                                quaternary
                                circle
                                size="tiny"
                                class="action-btn"
                            >
                                <template #icon>
                                    <n-icon>
                                        <trash />
                                    </n-icon>
                                </template>
                            </n-button>
                        </template>
                        {{ t('comment.confirm.deleteComment') }}
                    </n-popconfirm>
                </div>
            </template>
            <template #description v-if="comment.texts.length > 0">
                <span
                    v-for="content in comment.texts"
                    :key="content.id"
                    class="comment-text"
                    @click.stop="doClickText($event, comment.id)"
                    v-html="parsePostTag(content.content).content"
                ></span>
            </template>

            <template #footer>
                <post-image
                    v-if="comment.imgs.length > 0"
                    :imgs="comment.imgs" />
                  <!-- 回复编辑器 -->
                  <compose-reply
                    ref="replyComposeRef"
                    :comment="comment"
                    :column-id="props.columnId"
                    :locked="props.locked"
                    :at-userid="replyAtUserID"
                    :at-username="replyAtUsername"
                    @reload="reload"
                    @reset="resetReply"
                />
                <!-- 回复列表 -->
                <div class="reply-wrap">
                    <reply-item
                        v-for="reply in comment.replies"
                        :key="reply.id"
                        :reply="reply"
                        :tweet-id="comment.post_id"
                        :column-id="props.columnId"
                        :locked="props.locked"
                        @focusReply="focusReply"
                        @reload="reload"
                    />
                </div>
            </template>
        </n-thing>
    </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { useRouter } from 'vue-router';
import { parsePostTag } from '@/utils/content';
import { Trash, ArrowBarToUp, ArrowBarDown } from '@vicons/tabler';
import { deleteComment, highlightComment } from '@/api/post';
import { columnCommentAction } from '@/api/columns';
import { YesNoEnum } from '@/utils/IEnum';
import { AuditStatusEnum } from '@/utils/IEnum';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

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

const doClickText = (e: MouseEvent, id: number | string) => {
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

const execDelAction = () => {
  (props.columnId ? columnCommentAction(comment.value.id, 'delete') : deleteComment({ id: comment.value.id }))
    .then((_res) => {
      window.$message.success(t('comment.msg.deleteSuccess'));
      setTimeout(() => {
        reload();
      }, 50);
    })
    .catch((_err) => {});
};

const execHightlightAction = () => {
  (props.columnId ? columnCommentAction(comment.value.id, comment.value.is_essence ? 'unfeature' : 'feature').then(() => ({ highlight_status: comment.value.is_essence ? 0 : 1 })) : highlightComment({ id: comment.value.id }))
    .then((res) => {
      comment.value.is_essence = res.highlight_status;
      window.$message.success(t('comment.msg.operateSuccess'));
      setTimeout(() => {
        reload();
      }, 50);
    })
    .catch((_err) => {});
};
</script>

<style lang="less" scoped>
.comment-item {
    width: 100%;
    padding: 16px;
    box-sizing: border-box;

    &.comment-pending {
        opacity: 0.75;
    }

    .nickname-wrap {
        font-size: 14px;
    }
    .username-wrap {
        font-size: 14px;
        opacity: 0.75;
    }
    .top-tag {
        transform: scale(0.75);
    }
    .opt-wrap {
        display: flex;
        align-items: center;
        .timestamp {
            opacity: 0.75;
            font-size: 12px;
        }
        .action-btn {
            margin-left: 4px;
        }
    }
    .comment-text {
        display: block;
        text-align: justify;
        overflow: hidden;
        white-space: pre-wrap;
        word-break: break-all;
    }
    .opt-item {
        display: flex;
        align-items: center;
        opacity: 0.7;
        .opt-item-icon {
            margin-right: 10px;
        }
    }
}

.reply-wrap {
    margin-top: 10px;
    border-radius: 5px;
    background: #fafafc;

    .reply-item {
        &:last-child {
            border-bottom: none;
        }
    }
}
.dark {
    .reply-wrap {
        background: var(--dark-surface);
    }
    .comment-item {
        background-color: var(--dark-surface);
    }
}
</style>