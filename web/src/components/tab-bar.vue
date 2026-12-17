<!-- Phone navigation: a plain bar on the edge of the screen, one line that travels. -->
<template>
  <nav class="tabs" :aria-label="t('shell.mainNav')">
    <span class="tabs-line" :style="{ transform: `translateX(${(active < 0 ? 4 : active > 1 ? active + 1 : active) * 100}%)`, opacity: active < 0 && !more ? 0 : 1 }" aria-hidden="true" />
    <router-link v-for="tab in tabs.slice(0, 2)" :key="tab.key" :to="tab.href" class="tab" :aria-current="selectedPath === tab.key ? 'page' : undefined" @click="tap(tab.key)"><component :is="selectedPath === tab.key ? tab.iconOn : tab.icon" /><span>{{ tab.label }}</span></router-link>
    <button type="button" class="tab tab-add" :aria-label="t('home.compose')" @click="openCompose"><span><i-ph-plus-bold /></span></button>
    <router-link v-for="tab in tabs.slice(2)" :key="tab.key" :to="tab.href" class="tab" :aria-current="selectedPath === tab.key ? 'page' : undefined"><component :is="selectedPath === tab.key ? tab.iconOn : tab.icon" /><span>{{ tab.label }}</span><b v-if="tab.key === 'messages' && hasUnreadMsg" /></router-link>
    <button type="button" class="tab" :aria-expanded="more" :aria-label="t('common.more')" @click="more = !more"><i-ph-x v-if="more" /><i-ph-list v-else /><span>{{ t('common.more') }}</span></button>

    <Teleport to="body"><Transition name="index"><div v-if="more" class="index" role="dialog" aria-modal="true" :aria-label="t('shell.mainNav')" @keydown.esc="more = false">
      <header><span class="index-logo"><brand-mark live /><brand-word /></span><span class="row"><lang-switcher /><SButton icon variant="gray" tone="neutral" :aria-label="t('common.close')" @click="more = false"><i-ph-x-bold /></SButton></span></header>
      <div class="index-body">
        <router-link v-if="userInfo.id" class="index-me" to="/profile" @click="more = false"><SAvatar :src="userInfo.avatar" :name="userInfo.nickname" :size="44" /><span><b>{{ userInfo.nickname }}</b><small>@{{ userInfo.username }}</small></span></router-link>
        <div v-else class="row"><SButton variant="prominent" size="lg" @click="leave(() => triggerAuth('signin'))">{{ t('sidebar.login') }}</SButton><SButton v-if="profile.allowUserRegister" variant="gray" size="lg" @click="leave(() => triggerAuth('signup'))">{{ t('sidebar.signup') }}</SButton></div>
        <ul class="index-big"><li v-for="(item, i) in big" :key="item.key" class="lift" :style="{ '--i': i + 1 }"><span><router-link :to="item.href" :aria-current="selectedPath === item.key ? 'page' : undefined" @click="more = false">{{ item.label }}</router-link></span></li><li class="lift" :style="{ '--i': big.length + 1 }"><span><button type="button" @click="leave(() => storeMain.triggerSearch(true))">{{ t('shell.searchOpen') }}</button></span></li></ul>
        <ul class="index-small"><li v-for="item in small" :key="item.key"><router-link :to="item.href" :aria-current="selectedPath === item.key ? 'page' : undefined" @click="more = false">{{ item.label }}</router-link></li><li v-if="userInfo.id"><button type="button" @click="more = false; onAccount('logout')">{{ t('sidebar.logout') }}</button></li></ul>
        <community-links />
      </div>
    </div></Transition></Teleport>
  </nav>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useNavigation } from '@/composables/useNavigation';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';

const { t } = useI18n();
const storeMain = useStoreMain();
const { userInfo } = storeToRefs(useStoreUser());
const { profile } = storeToRefs(useStoreProfile());
const { menuOptions, groups, selectedPath, hasUnreadMsg, onAccount, openCompose, triggerAuth, goHome } = useNavigation();
const more = ref(false);
const tabs = computed(() => ['home', 'columns', userInfo.value.id ? 'messages' : 'topic', 'topic', 'courses'].map((key) => menuOptions.value.find((option) => option.key === key)).filter((option) => option !== undefined).filter((option, i, list) => list.indexOf(option) === i).slice(0, 3));
const active = computed(() => tabs.value.findIndex((tab) => tab.key === selectedPath.value));
const big = computed(() => groups.value.find((group) => group.key === 'discover')?.items ?? []);
const small = computed(() => groups.value.filter((group) => group.key !== 'discover').flatMap((group) => group.items));
const tap = (key: string) => { if (key === 'home' && selectedPath.value === 'home') goHome(); };
const leave = (next: () => void) => { more.value = false; window.setTimeout(next, 260); };
watch(more, (open) => { document.documentElement.style.overflow = open ? 'hidden' : ''; });
</script>

<style>
.tabs { position: fixed; z-index: var(--z-nav); right: 0; bottom: 0; left: 0; display: grid; grid-template-columns: repeat(5, 1fr); height: calc(var(--tabbar-h) + var(--safe-b)); padding-bottom: var(--safe-b); border-top: 1px solid var(--line); background: var(--surface); view-transition-name: tabs; } .tabs-line { position: absolute; top: -1px; left: 0; width: 20%; height: 3px; background: linear-gradient(var(--label), var(--label)) 50% 0 / 34px 3px no-repeat; transition: transform 520ms var(--tide), opacity 160ms ease; }
.tab { position: relative; display: grid; align-content: center; justify-items: center; gap: 2px; min-width: 0; color: var(--label-3); } .tab svg { font-size: 25px; transition: transform 360ms var(--ease-out); } .tab:active svg { transform: scale(0.86); } .tab > span { font: 600 0.6875rem / 1.3 var(--font); } .tab[aria-current], .tab[aria-expanded='true'] { color: var(--label); } .tab b { position: absolute; top: 8px; left: calc(50% + 8px); width: 9px; height: 9px; border: 2px solid #fff; border-radius: 50%; background: var(--heart); box-sizing: content-box; } .tab-add > span { display: grid; place-items: center; width: 52px; height: 38px; border-radius: 38px; color: var(--label); background: var(--accent); } .tab-add svg { font-size: 21px; }
.index { position: fixed; z-index: calc(var(--z-overlay) - 1); inset: 0; display: flex; flex-direction: column; padding: calc(14px + var(--safe-t)) 20px calc(20px + var(--safe-b)); background: var(--accent); } .index > header { display: flex; align-items: center; justify-content: space-between; } .index-logo { display: flex; align-items: center; gap: 9px; } .index-logo .mark { font-size: 34px; } .index-logo .word { height: 22px; } .index-body { flex: 1; display: flex; flex-direction: column; gap: 26px; min-height: 0; padding-top: 24px; overflow-y: auto; }
.index-me { display: flex; align-items: center; gap: 12px; color: var(--label); } .index-me b, .index-me small { display: block; } .index-me small { font: var(--text-footnote); } .index-big { font: 800 clamp(2.6rem, 13.5vw, 4rem) / 1.14 var(--font-display); letter-spacing: -0.035em; } .index-big :is(a, button) { color: var(--label); font: inherit; letter-spacing: inherit; } .index-big [aria-current] { text-decoration: underline; text-decoration-thickness: 5px; text-underline-offset: 7px; } .index-small { display: grid; grid-template-columns: 1fr 1fr; margin-top: auto; border-top: 1px solid var(--label); } .index-small :is(a, button) { display: flex; align-items: center; width: 100%; min-height: 44px; color: var(--label); font: 600 1rem / 1.3 var(--font); } .index .community-links a { color: var(--label); }
.index-enter-active { transition: clip-path 620ms var(--tide); } .index-leave-active { transition: clip-path 420ms var(--tide); } .index-enter-from { clip-path: inset(100% 0 0 0); } .index-leave-to { clip-path: inset(0 0 100% 0); } .index-enter-to, .index-leave-from { clip-path: inset(0); }
</style>
