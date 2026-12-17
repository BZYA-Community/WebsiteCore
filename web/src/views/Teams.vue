<!-- Calls for teammates. The plane says what this is; below it every call is one line of a directory. -->
<template>
  <SPage class="teams" :title="t('teams.title')" :large="false">
    <section class="teams-open" data-plane="solid">
      <h1 class="lift"><span>{{ t('teams.title') }}</span></h1>
      <p>{{ t('teams.lead') }}</p>
      <SButton variant="prominent" size="lg" @click="start"><template #icon><i-ph-plus-bold /></template>{{ t('teams.start') }}</SButton>
      <b v-if="openCount" class="teams-count num" aria-hidden="true">{{ openCount }}</b>
    </section>
    <div class="teams-sheet" data-plane-cover>
      <SSegmented class="teams-tabs" :value="state" :options="tabs" :label="t('teams.title')" @update:value="(next) => change(next as TeamTab)" />
      <div v-if="loading && !list.length" class="teams-wait" aria-hidden="true"><i v-for="n in 4" :key="n" /></div>
      <SEmpty v-else-if="failed && !list.length" :title="t('home.loadFailed')"><template #action><SButton variant="tinted" @click="load(1)">{{ t('common.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!list.length" :title="t(`teams.empty.${state}`)" :description="t('teams.emptyHint')"><template #action><SButton variant="tinted" @click="start">{{ t('teams.start') }}</SButton></template></SEmpty>
      <ol v-else class="teams-list">
        <li v-for="(row, i) in rows" :key="row.post.id" v-reveal :style="{ '--i': i % 6 }">
          <router-link :to="{ name: 'post', query: { id: row.post.id } }">
            <h2>{{ row.title }}</h2>
            <ul><li v-for="(role, n) in row.spec.roles" :key="n" :class="{ 'is-taken': taken(row.post.id, n) >= role.seats }">{{ role.name }}<span class="num">{{ taken(row.post.id, n) }}/{{ role.seats }}</span></li></ul>
            <p><SAvatar :src="row.post.user.avatar" :name="row.post.user.nickname" :size="30" /><span><b class="truncate">{{ row.post.user.nickname }}</b><small>{{ row.when }}</small></span></p>
            <i-ph-arrow-right-bold class="teams-go" aria-hidden="true" />
          </router-link>
        </li>
      </ol>
      <SInfinite v-if="list.length" :loading="loading" :finished="list.length >= total" :error="failed" quiet @load="load(failed ? page : page + 1)" />
    </div>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { getPanelPosts } from '@/api/community';
import { keepStates, panelOf, panelStates } from '@/composables/usePanels';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { formatDate, formatPrettyDate } from '@/utils/formatTime';

type TeamTab = 'open' | 'closed';
const { t } = useI18n();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const state = ref<TeamTab>('open');
const tabs = computed(() => [{ value: 'open', label: t('teams.tab.open') }, { value: 'closed', label: t('teams.tab.closed') }]);
const list = ref<Item.PostProps[]>([]);
const total = ref(0);
const openCount = ref(0);
const page = ref(1);
const loading = ref(true);
const failed = ref(false);
const pageSize = 20;
let turn = 0;

async function load(next: number) {
  const mine = ++turn;
  loading.value = true;
  failed.value = false;
  page.value = next;
  try {
    const res = await getPanelPosts({ kind: 'team', state: state.value, page: next, page_size: pageSize });
    if (mine !== turn) return;
    keepStates(res.states);
    const known = new Set(next > 1 ? list.value.map((post) => post.id) : []);
    list.value = next > 1 ? [...list.value, ...res.items.filter((post) => !known.has(post.id))] : res.items;
    total.value = res.total;
    if (state.value === 'open') openCount.value = res.total;
  } catch { if (mine === turn) failed.value = true; } finally { if (mine === turn) loading.value = false; }
}
function change(next: TeamTab) { state.value = next; list.value = []; void load(1); }

/** The call in one breath: its first sentence, without the topics. */
const titleOf = (post: Item.PostProps) => {
  const text = post.contents.filter((item) => [1, 2].includes(Number(item.type))).map((item) => item.content).join(' ').replace(/[#＃][^\s#＃]+/g, '').replace(/\s+/g, ' ').trim();
  const first = /^.{6,}?[。！？!?]/.exec(text)?.[0] ?? text;
  return first.length > 60 ? `${first.slice(0, 58)}…` : first || post.user.nickname;
};
const rows = computed(() => list.value.flatMap((post) => {
  const spec = panelOf(post);
  if (!spec) return [];
  return [{ post, spec, title: titleOf(post), when: spec.closes_on && state.value === 'open' ? t('panel.until', { date: formatDate(spec.closes_on) }) : formatPrettyDate(post.created_on) }];
}));
const taken = (id: number, role: number) => (panelStates.get(id)?.members ?? []).filter((member) => member.role === role).length;

function start() {
  if (!storeUser.userLogined) { storeMain.triggerAuthKey('signin'); storeMain.triggerAuth(true); return; }
  storeMain.triggerCompose(true, { kind: 'team' });
}
onMounted(() => load(1));
watch(() => [storeMain.refresh, storeUser.userInfo.id], () => load(1));
</script>

<style>
.teams.s-page { padding-bottom: 72px; } .teams-open { position: relative; display: grid; align-content: end; justify-items: start; gap: 18px; min-height: clamp(380px, 62svh, 620px); margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + 40px) calc(50vw - 50%) clamp(28px, 4vw, 56px); overflow: clip; background: var(--accent); } .teams-open h1 { position: relative; font: 800 clamp(4rem, 15vw, 14rem) / 0.94 var(--font-display); letter-spacing: -0.06em; } .teams-open p { position: relative; max-width: 24em; font: 500 clamp(1.125rem, 1rem + 0.5vw, 1.5rem) / 1.5 var(--font); } .teams-open .s-btn { position: relative; background-image: linear-gradient(#fff, #fff); }
/* How many are looking right now, half under the waterline. */
.teams-count { position: absolute; right: max(var(--gutter), calc(50vw - var(--content-max) / 2)); bottom: -0.2em; color: var(--accent-strong); font: 800 clamp(9rem, 30vw, 30rem) / 0.8 var(--font-display); letter-spacing: -0.07em; pointer-events: none; }
.teams-sheet { position: relative; background: var(--surface); } .teams-tabs.s-seg { display: flex; padding-top: 14px; } .teams-tabs.s-seg button { min-height: 56px; font: 650 1.1875rem / 1.2 var(--font-display); }
.teams-list, .teams-list ul { margin: 0; padding: 0; list-style: none; } .teams-list { border-top: 1px solid var(--label); } .teams-list > li { border-bottom: 1px solid var(--line); } .teams-list > li > a { position: relative; display: grid; grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr) 210px 32px; align-items: center; gap: 12px clamp(20px, 4vw, 64px); padding: clamp(22px, 2.6vw, 36px) 0; color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 520ms var(--tide), padding 520ms var(--tide); }
.teams-list h2 { font: 700 clamp(1.375rem, 1.1rem + 1vw, 2rem) / 1.28 var(--font-display); letter-spacing: -0.03em; text-wrap: pretty; overflow-wrap: anywhere; } .teams-list ul { display: flex; flex-wrap: wrap; gap: 4px 18px; } .teams-list ul li { font: 600 1rem / 1.6 var(--font); overflow-wrap: anywhere; } .teams-list ul span { margin-left: 6px; color: var(--label-3); font-weight: 500; } .teams-list ul li.is-taken { color: var(--label-3); text-decoration: line-through; }
.teams-list p { display: flex; align-items: center; gap: 10px; min-width: 0; font: 500 0.9375rem / 1.4 var(--font); } .teams-list p > span:last-child { display: grid; min-width: 0; } .teams-list p b { font-weight: 600; } .teams-list p small { color: var(--label-3); font-size: 0.875rem; } .teams-go { font-size: 22px; transition: transform 520ms var(--tide); }
@media (hover: hover) { .teams-list > li > a:hover { padding-right: 20px; padding-left: 20px; background-size: 100% 100%; } .teams-list > li > a:hover :is(p small, ul span, ul li.is-taken) { color: var(--label); } .teams-list > li > a:hover .teams-go { transform: translateX(8px); } }
.teams-wait i { display: block; height: 108px; border-bottom: 1px solid var(--line); background: linear-gradient(90deg, var(--surface-3), var(--surface-3)) 0 50% / 46% 28px no-repeat; animation: pulse 1.6s ease-in-out infinite alternate; } @keyframes pulse { to { opacity: 0.45; } }
@media (max-width: 821px) { .teams-list > li > a { grid-template-columns: minmax(0, 1fr); } .teams-go { display: none; } .teams-open { min-height: 420px; } .teams-count { bottom: auto; top: 0.18em; font-size: 46vw; } }
</style>
