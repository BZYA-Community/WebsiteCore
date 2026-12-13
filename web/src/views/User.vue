<template>
    <div>
        <main-nav :title="t('user.userPage.title')" />

        <n-list class="main-content-wrap profile-wrap" bordered>
            <!-- 基础信息 -->
            <n-spin :show="userLoading">
                <div v-if="profileAvailable" class="profile-baseinfo">
                    <div class="avatar">
                        <n-avatar :size="72" :src="user.avatar" />
                    </div>
                    <div class="base-info">
                        <div class="username">
                            <strong>{{ user.nickname }}</strong>
                            <span> @{{ user.username }} </span>
                            <n-tag
                                v-if="userInfo.id > 0 && userInfo.username != user.username && user.is_following"
                                class="top-tag" type="success" size="small" round>
                                {{ t('user.followed') }}
                            </n-tag>
                            <n-tag v-if="showIdentityBadge(user.identity)" class="top-tag" :type="identityTagType(user.identity)" size="small" round>
                                {{ identityLabel(user.identity) }}
                            </n-tag>
                        </div>
                        <div class="userinfo">
                            <span class="info-item">UID. {{ user.id }} </span>
                            <span class="info-item">{{ t('user.userPage.joinedDate', { date: formatDate(user.created_on) }) }}</span>
                        </div>
                        <div class="userinfo">
                            <span class="info-item">
                                <router-link
                                    @click.stop
                                    class="following-link"
                                    :to="{
                                        name: 'following',
                                        query: { 
                                            s: user.username, 
                                            n: user.nickname,
                                            t: 'follows',
                                        },
                                    }"
                                >
                                    {{ t('user.userPage.follows') }}&nbsp;&nbsp;{{ prettyQuoteNum(user.follows)}}
                                </router-link>
                            </span>
                            <span class="info-item">
                                <router-link
                                    @click.stop
                                    class="following-link"
                                    :to="{
                                        name: 'following',
                                        query: { 
                                            s: user.username, 
                                            n: user.nickname,
                                            t: 'followings',
                                        },
                                    }"
                                >
                                    {{ t('user.userPage.followers') }}&nbsp;&nbsp;{{ prettyQuoteNum(user.followings) }}
                                </router-link>
                            </span>
                            <span class="info-item">
                                {{ t('user.userPage.tweets') }}&nbsp;&nbsp;{{ prettyQuoteNum(user.tweets_count || 0) }}
                            </span>
                        </div>
                        <public-ui-copy :key="user.id" :username="user.username" />
                    </div>

                    <div class="user-opts" v-if="userInfo.id > 0">
                        <n-dropdown placement="bottom-end" trigger="click" size="small" :options="userOptions"
                            @select="handleUserAction">
                            <n-button quaternary circle>
                                <template #icon>
                                    <n-icon>
                                        <more-horiz-filled />
                                    </n-icon>
                                </template>
                            </n-button>
                        </n-dropdown>
                    </div>
                </div>

                <n-tabs v-if="profileAvailable && !userLoading" class="profile-tabs-wrap" type="line"
                    :value="section" role="tablist" @update:value="changeSection">
                    <n-tab-pane v-if="user.github_linked" name="github" :tab-props="sectionTabProps('github')">
                        <template #tab>{{ t('githubOAuth.publicTab') }}</template>
                    </n-tab-pane>
                    <n-tab-pane name="activity" :tab-props="sectionTabProps('activity')">
                        <template #tab>{{ t('user.userPage.tabActivity') }}</template>
                    </n-tab-pane>
                </n-tabs>
            </n-spin>
            <github-public-profile v-if="profileAvailable && user.github_linked" v-show="section === 'github' && !userLoading"
                :key="user.id" :username="user.username" :active="section === 'github' && !userLoading"
                id="public-profile-panel-github" role="tabpanel" aria-labelledby="public-profile-tab-github" />
            <div v-if="profileAvailable" v-show="activityVisible" id="public-profile-panel-activity"
                role="tabpanel" aria-labelledby="public-profile-tab-activity">
                <n-tabs v-if="activityVisible" class="profile-tabs-wrap activity-tabs" type="segment"
                    size="small" :value="pageType" @update:value="changeTab">
                    <n-tab-pane name="post"><template #tab>{{ t('user.userPage.tabPost') }}</template></n-tab-pane>
                    <n-tab-pane name="columns"><template #tab>{{ t('nav.columns') }}</template></n-tab-pane>
                    <n-tab-pane name="collections"><template #tab>{{ t('columns.collections') }}</template></n-tab-pane>
                    <n-tab-pane name="comment"><template #tab>{{ t('user.userPage.tabComment') }}</template></n-tab-pane>
                    <n-tab-pane name="highlight"><template #tab>{{ t('user.userPage.tabHighlight') }}</template></n-tab-pane>
                    <n-tab-pane name="media"><template #tab>{{ t('user.userPage.tabMedia') }}</template></n-tab-pane>
                    <n-tab-pane name="star"><template #tab>{{ t('user.userPage.tabStar') }}</template></n-tab-pane>
                </n-tabs>
                <author-columns v-if="activityVisible && columnKind" :author-id="user.id" :kind="columnKind" />
                <div v-else-if="activityVisible && feed?.loading && !feed.loaded" class="skeleton-wrap">
                    <post-skeleton :num="pageSize" />
                </div>
                <div v-else-if="activityVisible && feed">
                    <div v-if="feed.error && !feed.loaded" class="empty-wrap">
                        <n-empty size="large" :description="t('user.userPage.loadError')">
                            <template #extra><n-button @click="ensureFeed">{{ t('githubOAuth.retryProfile') }}</n-button></template>
                        </n-empty>
                    </div>
                    <div v-else-if="feed.loaded && feed.list.length === 0" class="empty-wrap">
                        <n-empty size="large" :description="t('common.noData')" />
                    </div>
                    <n-list-item v-for="post in feed.list" :key="post.id">
                        <post-item :post="post"
                            :is-owner="userInfo.id == post.user_id"
                            :is-mobile="!desktopModelShow"
                            add-follow-action
                            @send-whisper="onSendWhisper"
                            @post-follow-action="postFollowAction" />
                    </n-list-item>
                </div>
            </div>
            <div v-if="userLoading && !profileAvailable" class="profile-status" aria-busy="true">
                <n-spin size="small" />
            </div>
            <div v-else-if="!profileAvailable" class="profile-status">
                <n-empty size="large" :description="t('user.userPage.unavailable')" />
            </div>
        </n-list>

        <n-space v-if="activityVisible && feed?.loaded && feed.pages > 0" justify="center">
            <InfiniteLoading :key="`${user.id}:${pageType}`" class="load-more"
                :slots="{ complete: t('user.userPage.noMorePosts'), error: t('user.userPage.loadError') }" @infinite="nextPage">
                <template #spinner>
                    <div class="load-more-wrap">
                        <n-spin :size="14" />
                        <span class="load-more-spinner">{{ t('user.userPage.loadMore') }}</span>
                    </div>
                </template>
            </InfiniteLoading>
        </n-space>
    </div>
</template>

<script setup lang="ts">
import { h, ref, reactive, watch, onBeforeUnmount, computed } from 'vue';
import { NIcon } from 'naive-ui';
import type { Component } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { useRoute, useRouter } from 'vue-router';
import { useDialog, DropdownOption } from 'naive-ui';
import { MoreHorizFilled } from '@vicons/material';
import { formatDate } from '@/utils/formatTime';
import { identityTagType, showIdentityBadge, identityLabel } from '@/utils/identity';
import { prettyQuoteNum } from '@/utils/count';
import {
  SettingsOutline,
  PaperPlaneOutline,
  CubeOutline,
  BodyOutline,
  WalkOutline,
} from '@vicons/ionicons5';
import InfiniteLoading from 'v3-infinite-loading';
import type { StateHandler } from 'v3-infinite-loading/lib/types';
import { useStoreUser } from '@/store/user';
import { storeToRefs } from 'pinia';
import { Api } from '@/utils/request';
import UserAction, { canWhisperUser, useChatJump } from '@/composables/useUserAction';
import AuthorColumns from '@/components/columns/author-columns.vue';
import GithubPublicProfile from '@/components/github-public-profile.vue';

type PostPageType = 'post' | 'comment' | 'highlight' | 'media' | 'star';
type PageType = PostPageType | 'columns' | 'collections';
type Section = 'github' | 'activity';

const activityTypes: readonly PageType[] = ['post', 'comment', 'highlight', 'media', 'star', 'columns', 'collections'];
const pageSize = 20;

const { t } = useI18n();
const dialog = useDialog();

const storeMain = useStoreMain();
const storeUser = useStoreUser();
const { desktopModelShow } = storeToRefs(storeMain);
const { userInfo } = storeToRefs(storeUser);

const route = useRoute();
const router = useRouter();
const { goWhisper } = useChatJump();

const emptyProfile: Item.UserInfo = {
  id: 0, avatar: '', username: '', nickname: '', is_operator: false, is_following: false,
  created_on: 0, follows: 0, followings: 0, tweets_count: 0, status: 1, github_linked: false,
};
const user = reactive<Item.UserInfo>({ ...emptyProfile });
const userLoading = ref(true);
const profileAvailable = computed(() => user.id > 0 && user.status !== 2);
const section = ref<Section>('activity');
const activityVisible = computed(() => section.value === 'activity' && profileAvailable.value && !userLoading.value);
const pageType = ref<PageType>('post');
const columnKind = computed(() => pageType.value === 'columns' ? 'article' : pageType.value === 'collections' ? 'collection' : undefined);
const username = computed(() => typeof route.query.s === 'string' ? route.query.s : '');
const requestedView = computed(() => activityTypes.find((type) => type === route.query.view));

function newFeed() {
  return { list: [] as Item.PostProps[], page: 1, pages: 0, loaded: false, loading: false, error: false };
}

function newFeeds(): Record<PostPageType, ReturnType<typeof newFeed>> {
  return { post: newFeed(), comment: newFeed(), highlight: newFeed(), media: newFeed(), star: newFeed() };
}

const feeds = ref(newFeeds());
function isFeed(type: PageType): type is PostPageType {
  return type !== 'columns' && type !== 'collections';
}
const feed = computed(() => isFeed(pageType.value) ? feeds.value[pageType.value] : undefined);

const onSendWhisper = (receiver: Item.UserInfo) => {
	goWhisper(receiver);
};

function postFollowAction(userId: number, isFollowing: boolean) {
  for (const item of Object.values(feeds.value)) {
    for (const post of item.list) {
      if (post.user_id === userId) post.user.is_following = isFollowing;
    }
  }
}

async function loadFeed(type: PostPageType, page: number) {
  const current = feeds.value[type];
  if (current.loading) return false;
  current.loading = true;
  current.error = false;
  try {
    const result = await Api.v1.user.get.posts({ username: user.username, style: type, page, page_size: pageSize });
    if (current !== feeds.value[type]) return false;
    const list = result.list || [];
    current.list = current.loaded && page > current.page ? current.list.concat(list) : list;
    current.pages = Math.ceil((result.pager?.total_rows || 0) / pageSize);
    current.page = page;
    current.loaded = true;
    return true;
  } catch {
    current.error = true;
    return false;
  } finally {
    current.loading = false;
  }
}

function ensureFeed() {
  const type = pageType.value;
  if (!activityVisible.value || !isFeed(type)) return;
  const current = feeds.value[type];
  if (!current.loaded && !current.loading) void loadFeed(type, current.page);
}

function changeSection(tab: Section) {
  if (tab === 'github' && !user.github_linked) return;
  section.value = tab;
  ensureFeed();
}

function sectionTabProps(tab: Section) {
  return {
    id: `public-profile-tab-${tab}`,
    role: 'tab',
    'aria-selected': section.value === tab,
    'aria-controls': `public-profile-panel-${tab}`,
    tabindex: section.value === tab ? 0 : -1,
    onKeydown(event: KeyboardEvent) {
      if (!user.github_linked || !['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return;
      event.preventDefault();
      const next = event.key === 'Home' ? 'github' : event.key === 'End' ? 'activity' : tab === 'github' ? 'activity' : 'github';
      changeSection(next);
      document.getElementById(`public-profile-tab-${next}`)?.focus();
    },
  };
}

function changeTab(tab: PageType) {
  pageType.value = tab;
  ensureFeed();
}

let profileRequestId = 0;
async function loadUser(initial = false) {
  const current = ++profileRequestId;
  userLoading.value = true;
  if (initial) {
    Object.assign(user, emptyProfile, { identity: undefined });
    feeds.value = newFeeds();
    pageType.value = requestedView.value || 'post';
    const page = Number(route.query.p);
    if (isFeed(pageType.value) && Number.isSafeInteger(page) && page > 0) feeds.value[pageType.value].page = page;
    window.scrollTo(0, 0);
  }
  try {
    const result = username.value ? await Api.v1.user.get.profile({ username: username.value }) : undefined;
    if (current !== profileRequestId) return;
    Object.assign(user, emptyProfile, { identity: undefined });
    if (!result?.id || result.status === 2) return;
    Object.assign(user, result);
    if (!user.github_linked) section.value = 'activity';
    else if (initial) {
      section.value = route.query.tab === 'activity' || requestedView.value || route.query.p ? 'activity' : 'github';
    }
  } catch {
    if (current === profileRequestId) Object.assign(user, emptyProfile, { identity: undefined });
  } finally {
    if (current === profileRequestId) {
      userLoading.value = false;
      ensureFeed();
    }
  }
}
const openWhisper = () => {
  goWhisper(user);
};
const renderIcon = (icon: Component) => {
  return () => {
    return h(NIcon, null, {
      default: () => h(icon),
    });
  };
};
const userOptions = computed(() => {
  if (userInfo.value.username == user.username) {
    return [
      {
        label: t('user.userPage.actionSetting'),
        key: 'setting',
        icon: renderIcon(SettingsOutline),
      },
    ];
  }
  let options: DropdownOption[] = [];
  // 私信入口: 道友仅对高级身份可见(后端仍强制校验)
  if (canWhisperUser()) {
    options.push({
      label: t('user.userPage.actionWhisperLabel'),
      key: 'whisper',
      icon: renderIcon(PaperPlaneOutline),
    });
  }
  if (storeUser.hasPermission('user.manage') && (!user.is_operator || userInfo.value.is_operator)) {
    if (user.status === 1) {
      options.push({
        label: t('user.userPage.actionBan'),
        key: 'banned',
        icon: renderIcon(CubeOutline),
      });
    } else {
      options.push({
        label: t('user.userPage.actionUnban'),
        key: 'deblocking',
        icon: renderIcon(CubeOutline),
      });
    }
  }
  if (!storeUser.hasPermission('community.interact')) return options;
  if (user.is_following) {
    options.push({
      label: t('user.userPage.unfollow'),
      key: 'unfollow',
      icon: renderIcon(WalkOutline),
    });
  } else {
    options.push({
      label: t('user.userPage.follow'),
      key: 'follow',
      icon: renderIcon(BodyOutline),
    });
  }
  return options;
});
const handleUserAction = (
  item: 'whisper' | 'follow' | 'unfollow' | 'banned' | 'deblocking' | 'setting',
) => {
  switch (item) {
    case 'whisper':
      openWhisper();
      break;
    case 'follow':
    case 'unfollow':
      handleFollowUser();
      break;
    case 'banned':
    case 'deblocking':
      banUser();
      break;
    case 'setting':
      router.push({
        name: 'setting',
        query: {
          t: new Date().getTime(),
        },
      });
      break;
    default:
      break;
  }
};
const handleFollowUser = () => {
	UserAction.followAction(dialog, user.id, user.username, user.is_following)
		.then(_action => {
            userLoading.value = false;
            loadUser();
		})
		.catch(err => {
			userLoading.value = false;
			console.log(err);
		});
};
const banUser = () => {
  dialog.warning({
    title: t('user.userPage.dialogWarningTitle'),
    content: user.status === 1 ? t('user.userPage.dialogBanContent') : t('user.userPage.dialogUnbanContent'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      userLoading.value = true;
      Api.v1.admin.post.user.status({
        id: user.id,
        status: user.status === 1 ? 2 : 1,
      })
        .then((_res) => {
          userLoading.value = false;
          if (user.status === 1) {
            window.$message.success(t('user.userPage.banSuccess'));
          } else {
            window.$message.success(t('user.userPage.unbanSuccess'));
          }
          loadUser();
        })
        .catch((err) => {
          userLoading.value = false;
          console.log(err);
        });
    },
  });
};
async function nextPage(state: StateHandler) {
  const type = pageType.value;
  if (!activityVisible.value || !isFeed(type)) return;
  const current = feeds.value[type];
  if (current.page >= current.pages) {
    state.complete();
    return;
  }
  const loaded = await loadFeed(type, current.page + 1);
  if (!loaded) state.error();
  else if (current.page >= current.pages) state.complete();
  else state.loaded();
}

onBeforeUnmount(() => { profileRequestId++; });
watch(
  () => [username.value, route.query.tab, route.query.view, route.query.p],
  () => { if (route.name === 'user') void loadUser(true); },
  { immediate: true },
);
</script>

<style lang="less" scoped>
.profile-tabs-wrap {
    padding: 0 16px;
}

.activity-tabs { padding-block: 8px; }
.profile-status { display: grid; place-items: center; min-height: 180px; }

.profile-baseinfo {
    display: flex;
    padding: 16px;

    .avatar {
        width: 72px;
    }

    .base-info {
        position: relative;
        margin-left: 12px;
        width: calc(100% - 84px);

        .username {
            line-height: 16px;
            font-size: 16px;
        }

        .userinfo {
            font-size: 14px;
            line-height: 14px;
            margin-top: 10px;
            opacity: 0.75;
            .info-item {
                margin-right: 12px;
            }
        }

        .top-tag {
            transform: scale(0.75);
        }
    }

    .user-opts {
        position: absolute;
        top: 16px;
        right: 16px;
        opacity: 0.75;
    }
}

.load-more {
    margin: 20px;

    .load-more-wrap {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 14px;

        .load-more-spinner {
            font-size: 14px;
            opacity: 0.65;
        }
    }
}

.dark {
    .profile-wrap, .pagination-wrap {
        background-color: var(--dark-surface);
    }
}
</style>
