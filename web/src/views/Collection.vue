<template>
  <SPage class="saved-page" :title="t('user.collection.title')">
    <SSegmented v-if="projectsEnabled" class="saved-tabs" :value="activeTab" :options="tabs" :label="t('user.collection.title')" @update:value="(tab) => changeTab(String(tab))" />

    <template v-if="activeTab === 'posts'">
      <post-skeleton v-if="postLoading && !postList.length" :num="6" />
      <SEmpty v-else-if="postLoadFailed" :title="t('user.collection.loadError')" :description="t('user.hero.loadErrorHint')"><template #action><SButton variant="tinted" @click="loadPosts">{{ t('common.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!postList.length" :title="t('user.collection.postEmpty')" :description="t('user.collection.postEmptyHint')"><template #action><SButton variant="prominent" :to="{ name: 'home' }">{{ t('user.collection.browsePosts') }}</SButton></template></SEmpty>
      <template v-else>
        <feed-masonry v-slot="{ post }" :posts="postList" :max-columns="3"><post-item :post="post" :is-owner="userInfo.id === post.user_id" :is-mobile="!desktopModelShow" add-follow-action @send-whisper="onSendWhisper" @post-follow-action="postFollowAction" /></feed-masonry>
        <SInfinite :loading="postLoading" :finished="postNoMore" :error="postMoreFailed" :end-text="t('user.collection.noMore')" @load="nextPostPage" />
      </template>
    </template>

    <template v-else>
      <div v-if="projectLoading && !projectList.length" class="saved-projects" aria-busy="true"><div v-for="n in 6" :key="n" class="stack"><SSkeleton :height="260" /><SSkeleton width="55%" :height="26" /><SSkeleton width="80%" /></div></div>
      <SEmpty v-else-if="projectLoadFailed" :title="t('project.loadFailed')" :description="t('user.hero.loadErrorHint')"><template #action><SButton variant="tinted" @click="loadProjects">{{ t('common.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!projectList.length" :title="t('user.collection.projectEmpty')" :description="t('user.collection.projectEmptyHint')"><template #action><SButton variant="prominent" :to="{ name: 'projects' }">{{ t('user.collection.browseProjects') }}</SButton></template></SEmpty>
      <template v-else>
        <div class="saved-projects" :class="{ 'is-stale': projectLoading }"><project-card v-for="project in projectList" :key="project.id" :project="project" /></div>
        <SPagination v-if="projectTotal > projectPageSize" :page="projectPage" :page-size="projectPageSize" :item-count="projectTotal" @update:page="changeProjectPage" />
      </template>
    </template>
  </SPage>
</template>

<script setup lang="ts">
import { getProjects } from '@/api/project';
import type { ProjectItem } from '@/api/project';
import ProjectCard from '@/components/project-card.vue';
import { useChatJump } from '@/composables/useUserAction';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { Api } from '@/utils/request';
import { storeToRefs } from 'pinia';
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

type CollectionTab = 'posts' | 'projects';

const { t } = useI18n();
const tabs = computed(() => [
  { value: 'posts', label: t('user.collection.tabPosts'), count: postTotal.value },
  { value: 'projects', label: t('user.collection.tabProjects'), count: projectsLoaded.value ? projectTotal.value : undefined },
]);
const route = useRoute();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const storeProfile = useStoreProfile();
const { desktopModelShow } = storeToRefs(storeMain);
const { userInfo } = storeToRefs(storeUser);
const { profile } = storeToRefs(storeProfile);
const projectsEnabled = computed(() => profile.value.projectsEnabled);
const activeTab = ref<CollectionTab>(
  route.query.tab === 'projects' && projectsEnabled.value ? 'projects' : 'posts',
);

const postList = ref<Item.PostProps[]>([]);
const postLoading = ref(false);
const postLoadFailed = ref(false);
const postMoreFailed = ref(false);
const postNoMore = ref(false);
const postPage = ref(Math.max(1, Number(route.query.p) || 1));
const postPageSize = 20;
const postTotalPage = ref(0);
const postTotal = ref<number>();
const postsLoaded = ref(false);
let postRequestRevision = 0;

const projectList = ref<ProjectItem[]>([]);
const projectLoading = ref(false);
const projectLoadFailed = ref(false);
const projectPage = ref(1);
const projectPageSize = 12;
const projectTotal = ref(0);
const projectsLoaded = ref(false);
let projectRequestRevision = 0;

const { goWhisper: onSendWhisper } = useChatJump();

function postFollowAction(userId: number, isFollowing: boolean) {
  for (const post of postList.value) {
    if (post.user_id === userId) post.user.is_following = isFollowing;
  }
}

async function loadPosts() {
  if (postLoading.value) return;
  const revision = ++postRequestRevision;
  postLoading.value = true;
  postLoadFailed.value = false;
  postMoreFailed.value = false;
  try {
    const result = await Api.v1.user.get.collections({
      page: postPage.value,
      page_size: postPageSize,
    });
    if (revision !== postRequestRevision) return;
    postsLoaded.value = true;
    const rows = result.list || [];
    const known = new Set(postPage.value > 1 ? postList.value.map((post) => post.id) : []);
    postList.value = postPage.value > 1
      ? postList.value.concat(rows.filter((post) => !known.has(post.id)))
      : rows;
    postTotal.value = result.pager.total_rows;
    postTotalPage.value = Math.ceil(result.pager.total_rows / postPageSize);
    postNoMore.value = rows.length === 0 || postPage.value >= postTotalPage.value;
    if (postPage.value === 1) window.scrollTo(0, 0);
  } catch {
    if (revision === postRequestRevision) {
      // Without posts on screen there is nothing to add to: the whole tab failed.
      if (postPage.value > 1 && postList.value.length) {
        postPage.value--;
        postMoreFailed.value = true;
      } else postLoadFailed.value = true;
    }
  } finally {
    if (revision === postRequestRevision) postLoading.value = false;
  }
}

function nextPostPage() {
  if (postLoading.value) return;
  if (postPage.value < postTotalPage.value || postTotalPage.value === 0) {
    postNoMore.value = false;
    postPage.value++;
    void loadPosts();
  } else {
    postNoMore.value = true;
  }
}

async function loadProjects() {
  if (!projectsEnabled.value) return;
  const revision = ++projectRequestRevision;
  const requestedPage = projectPage.value;
  projectLoading.value = true;
  projectLoadFailed.value = false;
  try {
    const result = await getProjects({
      followed: true,
      page: projectPage.value,
      page_size: projectPageSize,
    });
    if (revision !== projectRequestRevision) return;
    const lastPage = Math.max(1, Math.ceil(result.pager.total_rows / projectPageSize));
    if (requestedPage > lastPage) {
      projectPage.value = lastPage;
      void loadProjects();
      return;
    }
    projectsLoaded.value = true;
    projectList.value = result.list || [];
    projectTotal.value = result.pager.total_rows;
  } catch {
    if (revision === projectRequestRevision) projectLoadFailed.value = true;
  } finally {
    if (revision === projectRequestRevision) projectLoading.value = false;
  }
}

function changeProjectPage(page: number) {
  projectPage.value = page;
  void loadProjects();
  window.scrollTo({ top: 0, behavior: 'smooth' });
}

function changeTab(value: string) {
  if (value !== 'posts' && value !== 'projects') return;
  if (value === 'projects' && !projectsEnabled.value) return;
  activeTab.value = value;
  void router.replace({
    query: {
      ...route.query,
      tab: value === 'projects' ? 'projects' : undefined,
      p: undefined,
    },
  });
  if (value === 'projects' && !projectsLoaded.value) void loadProjects();
  if (value === 'posts' && !postsLoaded.value) void loadPosts();
}

watch(projectsEnabled, (enabled) => {
  if (!enabled && activeTab.value === 'projects') changeTab('posts');
});

onMounted(() => {
  if (activeTab.value === 'projects') void loadProjects();
  else void loadPosts();
});
</script>

<style>
.saved-page { overflow-x: clip; } .saved-tabs.s-seg { display: flex; margin-bottom: 30px; border-bottom: 1px solid var(--label); } .saved-tabs.s-seg button { min-height: 56px; font: 650 1.1875rem / 1.2 var(--font-display); letter-spacing: -0.015em; }
.saved-projects { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 380px), 1fr)); gap: clamp(40px, 4vw, 64px) clamp(28px, 3vw, 52px); align-items: start; transition: opacity 200ms ease; } .saved-projects.is-stale { opacity: 0.45; }
</style>
