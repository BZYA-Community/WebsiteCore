<!-- The directory: quiet rows with an icon and the current value. One light green plane marks where you are. -->
<template>
  <nav class="set-index" :aria-label="t('setting.title')">
    <h1>{{ t('setting.title') }}</h1>
    <div ref="list" class="set-list">
      <span class="set-mark" :style="mark" aria-hidden="true" />
      <router-link class="set-item set-me" :to="to(profileId)" :replace="replace" :aria-current="active === profileId ? 'page' : undefined">
        <SAvatar :src="avatar" :name="name" :size="56" />
        <span class="set-me-text"><b class="truncate">{{ name }}</b><small class="truncate">@{{ username }}</small></span>
        <i-ph-caret-right-bold class="set-chevron" aria-hidden="true" />
      </router-link>
      <section v-for="group in groups" :key="group.id" class="set-group" :aria-label="group.title">
        <h2>{{ group.title }}</h2>
        <div class="s-list">
          <router-link v-for="row in group.rows" :key="row.id" class="set-item set-row" :to="to(row.id)" :replace="replace" :aria-current="active === row.id ? 'page' : undefined">
            <component :is="row.icon" class="set-icon" aria-hidden="true" />
            <span class="s-row-title">{{ row.title }}</span>
            <span v-if="row.detail" class="set-value truncate" :class="{ 'is-warn': row.warn }">{{ row.detail }}</span>
            <i-ph-caret-right-bold class="set-chevron" aria-hidden="true" />
          </router-link>
        </div>
      </section>
      <div class="set-foot"><slot /></div>
    </div>
  </nav>
</template>

<script setup lang="ts" generic="Key extends string">
import { ref, type Component } from 'vue';
import { useI18n } from 'vue-i18n';
import type { RouteLocationRaw } from 'vue-router';
import { useWaterline } from '@/composables/useWaterline';

const props = defineProps<{
  avatar?: string;
  name: string;
  username: string;
  profileId: Key;
  active?: Key;
  /** Side by side, choosing another row swaps the detail instead of adding a history step. */
  replace?: boolean;
  to: (id: Key) => RouteLocationRaw;
  groups: { id: string; title: string; rows: { id: Key; title: string; icon: Component; detail?: string; warn?: boolean }[] }[];
}>();
const { t } = useI18n();
const list = ref<HTMLElement | null>(null);
const mark = useWaterline(list, () => [props.active, props.groups.map((group) => group.rows.length)]);
</script>

<style>
.set-index { --pad: 14px; min-width: 0; }
.set-index h1 { margin: calc(30px + var(--safe-t)) 0 22px; font: var(--text-large-title); }
/* Rows reach past the margin by their padding, so icons stand on the page's own edge. */
.set-list { position: relative; isolation: isolate; margin-inline: calc(var(--pad) * -1); }
.set-mark { position: absolute; z-index: -1; inset: 0 0 auto; background: var(--accent); border-radius: var(--r-md); transition: transform 520ms var(--tide), height 520ms var(--tide), opacity 160ms ease, background-color 320ms ease; pointer-events: none; }
.set-item { display: flex; align-items: center; gap: 14px; width: 100%; min-height: 52px; padding: 8px var(--pad); color: var(--label); text-align: start; font: 500 1.125rem / 1.35 var(--font); transition: background-color 200ms ease; }
.set-icon { flex: none; font-size: 23px; } .set-item .s-row-title { flex: 0 1 auto; min-width: 0; }
.set-value { flex: 0 1 auto; min-width: 3em; max-width: 48%; margin-left: auto; text-align: end; color: var(--label-2); font: var(--text-callout); } .set-value.is-warn { color: var(--orange); font-weight: 600; } .set-item[aria-current] .set-value { color: var(--label); }
.s-row-title + .set-chevron { margin-left: auto; } .set-chevron { flex: none; color: var(--label-3); font-size: 13px; }
.set-me { min-height: 84px; } .set-me-text { flex: 1; min-width: 0; } .set-me-text :is(b, small) { display: block; } .set-me-text b { font: 650 1.375rem / 1.3 var(--font-display); letter-spacing: -0.02em; } .set-me-text small { color: var(--label-2); font: var(--text-callout); } .set-me[aria-current] small { color: var(--label); }
.set-group { margin-top: 26px; } .set-group h2 { padding: 0 var(--pad) 6px; color: var(--label-2); font: 600 0.9375rem / 1.4 var(--font); letter-spacing: 0; } .set-group .s-list { border: 0; }
.set-foot { margin-top: 26px; } .set-item:disabled { opacity: 0.5; }
.set-item:focus-visible { outline-offset: -2px; } .set-item:active { background: var(--fill-press); }
@media (hover: hover) { .set-item:not([aria-current]):hover { background: var(--fill); } }
@media (min-width: 822px) {
  .set-index { position: sticky; top: var(--nav-h); max-height: var(--view-h-full); margin-inline: calc(var(--pad) * -1); padding: clamp(28px, 5vh, 52px) var(--pad) 28px; overflow: hidden auto; overscroll-behavior: contain; scrollbar-width: none; } .set-index::-webkit-scrollbar { display: none; }
  .set-index h1 { margin: 0 0 18px; font: var(--text-title-2); }
  .set-item { min-height: 46px; } .set-me { min-height: 78px; } .set-group { margin-top: 20px; } .set-foot { margin-top: 20px; } .set-chevron { display: none; }
}
</style>
