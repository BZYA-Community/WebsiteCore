<!-- What has happened to a project: updates people wrote and versions that were released, along one line. -->
<template>
  <section v-if="entries.length || canWrite" class="ptl">
    <header><h2>{{ t('timeline.title') }}</h2><SButton v-if="canWrite" variant="tinted" @click="storeMain.triggerCompose(true, { kind: 'update', project })"><template #icon><i-ph-plus-bold /></template>{{ t('timeline.write') }}</SButton></header>
    <p v-if="!entries.length" class="ptl-none">{{ t('timeline.empty') }}</p>
    <ol v-else>
      <li v-for="(entry, i) in entries" :key="entry.key" v-reveal :class="{ 'is-release': !entry.post }" :style="{ '--i': i % 5 }">
        <time class="num" :datetime="new Date(entry.on * 1000).toISOString()">{{ formatDate(entry.on) }}</time>
        <router-link v-if="entry.post" :to="{ name: 'post', query: { id: entry.post.id } }">
          <h3 v-if="entry.version" class="num">{{ entry.version }}</h3>
          <p>{{ entry.text }}</p>
          <span v-if="entry.images.length" class="ptl-shots"><SImage v-for="src in entry.images" :key="src" plain :src="src" :full="src" alt="" ratio="4 / 3" /></span>
          <span class="ptl-by"><SAvatar :src="entry.post.user.avatar" :name="entry.post.user.nickname" :size="26" />{{ entry.post.user.nickname }}<template v-if="entry.post.comment_count"> · {{ t('timeline.comments', entry.post.comment_count) }}</template></span>
        </router-link>
        <a v-else :href="entry.url" target="_blank" rel="noopener noreferrer"><h3 class="num">{{ entry.version }}</h3><span class="ptl-by"><i-ph-tag-bold />{{ t('timeline.released') }}<i-ph-arrow-up-right-bold /></span></a>
      </li>
    </ol>
    <SButton v-if="updates.length < total" variant="gray" size="lg" :loading="loading" @click="load(page + 1)">{{ t('timeline.more') }}</SButton>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { getProjectTimeline, type ProjectRelease } from '@/api/community';
import { panelOf } from '@/composables/usePanels';
import { useStoreMain } from '@/store/main';
import { formatDate } from '@/utils/formatTime';

const props = defineProps<{ project: { id: number; title: string }; canWrite: boolean }>();
const { t } = useI18n();
const storeMain = useStoreMain();
const updates = ref<Item.PostProps[]>([]);
const releases = ref<ProjectRelease[]>([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
async function load(next: number) {
  const id = props.project.id;
  loading.value = true;
  try {
    const res = await getProjectTimeline(id, next, 10);
    if (id !== props.project.id) return;
    updates.value = next > 1 ? [...updates.value, ...res.updates] : res.updates;
    if (next === 1) releases.value = res.releases;
    total.value = res.total;
    page.value = next;
  } catch { /* the page stands without its timeline */ } finally { loading.value = false; }
}
watch(() => props.project.id, () => { updates.value = []; releases.value = []; total.value = 0; void load(1); }, { immediate: true });

const small = import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', 'w_800,h_600');
const entries = computed(() => {
  const written = updates.value.map((post) => {
    const text = post.contents.filter((item) => [1, 2].includes(Number(item.type))).map((item) => item.content).join('\n').trim();
    return { key: `u${post.id}`, on: post.created_on, post, version: panelOf(post)?.version ?? '', url: '', text: text.length > 280 ? `${text.slice(0, 276)}…` : text, images: post.contents.filter((item) => Number(item.type) === 3).slice(0, 3).map((item) => item.content + small) };
  });
  const told = new Set(written.map((entry) => entry.version).filter(Boolean));
  // Releases older than the updates loaded so far wait for their place in the line.
  const floor = updates.value.length < total.value ? Math.min(...written.map((entry) => entry.on)) : 0;
  const shipped = releases.value.filter((item) => !told.has(item.tag) && item.published_on >= floor)
    .map((item) => ({ key: `r${item.tag}`, on: item.published_on, post: undefined, version: item.tag, url: item.url, text: '', images: [] as string[] }));
  return [...written, ...shipped].sort((a, b) => b.on - a.on);
});
</script>

<style>
.ptl { padding: clamp(40px, 6vw, 88px) 0 8px; } .ptl > header { display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; padding-bottom: 20px; border-bottom: 1px solid var(--label); } .ptl h2 { font: var(--text-title-1); } .ptl-none { padding: 22px 0; color: var(--label-2); }
.ptl ol { --at: clamp(140px, 22vw, 330px); position: relative; margin: 0; padding: 0; list-style: none; } .ptl ol::before { content: ''; position: absolute; top: 0; bottom: 0; left: var(--at); width: 3px; background: var(--accent); } .ptl li { display: grid; grid-template-columns: var(--at) minmax(0, 1fr); padding: 30px 0; } .ptl time { padding-top: 5px; color: var(--label-3); font: 500 1rem / 1.4 var(--font); }
.ptl li > a { position: relative; display: grid; justify-items: start; gap: 12px; max-width: 760px; padding-left: clamp(22px, 3vw, 44px); color: var(--label); } .ptl li > a::before { content: ''; position: absolute; top: 9px; left: -6px; width: 15px; height: 15px; border: 3px solid var(--label); border-radius: 50%; background: var(--surface); transition: background-color 260ms ease; } .ptl li > a:hover::before { background: var(--accent); } .ptl li.is-release > a::before { border-color: var(--accent-strong); }
.ptl h3 { font: 750 1.625rem / 1.2 var(--font-display); letter-spacing: -0.03em; overflow-wrap: anywhere; } .ptl li > a > p { font: 400 1.0625rem / 1.7 var(--font); white-space: pre-wrap; overflow-wrap: anywhere; } .ptl-by { display: inline-flex; align-items: center; gap: 8px; color: var(--label-3); font: 500 0.9375rem / 1.4 var(--font); } .ptl li > a:hover .ptl-by { color: var(--label); } .ptl-shots { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 3px; width: 100%; } .ptl-shots > :only-child { grid-column: span 2; } .ptl > .s-btn { margin-top: 12px; }
@media (max-width: 821px) { .ptl ol { --at: 6px; } .ptl li { display: block; padding: 22px 0 22px 6px; } .ptl time { display: block; padding: 0 0 8px 22px; font-size: 0.875rem; } .ptl li > a::before { top: -24px; } }
</style>
