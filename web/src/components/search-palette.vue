<!-- ⌘K: jump to a page, a topic or a person, or search posts. -->
<template>
  <DialogRoot v-model:open="searchShow">
    <DialogPortal>
      <DialogOverlay class="s-sheet-mask" />
      <DialogContent class="find" :aria-describedby="undefined" @close-auto-focus.prevent>
        <DialogTitle class="sr-only">{{ t('shell.searchOpen') }}</DialogTitle>
        <form class="find-box" role="search" @submit.prevent="run(rows[active])"><i-ph-magnifying-glass-bold /><input v-model="query" type="search" enterkeyhint="search" autocomplete="off" :placeholder="t('shell.searchPlaceholder')" :aria-label="t('shell.searchPlaceholder')" role="combobox" aria-expanded="true" aria-controls="find-list" :aria-activedescendant="rows[active] ? `find-${active}` : undefined" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)"><SSpinner v-if="busy" :size="26" /><DialogClose as-child><SButton icon size="lg" variant="plain" :aria-label="t('common.close')"><i-ph-x-bold /></SButton></DialogClose></form>
        <div id="find-list" ref="listEl" class="find-list" role="listbox">
          <template v-for="(row, index) in rows" :key="row.key"><p v-if="row.section !== rows[index - 1]?.section" class="find-section">{{ row.section }}</p><div :id="`find-${index}`" role="option" class="find-row" :class="{ 'is-on': index === active }" :aria-selected="index === active" @pointermove="active = index" @click="run(row)"><span class="find-icon"><component :is="row.icon" /></span><span class="truncate">{{ row.label }}</span><i-ph-arrow-elbow-down-left-bold class="find-go" /></div></template>
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
<script setup lang="ts">
import { computed, nextTick, ref, watch, type Component } from 'vue';
import { DialogClose, DialogContent, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useRouter, type RouteLocationRaw } from 'vue-router';
import { debounce } from '@/utils/debounce';
import Glass from '~icons/ph/magnifying-glass';
import Hash from '~icons/ph/hash';
import User from '~icons/ph/user';
import { getTags } from '@/api/post';
import { useNavigation } from '@/composables/useNavigation';
import { useStoreMain } from '@/store/main';
import { Api } from '@/utils/request';

interface Row { key: string; section: string; label: string; icon: Component; to: RouteLocationRaw }
const { t } = useI18n();
const router = useRouter();
const { searchShow } = storeToRefs(useStoreMain());
const { menuOptions } = useNavigation();
const query = ref(''); const active = ref(0); const busy = ref(false);
const tags = ref<string[]>([]); const users = ref<string[]>([]); const hot = ref<string[]>([]);
const listEl = ref<HTMLElement | null>(null);
const text = computed(() => query.value.trim());
const topic = (tag: string): Row => ({ key: `t:${tag}`, section: t('shell.searchTopics'), label: tag, icon: Hash, to: { name: 'home', query: { q: tag, t: 'tag' } } });
const rows = computed<Row[]>(() => {
  const word = text.value.toLowerCase();
  const pages = menuOptions.value.filter((item) => !word || item.label.toLowerCase().includes(word)).map<Row>((item) => ({ key: `p:${item.key}`, section: t('shell.searchPages'), label: item.label, icon: item.icon, to: item.href }));
  if (!word) return [...hot.value.slice(0, 5).map(topic), ...pages];
  return [{ key: 'q', section: t('common.search'), label: t('shell.searchFor', { q: text.value }), icon: Glass, to: { name: 'home', query: { q: text.value } } }, ...tags.value.slice(0, 5).map(topic), ...users.value.slice(0, 5).map<Row>((name) => ({ key: `u:${name}`, section: t('shell.searchUsers'), label: `@${name}`, icon: User, to: { name: 'user', query: { s: name } } })), ...pages];
});
let turn = 0;
const look = debounce(async (word: string) => {
  const mine = ++turn;
  const [a, b] = await Promise.allSettled([Api.v1.suggest.get.tags({ k: word }), Api.v1.suggest.get.users({ k: word })]);
  if (mine !== turn) return;
  busy.value = false;
  tags.value = a.status === 'fulfilled' ? a.value.suggest ?? [] : [];
  users.value = b.status === 'fulfilled' ? b.value.suggest ?? [] : [];
}, 180);
watch(text, (word) => { active.value = 0; if (!word) { turn++; look.cancel(); busy.value = false; tags.value = []; users.value = []; return; } busy.value = true; void look(word); });
watch(searchShow, (open) => { if (!open) return; query.value = ''; active.value = 0; if (!hot.value.length) getTags({ type: 'hot', num: 8 }).then((res) => { hot.value = res.topics.map((item) => item.tag); }).catch(() => {}); });
function move(step: number) { active.value = (active.value + step + rows.value.length) % rows.value.length; void nextTick(() => listEl.value?.querySelector('.is-on')?.scrollIntoView({ block: 'nearest' })); }
function run(row?: Row) { if (!row) return; searchShow.value = false; void router.push(row.to); }
</script>
<style>
/* A sheet of white drops from the top; the question is as large as the answer deserves. */
.find { position: fixed; z-index: calc(var(--z-overlay) + 2); top: 0; right: 0; left: 0; display: flex; flex-direction: column; max-height: 88dvh; padding: 0 var(--gutter) 28px; outline: 0; background: var(--surface); animation: find-in 560ms var(--tide) both; } .find[data-state='closed'] { animation: find-in 320ms var(--tide) reverse both; } @keyframes find-in { from { clip-path: inset(0 0 100% 0); } to { clip-path: inset(0); } }
.find-box { display: flex; align-items: center; gap: 20px; min-height: clamp(96px, 12vw, 168px); border-bottom: 1px solid var(--label); } .find-box > svg:first-child { display: none; } .find-box input { flex: 1; min-width: 0; height: 1.5em; border: 0; outline: 0; background: none; appearance: none; font: 800 clamp(1.5rem, 1rem + 3.6vw, 4.5rem) / 1.3 var(--font-display); letter-spacing: -0.04em; caret-color: var(--mint-500); } .find-box input::placeholder { color: var(--label-4); } .find-box input::-webkit-search-cancel-button { display: none; }
.find-list { flex: 1; min-height: 0; padding-top: 18px; overflow: auto; columns: 3 280px; column-gap: 48px; } .find-section { padding: 10px 0 6px; color: var(--label-3); font: 600 0.875rem / 1.4 var(--font); break-after: avoid; } .find-row { display: flex; align-items: center; gap: 12px; min-height: 48px; padding: 8px 0; cursor: pointer; font: 600 1.125rem / 1.35 var(--font); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 260ms var(--ease-out), padding 360ms var(--ease-out); break-inside: avoid; } .find-row .truncate { flex: 1; } .find-row.is-on { padding-inline: 12px; background-size: 100% 100%; } .find-icon { flex: none; font-size: 21px; } .find-go { opacity: 0; } .find-row.is-on .find-go { opacity: 1; }
</style>
