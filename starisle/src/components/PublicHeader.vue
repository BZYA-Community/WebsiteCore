<script setup lang="ts">
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue';
import { useRoute } from 'vue-router';
import { state, en, language, registered } from '../store';
import { t } from '../locales';
import RollText from './RollText.vue';
const route = useRoute();
const nav = ref<HTMLElement>();
const mobileOpen = ref<HTMLButtonElement>();
const toggle = ref<HTMLButtonElement>();
const partner = ref(false);
const menu = ref(false);
const landing = computed(() => route.path === '/');
const scrolled = ref(false);
function skip() {
  document.getElementById('content')?.focus();
}
function scroll() {
  scrolled.value = window.scrollY > 26;
  if (landing.value && nav.value) {
    const distance = Math.max(
      1,
      document.documentElement.scrollHeight - window.innerHeight,
    );
    nav.value.style.setProperty(
      '--progress',
      String(Math.max(0, Math.min(1, window.scrollY / distance))),
    );
  }
}
function dismiss() {
  partner.value = menu.value = false;
}
function outside(e: Event) {
  if (!nav.value?.contains(e.target as Node)) dismiss();
}
function escape() {
  if (partner.value) {
    partner.value = false;
    toggle.value?.focus();
  } else if (menu.value) {
    dismiss();
    mobileOpen.value?.focus();
  }
}
watch(
  () => route.fullPath,
  () => {
    dismiss();
    scroll();
  },
  { flush: 'post' },
);
onMounted(() => {
  scroll();
  window.addEventListener('resize', scroll);
  document.addEventListener('pointerdown', outside);
  document.addEventListener('focusin', outside);
  window.addEventListener('scroll', scroll, { passive: true });
});
onBeforeUnmount(() => {
  window.removeEventListener('resize', scroll);
  document.removeEventListener('pointerdown', outside);
  document.removeEventListener('focusin', outside);
  window.removeEventListener('scroll', scroll);
});
</script>
<template>
  <a class="skip" href="#content" @click.prevent="skip">{{ t('nav.skipToContent') }}</a>
  <header
    ref="nav"
    class="public-header"
    :class="{ night: landing, scrolled, opened: menu }"
    @keydown.esc="escape"
  >
    <div class="public-line">
      <Brand />
      <nav id="visitor-menu" :class="{ shown: menu }" :aria-label="t('nav.mainNavigation')">
        <router-link to="/#about" @click="dismiss"><RollText :text="t('common.about')" /></router-link>
        <router-link to="/#academies" @click="dismiss"
          ><RollText :text="t('common.academies')"
        /></router-link>
        <div class="partner-menu">
          <button
            ref="toggle"
            :aria-expanded="partner"
            aria-controls="co-op-list"
            @click="partner = !partner"
          >
            <RollText :text="t('common.partnerships')" /> <Icon name="caret-down" />
          </button>
          <div id="co-op-list" v-show="partner">
            <router-link to="/#enterprise" @click="dismiss"
              ><Icon name="buildings" /><RollText :text="t('nav.companies')" /><Icon
                name="arrow-up-right"
            /></router-link>
            <router-link to="/#schools" @click="dismiss"
              ><Icon name="graduation-cap" /><RollText :text="t('nav.schools')" /><Icon
                name="arrow-up-right"
            /></router-link>
          </div>
        </div>
        <router-link to="/#media" @click="dismiss"><RollText :text="t('common.press')" /></router-link>
        <router-link to="/#contact" @click="dismiss"
          ><RollText :text="t('common.contact')"
        /></router-link>
        <router-link
          class="mobile-signin"
          v-if="!state.role && !registered"
          :to="{ path: '/login', query: { next: landing ? '/home' : route.fullPath } }"
          @click="dismiss"
          ><RollText :text="t('common.signIn')"
        /></router-link>
      </nav>
      <div class="visitor-actions row">
        <button class="action" :aria-label="t('common.switchToChinese')" @click="language">
          <Icon name="globe" />{{ en ? '中文' : 'EN' }}
        </button>
        <router-link
          v-if="!state.role && !registered"
          class="public-signin"
          :to="{ path: '/login', query: { next: landing ? '/home' : route.fullPath } }"
          ><RollText :text="t('common.signIn')"
        /></router-link>
        <router-link
          class="btn"
          :to="state.role ? '/home' : registered ? '/login?next=/home' : '/login?mode=register&next=/home'"
          ><RollText
            :text="
              state.role
                ? t('nav.community')
                : registered
                  ? t('nav.signIn')
                  : t('common.joinStarisle')
            " /><Icon name="arrow-up-right"
        /></router-link>
        <button
          ref="mobileOpen"
          class="icon-btn public-menu-button"
          :aria-expanded="menu"
          aria-controls="visitor-menu"
          :aria-label="menu ? t('nav.closeMenu') : t('nav.openMenu')"
          @click="menu ? dismiss() : (menu = true)"
        >
          <Icon :name="menu ? 'x' : 'list'" />
        </button>
      </div>
    </div>
  </header>
</template>
<style>
.public-header {
  position: sticky;
  inset: 0 0 auto;
  z-index: 26;
  background: #ffffffee;
  border-bottom: 1px solid var(--edge);
  backdrop-filter: blur(20px);
  height: var(--top);
  transition:
    background 0.3s,
    border-color 0.3s;
}
.public-header.night {
  background: #0a1422;
  color: #fff;
  border-color: transparent;
}
.public-header.night.scrolled {
  background: #0a1422ed;
  border-color: #d6d9df20;
}
.public-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: min(91%, 1440px);
  height: 100%;
  margin: auto;
  gap: 30px;
}
.public-header .brand {
  color: inherit;
}
.public-header nav {
  margin-right: auto;
  margin-left: clamp(12px, 2vw, 44px);
  display: flex;
  align-items: center;
  gap: clamp(20px, 2.3vw, 42px);
}
.public-header nav > a,
.partner-menu > button,
.public-signin {
  font-size: 15px;
  white-space: nowrap;
  line-height: 2.7;
  font-weight: 520;
}
.public-header nav > a:hover,
.public-signin:hover,
.partner-menu > button:hover {
  color: #557895;
}
.night nav > a,
.night .partner-menu > button,
.night .public-signin,
.night .action {
  color: #e7edf6;
}
.night nav > a:hover,
.night .public-signin:hover,
.night .partner-menu > button:hover {
  color: #ffd8a3;
}
.visitor-actions {
  gap: 22px;
}
.visitor-actions .action {
  font-weight: 530;
  padding: 0 6px;
  font-size: 14px;
}
.visitor-actions .btn {
  min-height: 39px;
  font-weight: 580;
  padding-inline: 17px;
}
.night .visitor-actions .btn {
  background: #ffffff0a;
  border: 1px solid #dfeaff75;
  color: white;
}
.night .visitor-actions .btn:hover {
  background: #fff;
  color: #142432;
}
.night .action:hover,
.night .icon-btn:hover {
  background: #ffffff12;
  color: white;
}
.partner-menu {
  position: relative;
}
.partner-menu > button {
  display: flex;
  align-items: center;
  gap: 4px;
}
.partner-menu > button svg {
  font-size: 12px;
  transition: rotate 0.25s;
}
.partner-menu > button[aria-expanded='true'] svg {
  rotate: 180deg;
}
#co-op-list {
  z-index: 1;
  padding: 8px;
  width: 215px;
  position: absolute;
  top: calc(100% + 5px);
  left: -18px;
  background: white;
  border: 1px solid var(--edge);
  box-shadow: 0 10px 45px #07122223;
  border-radius: 13px;
  color: var(--ink);
  animation: rise 0.25s var(--ease-out);
}
#co-op-list a {
  padding: 13px;
  font-size: 15px;
  display: flex;
  align-items: center;
  gap: 12px;
  border-radius: 9px;
}
#co-op-list a:hover {
  background: var(--wash);
}
#co-op-list .icon:last-child {
  margin-left: auto;
  color: var(--link);
  font-size: 13px;
}
.public-menu-button {
  display: none;
}
.night :is(a, button):focus-visible {
  outline-color: #edc38e;
}
@media (max-width: 1120px) {
  .public-line {
    gap: 20px;
    width: 94%;
  }
  .public-header nav {
    margin-left: 0;
    gap: 19px;
  }
  .public-header nav > a,
  .partner-menu > button {
    font-size: 14px;
  }
  .visitor-actions {
    gap: 14px;
  }
}
@media (max-width: 940px) {
  .public-header nav {
    display: none;
  }
  .public-menu-button {
    display: inline-flex;
  }
  .public-header nav.shown {
    display: grid;
    gap: 0;
    position: absolute;
    left: 0;
    right: 0;
    top: 100%;
    padding: 12px 5vw 23px;
    max-height: calc(100dvh - var(--top));
    overflow: auto;
    background: white;
    box-shadow: 0 18px 30px #0c192418;
  }
  .night nav.shown,
  .public-header.night.opened {
    background: #0a1422;
  }
  .public-header nav > a,
  .partner-menu > button {
    padding: 6px 0;
    font-size: 16px;
  }
  .partner-menu > button {
    justify-content: space-between;
    width: 100%;
  }
  #co-op-list {
    background: #849ab519;
    box-shadow: none;
    position: static;
    width: 100%;
    color: inherit;
    border: none;
    padding: 2px 6px;
  }
  .night #co-op-list a:hover {
    color: var(--ink);
  }
  .night #co-op-list a:not(:hover) .icon {
    color: inherit;
  }
  .public-line {
    width: calc(100% - 38px);
  }
}
.public-header nav > a.mobile-signin {
  display: none;
}
@media (max-width: 600px) {
  .public-header nav > a.mobile-signin {
    display: flex;
  }
  .public-line {
    gap: 8px;
    width: calc(100% - 26px);
  }
  .visitor-actions {
    gap: 5px;
  }
  .visitor-actions .btn,
  .public-signin,
  .visitor-actions .action {
    font-size: 13px;
  }
  .visitor-actions .btn {
    padding: 0 13px;
    min-height: 34px;
  }
  .visitor-actions .btn .icon,
  .public-signin {
    display: none;
  }
  .visitor-actions .action {
    min-height: 38px;
  }
}
@media (max-width: 360px) {
  .visitor-actions .action .icon {
    display: none;
  }
  .visitor-actions {
    gap: 1px;
  }
  .visitor-actions .btn {
    padding-inline: 10px;
  }
}
.public-header.night::after {
  content: '';
  position: absolute;
  inset: auto 0 -1px;
  height: 2px;
  background: linear-gradient(90deg, #7292b4, #c0d6ef 72%, #ffe0b0);
  transform: scaleX(var(--progress, 0));
  transform-origin: left;
  pointer-events: none;
}
.public-header .visitor-actions .btn {
  transition:
    color 0.34s,
    background-color 0.34s,
    box-shadow 0.35s;
}
.public-header .visitor-actions .btn .icon {
  transition: translate 0.38s var(--ease-out);
}
.public-header .visitor-actions .btn:hover .icon {
  translate: 1px -2px;
}
.public-header #co-op-list a {
  animation: menu-row 0.4s var(--ease-out) both;
}
.public-header #co-op-list a + a {
  animation-delay: 0.06s;
}
@keyframes menu-row {
  from {
    transform: translateY(-6px);
    opacity: 0.5;
  }
  to {
    transform: none;
    opacity: 1;
  }
}
@media (max-width: 940px) {
  .public-header nav.shown > * {
    animation: menu-row 0.42s var(--ease-out) both;
  }
  .public-header nav.shown > :nth-child(2) {
    animation-delay: 0.045s;
  }
  .public-header nav.shown > :nth-child(3) {
    animation-delay: 0.09s;
  }
  .public-header nav.shown > :nth-child(4) {
    animation-delay: 0.135s;
  }
  .public-header nav.shown > :nth-child(5) {
    animation-delay: 0.18s;
  }
}
body:has(.landing.paused) .public-header * {
  animation: none !important;
  transition: none !important;
}
</style>
