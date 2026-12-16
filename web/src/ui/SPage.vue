<!--
  Page scaffold. Top-level pages open with one very large title and their tools
  on the same line; pages you go into (`back`) get a slim sticky bar instead,
  where the title surfaces once the large one has scrolled away.
  Slot `heading` replaces the large title with the page's own header (bring the <h1>).
-->
<template>
  <div class="s-page" :class="[`is-${width}`, { 'has-back': back }]">
    <div v-if="back" class="s-topbar" :class="{ 'is-stuck': stuck }">
      <button type="button" class="s-back" :aria-label="backLabel || t('nav.back')" @click="goBack"><i-ph-arrow-left /><span class="roll" aria-hidden="true"><span :data-text="t('nav.back')">{{ t('nav.back') }}</span></span></button>
      <p class="s-topbar-title truncate" :aria-hidden="!!title && large">{{ title }}</p>
      <div class="s-topbar-tools"><slot name="toolbar" /></div>
    </div>
    <header v-if="$slots.heading" ref="head"><slot name="heading" /></header>
    <header v-else-if="large && title" ref="head" class="s-page-head">
      <h1 class="lift"><span>{{ title }}</span></h1>
      <p v-if="subtitle || $slots.subtitle"><slot name="subtitle">{{ subtitle }}</slot></p>
      <div v-if="!back && $slots.toolbar" class="s-page-tools"><slot name="toolbar" /></div>
    </header>
    <h1 v-else-if="title" class="sr-only">{{ title }}</h1>
    <div v-if="!back && $slots.toolbar && ($slots.heading || !large || !title)" class="s-page-tools is-alone"><slot name="toolbar" /></div>
    <slot />
  </div>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter, type RouteLocationRaw } from 'vue-router';
const props = withDefaults(defineProps<{
  title?: string; subtitle?: string; back?: boolean; backTo?: RouteLocationRaw; backLabel?: string; large?: boolean;
  /** reading 740 / content 1440 / form 680 */
  width?: 'reading' | 'content' | 'form';
}>(), { title: '', subtitle: '', backTo: undefined, backLabel: '', large: true, width: 'content' });
const { t } = useI18n();
const router = useRouter();
const head = ref<HTMLElement | null>(null);
const stuck = ref(!props.large);
const observer = new IntersectionObserver(([entry]) => { stuck.value = !entry.isIntersecting; }, { rootMargin: '-128px 0px 0px 0px' });
onMounted(() => { if (head.value) observer.observe(head.value); });
watch(head, (next, last) => { if (last) observer.unobserve(last); if (next) observer.observe(next); else stuck.value = true; });
onBeforeUnmount(() => observer.disconnect());
function goBack() {
  if (props.backTo) { void router.push(props.backTo); return; }
  if (window.history.length <= 1) void router.push({ path: '/' }); else router.go(-1);
}
</script>
<style>
.s-page { width: 100%; max-width: calc(var(--page-w, var(--content-max)) + var(--gutter) * 2); margin: 0 auto; padding: 0 var(--gutter) 120px; } .s-page.is-reading { --page-w: var(--reading-max); } .s-page.is-form { --page-w: 680px; } .s-page.is-content { --page-w: var(--appearance-max-width, var(--content-max)); }
.s-page-head { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: 12px 40px; padding: clamp(36px, 6vw, 88px) 0 clamp(24px, 3vw, 44px); } .s-page-head h1 { font: var(--text-large-title); } .s-page-head p { grid-column: 1; max-width: 40ch; color: var(--label-2); font: var(--text-body); font-size: 1.0625rem; } .s-page-tools { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 10px; } .s-page-head .s-page-tools { grid-column: 2; grid-row: 1; padding-bottom: 8px; } .s-page-tools.is-alone { padding: 20px 0; }
.s-topbar { position: sticky; z-index: 40; top: var(--nav-h); display: flex; align-items: center; gap: 20px; min-height: 60px; margin: 0 calc(var(--gutter) * -1); padding: 0 var(--gutter); background: var(--surface); } .s-topbar::after { content: ''; position: absolute; right: var(--gutter); bottom: 0; left: var(--gutter); height: 1px; background: var(--label); transform: scaleX(0); transform-origin: 0 50%; transition: transform 620ms var(--tide); } .s-topbar.is-stuck::after { transform: none; }
.s-back { display: inline-flex; flex: none; align-items: center; gap: 10px; min-height: 44px; font: 600 1rem / 1.3 var(--font); } .s-back > svg { font-size: 22px; transition: transform 420ms var(--ease-out); } .s-back:hover > svg { transform: translateX(-5px); }
.s-topbar-title { flex: 1; min-width: 0; overflow: hidden; font: 600 1rem / 1.5 var(--font); opacity: 0; transform: translateY(14px); transition: opacity 200ms ease, transform 460ms var(--ease-out); } .s-topbar.is-stuck .s-topbar-title { opacity: 1; transform: none; } .s-topbar-tools { display: flex; align-items: center; gap: 8px; }
@media (max-width: 821px) { .s-page { padding-bottom: calc(var(--tabbar-h) + 64px + var(--safe-b)); } .s-page-head { padding: calc(28px + var(--safe-t)) 0 22px; gap: 10px 16px; } .s-page-head p { grid-column: 1 / -1; } .s-topbar { min-height: calc(56px + var(--safe-t)); padding-top: var(--safe-t); } .s-back .roll { display: none; } .s-back { min-width: 44px; margin-left: -4px; } }
</style>
