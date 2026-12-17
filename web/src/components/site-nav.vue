<!-- Site navigation. Lies directly on the page; over the green opening plane it has no background at all. -->
<template>
  <header class="nav" :class="{ 'is-clear': clear, 'is-solid': solid, 'is-scrolled': scrolled }">
    <button type="button" class="nav-logo" :aria-label="t('nav.home')" @click="goHome"><brand-mark /><brand-word /></button>
    <nav ref="navEl" class="nav-main" :aria-label="t('shell.mainNav')">
      <router-link v-for="option in discover" :key="option.key" :to="option.href" class="nav-link" :aria-current="selectedPath === option.key ? 'page' : undefined" :data-key="option.key" @click="option.key === 'home' && route.path === '/' && storeMain.doRefresh()"><span class="roll"><span :data-text="option.label">{{ option.label }}</span></span></router-link>
      <span class="nav-line" :style="line" aria-hidden="true" />
    </nav>
    <div class="nav-side">
      <button type="button" class="nav-link nav-search" :aria-label="t('shell.searchOpen')" @click="storeMain.triggerSearch(true)"><i-ph-magnifying-glass-bold /><span class="nav-wide roll"><span :data-text="t('shell.searchOpen')">{{ t('shell.searchOpen') }}</span></span></button>
      <router-link v-if="canMessage" class="nav-link nav-mail" to="/messages" :aria-label="hasUnreadMsg ? `${t('nav.messages')} ${unreadMsgCount}` : t('nav.messages')" :aria-current="selectedPath === 'messages' ? 'page' : undefined"><i-ph-chats-circle-bold /><b v-if="hasUnreadMsg" class="num">{{ unreadMsgCount > 99 ? '99+' : unreadMsgCount }}</b></router-link>
      <SButton v-if="!storeUser.userLogined || storeUser.hasPermission('post.create') || storeUser.needsPhoneVerification" class="nav-compose" variant="prominent" :aria-label="t('home.compose')" @click="openCompose"><i-ph-plus-bold /><span class="nav-wide">{{ t('home.compose') }}</span></SButton>
      <SMenu v-if="userInfo.id > 0" :options="menu" :title="`@${userInfo.username}`" @select="select"><button type="button" class="nav-user" :aria-label="userInfo.nickname"><SAvatar :src="userInfo.avatar" :name="userInfo.nickname" :size="38" /></button></SMenu>
      <template v-else><SButton variant="plain" tone="neutral" class="nav-signin" @click="triggerAuth('signin')">{{ t('sidebar.login') }}</SButton><lang-switcher /></template>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useNavigation } from '@/composables/useNavigation';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import type { MenuOption } from '@/ui';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const storeMain = useStoreMain();
const storeUser = useStoreUser();
const { unreadMsgCount } = storeToRefs(storeMain);
const { userInfo } = storeToRefs(storeUser);
const { groups, menuOptions, selectedPath, hasUnreadMsg, accountMenu, onAccount, goHome, openCompose, triggerAuth } = useNavigation();

// The digest is announced on the home page; on this line it would be one link too many.
const discover = computed(() => (groups.value.find((group) => group.key === 'discover')?.items ?? []).filter((item) => item.key !== 'digest'));
const canMessage = computed(() => menuOptions.value.some((option) => option.key === 'messages'));
const menu = computed<MenuOption[]>(() => {
  const list: MenuOption[] = [];
  for (const key of ['mine', 'manage'] as const) {
    const items = groups.value.find((group) => group.key === key)?.items.filter((item) => item.key !== 'messages') ?? [];
    if (items.length && list.length) list.push({ key: `line-${key}`, type: 'divider' });
    list.push(...items.map((item) => ({ key: item.key, label: item.label, icon: item.icon })));
  }
  const logout = accountMenu.value.filter((item) => item.key === 'logout');
  return [...list, { key: 'line-out', type: 'divider' }, ...logout];
});
const select = (key: string) => { if (key === 'logout') void onAccount(key); else void router.push({ name: key }); };

const clear = ref(false);
const solid = ref(false);
const scrolled = ref(false);
function measure() {
  scrolled.value = window.scrollY > 8;
  // The opening plane on Home announces itself with data-plane.
  const plane = document.querySelector<HTMLElement>('[data-plane]');
  // A plane that scrolls away with its words must not show them through the navigation.
  solid.value = plane?.dataset.plane === 'solid' && scrolled.value;
  clear.value = !!plane && (document.querySelector('[data-plane-cover]')?.getBoundingClientRect().top ?? 0) > 72;
}

const navEl = ref<HTMLElement | null>(null);
const line = ref<Record<string, string>>({ opacity: '0' });
let sized: ResizeObserver | undefined;
let placed = false;
function place() {
  const el = navEl.value?.querySelector<HTMLElement>(`[data-key="${selectedPath.value}"]`);
  if (!el) { line.value = { ...line.value, opacity: '0' }; return; }
  line.value = { opacity: '1', width: `${el.offsetWidth}px`, transform: `translateX(${el.offsetLeft}px)`, ...(placed ? {} : { transition: 'none' }) };
  placed = true;
}
watch([selectedPath, discover], () => nextTick(() => { place(); measure(); }));
const stop = router.afterEach(() => { void nextTick(() => requestAnimationFrame(measure)); });
onMounted(() => { place(); measure(); window.addEventListener('scroll', measure, { passive: true }); sized = new ResizeObserver(() => { place(); measure(); }); if (navEl.value) sized.observe(navEl.value); sized.observe(document.body); });
onBeforeUnmount(() => { stop(); sized?.disconnect(); window.removeEventListener('scroll', measure); });
</script>

<style>
.nav { position: fixed; z-index: var(--z-nav); top: 0; right: 0; left: 0; display: flex; align-items: center; gap: clamp(20px, 4vw, 64px); height: var(--nav-h); padding: 0 max(var(--gutter), calc(50vw - var(--content-max) / 2)); background: var(--surface); transition: background-color 260ms ease; view-transition-name: nav; } .nav.is-clear { background: transparent; } .nav.is-clear.is-solid { background: var(--accent); }
.nav-logo { display: inline-flex; flex: none; align-items: center; gap: 10px; min-height: 44px; } .nav-logo .mark { font-size: 38px; } .nav-logo .word { height: 25px; }
.nav-main { position: relative; display: flex; align-items: stretch; align-self: stretch; gap: clamp(16px, 2.2vw, 34px); } .nav-link { display: inline-flex; align-items: center; gap: 8px; min-height: 44px; color: var(--label); font: 600 1rem / 1.3 var(--font); } .nav-line { position: absolute; bottom: 14px; left: 0; height: 3px; background: currentColor; transition: transform 620ms var(--tide), width 620ms var(--tide), opacity 160ms ease; pointer-events: none; }
.nav-side { display: flex; align-items: center; gap: clamp(8px, 1.4vw, 20px); margin-left: auto; } .nav-search svg, .nav-mail svg { font-size: 22px; } .nav-mail { position: relative; justify-content: center; min-width: 44px; } .nav-mail b { position: absolute; top: 3px; left: 23px; min-width: 19px; padding: 3px 5px; border-radius: 20px; color: #fff; background: var(--label); font: 700 0.6875rem / 1.2 var(--font); text-align: center; } .nav-user { display: grid; place-items: center; min-width: 44px; min-height: 44px; border-radius: 50%; } .nav-user .s-avatar { transition: transform 420ms var(--ease-out); } .nav-user:hover .s-avatar { transform: scale(1.08); }
@media (max-width: 1100px) { .nav-wide { display: none !important; } .nav-compose { width: 40px; padding: 0 !important; } }
::view-transition-group(nav) { z-index: 10; animation: none; } ::view-transition-old(nav) { display: none; } ::view-transition-new(nav) { animation: none; }
</style>
