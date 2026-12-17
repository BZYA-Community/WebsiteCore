<!--
  One topic: a quiet row with its newest picture and what was last said, or
  (`lead`) the opening of the page. Following is one tap; pinning and sticking
  open from the same control once the topic is followed.
-->
<template>
  <article ref="root" class="tag-item" :class="lead ? 'is-lead' : 'is-row'">
    <div class="tag-shots" :class="[`n-${photos.length}`, { 'is-bare': asked && !photos.length }]" aria-hidden="true"><SImage v-for="photo in photos" :key="photo.src" :src="photo.src" plain /><span v-if="asked && !photos.length">{{ [...tag.tag][0] }}</span></div>
    <div class="tag-copy">
      <p v-if="lead" class="tag-why">{{ t('post.topic.hottest') }}</p>
      <h2 class="tag-name"><router-link :to="{ name: 'home', query: { q: tag.tag, t: 'tag' } }">{{ tag.tag }}</router-link></h2>
      <p class="tag-meta num"><span>{{ t('post.topic.posts', { count: prettyQuoteNum(tag.quote_num) }) }}</span><span v-if="tag.is_top === 1"><i-ph-arrow-line-up-bold />{{ t('post.status.pinned') }}</span><span v-if="tag.is_pin === 1"><i-ph-push-pin-fill />{{ t('post.topic.tabPin') }}</span></p>
    </div>
    <p class="tag-latest" :class="lead ? 'clamp-3' : 'clamp-2'">{{ latest }}</p>
    <div v-if="showAction" class="tag-act">
      <SButton v-if="tag.is_following !== 1" :size="lead ? 'lg' : 'md'" :variant="lead ? 'prominent' : 'gray'" :loading="busy" :aria-label="t('post.topic.followLabel', { tag: tag.tag })" @click="follow"><i-ph-plus-bold />{{ t('post.action.follow') }}</SButton>
      <SMenu v-else :align="lead ? 'start' : 'end'" :options="tagOptions" :title="`#${tag.tag}`" @select="(key) => handleTagAction(key as TagAction)"><SButton :size="lead ? 'lg' : 'md'" :loading="busy" :aria-label="t('post.topic.followedLabel', { tag: tag.tag })"><i-ph-check-bold />{{ t('user.followed') }}<i-ph-caret-down-bold class="tag-caret" /></SButton></SMenu>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { getPosts, pinTopic, stickTopic, followTopic, unfollowTopic } from '@/api/post';
import { useNavigation } from '@/composables/useNavigation';
import { photosOf, whenSeen, type Photo } from '@/composables/usePhotos';
import { useStoreUser } from '@/store/user';
import type { MenuOption } from '@/ui';
import { prettyQuoteNum } from '@/utils/count';
import Minus from '~icons/ph/minus-circle';
import Pin from '~icons/ph/push-pin';
import Unpin from '~icons/ph/push-pin-slash';
import Stick from '~icons/ph/arrow-line-up';
import Unstick from '~icons/ph/arrow-line-down';

type TagAction = 'follow' | 'unfollow' | 'pin' | 'unpin' | 'stick' | 'unstick';
const { t } = useI18n();
const storeUser = useStoreUser();
const { triggerAuth } = useNavigation();

const props = defineProps<{
  tag: Item.TagProps;
  showAction?: boolean;
  /** the busiest topic opens the page, with its pictures */
  lead?: boolean;
}>();

// 关注/钉住/置顶状态由父组件持有, 通过 update 事件回写
const emit = defineEmits<{
  (e: 'update', patch: Partial<Pick<Item.TagProps, 'is_following' | 'is_pin' | 'is_top'>>): void;
}>();

/* ---------- what is being said, and shown, under the topic ---------- */
const root = ref<HTMLElement | null>(null);
const photos = ref<Photo[]>([]);
const asked = ref(false);
const latest = ref('');
whenSeen(root, async () => {
  if (!props.tag.quote_num) { asked.value = true; return; }
  try {
    const res = await getPosts({ query: props.tag.tag, type: 'tag', style: 'newest', page: 1, page_size: 8 });
    for (const post of res.list ?? []) {
      const text = post.contents.filter((item) => Number(item.type) <= 2).map((item) => item.content).join(' ').replace(/#[^\s#]+/g, '').trim();
      if (text) { latest.value = `${post.user.nickname}：${text}`; break; }
    }
    photos.value = await photosOf(res.list, props.lead ? 3 : 1, props.lead ? 1200 : 400);
  } catch { /* The row stands without its picture. */ } finally { asked.value = true; }
});

// The server only lets content managers pin and stick.
const tagOptions = computed<MenuOption[]>(() => [
  ...(storeUser.hasPermission('content.manage') ? manageOptions.value : []),
  { label: t('post.action.unfollow'), key: 'unfollow', icon: Minus, danger: true },
]);
const manageOptions = computed<MenuOption[]>(() => [
  props.tag.is_pin === 1
    ? { label: t('post.action.unpin'), key: 'unpin', icon: Unpin }
    : { label: t('post.action.pin'), key: 'pin', icon: Pin },
  props.tag.is_top === 1
    ? { label: t('post.action.unstick'), key: 'unstick', icon: Unstick }
    : { label: t('post.action.stick'), key: 'stick', icon: Stick },
  { key: 'line', type: 'divider' },
]);

const busy = ref(false);
const follow = () => {
  if (!storeUser.userLogined) triggerAuth('signin');
  else void handleTagAction('follow');
};
async function handleTagAction(item: TagAction) {
  if (busy.value || !storeUser.hasPermission('community.interact')) return;
  busy.value = true;
  const topic = { topic_id: props.tag.id };
  try {
    switch (item) {
      case 'follow':
        await followTopic(topic);
        emit('update', { is_following: 1, is_pin: 0, is_top: 0 });
        window.$message.success(t('post.msg.followSuccess'));
        break;
      case 'unfollow':
        await unfollowTopic(topic);
        emit('update', { is_following: 0, is_pin: 0, is_top: 0 });
        window.$message.success(t('post.msg.unfollowSuccess'));
        break;
      case 'pin':
        await pinTopic(topic);
        emit('update', { is_pin: 1 });
        window.$message.success(t('post.msg.pinSuccess'));
        break;
      case 'unpin':
        await pinTopic(topic);
        emit('update', { is_pin: 0 });
        window.$message.success(t('post.msg.unpinSuccess'));
        break;
      case 'stick': {
        const res = await stickTopic(topic);
        emit('update', { is_top: res.top_status });
        window.$message.success(t('post.msg.stickSuccess'));
        break;
      }
      case 'unstick': {
        const res = await stickTopic(topic);
        emit('update', { is_top: res.top_status });
        window.$message.success(t('post.msg.unstickSuccess'));
        break;
      }
    }
  } catch (err) {
    console.log(err);
  } finally {
    busy.value = false;
  }
}
</script>

<style>
.tag-item { position: relative; } .tag-name a { color: var(--label); overflow-wrap: anywhere; } .tag-name a::after { content: ''; position: absolute; inset: 0; } .tag-name a:focus-visible { outline: none; } .tag-item:has(.tag-name a:focus-visible) { box-shadow: 0 2px 0 var(--label); } .tag-act { position: relative; z-index: 1; } .tag-act .tag-caret { font-size: 0.8em; }
.tag-meta { display: flex; flex-wrap: wrap; gap: 2px 14px; color: var(--label-2); font: 500 0.9375rem / 1.5 var(--font); } .tag-meta span { display: inline-flex; align-items: center; gap: 4px; }

.tag-item.is-row { display: grid; grid-template-columns: 132px minmax(0, 5fr) minmax(0, 7fr) auto; align-items: center; gap: clamp(18px, 2.4vw, 36px); padding: 14px 0; border-bottom: 1px solid var(--line); isolation: isolate; }
/* The water under the row reaches both edges of the window. */
.tag-item.is-row::before { content: ''; position: absolute; z-index: -1; inset: 0 calc(50% - 50vw) -1px; background: var(--accent); transform: scaleY(0); transform-origin: 50% 100%; transition: transform 560ms var(--ease-out); pointer-events: none; } @media (hover: hover) { .tag-item.is-row:hover::before { transform: none; } .tag-item.is-row:hover :is(.tag-meta, .tag-latest) { color: var(--label); } }
.is-row .tag-shots { aspect-ratio: 4 / 3; overflow: hidden; background: var(--surface-3); } .is-row .tag-shots .s-image { height: 100%; } .is-row .tag-shots.is-bare { display: grid; place-items: end start; padding: 8px 10px; background: var(--accent); font: 750 2rem / 1 var(--font-display); } .is-row .tag-name { font: 700 clamp(1.25rem, 1.1rem + 0.6vw, 1.5rem) / 1.3 var(--font-display); letter-spacing: -0.02em; } .is-row .tag-latest { max-width: 40em; color: var(--label-2); font: var(--text-callout); } .is-row .tag-act .s-btn { background: var(--surface); }

/* The opening: one name, its pictures, one action. */
.tag-item.is-lead { display: grid; grid-template-columns: minmax(0, 10fr) minmax(0, 14fr); grid-template-rows: 1fr auto auto auto; gap: 0 clamp(32px, 4vw, 64px); min-height: clamp(380px, 56svh, 560px); margin: 0 calc(50% - 50vw); padding: 0 calc(50vw - 50%); background: var(--accent); } .is-lead > :not(.tag-shots) { grid-column: 1; } .is-lead .tag-copy { grid-row: 2; padding-top: 32px; } .is-lead .tag-why { font: 500 1rem / 1.5 var(--font); } .is-lead .tag-name { margin: 2px 0 10px; font: 800 clamp(3.5rem, 2rem + 6vw, 8rem) / 1.06 var(--font-display); letter-spacing: -0.045em; } .is-lead .tag-meta { color: var(--label); font-size: 1rem; } .is-lead .tag-latest { grid-row: 3; max-width: 32em; margin-top: 8px; font: var(--text-body); } .is-lead .tag-act { grid-row: 4; justify-self: start; margin: 22px 0 36px; } .is-lead .tag-act .s-btn.is-prominent { --accent: #fff; }
.is-lead .tag-shots { display: grid; grid-column: 2; grid-row: 1 / 5; grid-template-columns: 2fr 1fr; grid-template-rows: 1fr 1fr; gap: 3px; min-height: 0; margin-right: calc(var(--gutter) * -1); } .is-lead .tag-shots .s-image { height: 100%; min-height: 0; } .is-lead .tag-shots .s-image:first-child { grid-row: 1 / 3; } .is-lead .tag-shots.n-1 .s-image { grid-column: 1 / 3; } .is-lead .tag-shots.n-2 .s-image:last-child { grid-row: 1 / 3; } .is-lead .tag-shots.is-bare > span { display: none; } .is-lead .tag-shots .s-image img { position: absolute; inset: 0; }
@media (max-width: 1000px) { .tag-item.is-row { grid-template-columns: 112px minmax(0, 1fr) auto; } .is-row .tag-latest { display: none; } }
@media (max-width: 821px) { .tag-item.is-row { grid-template-columns: 84px minmax(0, 1fr) auto; gap: 14px; padding: 12px 0; } .tag-item.is-lead { display: flex; flex-direction: column; min-height: 0; } .is-lead .tag-shots { height: 38svh; margin: 0 calc(var(--gutter) * -1); } .is-lead .tag-shots.is-bare { height: 72px; } .is-lead .tag-copy { padding-top: 18px; } .is-lead .tag-act { margin: 16px 0 24px; } }
</style>
