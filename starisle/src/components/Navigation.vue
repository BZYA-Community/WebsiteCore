<script setup lang="ts">
import { computed, ref, watch, watchPostEffect, onBeforeUnmount } from 'vue';
import { useRoute } from 'vue-router';
import { state, account, en, paths, language, name, avatar } from '../store';
import { t } from '../locales';
import { canOperate } from '../service/operations';
import { connected } from '../service/env';
import { canReview, identity, me } from '../service/client';
import { reviewCount, reviewLink, unreadMessages } from '../service/updates';
import StudyStreak from './StudyStreak.vue';
import Badge from './Badge.vue';
import { viewer } from '../data/people';
import Dialog from './Dialog.vue';
function skip() {
  document.getElementById('content')?.focus();
}
const route = useRoute();
const drawer = ref(false);
const streakInPage = computed(() => ['/home', '/points'].includes(route.path));
const rail = ref<HTMLElement>();
const indicator = ref<{ opacity: number; transform?: string; height?: string }>(
  { opacity: 0 },
);
function place() {
  const active = rail.value?.querySelector<HTMLElement>('a.active');
  if (!active) {
    indicator.value = { opacity: 0 };
    return;
  }
  indicator.value = {
    opacity: 1,
    transform: 'translateY(' + active.offsetTop + 'px)',
    height: active.offsetHeight + 'px',
  };
}
const measure = new ResizeObserver(place);
watch(
  rail,
  (element) => {
    measure.disconnect();
    if (element) measure.observe(element);
  },
  { flush: 'post' },
);
watchPostEffect(() => {
  if (route.path) place();
});
onBeforeUnmount(() => measure.disconnect());

const selected = (path: string) =>
  route.path.startsWith(path) ||
  (path === '/courses' && route.path.startsWith('/studio'));
const localeLabel = computed(() => t('common.switchToChinese'));
watch(
  () => route.fullPath,
  () => (drawer.value = false),
);
</script>
<template>
  <a class="skip" href="#content" @click.prevent="skip">{{ t('nav.skipToContent') }}</a>
  <aside class="site-rail">
    <Brand />
    <nav ref="rail">
      <div class="rail-highlight" :style="indicator" aria-hidden="true" />
      <router-link
        v-for="(item, i) in paths"
        :key="item.path"
        :to="item.path"
        :class="{ active: selected(item.path), divider: i === 5 }"
      >
        <Icon
          :name="
            item.icon + (selected(item.path) && item.path !== '/messages' ? '-fill' : '')
          "
        />{{ t(item.titleKey)
        }}<span class="nav-counter" v-if="connected && item.path === '/messages' && unreadMessages">{{
          unreadMessages > 99 ? '99+' : unreadMessages
        }}</span>
      </router-link>
      <router-link v-if="connected && canOperate" to="/manage" :class="{ active: selected('/manage') }"
        ><Icon name="sliders-horizontal" />{{ t('common.manage') }}</router-link
      >
      <router-link v-if="connected && canReview" :to="reviewLink" :class="{ active: selected('/review') }"
        ><Icon name="shield-check" />{{ t('common.review')
        }}<span class="nav-counter" v-if="reviewCount">{{
          reviewCount > 99 ? '99+' : reviewCount
        }}</span></router-link
      >
    </nav>
    <div class="rail-bottom">
      <!-- Keep the same space for the links when check-in moves into the page. -->
      <StudyStreak
        v-if="!account.profile.quietStreak"
        :class="{ 'reserved-streak': streakInPage }"
        :inert="streakInPage"
      />
      <button class="language" @click="language" :aria-label="localeLabel">
        <Icon name="globe" />{{ en ? '简体中文' : 'English' }}
      </button>
      <router-link to="/profile" class="row rail-user">
        <Art set="people" :index="connected ? me.avatar : avatar" :label="name" />
        <div>
          <strong>{{ name }} <Badge :badge="connected ? me.badge : viewer.badge" /></strong
          ><small v-if="connected" :title="identity.user?.username">{{ identity.user?.username ? '@' + identity.user.username : '' }}</small
          ><small v-else>{{
            state.role === 'admin' ? t('nav.instructor') : t('common.student')
          }}</small>
        </div>
        <Icon name="caret-right" />
      </router-link>
    </div>
  </aside>
  <header class="site-top mobile">
    <div class="site-inner row">
      <Brand />
      <div class="row top-actions">
        <button class="action" @click="language" :aria-label="localeLabel">
          <Icon name="globe" />{{ en ? '中文' : 'EN' }}
        </button>
        <button class="icon-btn hamburger" :aria-label="t('nav.openMenu')" @click="drawer = true">
          <Icon name="list" /><span
            v-if="connected && (reviewCount || unreadMessages)"
            class="mobile-alert"
          />
        </button>
      </div>
    </div>
  </header>
  <Dialog v-if="drawer" :title="t('nav.menu')" @close="drawer = false">
    <nav class="drawer">
      <router-link v-for="item in paths" :key="item.path" :to="item.path" @click="drawer = false"
        ><Icon :name="item.icon" />{{ t(item.titleKey)
        }}<span class="nav-counter" v-if="connected && item.path === '/messages' && unreadMessages">{{
          unreadMessages > 99 ? '99+' : unreadMessages
        }}</span>
        </router-link
      >
      <router-link v-if="connected && canOperate" to="/manage" @click="drawer = false"
        ><Icon name="sliders-horizontal" />{{ t('common.manage') }}</router-link
      >
      <router-link v-if="connected && canReview" :to="reviewLink" @click="drawer = false"
        ><Icon name="shield-check" />{{ t('common.review')
        }}<span class="nav-counter" v-if="reviewCount">{{
          reviewCount > 99 ? '99+' : reviewCount
        }}</span></router-link
      >
    </nav>
  </Dialog>
</template>
<style>
.skip {
  position: fixed;
  left: 12px;
  top: -100px;
  z-index: 99;
  background: white;
  padding: 12px;
}
.skip:focus {
  top: 10px;
}
.site-top {
  height: var(--top);
  position: sticky;
  top: 0;
  background: #fffffffa;
  backdrop-filter: blur(16px);
  border-bottom: 1px solid var(--edge);
  z-index: 25;
}
.site-inner {
  height: 100%;
  max-width: 1500px;
  margin: auto;
  padding: 0 clamp(28px, 5vw, 86px);
  gap: clamp(36px, 6vw, 108px);
}
.top-actions {
  margin-left: auto;
  gap: 22px;
}
.top-actions .action {
  gap: 6px;
  padding: 0 7px;
  font-size: 14px;
}
.hamburger,
.site-top.mobile {
  display: none;
}
.site-rail {
  position: fixed;
  z-index: 24;
  top: 0;
  bottom: 0;
  left: 0;
  width: var(--rail);
  display: flex;
  flex-direction: column;
  overflow: auto;
  padding: 29px 14px 14px;
  background: #fafafa;
  border-right: 1px solid var(--edge);
}
.site-rail > .brand {
  padding-left: 7px;
}
.site-rail nav {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow-y: auto;
  scrollbar-width: thin;
  gap: 5px;
  margin: 36px 0 28px;
}
.site-rail nav a,
.language,
.drawer a {
  position: relative;
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 0 18px;
  min-height: 47px;
  font-weight: 530;
  font-size: 15px;
  border-radius: 11px;
  transition: background 0.35s var(--ease-out);
}
.site-rail nav a {
  flex: 0 1 47px;
  min-height: 37px;
}
.site-rail > .brand,
.rail-bottom {
  flex-shrink: 0;
}
.site-rail nav a .icon,
.drawer .icon {
  font-size: 18px;
}
.site-rail nav a:hover,
.language:hover,
.rail-user:hover,
.drawer a:hover {
  background: #eff1f3;
}
.site-rail nav a.active {
  color: #213f5f;
  background: none;
  font-weight: 665;
}
.rail-highlight {
  position: absolute;
  inset: 0 0 auto;
  height: 47px;
  border-radius: 11px;
  background: var(--accent);
  transition:
    opacity 0.25s,
    transform 0.55s var(--tide),
    height 0.5s var(--ease-out);
  pointer-events: none;
}
.site-rail nav a .icon {
  transition: scale 0.38s var(--spring-bouncy);
}
.site-rail nav a:hover .icon {
  scale: 1.13;
}
.site-rail .divider {
  margin-top: 21px;
}
.site-rail .divider:before {
  content: '';
  position: absolute;
  left: 10px;
  right: 10px;
  top: -14px;
  border-top: 1px solid var(--edge);
}
.rail-bottom {
  margin-top: auto;
}
.rail-bottom .reserved-streak {
  visibility: hidden;
}
.language {
  width: 100%;
  font-size: 14px;
  color: var(--muted);
  margin-bottom: 14px;
}
.rail-user {
  padding: 13px 8px;
  --face: 38px;
  border-radius: 12px;
  gap: 11px;
}
.rail-user strong {
  font-size: 15px;
  font-weight: 630;
}
.rail-user small {
  display: block;
  font-size: 12px;
  color: var(--muted);
}
.rail-user > .icon {
  margin-left: auto;
  color: var(--muted);
  font-size: 13px;
}
@media (max-height: 885px) {
  .site-rail {
    padding-block: 20px 12px;
  }
  .site-rail nav {
    margin: 23px 0 16px;
    gap: 3px;
  }
  .site-rail nav a {
    flex-basis: 42px;
  }
  .site-rail .language {
    min-height: 42px;
  }
  .rail-bottom .study-streak {
    margin: 5px 0;
    padding: 11px 9px;
  }
  .rail-bottom .language {
    margin-bottom: 6px;
  }
}
@media (max-height: 790px) {
  .site-rail nav {
    margin: 15px 0;
  }
  .site-rail nav a {
    flex-basis: 38px;
    min-height: 35px;
  }
  .site-rail .language {
    min-height: 38px;
  }
  .rail-bottom .streak-week {
    display: none;
  }
}
@media (max-width: 1160px) {
  .site-inner {
    gap: 30px;
    padding-inline: 30px;
  }
  .site-rail {
    padding-inline: 13px;
  }
  @media (min-height: 886px) {
    .site-rail {
      padding-block: 24px 14px;
    }
    .site-rail nav {
      margin-top: 32px;
    }
  }
  .top-actions {
    gap: 14px;
  }
}
@media (max-height: 740px) {
  .site-rail {
    padding-block: 14px 8px;
  }
  .site-rail nav {
    margin-block: 12px;
    gap: 2px;
  }
  .rail-bottom .language {
    margin-bottom: 0;
    min-height: 34px;
  }
  .rail-bottom .study-streak {
    padding-block: 6px;
  }
  .rail-user {
    padding-block: 7px;
  }
}
@media (max-width: 900px) {
  .site-rail {
    display: none;
  }
  .site-top.mobile {
    display: block;
  }
  .hamburger {
    display: inline-flex;
  }
  .site-inner {
    padding: 0 18px;
    gap: 12px;
  }
  .top-actions {
    gap: 10px;
  }
  .site-top .btn {
    min-height: 38px;
  }
}
@media (max-width: 540px) {
  .site-inner {
    padding: 0 11px 0 17px;
  }
  .top-actions {
    gap: 3px;
  }
  .top-actions .action {
    font-size: 13px;
  }
  .site-top .btn {
    font-size: 13px;
    padding: 0 13px;
  }
  .top-actions .btn .icon {
    display: none;
  }
  .site-top.mobile .btn {
    display: none;
  }
}
@media (max-width: 360px) {
  .site-inner {
    padding-inline: 10px;
    gap: 6px;
  }
  .top-actions .action .icon {
    display: none;
  }
  .top-actions .btn {
    padding-inline: 10px;
  }
}
.rail-user div {
  min-width: 0;
}
.rail-user strong,
.rail-user small {
  display: block;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.nav-counter {
  margin-inline-start: auto;
  display: inline-grid;
  place-items: center;
  padding: 0 5px;
  height: 18px;
  min-width: 18px;
  border-radius: 10px;
  font:
    650 11px/1 Inter,
    system-ui,
    sans-serif;
  font-variant-numeric: tabular-nums;
  background: #bd3e42;
  color: white;
}
.hamburger {
  position: relative;
}
.mobile-alert {
  position: absolute;
  top: 3px;
  right: 4px;
  width: 9px;
  height: 9px;
  background: #bd3e42;
  border: 1px solid white;
  border-radius: 50%;
}
</style>
