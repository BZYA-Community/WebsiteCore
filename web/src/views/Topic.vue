<!-- Topics: the busiest one opens the page with its own photographs, the rest follow as a list. -->
<template>
  <SPage class="topic-page" :title="t('post.topic.title')" :large="false">
    <tag-item v-if="lead" :key="lead.id" lead :tag="lead" :show-action="canFollow" @update="(patch) => lead && updateTag(lead, patch)" />
    <SSegmented class="topic-tabs" :value="tagType" :options="tabs" :label="t('post.topic.title')" @update:value="(tab) => changeTab(tab as TopicTab)" />

    <div class="topic-list" :class="{ 'is-stale': loading && tags.length }" :aria-busy="loading || undefined">
      <template v-if="loading && !tags.length"><div v-for="n in 6" :key="n" class="topic-wait"><SSkeleton :width="112" :height="84" /><span class="stack"><SSkeleton :width="120" :height="24" /><SSkeleton :width="72" /></span></div></template>
      <SEmpty v-else-if="failed" :title="t('post.home.loadError')" :description="t('home.loadFailed')"><template #action><SButton variant="tinted" @click="loadTags">{{ t('common.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!shown.length" :title="t(`post.topic.empty.${tagType}`)" :description="t(tagType === 'pin' && !storeUser.hasPermission('content.manage') ? 'post.topic.pinLocked' : `post.topic.emptyHint.${tagType}`)"><template #action><SButton v-if="personal" variant="prominent" @click="changeTab(tagType === 'pin' ? 'follow' : 'hot')">{{ t(tagType === 'pin' ? 'post.topic.seeFollowed' : 'post.topic.seeHot') }}</SButton><SButton v-else variant="prominent" :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton></template></SEmpty>
      <TransitionGroup v-else :key="tagType" name="topic" tag="div" class="topic-rows">
        <tag-item v-for="tag in rows" :key="tag.id" :tag="tag" :show-action="canFollow" @update="(patch) => updateTag(tag, patch)" />
      </TransitionGroup>
    </div>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { getTags } from '@/api/post';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';

type TopicTab = 'hot' | 'new' | 'follow' | 'pin';
const { t } = useI18n();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const { userLogined } = storeToRefs(storeUser);

const tags = ref<Item.TagProps[]>([]);
const tagType = ref<TopicTab>('hot');
const loading = ref(true);
const failed = ref(false);
const personal = computed(() => tagType.value === 'follow' || tagType.value === 'pin');
// Guests see the button too; it opens sign-in. Members without the permission do not.
const canFollow = computed(() => !userLogined.value || storeUser.hasPermission('community.interact'));
const tabs = computed(() => [
  { value: 'hot', label: t('post.topic.tabHot') },
  { value: 'new', label: t('post.topic.tabNew') },
  ...(userLogined.value ? [{ value: 'follow', label: t('post.topic.tabFollow') }, { value: 'pin', label: t('post.topic.tabPin') }] : []),
]);

let turn = 0;
const loadTags = () => {
  const mine = ++turn;
  const type = tagType.value;
  loading.value = true;
  failed.value = false;
  getTags({ type, num: 50 })
    .then((res) => {
      if (mine !== turn) return;
      tags.value = res.topics ?? [];
      if (type === 'hot') lead.value = [...tags.value].sort((a, b) => b.quote_num - a.quote_num)[0];
      loading.value = false;
    })
    .catch((err) => {
      if (mine !== turn) return;
      tags.value = [];
      failed.value = true;
      loading.value = false;
      console.log(err);
    });
};
const changeTab = (tab: TopicTab) => {
  tagType.value = tab;
  loadTags();
};

/* Home lists followed topics too; tell it once, when leaving, instead of on every tap. */
let changed = false;
function updateTag(tag: Item.TagProps, patch: Partial<Item.TagProps>) {
  Object.assign(tag, patch);
  // The same topic may be on screen twice, once as the opening.
  for (const other of [lead.value, ...tags.value]) if (other && other.id === tag.id) Object.assign(other, patch);
  changed = true;
}
onBeforeUnmount(() => { if (changed) storeMain.doRefreshTopicFollow(); });

/* ---------- list ---------- */
// The busiest topic opens the page and stays there while the tabs change the list below.
const lead = ref<Item.TagProps>();
// Unfollowing on a personal tab takes the topic off the list at once.
const shown = computed(() => {
  const list = tags.value.filter((tag) => !personal.value || loading.value || (tag.is_following === 1 && (tagType.value === 'follow' || tag.is_pin === 1)));
  return tagType.value === 'new' ? list : [...list].sort((a, b) => b.quote_num - a.quote_num);
});
const rows = computed(() => (tagType.value === 'hot' ? shown.value.filter((tag) => tag.id !== lead.value?.id) : shown.value));
onMounted(loadTags);
</script>

<style>
.topic-page { overflow-x: clip; } .topic-tabs.s-seg { display: flex; margin-top: 22px; border-bottom: 1px solid var(--label); } .topic-tabs.s-seg button { min-height: 56px; font: 650 1.1875rem / 1.2 var(--font-display); letter-spacing: -0.015em; }
.topic-list { transition: opacity 200ms ease; } .topic-list.is-stale { opacity: 0.45; } .topic-wait { display: flex; align-items: center; gap: 28px; padding: 14px 0; border-bottom: 1px solid var(--line); } .topic-rows { position: relative; }
.topic-move { transition: transform 620ms var(--ease-out); } .topic-leave-active { position: absolute !important; right: 0; left: 0; transition: opacity 160ms ease; } .topic-leave-to { opacity: 0; }
</style>
