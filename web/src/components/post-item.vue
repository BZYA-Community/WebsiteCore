<template>
  <article
    class="post" :class="{ 'is-project': isProject, 'is-words': !hasPicture, 'is-long': !isProject && post.markdowns.length > 0 }" tabindex="0" :aria-label="`${post.user.nickname}: ${isProject ? projectTitle : displayTexts[0]?.content.slice(0, 60) ?? ''}`"
    :style="sharedPost?.id === post.id && !hasPicture ? { viewTransitionName: 'post-hero' } : undefined" @click="openPostTarget" @keydown.enter.self="openPostTarget"
  >
    <post-image v-if="post.imgs.length > 0" class="post-pic" :hero-name="sharedPost?.id === post.id ? (isProject ? 'project-hero' : 'post-hero') : ''" :imgs="isProject ? post.imgs.slice(0, 1) : post.imgs" />
    <post-video v-if="post.videos.length > 0" :videos="post.videos" />

    <div class="post-body">
      <p v-if="post.is_top || post.is_essence || isProject || post.audit_status === 0 || post.audit_status === 2 || post.visibility" class="post-flags"><STag v-if="post.is_top" tone="accent">{{ t('post.status.pinned') }}</STag><STag v-if="isProject" tone="accent">{{ t('project.postBadge') }}</STag><STag v-if="post.is_essence" tone="accent">{{ t('post.status.essence') }}</STag><STag v-if="post.audit_status === 0" tone="orange">{{ t('post.status.pendingAudit') }}</STag><STag v-if="post.audit_status === 2" tone="red">{{ t('post.status.notPassed') }}</STag><STag v-if="post.visibility == 1">{{ t('post.status.private') }}</STag><STag v-if="post.visibility == 2">{{ t('post.status.friendVisible') }}</STag></p>
      <h3 v-if="isProject" class="post-title">{{ projectTitle }}</h3>
      <template v-else>
        <!-- eslint-disable-next-line vue/no-v-html -- preparePost escapes the text and only adds its own topic links -->
        <p v-for="content in displayTexts" :key="content.id" class="post-text" :class="{ 'is-short': content.content.length < 70 }" @click.stop="doClickText($event, post.id)" v-html="preparePost(content.content, t('post.action.expand'), t('post.action.collapse'), isMobile ? profile.tweetMobileEllipsisSize : profile.tweetWebEllipsisSize, inFoldStyle)" />
        <div v-for="md in post.markdowns" :key="md.id" class="post-md" @click.stop="handleMdClick($event, post.id)"><rich-excerpt :source="mdExcerptText(md.content)" /><span v-if="mdExcerptMore(md.content)" class="post-more tide-link">{{ t('post.action.readFull') }}</span></div>
      </template>
      <post-attachment v-if="post.attachments.length > 0" :attachments="post.attachments" />
      <post-attachment v-if="post.charge_attachments.length > 0" :attachments="post.charge_attachments" />
      <post-link v-if="!isProject && post.links.length > 0" :links="post.links" />
      <post-panel v-if="panel" :post-id="post.id" :owner-id="post.user_id" :spec="panel" />
    </div>

    <footer class="post-foot">
      <router-link class="post-by" :to="{ name: 'user', query: { s: post.user.username } }" @click.stop><SAvatar :src="post.user.avatar" :name="post.user.nickname" :size="30" /><span class="truncate"><b>{{ post.user.nickname }}</b> {{ formatPrettyDate(post.created_on) }}</span></router-link>
      <button type="button" class="act is-like" :class="{ 'is-on': starred }" :aria-pressed="!!starred" :aria-label="t('post.action.like')" :aria-disabled="!storeUser.hasPermission('community.interact')" @click.stop="handlePostStar" @keydown.enter.stop><span class="act-icon"><i-ph-heart-fill v-if="starred" /><i-ph-heart v-else /><svg v-if="burst" :key="burst" class="burst" viewBox="-20 -20 40 40" aria-hidden="true"><line v-for="n in 8" :key="n" x1="10" x2="17" pathLength="1" :transform="`rotate(${n * 45})`" /></svg></span><SCount :value="post.upvote_count" /></button>
      <button type="button" class="act" :aria-label="t('post.postDetail.commentTitle')" @click.stop="goPostDetail(post.id)" @keydown.enter.stop><span class="act-icon"><i-ph-chat-circle /></span><SCount :value="post.comment_count" /></button>
      <button type="button" class="act" :class="{ 'is-on': collected }" :aria-pressed="!!collected" :aria-label="t('nav.collection')" :aria-disabled="!storeUser.hasPermission('community.interact')" @click.stop="handlePostCollection" @keydown.enter.stop><span class="act-icon"><i-ph-bookmark-simple-fill v-if="collected" /><i-ph-bookmark-simple v-else /></span><SCount v-if="post.collection_count" :value="post.collection_count" /></button>
      <SMenu :options="tweetOptions" @select="(key) => handleTweetAction(key as 'copyTweetLink')"><button type="button" class="act" :aria-label="t('common.more')" @keydown.enter.stop><span class="act-icon"><i-ph-dots-three-bold /></span></button></SMenu>
    </footer>
  </article>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, nextTick } from 'vue';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { useRouter } from 'vue-router';
import { useDialog, type MenuOption } from '@/ui';
import { useI18n } from 'vue-i18n';
import { sharedPost } from '@/composables/useSharedPost';
import { formatPrettyDate } from '@/utils/formatTime';
import { preparePost } from '@/utils/content';
import { openExternalLink } from '@/utils/external-link';
import { mdExcerpt, prepareMdRender } from '@/utils/md-text';
import { postStar, postCollection } from '@/api/post';
import Whisper from '~icons/ph/paper-plane-tilt';
import Link from '~icons/ph/link-simple';
import Follow from '~icons/ph/user-plus';
import Unfollow from '~icons/ph/user-minus';
import copy from 'copy-to-clipboard';
import { useStoreProfile } from '@/store/profile';
import { storeToRefs } from 'pinia';
import UserAction, { canWhisperUser } from '@/composables/useUserAction';
import { panelOf } from '@/composables/usePanels';
import { isProjectPost, usePostContent } from '@/composables/usePostContent';

const PostPanel = defineAsyncComponent(() => import('@/components/post-panel.vue'));
const { t } = useI18n();
const router = useRouter();

const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { profile } = storeToRefs(storeProfile);

const dialog = useDialog();

const inFoldStyle = ref<boolean>(true);
const props = withDefaults(defineProps<{
    post: Item.PostProps;
    isOwner: boolean;
    addFollowAction?: boolean;
    isMobile?: boolean;
}>(), {
	addFollowAction: false,
    isMobile: false,
});

const emit = defineEmits<{
  (e: 'send-whisper', user: Item.UserInfo): void;
  (e: 'handle-follow-action', user: Item.PostProps): void;
  (e: 'post-follow-action', user_id: number, is_following: boolean): void;
}>();

const tweetOptions = computed(() => {
  const options: MenuOption[] = [];
  // 私信入口: 道友仅对高级身份可见(后端仍强制校验)
  if (!props.isOwner && canWhisperUser()) {
    options.push({
      label: t('post.menu.whisper', { user: props.post.user.username }),
      key: 'whisper',
      icon: Whisper,
    });
  }
  if (!props.isOwner && props.addFollowAction && storeUser.hasPermission('community.interact')) {
    if (props.post.user.is_following) {
      options.push({
        label: t('post.menu.unfollowUser', { user: props.post.user.username }),
        key: 'unfollow',
        icon: Unfollow,
      });
    } else {
      options.push({
        label: t('post.menu.followUser', { user: props.post.user.username }),
        key: 'follow',
        icon: Follow,
      });
    }
  }
  options.push({
    label: t('post.action.copyLink'),
    key: 'copyTweetLink',
    icon: Link,
  });
  return options;
});

const handleTweetAction = async (
  item: 'copyTweetLink' | 'whisper' | 'follow' | 'unfollow',
) => {
  switch (item) {
    case 'copyTweetLink':
      copy(
        `${window.location.origin}/#/post?id=${post.value.id}&share=copy_link&t=${new Date().getTime()}`,
      );
      window.$message.success(t('post.msg.linkCopied'));
      break;
    case 'whisper':
      emit('send-whisper', props.post.user);
      break;
    case 'follow':
    case 'unfollow':
      UserAction.followAction(dialog, props.post.user.id, props.post.user.username, props.post.user.is_following)
        .then(_action => {
          emit('post-follow-action', props.post.user.id, _action);
        })
		  emit('handle-follow-action', props.post);
      break;
    default:
    	break;
  }
};

// 使用 usePostContent composable
const post = usePostContent(props.post);
const panel = computed(() => panelOf(props.post));
const isProject = computed(() => isProjectPost(post.value, profile.value.projectsEnabled));
const projectTitle = computed(() => post.value.titles[0]?.content || t('project.untitled'));
const projectID = computed(() => {
  for (const content of post.value.contents || []) {
    const match = +content.type === 6 && /^project:(\d+)$/.exec(content.content);
    if (match) return Number(match[1]);
  }
  return 0;
});
const hasPicture = computed(() => post.value.imgs.length > 0 || post.value.videos.length > 0);
const displayTexts = computed(() => [...post.value.titles, ...post.value.texts].sort((a, b) => a.sort - b.sort));
const starred = ref<boolean | null>(null);
const collected = ref<boolean | null>(null);
const burst = ref(0);
const handlePostStar = () => {
  if (!storeUser.hasPermission('community.interact')) return;
  postStar({
    id: post.value.id,
  })
    .then((res) => {
      starred.value = res.status;
      if (res.status) {
        burst.value++;
        post.value = {
          ...post.value,
          upvote_count: post.value.upvote_count + 1,
        };
      } else {
        post.value = {
          ...post.value,
          upvote_count:
            post.value.upvote_count > 0 ? post.value.upvote_count - 1 : 0,
        };
      }
    })
    .catch((err) => {
      console.log(err);
    });
};
const handlePostCollection = () => {
  if (!storeUser.hasPermission('community.interact')) return;
  postCollection({
    id: post.value.id,
  })
    .then((res) => {
      collected.value = res.status;
      if (res.status) {
        post.value = {
          ...post.value,
          collection_count: post.value.collection_count + 1,
        };
      } else {
        post.value = {
          ...post.value,
          collection_count:
            post.value.collection_count > 0
              ? post.value.collection_count - 1
              : 0,
        };
      }
    })
    .catch((err) => {
      console.log(err);
    });
};
const goPostDetail = async (id: number) => {
  sharedPost.value = props.post;
  // Long reads travel as a plane of green, see motion.css.
  document.documentElement.dataset.hero = hasPicture.value ? 'photo' : post.value.markdowns.length ? 'plane' : '';
  await nextTick();
  void router.push({
    name: 'post',
    query: {
      id,
    },
  });
};
const openPostTarget = async () => {
  if (isProject.value && projectID.value > 0) {
    sharedPost.value = props.post;
    await nextTick();
    void router.push({ name: 'project', query: { id: projectID.value } });
    return;
  }
  goPostDetail(post.value.id);
};
const doClickText = (e: MouseEvent, id: number) => {
  const detail = (e.target as any).dataset.detail;
  if (detail && detail !== 'post') {
    const d = detail.split(':');
    if (d.length === 2) {
      storeMain.doRefresh();
      if (d[0] === 'tag') {
        router.push({
          name: 'home',
          query: {
            q: d[1],
            t: 'tag',
          },
        });
      } else {
        router.push({
          name: 'user',
          query: {
            s: d[1],
          },
        });
      }
    }
  } else if (detail && detail === 'post') {
    inFoldStyle.value = !inFoldStyle.value;
  } else {
    goPostDetail(id);
  }
};

// Markdown节选文本(前5行 话题链接化)
const mdExcerptText = (mdc: string) => prepareMdRender(mdExcerpt(mdc).text);
// 是否超出节选行数(需要展示阅读全文)
const mdExcerptMore = (mdc: string) => mdExcerpt(mdc).truncated;
// Markdown渲染区点击委托: 话题/站外链接拦截 其余跳详情
const handleMdClick = (e: MouseEvent, id: number) => {
  const anchor = (e.target as HTMLElement).closest('a');
  if (!anchor) {
    goPostDetail(id);
    return;
  }
  const href = anchor.getAttribute('href') || '';
  const text = anchor.textContent || '';
  if (href === '#' && (text.startsWith('#') || text.startsWith('＃'))) {
    e.preventDefault();
    const tag = text.replace(/^[#＃]/, '').replace(/[#＃]$/, '');
    if (tag) {
      storeMain.doRefresh();
      router.push({
        name: 'home',
        query: {
          q: tag,
          t: 'tag',
        },
      });
    }
    return;
  }
  if (href.startsWith('http://') || href.startsWith('https://')) {
    if (openExternalLink(router, href, {
      trustedDomains: profile.value.trustedExternalDomains,
    })) e.preventDefault();
    return;
  }
  if (href === '#') {
    e.preventDefault();
  }
};
</script>

<style>
/* A post is either a picture with a caption, or words set large enough to be the picture. */
.post { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; cursor: pointer; } .post:focus-visible { outline-offset: 8px; } .post-body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; } .post-flags { display: flex; flex-wrap: wrap; gap: 6px; }
.post-title { font: 750 1.625rem / 1.2 var(--font-display); letter-spacing: -0.03em; } .post-text { font: 400 1.0625rem / 1.7 var(--font); white-space: pre-wrap; overflow-wrap: anywhere; } .post.is-words:not(.is-long) { padding-top: 20px; border-top: 1px solid var(--label); } .post.is-words .post-text { font: 600 1.375rem / 1.5 var(--font-display); letter-spacing: -0.015em; } .post.is-words .post-text.is-short { font: 700 clamp(1.625rem, 1.2rem + 1vw, 2.125rem) / 1.32 var(--font-display); letter-spacing: -0.03em; }
/* Long reads are announced on a plane of green. */
.post.is-long { gap: 28px; padding: 24px 24px 12px; background: linear-gradient(var(--accent-strong), var(--accent-strong)) 0 100% / 100% 0% no-repeat var(--accent); transition: background-size 620ms var(--tide); } @media (hover: hover) { .post.is-long:hover { background-size: 100% 100%; } } .post-md { isolation: isolate; } .post-md .md-editor-preview { font-size: 1rem !important; line-height: 1.65 !important; } .post-md .md-editor-preview :is(h1, h2):first-child { margin-bottom: 0.7em; font: 800 clamp(1.75rem, 1.2rem + 1.5vw, 2.5rem) / 1.16 var(--font-display); letter-spacing: -0.04em; } .post-md .md-editor-preview :is(h2, h3):not(:first-child) { margin: 1em 0 0; font: 650 1.0625rem / 1.4 var(--font-display); } .post.is-long .tide-link { background-image: linear-gradient(var(--label), var(--label)); background-size: 100% 2px; } .post-more { display: inline-block; margin-top: 14px; padding-bottom: 4px; font: 600 1rem / 1.3 var(--font); } .post-more.tide-link:hover { background-size: 0% 2px !important; }
.post-foot { display: flex; align-items: center; gap: 2px; min-width: 0; } .post-by { display: flex; flex: 1; align-items: center; gap: 10px; min-width: 0; min-height: 44px; color: var(--label-3); font: 500 0.875rem / 1.4 var(--font); } .post-by b { margin-right: 4px; color: var(--label); font-weight: 600; } .post-by:hover b { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 3px; } .post.is-long .post-by { color: var(--label); }
.act { display: inline-flex; align-items: center; justify-content: center; gap: 5px; min-width: 40px; min-height: 44px; padding: 0 5px; color: var(--label); font: 500 0.875rem / 1 var(--font); } .act-icon { position: relative; font-size: 21px; transition: transform 420ms var(--ease-out); } .act:active .act-icon { transform: scale(0.8); } .act[aria-disabled='true'] { opacity: 0.45; } @media (hover: hover) { .act:not([aria-disabled='true']):hover .act-icon { transform: translateY(-3px); } } .act.is-on .act-icon > svg:first-child { animation: act-pop 560ms var(--spring-bouncy); } .act.is-like.is-on .act-icon > svg:first-child { color: var(--heart); } @keyframes act-pop { from { transform: scale(0.3); } }
.burst { position: absolute; inset: -14px; width: 49px; height: 49px; max-width: none; overflow: visible; pointer-events: none; } .burst line { stroke: var(--heart); stroke-width: 2; stroke-dasharray: 1; animation: burst 560ms var(--ease-out) both; } @keyframes burst { from { stroke-dashoffset: 1; } 55% { stroke-dashoffset: 0; } to { stroke-dashoffset: -1; } }
</style>
