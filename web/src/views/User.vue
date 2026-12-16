<template>
  <SPage class="me-page" :class="{ 'is-sunk': sunk }" back>
    <template #toolbar>
      <profile-bar :user="user" :show="sunk && profileAvailable">
        <SButton v-if="canFollow" :variant="user.is_following ? 'gray' : 'prominent'" @click="handleFollowUser">{{ user.is_following ? t('user.followed') : t('user.userPage.follow') }}</SButton>
      </profile-bar>
    </template>

    <profile-hero v-if="userLoading || profileAvailable" :user="user" :loading="userLoading" @sunk="sunk = $event">
      <SButton v-if="canFollow" size="lg" :variant="user.is_following ? 'gray' : 'prominent'" :aria-pressed="user.is_following" @click="handleFollowUser"><i-ph-check-bold v-if="user.is_following" /><i-ph-plus-bold v-else />{{ user.is_following ? t('user.followed') : t('user.userPage.follow') }}</SButton>
      <SButton v-if="!isSelf && userInfo.id > 0 && canWhisperUser()" size="lg" @click="goWhisper(user)"><i-ph-paper-plane-tilt-bold />{{ t('user.userPage.actionWhisperLabel') }}</SButton>
      <SButton v-if="isSelf" size="lg" :to="{ name: 'setting' }"><i-ph-gear-six-bold />{{ t('user.userPage.actionSetting') }}</SButton>
      <public-ui-copy :key="user.id" :username="user.username" />
      <SMenu v-if="manageOptions.length" :options="manageOptions" @select="banUser"><SButton icon size="lg" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
    </profile-hero>

    <profile-feed v-if="profileAvailable && !userLoading" :key="visit" ref="feedEl" v-model:tab="tab" :user="user" :own="isSelf" :github="!!user.github_linked" :page="startPage" @follow="onPostFollow" />
    <SEmpty v-else-if="!userLoading" :title="t('user.userPage.unavailable')" :description="t('user.hero.unavailableHint')"><template #action><SButton variant="tinted" @click="loadUser(true)">{{ t('common.retry') }}</SButton><SButton variant="gray" :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton></template></SEmpty>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';
import Prohibit from '~icons/ph/prohibit';
import LockOpen from '~icons/ph/lock-simple-open';
import ProfileBar from '@/components/profile/profile-bar.vue';
import ProfileFeed from '@/components/profile/profile-feed.vue';
import ProfileHero from '@/components/profile/profile-hero.vue';
import { activityTabs, type ProfileTab } from '@/components/profile/tabs';
import { useNavigation } from '@/composables/useNavigation';
import UserAction, { canWhisperUser, useChatJump } from '@/composables/useUserAction';
import { useStoreUser } from '@/store/user';
import { useDialog, type MenuOption } from '@/ui';
import { Api } from '@/utils/request';

const { t } = useI18n();
const dialog = useDialog();
const route = useRoute();
const storeUser = useStoreUser();
const { userInfo, userLogined } = storeToRefs(storeUser);
const { goWhisper } = useChatJump();
const { triggerAuth } = useNavigation();

const emptyProfile: Item.UserInfo = {
  id: 0, avatar: '', username: '', nickname: '', is_operator: false, is_following: false,
  created_on: 0, follows: 0, followings: 0, tweets_count: 0, status: 1, github_linked: false,
};
const user = reactive<Item.UserInfo>({ ...emptyProfile });
const userLoading = ref(true);
const sunk = ref(false);
const profileAvailable = computed(() => user.id > 0 && user.status !== 2);
const isSelf = computed(() => userInfo.value.id > 0 && userInfo.value.username === user.username);
// Guests see the button too; it opens sign-in. Members without the permission do not.
const canFollow = computed(() => !isSelf.value && (!userLogined.value || storeUser.hasPermission('community.interact')));
const username = computed(() => typeof route.query.s === 'string' ? route.query.s : '');
const requestedView = computed(() => activityTabs.find((type) => type === route.query.view));

const tab = ref<ProfileTab>('post');
const startPage = ref(1);
const visit = ref(0);
const feedEl = ref<InstanceType<typeof ProfileFeed> | null>(null);

let profileRequestId = 0;
/** `initial` starts the page over; otherwise the figures are refreshed in place. */
async function loadUser(initial = false) {
  const current = ++profileRequestId;
  if (initial) {
    userLoading.value = true;
    Object.assign(user, emptyProfile, { identity: undefined });
    tab.value = requestedView.value || 'post';
    const page = Number(route.query.p);
    startPage.value = Number.isSafeInteger(page) && page > 0 ? page : 1;
    window.scrollTo(0, 0);
  }
  try {
    const result = username.value ? await Api.v1.user.get.profile({ username: username.value }) : undefined;
    if (current !== profileRequestId) return;
    Object.assign(user, emptyProfile, { identity: undefined });
    if (!result?.id || result.status === 2) return;
    Object.assign(user, result);
    if (!user.github_linked) { if (tab.value === 'github') tab.value = 'post'; }
    else if (initial && route.query.tab !== 'activity' && !requestedView.value && !route.query.p) tab.value = 'github';
  } catch {
    // A failed refresh keeps the profile that is already on screen.
    if (current === profileRequestId && initial) Object.assign(user, emptyProfile, { identity: undefined });
  } finally {
    if (current === profileRequestId) {
      if (initial) visit.value++;
      userLoading.value = false;
    }
  }
}

function applyFollow(isFollowing: boolean) {
  if (user.is_following !== isFollowing) user.followings = Math.max(0, user.followings + (isFollowing ? 1 : -1));
  user.is_following = isFollowing;
}
function onPostFollow(userId: number, isFollowing: boolean) {
  if (userId === user.id) applyFollow(isFollowing);
}
const handleFollowUser = () => {
  if (!userLogined.value) { triggerAuth('signin'); return; }
  const id = user.id;
  UserAction.followAction(dialog, user.id, user.username, user.is_following)
    .then((isFollowing) => {
      if (user.id !== id) return;
      applyFollow(isFollowing);
      feedEl.value?.setFollowing(id, isFollowing);
      void loadUser();
    })
    .catch((err) => {
      console.log(err);
    });
};

const manageOptions = computed<MenuOption[]>(() => {
  if (isSelf.value || !storeUser.hasPermission('user.manage') || (user.is_operator && !userInfo.value.is_operator)) return [];
  return [user.status === 1
    ? { label: t('user.userPage.actionBan'), key: 'banned', icon: Prohibit, danger: true }
    : { label: t('user.userPage.actionUnban'), key: 'deblocking', icon: LockOpen }];
});
const banUser = () => {
  const { id, status } = user;
  dialog.warning({
    title: t('user.userPage.dialogWarningTitle'),
    content: status === 1 ? t('user.userPage.dialogBanContent') : t('user.userPage.dialogUnbanContent'),
    positiveText: status === 1 ? t('user.userPage.actionBan') : t('user.userPage.actionUnban'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => Api.v1.admin.post.user.status({ id, status: status === 1 ? 2 : 1 })
      .then((_res) => {
        window.$message.success(t(status === 1 ? 'user.userPage.banSuccess' : 'user.userPage.unbanSuccess'));
        if (user.id === id) void loadUser();
      })
      .catch((err) => {
        console.log(err);
      }),
  });
};

onBeforeUnmount(() => { profileRequestId++; });
watch(
  () => [username.value, route.query.tab, route.query.view, route.query.p],
  () => { if (route.name === 'user') void loadUser(true); },
  { immediate: true },
);
</script>
