<template>
  <SPage v-if="userInfo.id > 0" class="me-page" :class="{ 'is-sunk': sunk }">
    <div class="s-topbar"><profile-bar :user="userInfo" :show="sunk"><SButton icon :aria-label="t('user.userPage.actionSetting')" :to="{ name: 'setting' }"><i-ph-gear-six-bold /></SButton></profile-bar></div>
    <profile-hero :user="userInfo" @sunk="sunk = $event">
      <SButton v-if="storeUser.hasPermission('post.create')" size="lg" variant="prominent" @click="openCompose"><i-ph-plus-bold />{{ t('home.compose') }}</SButton>
      <SButton size="lg" :to="{ name: 'setting' }"><i-ph-gear-six-bold />{{ t('user.userPage.actionSetting') }}</SButton>
    </profile-hero>
    <profile-feed :key="visit" v-model:tab="tab" :user="userInfo" :page="+(route.query.p as string) || 1" own />
  </SPage>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';
import ProfileBar from '@/components/profile/profile-bar.vue';
import ProfileFeed from '@/components/profile/profile-feed.vue';
import ProfileHero from '@/components/profile/profile-hero.vue';
import { activityTabs, type ProfileTab } from '@/components/profile/tabs';
import { useNavigation } from '@/composables/useNavigation';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';

const { t } = useI18n();
const route = useRoute();
const storeUser = useStoreUser();
const { refresh } = storeToRefs(useStoreMain());
const { userInfo } = storeToRefs(storeUser);
const { openCompose } = useNavigation();

const sunk = ref(false);
const tab = ref<ProfileTab>(activityTabs.find((type) => type === route.query.view) || 'post');
// A new post or another page number starts the lists over; the chosen tab stays.
const visit = ref(0);
watch([refresh, () => route.query.p], () => { if (route.name === 'profile') visit.value++; });
</script>
