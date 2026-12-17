<!-- One person in a list, with a few of their latest photographs. -->
<template>
  <article ref="root" class="person">
    <SAvatar :src="contact.avatar" :name="contact.nickname" :size="64" />
    <div class="person-copy">
      <h2><router-link class="person-link" :to="{ name: 'user', query: { s: contact.username } }">{{ contact.nickname }}</router-link></h2>
      <p class="person-handle"><span class="truncate">@{{ contact.username }}</span><STag v-if="showIdentityBadge(contact.identity)" :tone="tone">{{ identityLabel(contact.identity) }}</STag></p>
      <p class="person-meta num"><span>UID {{ contact.user_id }}</span><span>{{ t('user.userPage.joinedDate', { date: formatDate(contact.created_on) }) }}</span></p>
    </div>
    <div class="person-shots" aria-hidden="true"><SImage v-for="photo in photos" :key="photo.src" :src="photo.src" plain /></div>
    <div v-if="!isSelf" class="person-acts">
      <SButton v-if="canWhisperUser()" icon variant="plain" :aria-label="t('user.actionWhisper', { username: contact.username })" @click="whisper"><i-ph-paper-plane-tilt-bold /></SButton>
      <SButton v-if="storeUser.hasPermission('community.interact')" :variant="contact.is_following ? 'gray' : 'tinted'" :aria-label="t(contact.is_following ? 'user.actionUnfollow' : 'user.actionFollow', { username: contact.username })" @click="handleFollowUser">{{ contact.is_following ? t('user.followed') : t('user.followAction') }}</SButton>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { photosOf, whenSeen, type Photo } from '@/composables/usePhotos';
import UserAction, { canWhisperUser } from '@/composables/useUserAction';
import { useStoreUser } from '@/store/user';
import { useDialog, type Tone } from '@/ui';
import { formatDate } from '@/utils/formatTime';
import { Api } from '@/utils/request';
import { identityLabel, identityTagType, showIdentityBadge } from '@/utils/identity';

const { t } = useI18n();
const dialog = useDialog();
const storeUser = useStoreUser();
const props = defineProps<{ contact: Item.ContactItemProps }>();
const emit = defineEmits<{
  (e: 'send-whisper', user: Item.UserInfo): void;
  (e: 'unfollow-success'): void;
  (e: 'update-following', value: boolean): void;
}>();

const isSelf = computed(() => storeUser.userInfo.id === props.contact.user_id);
const tone = computed<Tone>(() => ({ error: 'red', warning: 'orange', success: 'neutral', info: 'neutral', default: 'neutral' } as const)[identityTagType(props.contact.identity)]);

/* What they have been photographing lately. There is no room for it on a phone. */
const root = ref<HTMLElement | null>(null);
const photos = ref<Photo[]>([]);
whenSeen(root, async () => {
  if (window.innerWidth < 822) return;
  try {
    const res = await Api.v1.user.get.posts({ username: props.contact.username, style: 'post', page: 1, page_size: 8 });
    photos.value = await photosOf(res.list, 3, 400);
  } catch { /* The row stands without pictures. */ }
});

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
const whisper = () => emit('send-whisper', {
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
});
</script>

<style>
.person { position: relative; display: grid; grid-template-columns: auto minmax(0, 1fr) auto 168px; align-items: center; gap: clamp(16px, 1.8vw, 26px); min-height: 118px; padding: 14px 0; border-bottom: 1px solid var(--line); isolation: isolate; }
/* The water under the row reaches both edges of the window. */
.person::before { content: ''; position: absolute; z-index: -1; inset: 0 calc(50% - 50vw) -1px; background: var(--accent); transform: scaleY(0); transform-origin: 50% 100%; transition: transform 560ms var(--ease-out); pointer-events: none; }
.person-copy { min-width: 0; } .person h2 { font: 700 1.375rem / 1.3 var(--font-display); letter-spacing: -0.02em; } .person-link { display: block; overflow: hidden; color: var(--label); text-overflow: ellipsis; white-space: nowrap; } .person-link::after { content: ''; position: absolute; inset: 0; } .person-link:focus-visible { outline: none; } .person:has(.person-link:focus-visible) { box-shadow: 0 2px 0 var(--label); }
.person-handle, .person-meta { display: flex; align-items: center; gap: 2px 12px; min-width: 0; font: 500 0.9375rem / 1.55 var(--font); } .person-handle .s-tag { flex: none; } .person-meta { color: var(--label-3); font: var(--text-subhead); }
.person-shots { display: flex; gap: 3px; height: 90px; } .person-shots .s-image { width: 120px; height: 100%; }
.person-acts { position: relative; z-index: 1; display: flex; align-items: center; justify-content: flex-end; gap: 6px; } .person-acts .s-btn.is-icon { font-size: 21px; } .person-acts .s-btn.is-gray { background: var(--surface); }
@media (hover: hover) { .person:hover::before { transform: none; } .person:hover .person-meta { color: var(--label); } .person:hover .s-tag { background: var(--surface); } .person:hover .s-btn.is-tinted { color: #fff; background: linear-gradient(#fff, #fff) 0 100% / 100% 0% no-repeat var(--label); } .person:hover .s-btn.is-tinted:hover { color: var(--label); background-size: 100% 100%; } }
@media (max-width: 1100px) { .person { grid-template-columns: auto minmax(0, 1fr) auto auto; } .person-shots .s-image:nth-child(n + 2) { display: none; } }
@media (max-width: 821px) { .person { grid-template-columns: auto minmax(0, 1fr) auto; gap: 14px; min-height: 0; } .person .s-avatar { --size: 52px !important; } .person h2 { font-size: 1.1875rem; } .person-shots, .person-meta { display: none; } }
</style>
