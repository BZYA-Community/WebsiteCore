<template>
    <div class="user-card">
        <n-thing content-indented>
            <template #avatar>
                <n-avatar :size="54" :src="contact.avatar" />
            </template>
            <template #header>
                <span class="nickname-wrap">
                    <router-link
                        @click.stop
                        class="username-link"
                        :to="{
                            name: 'user',
                            query: { s: contact.username },
                        }"
                    >
                        {{ contact.nickname }}
                    </router-link>
                </span>
                <span class="username-wrap"> @{{ contact.username }} </span>
                <n-tag
                    v-if="contact.is_following"
                    class="top-tag" type="success" size="small" round>
                    {{ t('user.followed') }}
                </n-tag>
                <div class="user-info">
                    <span class="info-item">
                        UID. {{ contact.user_id }}
                    </span>
                     <span class="info-item">
                        {{ formatDate(contact.created_on) }}&nbsp;{{ t('user.joined') }}
                    </span>
                </div>
            </template>
            <template #header-extra>
                <div class="item-header-extra">
                    <n-dropdown
                        placement="bottom-end"
                        trigger="click"
                        size="small"
                        :options="actionOpts"
                        @select="handleAction"
                    >
                        <n-button quaternary circle>
                            <template #icon>
                                <n-icon>
                                    <more-horiz-filled />
                                </n-icon>
                            </template>
                        </n-button>
                    </n-dropdown>
                </div>
            </template>
        </n-thing>
    </div>
</template>

<script setup lang="ts">
import { computed, h } from 'vue';
import { useStoreUser } from '@/store/user';
import type { Component } from 'vue';
import { useI18n } from 'vue-i18n';
import { NIcon, useDialog, DropdownOption } from 'naive-ui';
import { formatDate } from '@/utils/formatTime';
import { MoreHorizFilled } from '@vicons/material';
import {
  PaperPlaneOutline,
  BodyOutline,
  WalkOutline,
} from '@vicons/ionicons5';
import UserAction, { canWhisperUser } from '@/composables/useUserAction';

const { t } = useI18n();
const dialog = useDialog();
const storeUser = useStoreUser();

const props = withDefaults(
  defineProps<{
    contact: Item.ContactItemProps;
  }>(),
  {},
);

const emit = defineEmits<{
  (e: 'send-whisper', user: Item.UserInfo): void;
  (e: 'unfollow-success'): void;
  (e: 'update-following', value: boolean): void;
}>();

const renderIcon = (icon: Component) => {
  return () => {
    return h(NIcon, null, {
      default: () => h(icon),
    });
  };
};

const handleFollowUser = () => {
  const wasFollowing = props.contact.is_following;
  UserAction.followAction(dialog, props.contact.user_id, props.contact.username, props.contact.is_following)
    .then(_action => {
      // 关注状态由父组件通过 update-following 事件更新自身数据
      emit('update-following', _action);
      if (wasFollowing && !_action) {
        emit('unfollow-success');
      }
    })
    .catch(err => {
      console.log(err);
    });
};

const actionOpts = computed(() => {
  let options: DropdownOption[] = [];

  // 私信入口: 道友仅对高级身份可见(后端仍强制校验)
  if (canWhisperUser()) {
    options.push({
      label: t('user.actionWhisper', { username: props.contact.username }),
      key: 'whisper',
      icon: renderIcon(PaperPlaneOutline),
    });
  }

  if (!storeUser.hasPermission('community.interact')) return options;
  if (props.contact.is_following) {
    options.push({
      label: t('user.actionUnfollow', { username: props.contact.username }),
      key: 'unfollow',
      icon: renderIcon(WalkOutline),
    });
  } else {
    options.push({
      label: t('user.actionFollow', { username: props.contact.username }),
      key: 'follow',
      icon: renderIcon(BodyOutline),
    });
  }

  return options;
});

const handleAction = (item: 'follow' | 'unfollow' | 'whisper') => {
  switch (item) {
    case 'follow':
    case 'unfollow':
      handleFollowUser();
      break;
    case 'whisper':
      const user: Item.UserInfo = {
        id: props.contact.user_id,
        avatar: props.contact.avatar,
        username: props.contact.username,
        nickname: props.contact.nickname,
        is_following: false,
        created_on: 0,
        follows: 0,
        followings: 0,
        status: 1,
        identity: props.contact.identity || '',
      };
      emit('send-whisper', user);
      break;
    default:
      break;
  }
};
</script>

<style lang="less" scoped>
.user-card {
    width: 100%;
    box-sizing: border-box;
    padding: 12px 16px;

    &:hover {
        background: #f7f9f9;
    }

    .nickname-wrap {
        line-height: 16px;
        font-size: 16px;
    }
    .username-wrap {
        line-height: 16px;
        font-size: 16px;
    }

    .top-tag {
        transform: scale(0.75);
    }
    .user-info {
        .info-item {
            font-size: 14px;
            line-height: 14px;
            margin-right: 8px;
            opacity: 0.75;
        }
    }
    .item-header-extra {
        display: flex;
        align-items: center;
        opacity: 0.75;
    }
}

.dark {
    .user-card {
        &:hover {
            background: var(--dark-hover);
        }
        background-color: var(--dark-surface);
    }
}
</style>
