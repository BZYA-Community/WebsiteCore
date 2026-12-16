<template>
  <SPage class="people-page" :title="nickname" back>
    <SSegmented class="people-tabs" :value="tabler" :options="tabs" :label="nickname" @update:value="(tab) => changeTab(tab as FollowTab)" />

    <div v-if="loading && !list.length" class="people" aria-busy="true"><div v-for="n in 6" :key="n" class="person"><SSkeleton circle :width="64" :height="64" /><span class="stack"><SSkeleton :width="140" :height="22" /><SSkeleton :width="96" /></span></div></div>
    <SEmpty v-else-if="failed && !list.length" :title="t('user.following.loadError')" :description="t('user.hero.loadErrorHint')"><template #action><SButton variant="tinted" @click="loadPage()">{{ t('common.retry') }}</SButton></template></SEmpty>
    <SEmpty v-else-if="!list.length" :title="t(tabler === 'follows' ? 'user.following.emptyFollowing' : 'user.following.emptyFollowers')" :description="isOwn ? t(tabler === 'follows' ? 'user.following.emptyFollowingHint' : 'user.following.emptyFollowersHint') : ''"><template #action><SButton variant="prominent" :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton></template></SEmpty>
    <template v-else>
      <TransitionGroup name="list" tag="div" class="people"><user-card v-for="contact in list" :key="contact.user_id" :contact="contact" @send-whisper="onSendWhisper" @update-following="(v) => (contact.is_following = v)" @unfollow-success="handleUnfollowSuccess(contact.user_id)" /></TransitionGroup>
      <SInfinite :loading="loading" :finished="page >= totalPage" :error="failed" :end-text="completeStr" @load="loadPage(failed ? page : page + 1)" />
    </template>
  </SPage>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import UserCard from '@/components/user-card.vue';
import { useChatJump } from '@/composables/useUserAction';
import { useStoreUser } from '@/store/user';
import { Api } from '@/utils/request';

type FollowTab = 'follows' | 'followings';
const route = useRoute();
const router = useRouter();
const { t } = useI18n();
const storeUser = useStoreUser();

const username = computed(() => (route.query.s as string) || storeUser.userInfo.username);
const isOwn = computed(() => username.value === storeUser.userInfo.username);
const nickname = computed(() => (route.query.n as string) || username.value || t('user.following.titleDefault'));
const tabler = ref<FollowTab>('follows');
const list = ref<Item.ContactItemProps[]>([]);
const page = ref(1);
const pageSize = 20;
const totalPage = ref(0);
const total = ref<number>();
const loading = ref(false);
const failed = ref(false);
let turn = 0;

const { goWhisper: onSendWhisper } = useChatJump();
const tabs = computed(() => [
  { value: 'follows', label: t('user.following.tabFollowing'), count: tabler.value === 'follows' ? total.value : undefined },
  { value: 'followings', label: t('user.following.tabFollowers'), count: tabler.value === 'followings' ? total.value : undefined },
]);
const completeStr = computed(() => t(tabler.value === 'follows' ? 'user.following.noMoreFollowing' : 'user.following.noMoreFollowers'));

async function loadPage(next = page.value) {
  const mine = ++turn;
  loading.value = true;
  failed.value = false;
  page.value = next;
  try {
    const query = { username: username.value, page: next, page_size: pageSize };
    const res = await (tabler.value === 'follows' ? Api.v1.user.get.follows(query) : Api.v1.user.get.followings(query));
    if (mine !== turn) return;
    const rows = res.list || [];
    const known = new Set(list.value.map((contact) => contact.user_id));
    list.value = list.value.concat(rows.filter((contact) => !known.has(contact.user_id)));
    total.value = res.pager.total_rows;
    totalPage.value = Math.ceil(res.pager.total_rows / pageSize);
  } catch {
    if (mine === turn) failed.value = true;
  } finally {
    if (mine === turn) loading.value = false;
  }
}

/** The tab lives in the address, so going back from a profile returns to the same list. */
const changeTab = (tab: FollowTab) => { void router.replace({ query: { ...route.query, t: tab } }); };

const handleUnfollowSuccess = (userId: number) => {
  // Only one's own "following" list loses the person.
  if (tabler.value !== 'follows' || !isOwn.value) return;
  list.value = list.value.filter((contact) => contact.user_id !== userId);
  if (total.value) total.value--;
  // The list moved up by one on the server: fetch the last page again for the person who slid into it.
  void loadPage(page.value);
};

watch(() => [route.query.s, route.query.t], () => {
  if (route.name !== 'following') return;
  tabler.value = route.query.t === 'followings' ? 'followings' : 'follows';
  list.value = [];
  totalPage.value = 0;
  total.value = undefined;
  void loadPage(1);
}, { immediate: true });
</script>

<style>
.people-page { overflow-x: clip; } .people-tabs.s-seg { display: flex; border-bottom: 1px solid var(--label); } .people-tabs.s-seg button { min-height: 56px; font: 650 1.1875rem / 1.2 var(--font-display); letter-spacing: -0.015em; }
.people { position: relative; } .people .list-leave-active { right: 0; left: 0; }
</style>
