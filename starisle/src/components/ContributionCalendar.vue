<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { en } from '../store';
import { t } from '../locales';
import { type Card, routeFor, label } from '../service/client';
import { excerpt } from '../data/feed';

const props = defineProps<{ works: Card[] }>();
// Match the community calendar (UTC+8) without depending on the viewer's timezone.
const dayMs = 86400000;
const dateId = (millis: number) => Math.floor((millis + 8 * 3600000) / dayMs);
const today = dateId(Date.now());
const byDate = computed(() => {
  const groups = new Map<number, Card[]>();
  for (const item of props.works) {
    const id = dateId(item.created_on * 1000);
    if (item.created_on <= 0 || !Number.isFinite(id) || id > today) continue;
    const group = groups.get(id) || [];
    group.push(item);
    groups.set(id, group);
  }
  return groups;
});
const years = computed(() =>
  [
    ...new Set(
      [...byDate.value.keys()].map((id) =>
        new Date(id * dayMs).getUTCFullYear(),
      ),
    ),
  ].sort((a, b) => b - a),
);
const year = ref(0);
const selected = ref<number>();
const hovered = ref<number>();
const scroller = ref<HTMLElement>();
const format = computed(() => {
  const locale = en.value ? 'en-GB' : 'zh-CN';
  return {
    date: new Intl.DateTimeFormat(locale, {
      timeZone: 'UTC',
      dateStyle: 'medium',
    }),
    month: new Intl.DateTimeFormat(locale, { timeZone: 'UTC', month: 'short' }),
    weekday: new Intl.DateTimeFormat(locale, {
      timeZone: 'UTC',
      weekday: 'short',
    }),
  };
});
const range = computed(() => {
  const first = year.value ? Date.UTC(year.value, 0, 1) / dayMs : today - 364;
  const last = year.value
    ? Math.min(today, Date.UTC(year.value + 1, 0, 1) / dayMs - 1)
    : today;
  const start = first - ((new Date(first * dayMs).getUTCDay() + 6) % 7);
  const weeks = Math.ceil((last - start + 1) / 7);
  const months: { name: string; column: number }[] = [];
  const days: { id: number; count: number; tone: number }[] = [];
  let total = 0;
  for (let id = start; id < start + weeks * 7; id++) {
    const count =
      id >= first && id <= last ? byDate.value.get(id)?.length || 0 : -1;
    const date = new Date(id * dayMs);
    const column = Math.floor((id - start) / 7) + 1;
    if (date.getUTCDate() === 1 && column < weeks && count >= 0)
      months.push({ name: format.value.month.format(date), column });
    total += Math.max(count, 0);
    days.push({ id, count, tone: Math.min(count, 4) });
  }
  return { months, days, total, weeks, start };
});
const focused = computed(() => hovered.value ?? selected.value);
function description(id: number) {
  return t('user.contributionDate', {
    date: format.value.date.format(id * dayMs),
    count: byDate.value.get(id)?.length || 0,
  });
}
function showRecent() {
  if (scroller.value) scroller.value.scrollLeft = scroller.value.scrollWidth;
}
// A rotation can turn the full-width year into a horizontal scroller.
const resize = new ResizeObserver(showRecent);
onMounted(() => {
  if (scroller.value) resize.observe(scroller.value);
  showRecent();
});
onBeforeUnmount(() => resize.disconnect());
watch(
  year,
  () => {
    selected.value = hovered.value = undefined;
    showRecent();
  },
  { flush: 'post' },
);
</script>

<template>
  <section class="contributions">
    <header class="spread">
      <h2>{{ t('user.publicActivity') }} <span>{{ t('user.publicCount', { count: range.total }) }}</span></h2>
      <select v-if="years.length" v-model="year" :aria-label="t('user.activityPeriod')">
        <option :value="0">{{ t('user.pastYear') }}</option>
        <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
      </select>
      <span class="muted" v-else>{{ t('user.pastYear') }}</span>
    </header>
    <div class="activity-panel" @keydown.esc="selected = hovered = undefined">
      <div class="heatmap" :style="{ '--weeks': range.weeks }">
        <div class="weekdays" aria-hidden="true">
          <span v-for="offset of [0, 2, 4, 6]" :key="offset" :style="{ gridRow: offset + 1 }">
            {{ format.weekday.format((range.start + offset) * dayMs) }}
          </span>
        </div>
        <div class="scroll-grid" ref="scroller">
          <div class="contribution-months" aria-hidden="true">
            <span v-for="m in range.months" :key="m.column" :style="{ gridColumn: m.column }">{{ m.name }}</span>
          </div>
          <div class="contribution-grid" @mouseleave="hovered = undefined">
            <template v-for="d of range.days" :key="d.id">
              <button v-if="d.count > 0" :data-level="d.tone" :aria-label="description(d.id)"
                :aria-pressed="d.id === selected" @mouseenter="hovered = d.id" @focus="hovered = d.id"
                @blur="hovered = undefined" @click="selected = selected === d.id ? undefined : d.id" />
              <i v-else :data-level="d.tone" aria-hidden="true" @mouseenter="hovered = d.count === 0 ? d.id : undefined" />
            </template>
          </div>
        </div>
      </div>
      <footer class="spread">
        <span>{{ focused !== undefined ? description(focused) : t('user.activityScope') }}</span>
        <span class="legend" aria-hidden="true">
          {{ t('user.fewer') }} <i v-for="n of [0, 1, 2, 3, 4]" :key="n" :data-level="n" /> {{ t('user.more') }}
        </span>
      </footer>
      <div class="contribution-list" v-if="selected !== undefined">
        <div class="spread">
          <strong>{{ description(selected) }}</strong>
          <button class="icon-btn" :aria-label="t('common.close')" @click="selected = undefined"><Icon name="x" /></button>
        </div>
        <router-link v-for="work in byDate.get(selected)" :key="work.kind + work.id" :to="routeFor(work.kind, work.id)">
          <span>{{ label(work.kind) }}</span>
          <b class="clamp">{{ work.title || excerpt(work.summary) || label(work.kind) }}</b>
          <Icon name="arrow-up-right" />
        </router-link>
      </div>
    </div>
  </section>
</template>

<style scoped>
.contributions { min-width: 0; margin: 30px 0; font-size: 13px; color: var(--muted); }
.contributions header { margin-bottom: 12px; gap: 10px; flex-wrap: wrap; }
.contributions h2 { color: var(--ink); font-size: 18px; }
.contributions h2 span { color: var(--muted); font-weight: 450; font-size: 14px; margin-left: 6px; }
.contributions select { color: var(--link); font: inherit; background: white; padding: 6px 11px; border: 1px solid var(--edge); border-radius: 8px; }
.activity-panel { border: 1px solid var(--edge); border-radius: 14px; padding: 18px 20px; }
.heatmap { display: flex; align-items: flex-start; gap: 8px; font-size: 11px; line-height: 1; }
.weekdays { width: 28px; flex: none; margin-top: 25px; display: grid; grid-template-rows: repeat(7, 1fr); gap: 3px; height: var(--grid-height); }
.weekdays > span { align-self: center; }
.scroll-grid { flex: 1; overflow-x: auto; min-width: 0; scrollbar-width: thin; }
.contribution-grid, .contribution-months {
  min-width: calc(var(--weeks) * 13px - 3px);
  max-width: calc(var(--weeks) * 18px - 3px);
  display: grid;
  grid-template-columns: repeat(var(--weeks), minmax(0, 1fr));
  gap: 3px;
}
.contribution-months { height: 25px; white-space: nowrap; }
.contribution-grid { grid-auto-flow: column; grid-template-rows: repeat(7, 1fr); padding-bottom: 3px; }
.heatmap { container-type: inline-size; --grid-height: calc((clamp(var(--weeks) * 13px - 3px, 100cqi - 36px, var(--weeks) * 18px - 3px) + 3px) / var(--weeks) * 7 - 3px); }
[data-level] { display: block; aspect-ratio: 1; border-radius: 3px; background-color: #eef2f5; box-shadow: inset 0 0 0 1px #163e6310; padding: 0; min-width: 0; }
[data-level='-1'] { visibility: hidden; }
[data-level='1'] { background-color: #bddad7; }
[data-level='2'] { background-color: #7bb6b1; }
[data-level='3'] { background-color: #428c88; }
[data-level='4'] { background-color: #226360; }
button[data-level]:is(:hover, :focus-visible, [aria-pressed='true']) { outline: 2px solid #244a5f; outline-offset: -1px; }
footer { font-size: 12px; flex-wrap: wrap; margin-top: 12px; gap: 9px; line-height: 1.7; }
.legend { display: inline-flex; align-items: center; gap: 4px; }
.legend i { width: 11px; }
.contribution-list { margin-top: 14px; border-top: 1px solid var(--edge); padding-top: 12px; }
.contribution-list strong { color: var(--ink); }
.contribution-list a { display: flex; align-items: center; gap: 12px; padding: 9px 0; }
.contribution-list b { color: var(--ink); font-weight: 520; font-size: 14px; flex: 1; overflow-wrap: anywhere; }
.contribution-list a:hover b { color: var(--link); }
@media (max-width: 640px) {
  .activity-panel { padding: 14px 10px; }
  .legend { margin-left: auto; }
  .contributions h2 { font-size: 16px; }
  .contributions h2 span { font-size: 12px; }
}
</style>
