<template>
  <SPage class="home" :title="query ? title : ''" :back="!!query" :back-to="{ name: 'home' }" :back-label="t('home.backToFeed')">
    <div v-if="!query && !desktopModelShow" class="home-bar"><span class="home-logo"><brand-mark /><brand-word /></span><button type="button" :aria-label="t('shell.searchOpen')" @click="storeMain.triggerSearch(true)"><i-ph-magnifying-glass-bold /></button></div>
    <home-opening v-if="!query" :title="greeting" :topics="hotTags" @compose="openCompose" />
    <div class="home-sheet" :class="{ 'is-over': !query }" data-plane-cover>
      <div v-if="!query" class="home-head">
        <SSegmented class="home-tabs" :value="style" :options="filters" :label="t('post.home.squareTitle')" @update:value="(next) => changeStyle(next as FeedStyle)" />
      </div>
      <router-link v-if="!query && issue" class="home-issue" :to="{ name: 'digest', query: { id: issue.id } }"><b class="num">{{ weekNumber(issue.week_on) }}</b><span><small>{{ t('digest.title') }}</small>{{ issue.title || t('digest.issue', { n: weekNumber(issue.week_on) }) }}</span><i-ph-arrow-right-bold /></router-link>
      <p v-if="!query && followTags.length" class="home-follow"><span>{{ t('home.followed') }}</span><router-link v-for="tag in followTags" :key="tag.id" class="tide-link" :to="{ name: 'home', query: { q: tag.tag, t: 'tag' } }">#{{ tag.tag }}</router-link></p>

      <post-skeleton v-if="loading && !list.length" :num="6" />
      <SEmpty v-else-if="failed && !list.length" :description="t('home.loadFailed')"><template #action><SButton variant="tinted" @click="reload">{{ t('common.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!list.length" :title="t(query ? 'home.emptySearchTitle' : 'home.emptyTitle')" :description="t(query ? 'home.emptySearchText' : 'home.emptyText')"><template #action><SButton v-if="query" variant="tinted" :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton><SButton v-else variant="prominent" @click="openCompose">{{ t('home.compose') }}</SButton></template></SEmpty>
      <feed-masonry v-else :key="feedKey" v-slot="{ post }" :posts="list" :max-columns="3"><post-item :post="post" :is-owner="userInfo.id == post.user_id" :is-mobile="!desktopModelShow" add-follow-action @send-whisper="goWhisper" @post-follow-action="postFollowAction" /></feed-masonry>
      <SInfinite v-if="list.length" :loading="loading" :finished="noMore" :error="failed" :end-text="t('post.home.noMoreBubbles')" @load="failed ? loadPosts() : handleNextPage()" />
      <site-footer v-if="!list.length || noMore" />
    </div>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';
import { getPanelPosts } from '@/api/community';
import { getPosts, getTags } from '@/api/post';
import { keepStates } from '@/composables/usePanels';
import { getDigests, type DigestIssue } from '@/api/events';
import { weekNumber } from '@/utils/event-time';
import HomeOpening from '@/components/home/home-opening.vue';
import SiteFooter from '@/components/home/site-footer.vue';
import { useNavigation } from '@/composables/useNavigation';
import { useChatJump } from '@/composables/useUserAction';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';

type FeedStyle = 'newest' | 'hots' | 'question' | 'following';
const { t } = useI18n();
const route = useRoute();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const { desktopModelShow, refresh, refreshTopicFollow } = storeToRefs(storeMain);
const { userInfo, userLogined } = storeToRefs(storeUser);
const { goWhisper } = useChatJump();
const { openCompose } = useNavigation();

/* ---------- header ---------- */
const query = ref('');
const queryType = ref('');
const title = computed(() => (queryType.value === 'tag' ? `#${query.value}` : `${t('post.home.searchPrefix')}${query.value}`));
const greeting = computed(() => {
  const hour = new Date().getHours();
  const part = hour < 5 ? t('home.greeting.dawn') : hour < 11 ? t('home.greeting.morning') : hour < 13 ? t('home.greeting.noon') : hour < 18 ? t('home.greeting.afternoon') : t('home.greeting.evening');
  return userLogined.value ? t('home.hello', { greeting: part, name: userInfo.value.nickname }) : t('home.helloGuest', { greeting: part });
});
const filters = computed(() => [
  { value: 'newest', label: t('post.home.latest') },
  { value: 'hots', label: t('post.home.filterHot') },
  { value: 'question', label: t('post.home.filterQuestion') },
  ...(userLogined.value ? [{ value: 'following', label: t('post.home.filterFollowing') }] : []),
]);
const hotTags = ref<Item.TagProps[]>([]);
const followTags = ref<Item.TagProps[]>([]);
function loadTags() {
  getTags({ type: 'hot_extral', num: Number(import.meta.env.VITE_RIGHT_HOT_TOPIC_MAX_SIZE), extral_num: Number(import.meta.env.VITE_RIGHT_FOLLOW_TOPIC_MAX_SIZE) })
    .then((res) => { hotTags.value = res.topics ?? []; followTags.value = userLogined.value ? res.extral_topics ?? [] : []; })
    .catch(() => {});
}

/* ---------- the latest digest, while it is news ---------- */
const issue = ref<DigestIssue>();
const loadIssue = () => getDigests(1, 5).then((res) => { issue.value = res.items.find((item) => item.published_on && Date.now() / 1000 - item.published_on < 7 * 86400); }).catch(() => {});

/* ---------- feed ---------- */
const pageSize = 20;
const style = ref<FeedStyle>('newest');
const list = ref<Item.PostProps[]>([]);
const page = ref(1);
const loading = ref(false);
const noMore = ref(false);
const failed = ref(false);
const feedKey = ref(0);
let turn = 0;
/** Questions come with their state, so nothing is asked twice. */
async function questions() {
  const res = await getPanelPosts({ kind: 'question', page: page.value, page_size: pageSize });
  keepStates(res.states);
  return { list: res.items, pager: { total_rows: res.total } };
}
async function loadPosts() {
  const mine = ++turn;
  loading.value = true;
  failed.value = false;
  try {
    const rsp = style.value === 'question' && !query.value ? await questions() : await getPosts({ query: query.value || null, type: queryType.value, style: style.value === 'question' ? 'newest' : style.value, page: page.value, page_size: pageSize });
    if (mine !== turn) return;
    const rows = rsp.list || [];
    const known = new Set(page.value > 1 ? list.value.map((post) => post.id) : []);
    list.value = page.value > 1 ? list.value.concat(rows.filter((post) => !known.has(post.id))) : rows;
    noMore.value = rows.length === 0 || page.value * pageSize >= rsp.pager.total_rows;
  } catch {
    if (mine === turn) failed.value = true;
  } finally {
    if (mine === turn) loading.value = false;
  }
}
function reload() {
  page.value = 1;
  list.value = [];
  noMore.value = false;
  feedKey.value++;
  void loadPosts();
}
function handleNextPage() {
  page.value++;
  void loadPosts();
}
function changeStyle(next: FeedStyle) {
  style.value = next;
  reload();
}
function postFollowAction(userId: number, isFollowing: boolean) {
  for (const post of list.value) if (post.user_id === userId) post.user.is_following = isFollowing;
  if (style.value === 'following' && !isFollowing) reload();
}

/** Returns whether the search in the address bar differs from the one on screen. */
function syncQuery() {
  const raw = route.query.q ? String(route.query.q) : '';
  let next = raw;
  try { next = decodeURIComponent(raw); } catch { /* a literal % in the search text */ }
  const type = raw ? String(route.query.t || '') : '';
  if (next === query.value && type === queryType.value) return false;
  query.value = next;
  queryType.value = type;
  return true;
}
onMounted(() => { syncQuery(); loadTags(); void loadPosts(); void loadIssue(); });
watch(() => [route.path, route.query.q, route.query.t], () => {
  // The page is kept alive; changes made while another page is open are not ours.
  if (route.path === '/' && syncQuery()) { style.value = 'newest'; reload(); window.scrollTo(0, 0); }
});
watch(refresh, () => { syncQuery(); loadTags(); reload(); });
watch([refreshTopicFollow, () => userInfo.value.id], ([, id], [, last]) => { loadTags(); if (id !== last) { if (!id && style.value === 'following') style.value = 'newest'; reload(); } });
</script>

<style>
.home.s-page { padding-bottom: 0; }
/* White slides over the green plane, which stays put. */
.home-sheet { position: relative; z-index: 1; background: var(--surface); } .home-sheet.is-over { margin: 0 calc(50% - 50vw); padding: 0 max(var(--gutter), calc(50vw - var(--page-w) / 2)); }
.home-head { position: sticky; z-index: 30; top: var(--nav-h); display: flex; align-items: center; justify-content: space-between; gap: 32px; padding: 18px 0 14px; background: var(--surface); } .home-tabs.s-seg { gap: clamp(18px, 2.4vw, 36px); } .home-tabs.s-seg button { min-height: 52px; font: 700 clamp(1.25rem, 1rem + 0.9vw, 1.75rem) / 1.2 var(--font-display); letter-spacing: -0.025em; }
.home-issue { display: flex; align-items: center; gap: 22px; margin: 4px 0 18px; padding: 14px 20px; color: var(--label); background: linear-gradient(var(--accent-strong), var(--accent-strong)) 0 100% / 100% 0% no-repeat var(--accent); transition: background-size 520ms var(--tide); } .home-issue b { font: 800 3.25rem / 0.9 var(--font-display); letter-spacing: -0.06em; } .home-issue span { flex: 1; min-width: 0; font: 700 1.25rem / 1.35 var(--font-display); letter-spacing: -0.02em; } .home-issue small { display: block; font: 500 0.9375rem / 1.4 var(--font); letter-spacing: 0; } .home-issue svg { font-size: 22px; transition: transform 420ms var(--ease-out); } @media (hover: hover) { .home-issue:hover { background-size: 100% 100%; } .home-issue:hover svg { transform: translateX(6px); } }
.home-follow { display: flex; flex-wrap: wrap; align-items: baseline; gap: 6px 18px; padding-bottom: 14px; font: 500 1rem / 1.6 var(--font); } .home-follow > span { color: var(--label-3); } .home-sheet .feed, .home-sheet .post-skeletons { padding-top: 18px; }
.home-bar { position: absolute; z-index: 2; top: calc(14px + var(--safe-t)); right: var(--gutter); left: var(--gutter); display: flex; align-items: center; justify-content: space-between; } .home-logo { display: flex; align-items: center; gap: 9px; } .home-logo .mark { font-size: 34px; } .home-logo .word { height: 22px; } .home-bar button { display: grid; place-items: center; width: 44px; height: 44px; margin-right: -10px; font-size: 25px; }
@media (max-width: 821px) { .home.s-page { padding-bottom: var(--tabbar-h); } .home-head { top: 0; padding: calc(8px + var(--safe-t)) 0 6px; } }
</style>
