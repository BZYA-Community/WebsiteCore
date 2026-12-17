<!--
  Everything a member has published, behind one row of tabs. Each tab keeps its
  own list, page and error state; the parent re-keys this component to start over.
-->
<template>
  <section class="me-feed">
    <i class="me-level" data-plane-cover aria-hidden="true" />
    <SSegmented class="me-tabs" :value="tab" :options="tabs" :label="t('user.userPage.tabActivity')" @update:value="(next) => emit('update:tab', next as ProfileTab)" />

    <div v-if="github" v-show="tab === 'github'" role="tabpanel" :aria-label="t('githubOAuth.publicTab')"><github-public-profile :username="user.username" :active="tab === 'github'" /></div>

    <div v-if="tab !== 'github'" role="tabpanel" :aria-label="tabs.find((item) => item.value === tab)?.label">
      <author-columns v-if="columnKind" :author-id="user.id" :kind="columnKind" :own="own" />
      <template v-else-if="feed">
        <post-skeleton v-if="!feed.loaded && !feed.error" :num="6" />
        <SEmpty v-else-if="!feed.loaded" :title="t('user.userPage.loadError')" :description="t('user.hero.loadErrorHint')"><template #action><SButton variant="tinted" @click="ensureFeed">{{ t('common.retry') }}</SButton></template></SEmpty>
        <SEmpty v-else-if="!feed.list.length" :title="t(own ? `user.empty.own.${tab}` : `user.empty.other.${tab}`)" :description="own ? t(`user.empty.hint.${tab}`) : ''"><template #action><SButton v-if="own && canPost" variant="tinted" @click="openCompose">{{ t('home.compose') }}</SButton><SButton v-else variant="tinted" :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton></template></SEmpty>
        <template v-else>
          <feed-masonry :key="tab" v-slot="{ post }" :posts="feed.list" :max-columns="3"><post-item :post="post" :is-owner="userInfo.id == post.user_id" :is-mobile="!desktopModelShow" add-follow-action @send-whisper="goWhisper" @post-follow-action="onFollow" /></feed-masonry>
          <SInfinite :key="tab" :loading="feed.loading" :finished="feed.page >= feed.pages" :error="feed.error" :end-text="t('user.userPage.noMorePosts')" @load="nextPage" />
        </template>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import AuthorColumns from '@/components/columns/author-columns.vue';
import GithubPublicProfile from '@/components/github-public-profile.vue';
import { useNavigation } from '@/composables/useNavigation';
import { useChatJump } from '@/composables/useUserAction';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { Api } from '@/utils/request';
import { feedTypes, type FeedType, type ProfileTab } from './tabs';

const props = withDefaults(defineProps<{ user: Item.ProfileUser; tab: ProfileTab; page?: number; own?: boolean; github?: boolean }>(), { page: 1 });
const emit = defineEmits<{ 'update:tab': [tab: ProfileTab]; follow: [userId: number, isFollowing: boolean] }>();
const pageSize = 20;
const { t } = useI18n();
const storeUser = useStoreUser();
const { desktopModelShow } = storeToRefs(useStoreMain());
const { userInfo } = storeToRefs(storeUser);
const { goWhisper } = useChatJump();
const { openCompose } = useNavigation();

const tabs = computed(() => [
  ...(props.github ? [{ value: 'github', label: t('githubOAuth.publicTab') }] : []),
  { value: 'post', label: t('user.userPage.tabPost') },
  { value: 'media', label: t('user.userPage.tabMedia') },
  { value: 'highlight', label: t('user.userPage.tabHighlight') },
  { value: 'comment', label: t('user.userPage.tabComment') },
  { value: 'star', label: t('user.userPage.tabStar') },
  { value: 'columns', label: t('nav.columns') },
  { value: 'collections', label: t('columns.collections') },
]);
const columnKind = computed(() => props.tab === 'columns' ? 'article' : props.tab === 'collections' ? 'collection' : undefined);
const canPost = computed(() => props.tab !== 'comment' && props.tab !== 'star' && storeUser.hasPermission('post.create'));

const newFeed = () => ({ list: [] as Item.PostProps[], page: 1, pages: 0, loaded: false, loading: false, error: false });
const feeds = ref(Object.fromEntries(feedTypes.map((type) => [type, newFeed()])) as Record<FeedType, ReturnType<typeof newFeed>>);
const isFeed = (tab: ProfileTab): tab is FeedType => (feedTypes as readonly string[]).includes(tab);
const feed = computed(() => isFeed(props.tab) ? feeds.value[props.tab] : undefined);
if (isFeed(props.tab)) feeds.value[props.tab].page = props.page;

async function loadFeed(type: FeedType, page: number) {
  const current = feeds.value[type];
  if (current.loading) return;
  current.loading = true;
  current.error = false;
  try {
    const result = await Api.v1.user.get.posts({ username: props.user.username, style: type, page, page_size: pageSize });
    const rows = result.list || [];
    const known = new Set(current.list.map((post) => post.id));
    current.list = current.loaded ? current.list.concat(rows.filter((post) => !known.has(post.id))) : rows;
    current.pages = Math.ceil((result.pager?.total_rows || 0) / pageSize);
    current.page = page;
    current.loaded = true;
  } catch {
    current.error = true;
  } finally {
    current.loading = false;
  }
}
function ensureFeed() {
  const type = props.tab;
  if (isFeed(type) && !feeds.value[type].loaded) void loadFeed(type, feeds.value[type].page);
}
function nextPage() {
  const type = props.tab;
  if (isFeed(type) && feeds.value[type].page < feeds.value[type].pages) void loadFeed(type, feeds.value[type].page + 1);
}
watch(() => props.tab, ensureFeed, { immediate: true });

/** Keeps every loaded post by the same author in step. */
function setFollowing(userId: number, isFollowing: boolean) {
  for (const item of Object.values(feeds.value)) for (const post of item.list) if (post.user_id === userId) post.user.is_following = isFollowing;
}
function onFollow(userId: number, isFollowing: boolean) {
  setFollowing(userId, isFollowing);
  emit('follow', userId, isFollowing);
}
defineExpose({ setFollowing });
</script>

<style>
/* White rises over the green plane. The marker tells the site navigation when the bar above it has turned white. */
.me-feed { position: relative; z-index: 1; min-height: 70svh; margin: 0 calc(50% - 50vw); padding: 14px calc(50vw - 50%) 96px; background: var(--surface); } .me-level { position: absolute; top: calc(var(--bar) * -1); left: 0; }
.me-tabs.s-seg { gap: clamp(22px, 2.2vw, 32px); margin-bottom: 26px; } .me-tabs.s-seg button { min-height: 56px; font: 650 1.1875rem / 1.2 var(--font-display); letter-spacing: -0.015em; }
@media (max-width: 821px) { .me-feed { padding-bottom: calc(var(--tabbar-h) + 48px + var(--safe-b)); } .me-tabs.s-seg { display: flex; margin-right: calc(var(--gutter) * -1); margin-bottom: 18px; } }
</style>
