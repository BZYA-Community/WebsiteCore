<template>
  <SPage class="post-page" :class="{ 'is-scrolled': scrolled, 'is-long': detailRef?.isLong, 'has-title': leadGone || hasPictures }" :style="{ '--read': read }" :title="barTitle" back :large="false">
    <template #toolbar>
      <SMenu v-if="toc.length" :options="tocOptions" :title="t('post.postDetail.toc')" @select="(key) => goHeading(Number(key))"><SButton class="post-toc-btn" icon size="lg" variant="plain" :aria-label="t('post.postDetail.toc')"><i-ph-list-bullets-bold /></SButton></SMenu>
    </template>

    <post-detail v-if="post.id > 0" :key="post.id" ref="detailRef" :post="post" @reload="reloadPost" @comment="writeComment" @catalog="headings = $event" @answer="goAnswer">
      <template #side>
        <nav v-if="toc.length" class="post-toc" :aria-label="t('post.postDetail.toc')">
          <span class="post-toc-thumb" :style="tocThumb" aria-hidden="true" />
          <button v-for="(heading, index) in toc" :key="index" :ref="(el) => { tocItems[index] = el as HTMLElement }" type="button" :aria-current="index === activeHeading ? 'true' : undefined" :style="{ paddingLeft: `${20 + (heading.level - tocBase) * 14}px` }" @click="goHeading(index)">{{ heading.text }}</button>
        </nav>
      </template>
    </post-detail>
    <div v-else-if="loading" class="post-loading" aria-hidden="true">
      <div class="post-loading-big"><SSkeleton width="92%" :height="84" /><SSkeleton width="58%" :height="84" /></div>
      <div class="post-loading-by"><SSkeleton circle :width="48" :height="48" /><SSkeleton :width="120" /><SSkeleton :width="150" :height="11" /></div>
      <div class="post-loading-text"><SSkeleton /><SSkeleton width="94%" /><SSkeleton width="56%" /></div>
    </div>
    <SEmpty v-else :title="t('post.postDetail.failedTitle')" :description="t('post.postDetail.failedText')">
      <template #action><SButton variant="prominent" @click="loadPost">{{ t('common.retry') }}</SButton><SButton :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton></template>
    </SEmpty>

    <section v-if="post.id > 0" ref="discussionRef" class="post-talk">
      <header class="post-talk-head">
        <h2>{{ isProject ? t('project.discussionTitle') : t('post.postDetail.commentTitle') }}<SCount v-if="post.comment_count > 0" :value="post.comment_count" /></h2>
        <p v-if="post.comment_count > 0 && post.created_on != post.latest_replied_on" class="post-talk-last">{{ t('post.lastReply') }} {{ formatPrettyTime(post.latest_replied_on) }}</p>
        <SSegmented v-if="comments.length > 1" v-model:value="sortStrategy" :options="sortOptions" :label="t('post.postDetail.commentTitle')" @change="(tab) => commentTab(tab as CommentSort)" />
      </header>

      <div class="post-talk-main">
        <div v-if="comments.length === 0 && (commentLoading || !feed.loaded) && !commentError" class="post-talk-wait" aria-hidden="true">
          <div v-for="n in 3" :key="n"><SSkeleton circle :width="48" :height="48" /><div><SSkeleton :width="110" /><SSkeleton :width="n % 2 ? '86%' : '58%'" :height="18" /><SSkeleton :width="90" :height="11" /></div></div>
        </div>
        <SNotice v-else-if="commentError && comments.length === 0" tone="red">{{ t('comment.error.title') }}<template #action><SButton size="sm" @click="loadComments">{{ t('common.retry') }}</SButton></template></SNotice>
        <div v-else-if="comments.length === 0" class="post-talk-none">
          <p>{{ t(post.is_lock ? 'comment.empty.locked' : 'comment.empty.title') }}</p>
          <span v-if="!post.is_lock">{{ t('comment.empty.description') }}</span>
          <SButton v-if="!post.is_lock && storeUser.hasPermission('comment.create')" variant="tinted" size="lg" @click="writeComment">{{ t('comment.action.write') }}</SButton>
        </div>
        <template v-else>
          <TransitionGroup name="list" tag="div" class="post-talk-list">
            <comment-item v-for="comment in comments" :key="comment.id" :comment="comment" :post-user-id="post.user_id" :locked="post.is_lock === 1" @reload="refreshDiscussion" />
          </TransitionGroup>
          <SInfinite v-if="!feed.noMore || comments.length >= pageSize" :loading="commentLoading" :finished="feed.noMore" :error="commentError" @load="loadComments" />
        </template>
      </div>
    </section>

    <div v-if="post.id > 0" class="post-dock" :class="{ 'is-typing': keyboard > 80 }" :style="{ '--kb': `${keyboard}px` }">
      <compose-comment ref="composerRef" dock :lock="post.is_lock" :post-id="post.id" @post-success="onCommentPosted">
        <template #actions>
          <Transition name="pop">
            <div v-if="detailRef && !detailRef.actsVisible" class="post-dock-acts">
              <button type="button" class="pd-act is-like" :class="{ 'is-on': detailRef.hasStarred }" :aria-pressed="detailRef.hasStarred" :aria-label="`${t('post.action.like')} ${post.upvote_count}`" :aria-disabled="!storeUser.hasPermission('community.interact')" @click="detailRef.handlePostStar()"><span class="pd-act-icon"><i-ph-heart-fill v-if="detailRef.hasStarred" /><i-ph-heart v-else /><svg v-if="detailRef.burst" :key="detailRef.burst" class="pd-burst" viewBox="-20 -20 40 40" aria-hidden="true"><line v-for="n in 8" :key="n" x1="10" x2="17" pathLength="1" :transform="`rotate(${n * 45})`" /></svg></span><SCount :value="post.upvote_count" /></button>
              <button type="button" class="pd-act" :aria-label="`${t('post.postDetail.jumpToComments')} ${post.comment_count}`" @click="goComments"><span class="pd-act-icon"><i-ph-chat-circle /></span><SCount :value="post.comment_count" /></button>
            </div>
          </Transition>
        </template>
      </compose-comment>
    </div>
  </SPage>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, provide, reactive, ref, shallowRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';
import { getPost, getPostComments } from '@/api/post';
import { acceptAnswer } from '@/api/community';
import { keepStates, panelOf, panelStates, questionKey } from '@/composables/usePanels';
import { isProjectPost } from '@/composables/usePostContent';
import { takeSharedPost } from '@/composables/useSharedPost';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { formatPrettyTime } from '@/utils/formatTime';
import { storeToRefs } from 'pinia';
import type PostDetail from '@/components/post-detail.vue';
import type { PostHeading } from '@/components/post-detail.vue';
import type ComposeComment from '@/components/compose-comment.vue';

type CommentSort = 'default' | 'hots' | 'newest';

const route = useRoute();
const { t } = useI18n();
const { profile } = storeToRefs(useStoreProfile());
const storeUser = useStoreUser();
const postId = computed(() => +(route.query.id as string));
// 从信息流点进来时已有数据: 首屏直接画出 再拉取最新
const fromFeed = (id: number) => {
  const shared = takeSharedPost(id);
  return (shared ? { ...shared } : { id: 0 }) as Item.PostProps;
};
const post = ref<Item.PostProps>(fromFeed(postId.value));
const loading = ref(true);
const isProject = computed(() => post.value.id > 0 && isProjectPost(post.value, profile.value.projectsEnabled));

/* ---------- 动态 ---------- */
const reloadPost = (post_id: number) => {
  getPost({
    id: post_id,
  })
    .then((res) => {
      // 保持同一个对象 让正文组件里的状态(锁定/置顶/计数)跟着更新
      if (post.value.id === res.id) Object.assign(post.value, res);
    })
    .catch((_err) => {});
};

const loadPost = () => {
  const id = postId.value;
  post.value = fromFeed(id);
  headings.value = [];
  resetFeeds();
  // 允许本次加载后重新定位审核跳转目标
  pendingLocate = true;
  if (!(id > 0)) {
    loading.value = false;
    return;
  }
  loading.value = true;
  const early = post.value.id > 0;
  if (early) void loadComments();
  getPost({
    id,
  })
    .then((res) => {
      if (id !== postId.value) return;
      loading.value = false;
      if (post.value.id === res.id) Object.assign(post.value, res);
      else post.value = res;
      if (!early) void loadComments();
    })
    .catch((_err) => {
      if (id !== postId.value) return;
      loading.value = false;
    });
};

/* ---------- 评论 ---------- */
const pageSize = 20;
interface CommentFeed { items: Item.CommentProps[]; page: number; noMore: boolean; loaded: boolean }
const emptyFeed = (): CommentFeed => ({ items: [], page: 1, noMore: false, loaded: false });
const feeds = reactive<Record<CommentSort, CommentFeed>>({ default: emptyFeed(), hots: emptyFeed(), newest: emptyFeed() });
const sortStrategy = ref<CommentSort>('default');
const sortOptions = computed(() => [
  { value: 'default', label: t('post.postDetail.sortRecommended') },
  { value: 'hots', label: t('post.postDetail.sortHot') },
  { value: 'newest', label: t('post.postDetail.sortNewest') },
]);
const feed = computed(() => feeds[sortStrategy.value]);
// 换排序时旧列表先留在原位 新的一页到了再替换
const lastItems = shallowRef<Item.CommentProps[]>([]);
const comments = computed(() => (feed.value.loaded ? feed.value.items : lastItems.value));
const commentLoading = ref(false);
const commentError = ref(false);
// 每次切换动态、排序或整体刷新都递增; 旧请求的结果据此作废
let revision = 0;

const resetFeeds = () => {
  revision++;
  commentLoading.value = false;
  commentError.value = false;
  lastItems.value = [];
  for (const sort of ['default', 'hots', 'newest'] as const) feeds[sort] = emptyFeed();
};
const fetchComments = (sort: CommentSort, page: number) => getPostComments({
  id: postId.value,
  style: sort,
  page,
  page_size: pageSize,
});

const loadComments = async () => {
  const target = feed.value;
  if (!(postId.value > 0) || target.noMore || commentLoading.value) return;
  const current = revision;
  commentLoading.value = true;
  commentError.value = false;
  try {
    const res = await fetchComments(sortStrategy.value, target.page);
    if (current !== revision) return;
    // 翻页期间有新评论时 后一页会带回已有的条目
    const known = new Set(target.items.map((item) => item.id));
    target.items.push(...res.list.filter((item) => !known.has(item.id)));
    target.noMore = res.list.length < pageSize;
    target.loaded = true;
    target.page++;
    commentLoading.value = false;
    tryLocateAuditComment();
  } catch {
    if (current === revision) commentError.value = true;
  } finally {
    if (current === revision) commentLoading.value = false;
  }
};

const commentTab = (tab: CommentSort) => {
  revision++;
  commentLoading.value = false;
  commentError.value = false;
  sortStrategy.value = tab;
  if (!feeds[tab].loaded) void loadComments();
};
watch(comments, (items) => { if (feed.value.loaded) lastItems.value = [...items]; }, { deep: 1 });

// 评论变动后: 重新拉取已展开的每一页并整体替换 阅读位置不变; 其他排序作废
const reloadComments = async () => {
  const sort = sortStrategy.value;
  const pages = Math.max(1, feeds[sort].page - 1);
  const current = ++revision;
  commentLoading.value = true;
  commentError.value = false;
  for (const other of ['default', 'hots', 'newest'] as const) if (other !== sort) feeds[other] = emptyFeed();
  try {
    const results = await Promise.all(Array.from({ length: pages }, (_, index) => fetchComments(sort, index + 1)));
    if (current !== revision) return;
    const unique = new Map(results.flatMap((res) => res.list).map((item) => [item.id, item]));
    feeds[sort] = { items: [...unique.values()], page: pages + 1, noMore: results[pages - 1].list.length < pageSize, loaded: true };
    commentLoading.value = false;
    tryLocateAuditComment();
  } catch {
    if (current === revision) commentError.value = true;
  } finally {
    if (current === revision) commentLoading.value = false;
  }
};
const refreshDiscussion = () => {
  void reloadComments();
  reloadPost(post.value.id);
};

/* ---------- 求助: 采纳一条回答 ---------- */
const isQuestion = computed(() => post.value.id > 0 && panelOf(post.value)?.kind === 'question');
provide(questionKey, {
  answerId: computed(() => (isQuestion.value ? panelStates.get(post.value.id)?.answer_id ?? 0 : 0)),
  canAccept: computed(() => isQuestion.value && post.value.audit_status === 1 && (storeUser.userInfo.id === post.value.user_id || storeUser.hasPermission('content.manage'))),
  accept: async (commentId) => {
    keepStates((await acceptAnswer(post.value.id, commentId)).items);
    if (commentId) window.$message.success(t('panel.acceptedToast'));
  },
});
const goAnswer = (id: number) => {
  wanted = id;
  pendingLocate = true;
  tryLocateAuditComment();
};
let wanted = 0;

const spotlight = (el: HTMLElement) => {
  el.scrollIntoView({ behavior: 'smooth', block: 'center' });
  el.classList.add('audit-highlight');
  setTimeout(() => el.classList.remove('audit-highlight'), 5000);
};
// 审核跳转定位: /post?id=x&comment_id=y(可带reply_id=z)
// 评论加载完成后滚动至目标评论并高亮 未命中且还有下一页时自动续载
let pendingLocate = true;
const tryLocateAuditComment = () => {
  const commentId = wanted ? String(wanted) : route.query.comment_id as string | undefined;
  if (!commentId || !pendingLocate) {
    return;
  }
  nextTick(() => {
    const anchorId = !wanted && route.query.reply_id
      ? `reply-${route.query.reply_id}`
      : `comment-${commentId}`;
    const el =
      document.getElementById(anchorId) ||
      document.getElementById(`comment-${commentId}`);
    if (el) {
      pendingLocate = false;
      spotlight(el);
      return;
    }
    if (!feed.value.noMore) void loadComments();
  });
};

// 发布后带读者去看自己的评论; 当前排序里还没加载到就切到最新
const onCommentPosted = async (id?: number) => {
  reloadPost(post.value.id);
  await reloadComments();
  if (!id) return;
  if (!feed.value.items.some((item) => item.id === id) && sortStrategy.value !== 'newest') {
    commentTab('newest');
    await loadComments();
    await until(() => !commentLoading.value);
  }
  await nextTick();
  const el = document.getElementById(`comment-${id}`);
  if (el) spotlight(el);
};
const until = (ready: () => boolean) => new Promise<void>((resolve) => {
  if (ready()) { resolve(); return; }
  const stop = watch(ready, (ok) => { if (ok) { stop(); resolve(); } });
});

/* ---------- 评论入口 ---------- */
const detailRef = ref<InstanceType<typeof PostDetail>>();
const composerRef = ref<InstanceType<typeof ComposeComment>>();
const discussionRef = ref<HTMLElement | null>(null);
const goComments = () => discussionRef.value?.scrollIntoView({ behavior: 'smooth' });
const writeComment = () => { if (!composerRef.value?.focus()) goComments(); };
// 手机键盘盖住的高度: 输入条要停在键盘上方
const keyboard = ref(0);
const onViewport = () => {
  const view = window.visualViewport;
  if (view) keyboard.value = view.scale > 1.01 ? 0 : Math.max(0, Math.round(window.innerHeight - view.height - view.offsetTop));
};

/* ---------- 目录 ---------- */
const headings = shallowRef<PostHeading[]>([]);
const toc = computed(() => (headings.value.length > 1 ? headings.value : []));
const tocBase = computed(() => Math.min(...toc.value.map((heading) => heading.level)));
const tocOptions = computed(() => toc.value.map((heading, index) => ({ key: String(index), label: `${'\u2003'.repeat(heading.level - tocBase.value)}${heading.text}`, checked: index === activeHeading.value })));
const activeHeading = ref(-1);
const tocItems: (HTMLElement | null)[] = [];
const tocThumb = ref<Record<string, string>>({ opacity: '0' });
const leadGone = ref(false);
const scrolled = ref(false);
const read = ref(0);
const hasPictures = computed(() => !detailRef.value?.isLong && (post.value.contents ?? []).some((item) => +item.type === 3 || +item.type === 4));
// 吸顶条写这条动态本身: 长文和项目用标题, 其他用作者
const barTitle = computed(() => (isProject.value ? detailRef.value?.projectTitle : detailRef.value?.headline) || post.value.user?.nickname || t('post.postDetail.title'));
const goHeading = (index: number) => toc.value[index]?.el.scrollIntoView({ behavior: 'smooth' });
let frame = 0;
const measure = () => {
  frame = 0;
  scrolled.value = window.scrollY > 8;
  const bar = discussionRef.value?.parentElement?.querySelector('.s-topbar')?.getBoundingClientRect().bottom ?? 0;
  const spans = detailRef.value?.spans();
  leadGone.value = !!spans && spans.head < bar;
  const length = spans ? spans.bottom - spans.top - window.innerHeight + bar : 0;
  read.value = !spans || !detailRef.value?.isLong ? 0 : Math.round(Math.min(1, Math.max(0, length > 0 ? (bar - spans.top) / length : +(spans.bottom < window.innerHeight))) * 1000) / 1000;
  let at = -1;
  toc.value.forEach((heading, index) => { if (heading.el.getBoundingClientRect().top < bar + 60) at = index; });
  activeHeading.value = at;
};
const onScroll = () => { frame ||= requestAnimationFrame(measure); };
watch([activeHeading, toc], async () => {
  await nextTick();
  const el = tocItems[activeHeading.value];
  tocThumb.value = el ? { height: `${el.offsetHeight}px`, transform: `translateY(${el.offsetTop}px)` } : { ...tocThumb.value, opacity: '0' };
});
watch([toc, detailRef], onScroll, { flush: 'post' });

onMounted(() => {
  loadPost();
  window.addEventListener('scroll', onScroll, { passive: true });
  window.visualViewport?.addEventListener('resize', onViewport);
  window.visualViewport?.addEventListener('scroll', onViewport);
});
onBeforeUnmount(() => {
  revision++;
  cancelAnimationFrame(frame);
  window.removeEventListener('scroll', onScroll);
  window.visualViewport?.removeEventListener('resize', onViewport);
  window.visualViewport?.removeEventListener('scroll', onViewport);
});

watch(postId, () => {
  if (postId.value > 0 && route.name === 'post') {
    loadPost();
  }
});
</script>

<style>
.post-page.s-page { display: flex; flex-direction: column; min-height: var(--view-h-full); padding-bottom: 0; }
/* The bar names the post once its opening has gone by; on a long read its line is how far you have come. */
.post-page:not(.is-scrolled) > .s-topbar::after { transform: scaleX(0); } .post-page:not(.has-title) .s-topbar-title { opacity: 0; transform: translateY(14px); }
.post-page.is-long > .s-topbar { z-index: 41; transition: background-color 260ms ease; } .post-page.is-long > .s-topbar::before { content: ''; position: absolute; z-index: -1; inset: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; background: inherit; } .post-page.is-long > .s-topbar::after { right: calc(50% - 50vw); left: calc(50% - 50vw); height: 4px; transform: scaleX(var(--read)); transition: none; } .post-page.is-long:not(.has-title) > .s-topbar { background: var(--accent); }

/* Contents: one line travels down the side. */
.post-toc { position: sticky; top: calc(var(--nav-h) + 60px + 40px); display: grid; justify-items: start; max-height: calc(var(--view-h-full) - 240px); overflow-y: auto; scrollbar-width: none; box-shadow: inset 1px 0 var(--line); } .post-toc-btn.s-btn { display: none; }
.post-toc button { width: 100%; min-height: 44px; padding: 10px 0 10px 20px; color: var(--label-3); font: 500 0.9375rem / 1.5 var(--font); text-align: start; transition: color 200ms ease; } .post-toc button:hover, .post-toc button[aria-current] { color: var(--label); } .post-toc button[aria-current] { font-weight: 650; } .post-toc button:focus-visible { outline-offset: -3px; }
.post-toc-thumb { position: absolute; top: 0; left: 0; width: 3px; background: var(--label); transition: transform 620ms var(--tide), height 620ms var(--tide), opacity 200ms ease; }

.post-loading, .post-talk { display: grid; grid-template-columns: clamp(200px, 23vw, 350px) minmax(0, 1fr); } .post-loading { row-gap: 64px; padding: 60px 0 120px; } .post-loading-big { grid-column: 1 / -1; display: grid; gap: 18px; } .post-loading-by, .post-loading-text { display: grid; align-content: start; gap: 12px; }

.post-talk { align-items: start; margin-top: clamp(72px, 9vw, 140px); padding-bottom: clamp(64px, 8vw, 120px); border-top: 1px solid var(--label); scroll-margin-top: calc(var(--nav-h) + 59px); }
.post-talk-head { position: sticky; top: calc(var(--nav-h) + 60px); display: grid; justify-items: start; gap: 10px; padding: 26px 24px 0 0; } .post-talk-head h2 { display: flex; align-items: flex-start; gap: 8px; font: 800 clamp(2.5rem, 4.6vw, 4.5rem) / 1.05 var(--font-display); letter-spacing: -0.045em; } .post-talk-head h2 .s-count { margin-top: 0.1em; font-size: 0.36em; font-weight: 650; letter-spacing: 0; } .post-talk-head .s-seg { gap: 20px; } .post-talk-last { color: var(--label-3); font: var(--text-subhead); }
.post-talk-list { position: relative; } .post-talk-list > .comment-item:first-child { border-top: 0; } .post-talk-wait { display: grid; gap: 40px; padding: 30px 0 24px; } .post-talk-wait > div { display: flex; gap: 18px; } .post-talk-wait > div > div { flex: 1; display: grid; align-content: start; gap: 12px; }
.post-talk-none { display: grid; justify-items: start; gap: 14px; padding: 26px 0 40px; color: var(--label-2); font-size: 1.0625rem; } .post-talk-none p { color: var(--label); font: 800 clamp(2.5rem, 4.6vw, 4.5rem) / 1.05 var(--font-display); letter-spacing: -0.045em; } .post-talk-none .s-btn { margin-top: 14px; }

/* A line to write on, along the bottom of the window. */
.post-dock { position: sticky; z-index: 45; bottom: 0; margin-top: auto; transition: transform 420ms var(--ease-out), opacity 180ms ease, bottom 320ms var(--ease-out); } .post-dock-acts { display: flex; margin-left: -10px; } .post-dock-acts .pd-act { gap: 7px; font-size: 1rem; } .post-dock-acts .pd-act-icon { font-size: 24px; }
/* One composer at a time: an open reply takes the stage. */
.post-page:has(.reply-input-wrap) .post-dock { visibility: hidden; opacity: 0; transform: translateY(40px); transition: transform 420ms var(--ease-out), opacity 180ms ease, visibility 0s 180ms; }
@media (max-width: 821px) {
  .post-page.s-page { min-height: calc(100dvh - var(--credit-h)); padding-bottom: 32px; } .post-toc-btn.s-btn { display: inline-flex; margin-right: -10px; }
  .post-loading, .post-talk { grid-template-columns: minmax(0, 1fr); } .post-loading { row-gap: 32px; padding-top: 28px; } .post-talk { margin-top: 48px; padding-bottom: 48px; scroll-margin-top: calc(55px + var(--safe-t)); }
  .post-talk-head { position: static; grid-template-columns: 1fr auto; align-items: end; gap: 4px 16px; padding: 20px 0 6px; } .post-talk-head h2 { font-size: 2.75rem; } .post-talk-last { grid-column: 1 / -1; grid-row: 2; } .post-talk-head .s-seg { gap: 18px; } .post-talk-none { padding-top: 8px; } .post-talk-none p { font-size: 2rem; }
  .post-dock { bottom: calc(var(--tabbar-h) + var(--safe-b)); }
  .tabs { transition: transform 420ms var(--ease-out), opacity 180ms ease; } body:has(.post-dock .cc.is-open) .tabs, body:has(.post-page .reply-input-wrap) .tabs { opacity: 0; transform: translateY(100%); pointer-events: none; }
  body:has(.post-dock .cc.is-open) .post-dock { bottom: 0; } body .post-dock.is-typing { bottom: var(--kb) !important; }
}

/* 审核跳转高亮(作用于comment-item/reply-item根元素 需全局作用域) */
.audit-highlight { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; animation: audit-highlight 5s var(--tide) both; } @keyframes audit-highlight { 0% { background-size: 100% 0%; } 14%, 60% { background-size: 100% 100%; } to { background-size: 100% 0%; } }
</style>
