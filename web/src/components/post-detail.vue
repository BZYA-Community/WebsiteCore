<!--
  One post as a spread. Pictures open the page edge to edge, short words are set
  large enough to be the picture, and a long read starts on a plane of green.
  Every kind shares one vertical: a narrow side column and the main one.
-->
<template>
  <article ref="rootRef" class="pd" :class="{ 'project-detail': isProject, 'is-long': isLong, 'is-photo': !isLong && (post.imgs.length > 0 || post.videos.length > 0), 'is-tall': leadTall }">
    <div v-if="lead" class="pd-lead pd-hero" @load.capture="onPicture($event, lead.id)"><SImage :src="large(lead.content)" :full="lead.content" :group="pictures" :ratio="ratios[lead.id] || '4 / 3'" @error="lost(lead)" /></div>
    <div v-if="post.videos.length > 0" class="pd-film"><post-video :videos="post.videos" :full="true" /></div>

    <div ref="topRef" class="pd-top" :class="{ 'pd-hero': isLong }" :data-plane="isLong ? '' : undefined">
      <div v-if="isProject" class="pd-project">
        <h2 :class="sizeOf(projectTitle, 16, 30)">{{ projectTitle }}</h2>
        <SButton v-if="projectID" variant="prominent" size="lg" @click.stop="goProject">{{ t('project.viewDetails') }}<i-ph-arrow-right-bold /></SButton>
      </div>
      <h2 v-else-if="headline" class="pd-headline" :class="sizeOf(headline, 12, 26)"><span v-for="(part, i) in phrases" :key="i" class="lift" :style="{ '--i': i }"><span>{{ part }}</span></span></h2>
      <div v-if="displayTexts.length > 0 && !isProject" class="pd-texts" :class="[textSize, { 'pd-hero': !isLong && !lead }]">
        <!-- eslint-disable-next-line vue/no-v-html -- parsePostTag escapes the text and only adds its own topic links -->
        <p v-for="content in displayTexts" :key="content.id" class="pd-text" :class="{ 'is-title': +content.type === 1 }" @click="doClickText" v-html="parsePostTag(content.content.trim()).content" />
      </div>

      <header class="pd-head">
        <router-link :to="{ name: 'user', query: { s: post.user.username } }" tabindex="-1" aria-hidden="true"><SAvatar :src="post.user.avatar" :name="post.user.nickname" :size="48" /></router-link>
        <div class="pd-who">
          <p><router-link class="username-link" :to="{ name: 'user', query: { s: post.user.username } }">{{ post.user.nickname }}</router-link></p>
          <p class="pd-meta"><span class="pd-handle">@{{ post.user.username }}</span><span>{{ formatPrettyTime(post.created_on) }}<template v-if="post.ip_loc"> · {{ post.ip_loc }}</template></span></p>
          <p v-if="isProject || post.is_top || post.is_essence || post.is_lock || post.audit_status === 0 || post.audit_status === 2 || post.visibility != VisibilityEnum.PUBLIC" class="pd-flags">
            <STag v-if="isProject" tone="accent">{{ t('project.postBadge') }}</STag>
            <STag v-if="post.is_top" tone="accent"><template #icon><i-ph-push-pin-fill /></template>{{ t('post.status.pinned') }}</STag>
            <STag v-if="post.is_essence" tone="accent"><template #icon><i-ph-star-fill /></template>{{ t('post.status.essence') }}</STag>
            <STag v-if="post.is_lock"><template #icon><i-ph-lock-simple-fill /></template>{{ t('comment.compose.placeholderLocked') }}</STag>
            <STag v-if="post.audit_status === 0" tone="orange">{{ t('post.status.pendingAudit') }}</STag>
            <STag v-if="post.audit_status === 2" tone="red">{{ t('post.status.notPassed') }}</STag>
            <STag v-if="post.visibility == VisibilityEnum.PRIVATE"><template #icon><i-ph-eye-slash-fill /></template>{{ t('post.status.private') }}</STag>
            <STag v-else-if="post.visibility == VisibilityEnum.FRIEND || post.visibility == VisibilityEnum.Following"><template #icon><i-ph-users-fill /></template>{{ getVisibilityName(post.visibility) }}</STag>
          </p>
        </div>
        <div class="pd-tools">
          <SButton v-if="canFollow" class="pd-follow" variant="gray" @click="onHandleFollowAction(props.post)">{{ t('post.action.follow') }}</SButton>
          <SMenu :options="adminOptions" @select="(key) => handlePostAction(key as 'copyLink')"><SButton class="pd-more" icon variant="plain" tone="neutral" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
        </div>
      </header>
    </div>

    <div ref="bodyRef" class="pd-body" :data-plane-cover="isLong ? '' : undefined">
      <div v-if="isLong" class="pd-side"><slot name="side" /></div>
      <div class="pd-main">
        <div v-if="isLong" class="pd-md" @click="handleMdClick">
          <md-preview v-for="md in markdowns" :key="md.id" :model-value="prepareMdRender(md.content)" :theme="editorTheme" no-mermaid no-echarts no-html no-img-zoom-in @on-html-changed="collectHeadings" />
        </div>
        <post-panel v-if="panel" full class="pd-panel" :post-id="post.id" :owner-id="post.user_id" :spec="panel" @answer="(id) => emit('answer', id)" />
        <div v-if="hasFiles" class="pd-files">
          <post-attachment v-if="post.attachments.length > 0" :attachments="post.attachments" />
          <post-attachment v-if="post.charge_attachments.length > 0" :attachments="post.charge_attachments" />
          <post-link v-if="!isProject && post.links.length > 0" :links="post.links" />
        </div>
        <footer ref="actsRef" class="pd-acts">
          <button type="button" class="pd-act is-like" :class="{ 'is-on': hasStarred }" :aria-pressed="hasStarred" :aria-label="`${t('post.action.like')} ${post.upvote_count}`" :aria-disabled="!storeUser.hasPermission('community.interact')" @click="handlePostStar"><span class="pd-act-icon"><i-ph-heart-fill v-if="hasStarred" /><i-ph-heart v-else /><svg v-if="burst" :key="burst" class="pd-burst" viewBox="-20 -20 40 40" aria-hidden="true"><line v-for="n in 8" :key="n" x1="10" x2="17" pathLength="1" :transform="`rotate(${n * 45})`" /></svg></span><SCount :value="post.upvote_count" /></button>
          <button type="button" class="pd-act" :aria-label="`${t('comment.action.write')} ${post.comment_count}`" @click="emit('comment')"><span class="pd-act-icon"><i-ph-chat-circle /></span><SCount :value="post.comment_count" /></button>
          <button type="button" class="pd-act" :class="{ 'is-on': hasCollected }" :aria-pressed="hasCollected" :aria-label="`${t('nav.collection')} ${post.collection_count}`" :aria-disabled="!storeUser.hasPermission('community.interact')" @click="handlePostCollection"><span class="pd-act-icon"><i-ph-bookmark-simple-fill v-if="hasCollected" /><i-ph-bookmark-simple v-else /></span><SCount :value="post.collection_count" /></button>
          <button type="button" class="pd-act" :aria-label="t('post.action.copyLink')" @click="handlePostShare"><span class="pd-act-icon"><i-ph-share-network /></span><SCount :value="post.share_count" /></button>
        </footer>
      </div>
    </div>

    <div v-if="plates.length" class="pd-plates">
      <div v-for="(img, i) in plates" :key="img.id" class="pd-plate" :class="`at-${spotOf(i)}`" @load.capture="onPicture($event, img.id)"><SImage :src="large(img.content)" :full="img.content" :group="pictures" :ratio="spotOf(i) === 'b' || spotOf(i) === 'd' ? '4 / 5' : ratios[img.id] || '4 / 3'" @error="lost(img)" /></div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { defineAsyncComponent, computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useDialog, type MenuOption } from '@/ui';
import { openViewer } from '@/ui/viewer';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { useRouter } from 'vue-router';
import { formatPrettyTime } from '@/utils/formatTime';
import { parsePostTag } from '@/utils/content';
import { openExternalLink } from '@/utils/external-link';
import { mdTheme, prepareMdRender } from '@/utils/md-text';
import Whisper from '~icons/ph/paper-plane-tilt';
import Follow from '~icons/ph/user-plus';
import Unfollow from '~icons/ph/user-minus';
import Link from '~icons/ph/link-simple';
import Pin from '~icons/ph/push-pin';
import Unpin from '~icons/ph/push-pin-slash';
import Trash from '~icons/ph/trash';
import Lock from '~icons/ph/lock-simple';
import Unlock from '~icons/ph/lock-simple-open';
import Star from '~icons/ph/star';
import Unstar from '~icons/ph/star-fill';
import Globe from '~icons/ph/globe-hemisphere-east';
import Private from '~icons/ph/eye-slash';
import Followers from '~icons/ph/users';
import {
  getPostStar,
  postStar,
  getPostCollection,
  postCollection,
  deletePost,
  lockPost,
  stickPost,
  highlightPost,
  visibilityPost,
} from '@/api/post';
import { VisibilityEnum } from '@/utils/IEnum';
import copy from 'copy-to-clipboard';
import { storeToRefs } from 'pinia';
import { useStoreUser } from '@/store/user';
import { useStoreProfile } from '@/store/profile';
import UserAction, { canWhisperUser, useChatJump } from '@/composables/useUserAction';
import { panelOf } from '@/composables/usePanels';
import { isProjectPost, usePostContent } from '@/composables/usePostContent';

const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));
const PostPanel = defineAsyncComponent(() => import('@/components/post-panel.vue'));

export interface PostHeading { el: HTMLElement; text: string; level: number }

const { t } = useI18n();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { theme } = storeToRefs(storeMain);
const { userInfo } = storeToRefs(storeUser);
const { profile } = storeToRefs(storeProfile);
const editorTheme = computed(() => mdTheme(theme.value));

const router = useRouter();
const dialog = useDialog();
const hasStarred = ref(false);
const hasCollected = ref(false);
const burst = ref(0);
const rootRef = ref<HTMLElement | null>(null);
const props = withDefaults(
  defineProps<{
    post: Item.PostProps;
  }>(),
  {},
);
const tempVisibility = ref<VisibilityEnum>(VisibilityEnum.PUBLIC);
// 私信入口: 跳转消息页会话(原 whisper 弹窗已移除)
const { goWhisper: onSendWhisper } = useChatJump();
const emit = defineEmits<{
  (e: 'reload', post_id: number): void;
  (e: 'comment'): void;
  (e: 'answer', comment_id: number): void;
  (e: 'catalog', headings: PostHeading[]): void;
}>();

// 使用 usePostContent composable (包含额外字段)
const post = usePostContent(props.post, true);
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
const isLong = computed(() => !isProject.value && post.value.markdowns.length > 0);
const hasFiles = computed(() => post.value.attachments.length > 0 || post.value.charge_attachments.length > 0 || (!isProject.value && post.value.links.length > 0));

/* ---------- 长文标题: 有标题用标题, 否则把正文开头的标题行(或一句短导语)移到绿色平面上 ---------- */
const article = computed(() => {
  const list = post.value.markdowns;
  if (!isLong.value) return { title: '', list };
  if (post.value.titles[0]) return { title: post.value.titles[0].content, list };
  const [first, ...others] = list;
  const found = /^(?:[ \t]*\r?\n)* {0,3}#{1,2}[ \t]+(.+?)(?:[ \t]+#+)?[ \t]*(?:\r?\n|$)/.exec(first.content)
    ?? /^\s*([^\s#＃>|\-+*_`$<[\]!\d][^#＃|*_`$<[\]\r\n]{0,79})[ \t]*(?:\r?\n[ \t]*\r?\n|$)/.exec(first.content);
  if (!found || /[$<]|!\[|&#?\w+;|https?:/.test(found[1])) return { title: '', list };
  const title = found[1].replace(/\[([^\]]+)\]\([^)]*\)/g, '$1').replace(/(\*\*|__|~~|\*|`)(.+?)\1/g, '$2').trim();
  return { title, list: [{ ...first, content: first.content.slice(found[0].length) }, ...others] };
});
const markdowns = computed(() => article.value.list);
const headline = computed(() => article.value.title);
// 换行优先落在标点后面
const phrases = computed(() => headline.value.split(/(?<=[：，。！？；、—])/).filter(Boolean));
const displayTexts = computed(() => [...post.value.titles.slice(isLong.value ? 1 : 0), ...post.value.texts].sort((a, b) => a.sort - b.sort));

/* ---------- 字越少越大 ---------- */
const sizeOf = (text: string, huge: number, big: number) => {
  const length = [...text].length;
  return length <= huge ? 'sz-1' : length <= big ? 'sz-2' : length <= big * 2 ? 'sz-3' : 'sz-4';
};
const textSize = computed(() => {
  const length = displayTexts.value.reduce((sum, item) => sum + [...item.content.trim()].length, 0);
  const lines = displayTexts.value.reduce((sum, item) => sum + item.content.trim().split('\n').length, 0);
  const step = [16, 34, 64, 130, 280].findIndex((limit) => length <= limit);
  return `sz-${Math.max(step < 0 ? 6 : step + 1, lines > 12 ? 6 : lines > 6 ? 5 : lines > 3 ? 4 : 1)}`;
});

/* ---------- 图片: 第一张领头, 其余错落排开 ---------- */
const ratios = reactive<Record<number, string>>({});
const leadTall = ref(false);
const lead = computed(() => (isLong.value ? undefined : post.value.imgs[0]));
const plates = computed(() => (isProject.value ? [] : isLong.value ? post.value.imgs : post.value.imgs.slice(1)));
const pictures = computed(() => (isProject.value ? post.value.imgs.slice(0, 1) : post.value.imgs).map((img) => img.content));
const missing = import.meta.env.VITE_DEFAULT_TWEET_IMAGE_404;
const large = (src: string) => (src === missing ? src : src + import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('m_fill,w_300,h_300', 'm_lfit,w_2000,h_2000'));
const lost = (img: Item.PostItemProps) => { if (img.content !== missing) img.content = missing; };
const onPicture = (event: Event, id: number) => {
  const { naturalWidth: w, naturalHeight: h } = event.target as HTMLImageElement;
  if (!w || !h) return;
  ratios[id] = `${w} / ${h}`;
  if (id === lead.value?.id) leadTall.value = w / h < 0.95;
};
// a 大图靠左 b 小图靠右下沉 c 出血大图 d 小图靠左 e 大图靠右; 落单的一张总是用大图
const spotOf = (index: number) => {
  const spot = 'abcde'[index % 5];
  return index === plates.value.length - 1 && (spot === 'a' || spot === 'd') ? 'c' : spot;
};

const getVisibilityName = (v: number) => {
  switch (v) {
    case 0: return t('post.status.public');
    case 1: return t('post.status.private');
    case 2: return t('post.status.friendVisible');
    default: return t('post.status.followingVisible');
  }
};

const adminOptions = computed(() => {
  const options: MenuOption[] = [{ label: t('post.action.copyLink'), key: 'copyLink', icon: Link }];
  if (
    !storeUser.hasPermission('content.manage') &&
    (userInfo.value.id != props.post.user.id || !storeUser.hasPermission('post.create'))
  ) {
    // The server decides whether an existing conversation permits a reply.
    if (canWhisperUser()) {
      options.push({
        label: t('post.menu.whisper', { user: props.post.user.username }),
        key: 'whisper',
        icon: Whisper,
      });
    }
    if (!storeUser.hasPermission('community.interact')) return options;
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
    return options;
  }
  if (post.value.is_lock === 0) {
    options.push({
      label: t('post.action.lock'),
      key: 'lock',
      icon: Lock,
    });
  } else {
    options.push({
      label: t('post.action.unlock'),
      key: 'unlock',
      icon: Unlock,
    });
  }
  if (storeUser.hasPermission('content.manage')) {
    if (post.value.is_top === 0) {
      options.push({
        label: t('post.action.stick'),
        key: 'stick',
        icon: Pin,
      });
    } else {
      options.push({
        label: t('post.action.unstick'),
        key: 'unstick',
        icon: Unpin,
      });
    }
  }
  // 亮点: 服务端要求既有内容管理权限又是作者本人 其他人点了必然失败
  const canHighlight = storeUser.hasPermission('content.manage') && userInfo.value.id === props.post.user.id;
  if (canHighlight && post.value.is_essence === 0) {
    options.push({
      label: t('post.action.highlight'),
      key: 'highlight',
      icon: Star,
    });
  } else if (canHighlight) {
    options.push({
      label: t('post.action.unhighlight'),
      key: 'unhighlight',
      icon: Unstar,
    });
  }
  // 当前可见范围打勾; 好友可见只能由旧数据带来 不再提供切换入口
  const { PUBLIC, PRIVATE, Following } = VisibilityEnum;
  options.push(
    { type: 'divider', key: 'd1' },
    { label: getVisibilityName(PUBLIC), key: 'vpublic', icon: Globe, checked: post.value.visibility === PUBLIC },
    { label: getVisibilityName(PRIVATE), key: 'vprivate', icon: Private, checked: post.value.visibility === PRIVATE },
    { label: getVisibilityName(Following), key: 'vfollowing', icon: Followers, checked: post.value.visibility === Following },
    { type: 'divider', key: 'd2' },
    { label: t('post.action.delete'), key: 'delete', icon: Trash, danger: true },
  );
  return options;
});
// 可以关注作者时 直接在头部给出按钮
const canFollow = computed(() => userInfo.value.id > 0 && userInfo.value.id !== props.post.user.id && !props.post.user.is_following && storeUser.hasPermission('community.interact'));

const onHandleFollowAction = (post: Item.PostProps) => {
	UserAction.followAction(dialog, post.user.id, post.user.username, post.user.is_following)
		.then(_action => {
			post.user.is_following = _action;
		})
		.catch((err) => { console.log(err); });
};

const goProject = () => {
  if (projectID.value) void router.push({ name: 'project', query: { id: projectID.value } });
};
const doClickText = (e: MouseEvent) => {
  if ((e.target as any).dataset.detail) {
    const d = (e.target as any).dataset.detail.split(':');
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
  }
};
// Markdown渲染区点击委托: 话题/站外链接拦截
const handleMdClick = (e: MouseEvent) => {
  const image = e.target as HTMLImageElement;
  if (image.tagName === 'IMG' && !image.closest('a')) {
    const images = [...(rootRef.value?.querySelectorAll<HTMLImageElement>('.pd-md img') ?? [])];
    openViewer(images.map((img) => img.src), images.indexOf(image), image);
    return;
  }
  const anchor = (e.target as HTMLElement).closest('a');
  if (!anchor) {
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
  // 文内锚点: hash 路由下不能让浏览器直接改地址
  if (href.startsWith('#') && !href.startsWith('#/')) {
    e.preventDefault();
    let id = href.slice(1);
    try { id = decodeURIComponent(id); } catch { /* 保留原样 */ }
    if (id) document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' });
  }
};
const ask = (action: 'lock' | 'unlock' | 'stick' | 'unstick' | 'highlight' | 'unhighlight', run: () => unknown) => {
  dialog.info({
    title: t(`post.confirm.${action}Title`),
    content: t(`post.confirm.${action}Text`),
    positiveText: t(`post.action.${action}`),
    negativeText: t('common.cancel'),
    onPositiveClick: run,
  });
};
const askVisibility = (value: VisibilityEnum, hint: 'visibilityPublic' | 'visibilityPrivate' | 'visibilityFollowing') => {
  if (post.value.visibility === value) return;
  tempVisibility.value = value;
  dialog.info({
    title: t('post.confirm.visibilityTitle', { visibility: getVisibilityName(value) }),
    content: t(`post.confirm.${hint}`),
    positiveText: t('post.confirm.change'),
    negativeText: t('common.cancel'),
    onPositiveClick: execVisibilityAction,
  });
};
const handlePostAction = (
  item:
    | 'copyLink'
    | 'whisper'
    | 'follow'
    | 'unfollow'
    | 'delete'
    | 'lock'
    | 'unlock'
    | 'stick'
    | 'unstick'
    | 'highlight'
    | 'unhighlight'
    | 'vpublic'
    | 'vprivate'
    | 'vfollowing',
) => {
  switch (item) {
    case 'whisper':
      onSendWhisper(props.post.user);
      break;
    case 'follow':
    case 'unfollow':
      onHandleFollowAction(props.post);
      break;
    case 'copyLink':
      handlePostShare();
      break;
    case 'delete':
      dialog.warning({
        title: t('post.confirm.deleteTitle'),
        content: t('post.confirm.deleteText'),
        positiveText: t('post.action.delete'),
        negativeText: t('common.cancel'),
        onPositiveClick: execDelAction,
      });
      break;
    case 'lock':
    case 'unlock':
      ask(item, execLockAction);
      break;
    case 'stick':
    case 'unstick':
      ask(item, execStickAction);
      break;
    case 'highlight':
    case 'unhighlight':
      ask(item, execHighlightAction);
      break;
    case 'vpublic':
      askVisibility(VisibilityEnum.PUBLIC, 'visibilityPublic');
      break;
    case 'vprivate':
      askVisibility(VisibilityEnum.PRIVATE, 'visibilityPrivate');
      break;
    case 'vfollowing':
      askVisibility(VisibilityEnum.Following, 'visibilityFollowing');
      break;
    default:
      break;
  }
};
const execDelAction = () => {
  return deletePost({
    id: post.value.id,
  })
    .then((_res) => {
      window.$message.success(t('post.msg.deleteSuccess'));
      router.replace('/');

      setTimeout(() => {
        storeMain.doRefresh();
      }, 50);
    })
    .catch((_err) => {});
};
const execLockAction = () => {
  return lockPost({
    id: post.value.id,
  })
    .then((res) => {
      emit('reload', post.value.id);
      if (res.lock_status === 1) {
        window.$message.success(t('post.msg.lockSuccess'));
      } else {
        window.$message.success(t('post.msg.unlockSuccess'));
      }
    })
    .catch((_err) => {});
};
const execStickAction = () => {
  return stickPost({
    id: post.value.id,
  })
    .then((res) => {
      emit('reload', post.value.id);
      if (res.top_status === 1) {
        window.$message.success(t('post.msg.stickSuccess'));
      } else {
        window.$message.success(t('post.msg.unstickSuccess'));
      }
    })
    .catch((_err) => {});
};
const execHighlightAction = () => {
  return highlightPost({
    id: post.value.id,
  })
    .then((res) => {
      post.value = {
        ...post.value,
        is_essence: res.highlight_status,
      };
      if (res.highlight_status === 1) {
        window.$message.success(t('post.msg.highlightSuccess'));
      } else {
        window.$message.success(t('post.msg.unhighlightSuccess'));
      }
    })
    .catch((_err) => {});
};
const execVisibilityAction = () => {
  return visibilityPost({
    id: post.value.id,
    visibility: tempVisibility.value,
  })
    .then((_res) => {
      emit('reload', post.value.id);
      window.$message.success(t('post.msg.visibilitySuccess'));
    })
    .catch((_err) => {});
};
const handlePostStar = () => {
  if (!storeUser.hasPermission('community.interact')) return;
  postStar({
    id: post.value.id,
  })
    .then((res) => {
      hasStarred.value = res.status;
      if (res.status) {
        burst.value++;
        post.value = {
          ...post.value,
          upvote_count: post.value.upvote_count + 1,
        };
      } else {
        post.value = {
          ...post.value,
          upvote_count: Math.max(0, post.value.upvote_count - 1),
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
      hasCollected.value = res.status;
      if (res.status) {
        post.value = {
          ...post.value,
          collection_count: post.value.collection_count + 1,
        };
      } else {
        post.value = {
          ...post.value,
          collection_count: Math.max(0, post.value.collection_count - 1),
        };
      }
    })
    .catch((err) => {
      console.log(err);
    });
};
const handlePostShare = () => {
  copy(
    `${window.location.origin}/#/post?id=${post.value.id}&share=copy_link&t=${new Date().getTime()}`,
  );
  window.$message.success(t('post.msg.linkCopied'));
};

// 登录后(包括在本页登录)取回自己的点赞和收藏状态
const loadMine = () => {
  if (userInfo.value.id > 0) {
    getPostStar({
      id: post.value.id,
    })
      .then((res) => {
        hasStarred.value = res.status;
      })
      .catch((err) => {
        console.log(err);
      });

    getPostCollection({
      id: post.value.id,
    })
      .then((res) => {
        hasCollected.value = res.status;
      })
      .catch((err) => {
        console.log(err);
      });
  }
};
watch(() => userInfo.value.id, loadMine);

// 目录: 从渲染结果里取标题 每次重新渲染后更新
const collectHeadings = async () => {
  await nextTick();
  const found = [...(rootRef.value?.querySelectorAll<HTMLElement>('.pd-md :is(h1, h2, h3)') ?? [])];
  emit('catalog', found.map((el) => ({ el, text: el.textContent?.trim() ?? '', level: Number(el.tagName[1]) })).filter((heading) => heading.text));
};

// 操作栏离开可见区(含被底部输入条盖住)后 由输入条接手
const actsVisible = ref(true);
const actsRef = ref<HTMLElement | null>(null);
const actsObserver = new IntersectionObserver(([entry]) => { actsVisible.value = entry.isIntersecting; }, { rootMargin: `-72px 0px -${window.innerWidth <= 821 ? 140 : 90}px 0px` });
onMounted(() => {
  loadMine();
  if (actsRef.value) actsObserver.observe(actsRef.value);
});
onBeforeUnmount(() => actsObserver.disconnect());
// 给页面的吸顶条和进度线: 开头在哪里结束, 正文从哪到哪
const topRef = ref<HTMLElement | null>(null);
const bodyRef = ref<HTMLElement | null>(null);
const spans = () => {
  const head = isLong.value ? topRef.value : topRef.value?.firstElementChild;
  const body = bodyRef.value?.querySelector('.pd-md')?.getBoundingClientRect();
  return { head: head?.getBoundingClientRect().bottom ?? 0, top: body?.top ?? 0, bottom: body?.bottom ?? 0 };
};
defineExpose({ hasStarred, burst, handlePostStar, actsVisible, isLong, headline, projectTitle, spans });
</script>

<style>
.pd { --bar: 60px; --side: clamp(200px, 23vw, 350px); display: grid; grid-template-columns: var(--side) minmax(0, 1fr); align-items: start; }
/* The feed card this grew out of carries the same name; see post-item.vue. */
.pd-hero { view-transition-name: post-hero; } .post-page .s-topbar { view-transition-name: post-bar; } ::view-transition-group(post-bar) { z-index: 9; animation: none; } ::view-transition-old(post-bar) { display: none; } ::view-transition-new(post-bar) { animation: none; }
.pd:not(.is-long) :is(.pd-top, .pd-body) { display: contents; }

/* Pictures first: edge to edge, as tall as the window leaves room for. Scrolling pans through the part that is cut off. */
.pd-lead { --frame: calc(100svh - var(--nav-h) - var(--bar) - 73px); grid-column: 1 / -1; grid-row: 1; max-height: var(--frame); margin: 0 calc(50% - 50vw); overflow: clip; } .pd-film { grid-column: 1 / -1; grid-row: 2; } .pd-lead + .pd-film { margin-top: 40px; }
.pd-lead > .s-image { transform: translateY(min(0px, (var(--frame) - 100%) * 0.4)); }
.pd.is-tall .pd-lead { grid-column: 2; max-height: none; margin: 0 calc((min(var(--page-w), 100vw - var(--gutter) * 2) - 100vw) / 2) 0 0; } .pd.is-tall .pd-lead > .s-image { transform: none; }
/* An upright picture stands beside its words instead of above them. */
@media (min-width: 822px) { .pd.is-tall { grid-template-rows: auto auto 1fr; } .pd.is-tall .pd-lead { grid-row: 1 / 4; } .pd.is-tall .pd-film { grid-row: 4; } .pd.is-photo.is-tall :is(.pd-texts, .pd-project) { grid-column: 1; grid-row: 1; padding: 22px 32px 44px 0; --fs: clamp(1.625rem, 2.9vw, 3rem); --lh: 1.26; } .pd.is-photo.is-tall .pd-texts.sz-3 { --fs: clamp(1.375rem, 2.2vw, 2.25rem); } .pd.is-photo.is-tall .pd-texts:is(.sz-4, .sz-5, .sz-6) { --fs: 1.25rem; --lh: 1.6; } .pd.is-photo.is-tall .pd-project h2 { font-size: clamp(1.75rem, 3vw, 3rem); } .pd.is-photo.is-tall .pd-head { position: static; grid-row: 2; padding-top: 0; } .pd.is-tall .pd-main { grid-column: 1; grid-row: 3; padding: 24px 24px 0 0; } .pd.is-tall .pd-acts { gap: 0; } .pd.is-tall .pd-act { min-width: 56px; } }
@media (prefers-reduced-motion: no-preference) { @supports (animation-timeline: scroll()) {
  .pd:not(.is-tall) .pd-lead > .s-image { animation: pd-pan linear both; animation-timeline: scroll(root); animation-range: 0 90vh; }
  .pd-plate:is(.at-b, .at-d) > .s-image { animation: pd-drift linear both; animation-timeline: view(); }
} }
@keyframes pd-pan { from { transform: translateY(min(0px, (var(--frame) - 100%) * 0.4)); } to { transform: translateY(min(0px, var(--frame) - 100%)); } } @keyframes pd-drift { from { transform: translateY(70px); } to { transform: translateY(-70px); } }

.pd-plates { grid-column: 1 / -1; grid-row: 5; display: grid; grid-template-columns: repeat(12, minmax(0, 1fr)); align-items: start; gap: clamp(40px, 6vw, 96px) 24px; padding-top: clamp(64px, 8vw, 128px); }
.pd-plate.at-a { grid-column: 1 / 8; margin-left: calc((min(var(--page-w), 100vw - var(--gutter) * 2) - 100vw) / 2); } .pd-plate.at-b { grid-column: 9 / -1; margin-top: clamp(80px, 13vw, 200px); } .pd-plate.at-c { grid-column: 3 / -1; margin-right: calc((min(var(--page-w), 100vw - var(--gutter) * 2) - 100vw) / 2); } .pd-plate.at-c > .s-image { max-height: 96vh; } .pd-plate.at-d { grid-column: 1 / 5; margin-top: clamp(60px, 9vw, 140px); } .pd-plate.at-e { grid-column: 6 / -1; margin-right: calc((min(var(--page-w), 100vw - var(--gutter) * 2) - 100vw) / 2); }

@media (min-width: 822px) and (max-width: 1240px) { .pd.is-tall .pd-act { gap: 5px; min-width: 46px; padding: 0 5px; font-size: 0.9375rem; } .pd.is-tall .pd-act-icon { font-size: 22px; } .pd.is-tall .pd-acts { margin-left: -5px; } }

/* Words. The fewer there are, the larger they stand. */
.pd-texts, .pd-project { grid-column: 1 / -1; grid-row: 3; display: grid; grid-template-columns: minmax(0, 1fr); gap: 0.5em; padding: clamp(36px, 5vw, 76px) 0 clamp(40px, 5vw, 80px); } .pd-text { font: 750 var(--fs) / var(--lh, 1.2) var(--font-display); letter-spacing: -0.04em; white-space: pre-wrap; overflow-wrap: anywhere; text-autospace: normal; text-wrap: balance; } .pd-texts:is(.sz-5, .sz-6) .pd-text { text-wrap: wrap; } .pd-text.is-title { font-weight: 800; }
.pd-texts { --fs: clamp(3.5rem, 9.6vw, 10rem); --lh: 1.1; } .pd-texts.sz-2 { --fs: clamp(3rem, 7.2vw, 7.5rem); --lh: 1.14; } .pd-texts.sz-3 { --fs: clamp(2.5rem, 5.6vw, 5.75rem); --lh: 1.18; } .pd-texts.sz-4 { --fs: clamp(2rem, 3.7vw, 3.75rem); --lh: 1.3; } .pd-texts.sz-5 { --fs: clamp(1.5rem, 2.2vw, 2.125rem); --lh: 1.5; } .pd-texts.sz-6 { --fs: 1.25rem; --lh: 1.8; grid-column: 2; max-width: var(--reading-max); } .pd-texts.sz-5 .pd-text:not(.is-title) { font-weight: 600; letter-spacing: -0.02em; } .pd-texts.sz-6 .pd-text:not(.is-title) { font-weight: 400; letter-spacing: 0; } .pd-texts:is(.sz-5, .sz-6) .is-title { font-size: clamp(2.25rem, 4.6vw, 4.5rem); line-height: 1.14; }
.pd-texts .hash-link { display: inline-block; max-width: 100%; background-size: 100% 0.16em; background-position: 0 94%; } .pd-texts .hash-link:hover { background-size: 100% 100%; }
.pd:not(.is-long):not(.is-photo) .pd-texts { animation: s-unmask 900ms var(--tide) both; }
.pd.is-photo :is(.pd-texts, .pd-project) { grid-column: 2; padding: clamp(32px, 4vw, 60px) 0 clamp(20px, 2.4vw, 36px); } .pd.is-photo .pd-texts { --fs: clamp(2.5rem, 5.4vw, 5.75rem); } .pd.is-photo .pd-texts.sz-2 { --fs: clamp(2.25rem, 4.6vw, 4.75rem); } .pd.is-photo .pd-texts.sz-3 { --fs: clamp(2rem, 3.5vw, 3.625rem); --lh: 1.28; } .pd.is-photo .pd-texts.sz-4 { --fs: clamp(1.5rem, 2.4vw, 2.5rem); --lh: 1.42; } .pd.is-photo .pd-texts.sz-5 { --fs: 1.5rem; } .pd.is-photo .pd-texts.sz-6 { --fs: 1.1875rem; }
.pd-project { justify-items: start; gap: 32px; } .pd-project h2 { max-width: 100%; font: 800 clamp(3rem, 7vw, 7.5rem) / 1.06 var(--font-display); letter-spacing: -0.045em; overflow-wrap: anywhere; } .pd-project h2:is(.sz-3, .sz-4) { font-size: clamp(2.25rem, 4vw, 4.25rem); line-height: 1.14; }

/* Who wrote it, kept to the side. */
.pd-head { grid-column: 1; grid-row: 4; display: grid; justify-items: start; gap: 14px; padding-right: 24px; } .pd.is-photo .pd-head { position: sticky; top: calc(var(--nav-h) + var(--bar)); grid-row: 3 / span 2; padding-top: clamp(32px, 4vw, 60px); }
.pd-who { display: grid; gap: 4px; min-width: 0; } .pd-who .username-link { font: 700 1.1875rem / 1.3 var(--font-display); letter-spacing: -0.015em; } .pd-meta { color: var(--label-3); font: var(--text-subhead); } .pd-meta > span { display: block; } .pd-flags { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px; } .pd-tools { display: flex; align-items: center; gap: 6px; } .s-btn.pd-more { font-size: 24px; } .pd-tools .pd-more:first-child { margin-left: -8px; }
.pd-main { grid-column: 2; grid-row: 4; min-width: 0; } .pd-files { display: grid; gap: 12px; max-width: var(--reading-max); margin-bottom: 20px; }
.pd:not(.is-long):not(.is-photo) .pd-head, .pd:not(.is-long):not(.is-photo) .pd-main { padding-top: 20px; } .pd:not(.is-long):not(.is-photo) .pd-body { position: relative; }

/* Long reads open on the same plane of green that announced them in the feed. */
.pd.is-long { display: block; } .pd.is-long .pd-top { position: relative; display: grid; grid-template-columns: var(--side) minmax(0, 1fr); margin: calc((var(--nav-h) + var(--bar)) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + var(--bar) + clamp(40px, 6vw, 96px)) calc(50vw - 50%) clamp(28px, 3vw, 48px); background: var(--accent); }
.pd-headline { grid-column: 1 / -1; font: 800 clamp(3.5rem, 10vw, 10.5rem) / 1.04 var(--font-display); letter-spacing: -0.05em; overflow-wrap: anywhere; text-autospace: normal; } .pd-headline.sz-2 { font-size: clamp(3rem, 7.6vw, 8rem); line-height: 1.08; } .pd-headline.sz-3 { font-size: clamp(2.5rem, 5.4vw, 5.75rem); line-height: 1.12; } .pd-headline.sz-4 { font-size: clamp(2rem, 3.8vw, 4rem); line-height: 1.18; } .pd-headline > .lift { display: inline-block; max-width: 100%; vertical-align: top; } :lang(zh) .pd-headline { letter-spacing: -0.045em; }
.pd.is-long .pd-texts { grid-column: 2; grid-row: auto; max-width: var(--reading-max); padding: 40px 0 0; --fs: 1.375rem; --lh: 1.6; } .pd.is-long .pd-text { font-weight: 500; letter-spacing: -0.01em; } .pd.is-long .pd-top .hash-link { background-image: linear-gradient(var(--label), var(--label)); background-size: 100% 2px; background-position: 0 100%; }
.pd.is-long .pd-head { grid-column: 2; grid-row: auto; display: flex; align-items: center; margin-top: clamp(48px, 7vw, 120px); padding: 0; } .pd.is-long .pd-who { flex: 1; } .pd.is-long .pd-meta { color: var(--label); } .pd.is-long .pd-meta > span { display: inline; } .pd.is-long .pd-handle::after { content: ' · '; } .pd.is-long .pd-top .s-tag { color: #fff; background: var(--label); } .pd.is-long .pd-top .s-btn { color: var(--label); } .pd.is-long .pd-follow { box-shadow: inset 0 0 0 1.5px var(--label); } .pd.is-long .pd-top > .pd-head:first-child { margin-top: 0; }
.pd.is-long .pd-body { display: grid; grid-template-columns: var(--side) minmax(0, 1fr); padding-top: clamp(40px, 5vw, 80px); } .pd.is-long .pd-side { align-self: stretch; padding-right: 40px; } .pd.is-long .pd-main { grid-row: 1; } .pd.is-long .pd-files { margin-top: 48px; } .pd.is-long .pd-acts { margin-top: 48px; }

.pd-md { isolation: isolate; text-autospace: normal; } .pd-md .md-editor .md-editor-preview { font-size: 1.125rem; line-height: 1.9; } .pd-md .md-editor-preview > * { max-width: var(--reading-max); } .pd-md .md-editor-preview p { margin: 1.15em 0; } .pd-md .md-editor:first-child .md-editor-preview > p:first-child { font: 500 clamp(1.375rem, 1.1rem + 0.9vw, 1.75rem) / 1.6 var(--font-display); letter-spacing: -0.015em; } .pd-md .md-editor-preview p:first-child strong { font-weight: 750; }
.pd-md .md-editor-preview :is(h1, h2, h3, h4) { scroll-margin-top: calc(var(--nav-h) + var(--bar) + 28px); text-wrap: pretty; } .pd-md .md-editor-preview h1 { margin: 1.7em 0 0.6em; font: 800 clamp(2.25rem, 1.5rem + 2.2vw, 3.5rem) / 1.14 var(--font-display); letter-spacing: -0.04em; } .pd-md .md-editor-preview h2 { margin: 2em 0 0.65em; font: 750 clamp(1.75rem, 1.3rem + 1.4vw, 2.5rem) / 1.2 var(--font-display); letter-spacing: -0.035em; } .pd-md .md-editor-preview h3 { margin: 1.9em 0 0.5em; font: 700 1.375rem / 1.35 var(--font-display); letter-spacing: -0.02em; }
/* A quotation is pulled out by size, under its own line. */
.pd-md .md-editor-preview blockquote { margin: 1.5em 0; padding: 22px 0 0; border-top: 1px solid var(--label); background: none; color: var(--label); font: 650 clamp(1.375rem, 1.1rem + 0.9vw, 1.75rem) / 1.5 var(--font-display); letter-spacing: -0.02em; } .pd-md .md-editor-preview blockquote p { margin: 0 0 0.5em; }
.pd-md .md-editor-preview li::marker { color: var(--label); font-weight: 600; }
.pd-md .md-editor-preview a { color: inherit; text-decoration: none; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0.28em no-repeat; transition: background-size 320ms var(--ease-out); } .pd-md .md-editor-preview a:hover { background-size: 100% 100%; }
.pd-md .md-editor-preview :not(pre) > code { border-radius: 0; color: var(--label); background: var(--surface-3); }
.pd-md .md-editor-preview .md-editor-code { max-width: 900px; margin: 2em 0; box-shadow: none; } .pd-md .md-editor-preview .md-editor-code pre code { border-radius: 0; }
.pd-md .md-editor-preview table { display: table; width: 100%; margin: 2.2em 0; border-top: 1px solid var(--label); box-shadow: none; font-variant-numeric: tabular-nums; } .pd-md .md-editor-preview table tr:nth-child(2n) { background: none; } .pd-md .md-editor-preview table :is(th, td) { border-inline: 0; padding: 14px 20px 14px 0; text-align: start; } .pd-md .md-editor-preview table th { background: none; color: var(--label-3); font: 600 0.9375rem / 1.4 var(--font); } .pd-md .md-editor-preview table tr:last-child td { border-bottom: 1px solid var(--line); }
/* Pictures leave the column and run off the right edge of the window. */
.pd-md .md-editor-preview img { cursor: zoom-in; } .pd-md .md-editor-preview :is(p, figure):has(> img:only-child) { max-width: none; margin: 3em calc((min(var(--page-w), 100vw - var(--gutter) * 2) - 100vw) / 2) 3em 0; } .pd-md .md-editor-preview :is(p, figure) > img:only-child { max-width: 100%; max-height: 92vh; }

.pd-acts { display: flex; align-items: center; gap: 12px; margin-left: -10px; } .pd-act { display: inline-flex; align-items: center; gap: 9px; min-width: 60px; min-height: 48px; padding: 0 10px; color: var(--label); font: 600 1.0625rem / 1 var(--font); }
.pd-act-icon { position: relative; font-size: 26px; transition: transform 420ms var(--ease-out); } .pd-act:active .pd-act-icon { transform: scale(0.8); } .pd-act[aria-disabled='true'] { opacity: 0.45; } @media (hover: hover) { .pd-act:not([aria-disabled='true']):hover .pd-act-icon { transform: translateY(-3px); } }
.pd-act.is-on .pd-act-icon > svg:first-child { animation: pd-pop 560ms var(--spring-bouncy); } .pd-act.is-like.is-on .pd-act-icon > svg:first-child { color: var(--heart); } @keyframes pd-pop { from { transform: scale(0.3); } }
.pd-burst { position: absolute; inset: -14px; width: calc(100% + 28px); height: calc(100% + 28px); max-width: none; overflow: visible; pointer-events: none; } .pd-burst line { stroke: var(--heart); stroke-width: 2; stroke-dasharray: 1; animation: pd-burst 560ms var(--ease-out) both; } @keyframes pd-burst { from { stroke-dashoffset: 1; } 55% { stroke-dashoffset: 0; } to { stroke-dashoffset: -1; } }

@media (max-width: 821px) {
  .pd { --bar: calc(56px + var(--safe-t)); grid-template-columns: minmax(0, 1fr); } .pd > *, .pd-top > *, .pd-body > * { grid-column: 1 !important; } .pd:not(.is-long) .pd-head { grid-row: 4 !important; } .pd:not(.is-long) .pd-main { grid-row: 5; } .pd-plates { grid-row: 6; }
  .pd-lead { --frame: min(125vw, 72svh); height: var(--frame); } .pd-lead > .s-image { height: 100%; aspect-ratio: auto !important; transform: none; animation: none !important; } .pd.is-tall .pd-lead { margin: 0 calc(50% - 50vw); height: auto; } .pd.is-tall .pd-lead > .s-image { height: auto; aspect-ratio: 3 / 4 !important; }
  .pd-texts { --fs: 16vw; } .pd-texts.sz-2 { --fs: 12.4vw; } .pd-texts.sz-3 { --fs: 9.8vw; } .pd-texts.sz-4 { --fs: 7.2vw; } .pd-texts.sz-5 { --fs: 1.375rem; } .pd-texts.sz-6 { --fs: 1.125rem; }
  .pd.is-photo .pd-texts { --fs: 12vw; } .pd.is-photo .pd-texts.sz-2 { --fs: 9.6vw; } .pd.is-photo .pd-texts.sz-3 { --fs: 7.6vw; } .pd.is-photo .pd-texts.sz-4 { --fs: 6vw; } .pd.is-photo .pd-texts:is(.sz-5, .sz-6) { --fs: 1.1875rem; } .pd.is-photo :is(.pd-texts, .pd-project) { padding: 26px 0 24px; } .pd-project h2 { font-size: 13vw; }
  .pd .pd-head, .pd.is-photo .pd-head { position: static; display: flex; align-items: center; gap: 12px; padding: 0; } .pd-who { flex: 1; } .pd-meta > span { display: inline; } .pd .pd-meta > .pd-handle { display: none !important; } .pd.is-photo .pd-main { padding-top: 12px; } .pd:not(.is-long):not(.is-photo) .pd-head { padding-top: 16px; border-top: 1px solid var(--label); } .pd:not(.is-long):not(.is-photo) .pd-main { padding-top: 12px; }
  .pd.is-long .pd-top, .pd.is-long .pd-body { grid-template-columns: minmax(0, 1fr); } .pd.is-long .pd-top { padding-bottom: 20px; } .pd.is-long .pd-side { display: none; } .pd-headline { font-size: 17vw; } .pd-headline.sz-2 { font-size: 13vw; } .pd-headline.sz-3 { font-size: 10vw; } .pd-headline.sz-4 { font-size: 8vw; } .pd.is-long .pd-head { margin-top: 56px; } .pd.is-long .pd-texts { --fs: 1.1875rem; }
  .pd-md .md-editor .md-editor-preview { font-size: 1.0625rem; line-height: 1.85; } .pd-md .md-editor-preview .md-editor-code { margin-inline: calc(var(--gutter) * -1); max-width: none; } .pd-md .md-editor-preview :is(p, figure):has(> img:only-child) { margin-inline: calc(50% - 50vw); }
  .pd-acts { justify-content: space-between; gap: 0; }
  .pd-plates { gap: 14px; padding-top: 40px; margin: 0 calc(50% - 50vw); } .pd-plate:is(.at-a, .at-c, .at-e) { grid-column: 1 / -1; margin: 0; } .pd-plate.at-b { grid-column: 5 / -1; margin: 0; } .pd-plate.at-d { grid-column: 1 / 9; margin: 0; } .pd-plate > .s-image { animation: none !important; }
}
.pd-panel { margin: 8px 0 28px; }
</style>
