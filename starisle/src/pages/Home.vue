<script setup lang="ts">
import { suggestions } from '../service/operations'
import ListFrame from '../components/ListFrame.vue'
import { computed, ref, watch, watchEffect, shallowRef, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { account, t, words as w } from '../state'
import {
  stream,
  myActivity,
  resources,
  itemMap,
  topics as localTopics,
  matches,
  isFollowed,
  recommendations,
  type FeedItem,
} from '../data/feed'
import { entries } from '../data/projects'
import { viewer } from '../data/people'
import Search from '../components/Search.vue'
import StatusRail from '../components/StatusRail.vue'
import Masonry from '../components/Masonry.vue'
import FeedCard from '../components/FeedCard.vue'
import Composer from '../components/Composer.vue'
import WelcomeGuide from '../components/WelcomeGuide.vue'
import Discussion from '../components/Discussion.vue'
import { connected } from '../service/env'
import { can, canCreateWork } from '../service/client'
import { useCommunity } from '../service/useDashboard'
const router = useRouter()
const route = useRoute()
const tabs = [
  { id: 'recommend', label: w('推荐', 'For you') },
  { id: 'topics', label: w('话题', 'Topics') },
  { id: 'mine', label: w('我的', 'My space') },
]
const participating = computed(
  () =>
    new Set(
      entries.value
        .filter((e) => e.person.id === viewer.value.id || e.members.some((m) => m.id === viewer.value.id))
        .map((e) => 'work/' + e.id),
    ),
)
const ownStories = computed(() =>
  stream.value.filter((item) => item.kind === 'story' && item.person.id === viewer.value.id),
)
const savedRows = computed(() =>
  [...stream.value, ...resources.value].filter((item) => account.value.saved.includes(item.key)),
)
const personal: { id: string; label: ReturnType<typeof w>; count: () => number | undefined }[] = [
  {
    id: 'mywork',
    label: w('我的项目', 'Projects'),
    count: () => (connected ? stats.value?.projects : participating.value.size),
  },
  {
    id: 'articles',
    label: w('我的文章', 'Stories'),
    count: () => (connected ? stats.value?.articles : ownStories.value.length),
  },
  {
    id: 'saved',
    label: w('我的收藏', 'Saved'),
    count: () => (connected ? stats.value?.saved : savedRows.value.length),
  },
  {
    id: 'following',
    label: w('我的关注', 'Following'),
    count: () => (connected ? stats.value?.following : account.value.follows.length),
  },
  {
    id: 'mine',
    label: w('我的动态', 'My activity'),
    count: () =>
      connected
        ? stats.value &&
          stats.value.published +
            stats.value.comments +
            (stats.value.own_total ?? stats.value.own_posts?.length ?? 0)
        : myActivity.value.length,
  },
]
const query = ref('')
const expanded = ref(false)
const composing = ref(false)
const tab = computed<string>(() => {
  const id = String(route.query.tab || 'recommend')
  if (connected && id === 'hidden') return id
  return [...tabs, ...personal].some((x) => x.id === id) ? id : 'recommend'
})
const activityFilter = ref('all')
const mine = computed(() => personal.some((entry) => entry.id === tab.value))
const tag = computed(() => (tab.value === 'topics' ? String(route.query.topic || '') : ''))
const online = connected ? useCommunity(tab, tag, query, activityFilter) : null
const stats = computed(() => online?.dashboard.value)
const topics = computed(() =>
  online ? [...new Set([...suggestions('topic'), ...online.feed.tags.value])] : localTopics.value,
)
const canPost = computed(() => !connected || can('post.create'))
const shownTags = computed(() => {
  const sorted = tag.value ? [tag.value, ...topics.value.filter((x) => x !== tag.value)] : topics.value
  return expanded.value ? sorted : sorted.slice(0, 8)
})
const active = computed(() =>
  online
    ? online.rows.value.find((row) => row.key === route.query.open)
    : itemMap.value.get(String(route.query.open || '')),
)
const comment = ref(false)
const personalNav = ref<HTMLElement>()
watch(
  [personalNav, tab],
  ([nav]) => {
    const active = nav?.querySelector<HTMLButtonElement>('button.active')
    if (!nav || !active || nav.scrollWidth <= nav.clientWidth) return
    const bounds = nav.getBoundingClientRect()
    const button = active.getBoundingClientRect()
    if (button.left < bounds.left || button.right > bounds.right)
      nav.scrollLeft += button.left - bounds.left - (bounds.width - button.width) / 2
  },
  { flush: 'post' },
)
const suggested = shallowRef<FeedItem[]>([])
// Update on a new visit or change of content, keeping the reading order stable during reactions.
function rank() {
  suggested.value = recommendations(stream.value, Date.now())
}
if (!online) watch(stream, rank, { immediate: true })
watch(tab, (v) => {
  if (!online && v === 'recommend') rank()
})
const results = computed(() => {
  if (online) return online.rows.value
  let rows = stream.value
  const q = query.value.trim()
  if (tab.value === 'saved') rows = savedRows.value
  else if (tab.value === 'articles') rows = ownStories.value
  else if (tab.value === 'following') rows = rows.filter(isFollowed)
  else if (tab.value === 'mywork') rows = rows.filter((row) => participating.value.has(row.key))
  else if (tab.value === 'mine')
    rows = myActivity.value.filter(
      (x) =>
        activityFilter.value === 'all' || (activityFilter.value === 'comments' ? !!x.activity : !x.activity),
    )
  else if (tab.value === 'topics')
    rows = rows.filter((row) => (tag.value ? row.tags.includes(tag.value) : row.tags.length))
  else if (q) rows = [...rows, ...resources.value]
  else rows = suggested.value
  return q ? rows.filter((row) => matches(row, q)) : rows
})
const limit = ref(28)
const more = ref<HTMLElement>()
const nextPage = () => {
  if (limit.value < results.value.length) limit.value += 24
  else online?.moreItems()
}
const observer = new IntersectionObserver(
  (entries) => {
    if (limit.value < results.value.length && entries.some((x) => x.isIntersecting)) nextPage()
  },
  { rootMargin: '360px' },
)
watchEffect((onCleanup) => {
  const node = more.value
  if (node) {
    observer.observe(node)
    onCleanup(() => observer.unobserve(node))
  }
})
onBeforeUnmount(() => observer.disconnect())
watch([tab, tag, query, activityFilter], () => {
  limit.value = 28
})
function browse(next = 'recommend', topic = '') {
  expanded.value = false
  query.value = ''
  activityFilter.value = 'all'
  router.replace({
    path: '/home',
    query: next === 'recommend' ? {} : { tab: next, topic: topic || undefined },
  })
  window.scrollTo({ top: 0 })
}
function byTopic(topic: string) {
  browse('topics', topic)
}
function startPost() {
  composing.value = true
}
function published(topic: string) {
  composing.value = false
  if (online) {
    // A successful submission should never disappear behind a recommendation
    // rank, topic filter or an unrelated search (including exempt authors).
    if (tab.value === 'mine') online.reload()
    browse('mine')
    return
  }
  if (topic && tab.value === 'topics') byTopic(topic)
  else browse(tab.value === 'mine' ? 'mine' : 'recommend')
}
function open(item: FeedItem, focus: boolean) {
  if (item.response && item.url) {
    router.push({ path: item.url, query: { comment: String(item.response.comment_id) } })
    return
  }
  if (item.activity) {
    const source = itemMap.value.get(item.activity.key)
    if (source?.url) router.push({ path: source.url, query: { comment: item.activity.id } })
    else if (source)
      router.replace({ query: { ...route.query, open: source.key, comment: item.activity.id } })
    return
  }
  if (item.kind === 'program' || item.kind === 'course') {
    if (item.url) router.push(item.url)
    return
  }
  comment.value = focus
  router.replace({ query: { ...route.query, open: item.key } })
}
function close() {
  const { open, comment: target, ...keep } = route.query
  router.replace({ query: keep })
  comment.value = false
}
const emptyText = computed(() =>
  query.value.trim()
    ? t('没有找到匹配内容', 'No matches')
    : tab.value === 'topics'
      ? tag.value
        ? t('这个话题下还没有公开动态', 'No public posts for this topic yet')
        : t('还没有公开动态', 'No public posts yet')
      : tab.value === 'saved'
        ? t('收藏的作品、文章和课程会出现在这里', 'Saved posts, projects and courses will appear here')
        : tab.value === 'mywork'
          ? t('参与的项目会出现在这里', 'Projects you work on will appear here')
          : tab.value === 'articles'
            ? t('发表的文章会出现在这里', 'Your published stories will appear here')
            : tab.value === 'following'
              ? t('关注项目后，在这里查看进展', 'Follow a project to see its updates here')
              : t('还没有动态', 'No posts yet'),
)
onMounted(() => {
  if (route.query.new && canPost.value) {
    composing.value = true
    router.replace('/home')
  }
})
</script>
<template>
  <section class="content community">
    <h1 class="sr-only">{{ t('主页', 'Home') }}</h1>
    <header class="feed-head">
      <div class="menu-tabs">
        <button
          v-for="x in tabs"
          :key="x.id"
          :class="{ active: x.id === tab || (x.id === 'mine' && mine) }"
          :aria-pressed="x.id === tab || (x.id === 'mine' && mine)"
          @click="browse(x.id)"
        >
          {{ t(x.label) }}
        </button>
        <button v-if="tab === 'hidden'" class="active" aria-pressed="true">
          {{ t('不感兴趣', 'Hidden') }}
        </button>
      </div>
      <div class="row feed-controls">
        <Search
          v-model="query"
          :hint="
            mine
              ? t('搜索当前列表', 'Search this list')
              : tab === 'topics'
                ? t('搜索话题或动态', 'Search topics or posts')
                : t('搜索社区', 'Search community')
          "
        />
        <button v-if="canPost" class="btn primary compose-button" @click="startPost">
          <Icon name="plus-bold" />{{ tab === 'topics' ? t('聊话题', 'Post') : t('发布', 'Post') }}
        </button>
      </div>
    </header>
    <div class="community-layout" :class="{ 'my-space': mine }">
      <StatusRail :full="mine" :learning="stats?.courses || []" />
      <div class="feed-space">
        <div class="topic-panel" v-if="tab === 'topics'">
          <button class="pill" :aria-pressed="!tag" :class="{ active: !tag }" @click="browse('topics')">
            {{ t('全部', 'All') }}
          </button>
          <button
            class="pill"
            v-for="topic in shownTags"
            :key="topic"
            :aria-pressed="tag === topic"
            :class="{ active: tag === topic }"
            @click="byTopic(topic)"
          >
            # {{ topic }}
          </button>
          <button class="more-topics" v-if="topics.length > 8" @click="expanded = !expanded">
            {{ expanded ? t('收起', 'Less') : t('更多', 'More')
            }}<Icon :name="expanded ? 'caret-up' : 'caret-down'" />
          </button>
        </div>
        <div v-else-if="mine" class="personal-area">
          <nav ref="personalNav" class="personal-nav" :aria-label="t('我的', 'My space')">
            <button
              v-for="x in personal"
              :key="x.id"
              :class="{ active: tab === x.id }"
              :aria-pressed="tab === x.id"
              @click="browse(x.id)"
            >
              {{ t(x.label) }} <span>{{ x.count() }}</span>
            </button>
          </nav>
          <div v-if="tab === 'mine'" class="member-links">
            <button
              v-for="(label, key) of {
                all: t('全部动态', 'All activity'),
                published: t('我发布的', 'Published'),
                comments: t('我的评论', 'Comments'),
              }"
              :key="key"
              :class="{ active: activityFilter === key }"
              :aria-pressed="activityFilter === key"
              @click="activityFilter = key"
            >
              {{ label }}
            </button>
            <button
              v-if="online"
              class="activity-refresh"
              :disabled="online.busy.value"
              @click="online.reload"
            >
              <Icon name="arrows-clockwise" />{{ t('刷新', 'Refresh') }}
            </button>
          </div>
        </div>
        <div class="home-list">
          <router-link
            class="my-review-hint"
            v-if="!mine && stats?.own_posts?.some((p) => p.audit_status === 0)"
            to="/home?tab=mine"
          >
            <Icon name="clock" />{{ t('有动态正在审核，前往我的动态查看', 'Post in review · See My activity')
            }}<Icon name="caret-right" />
          </router-link>
          <div class="empty" role="alert" v-if="online?.error.value">
            {{ online.error.value }}
            <button class="btn soft" @click="online.reload">{{ t('重试', 'Retry') }}</button>
          </div>
          <ListFrame kind="home" :loading="online?.busy.value && !results.length" :count="results.length">
            <Masonry v-if="results.length">
              <FeedCard
                v-for="item of results.slice(0, limit)"
                :key="item.key"
                :item="item"
                :dated="tab === 'mine'"
                @open="open(item, $event)"
                @tag="byTopic"
              />
            </Masonry>
            <div v-else-if="!online?.busy.value && !online?.error.value" class="empty">
              <Icon :name="query ? 'magnifying-glass' : 'chats-circle'" />
              <h2>{{ tab === 'hidden' && !query ? t('还没有隐藏的内容', 'No hidden posts') : emptyText }}</h2>
              <button class="btn soft" v-if="query" @click="query = ''">
                {{ t('清空搜索', 'Clear search') }}
              </button>
              <template v-else-if="tab === 'topics'">
                <p>
                  {{
                    t(
                      '这里按时间展示审核通过的动态。项目和文章可以在「推荐」里看到。',
                      'Public posts appear here in time order. Find projects and articles in For you.',
                    )
                  }}
                </p>
                <button v-if="canPost" class="btn soft" @click="startPost">{{ t('聊话题', 'Post') }}</button>
              </template>
              <router-link
                v-else-if="tab === 'articles' && (!connected || can('column.publish'))"
                class="btn soft"
                to="/write"
                >{{ t('写文章', 'Write a story') }}</router-link
              >
              <router-link
                v-else-if="tab === 'mywork' && (!connected || canCreateWork)"
                class="btn soft"
                to="/projects/new"
                >{{ t('发布项目', 'Share project') }}</router-link
              >
              <router-link v-else-if="tab === 'following'" class="btn soft" to="/projects">{{
                t('浏览项目', 'Explore projects')
              }}</router-link>
              <button v-else class="btn soft" @click="browse()">
                {{ t('看看推荐', 'Browse recommendations') }}
              </button>
            </div>
          </ListFrame>
          <div v-if="limit < results.length || online?.more.value" class="load-more" ref="more">
            <button class="btn soft" :disabled="online?.busy.value" @click="nextPage">
              {{ t('加载更多', 'Load more') }}
            </button>
          </div>
          <nav v-if="online && tab === 'recommend'" class="feed-utility">
            <router-link to="/settings?tab=preferences">{{
              online.feed.personal.value
                ? t('个性化推荐已开启', 'Personalization on')
                : t('按热度和时间推荐', 'Popular and recent')
            }}</router-link>
            <router-link to="/home?tab=hidden">{{ t('管理不感兴趣', 'Hidden posts') }}</router-link>
          </nav>
        </div>
      </div>
    </div>
    <WelcomeGuide v-if="account.guideStep !== undefined && !composing && !active && !route.query.new" />
    <Composer
      v-if="composing"
      :topic="tag"
      :in-topics="tab === 'topics'"
      :suggestions="topics"
      @published="published"
      @close="composing = false"
    />
    <Discussion
      v-if="active"
      :key="active.key"
      :item="active"
      :comment="comment"
      @close="close"
      @commented="online?.refresh()"
      @tag="byTopic"
    />
  </section>
</template>
<style src="../styles/community.css"></style>
<style>
.my-review-hint {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 13px;
  color: var(--link);
  padding: 10px 14px;
  margin: 0 0 17px;
  background: var(--wash);
  border-radius: 9px;
}
.my-review-hint .icon:last-child {
  margin-left: auto;
}
.member-links .activity-refresh {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}
@media (max-width: 410px) {
  .personal-area .member-links {
    gap: 12px;
    flex-wrap: wrap;
  }
}
</style>
