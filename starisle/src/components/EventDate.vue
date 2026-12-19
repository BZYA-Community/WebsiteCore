<script setup lang="ts">
import { computed } from 'vue';
import { localize } from '../store';
import { t } from '../locales';
import { calendarDate, type Program } from '../data/programs';
const props = defineProps<{ entry: Program }>();
const date = computed(() => calendarDate(props.entry.starts));
</script>
<template>
  <div class="event-date" :class="'event-' + entry.kind" aria-hidden="true">
    <small
      >{{ entry.record ? t('common.published') : date.slice(0, 4) }} <span> / </span>
      {{ entry.record ? date.slice(0, 4) : localize(entry.format) }}</small
    >
    <strong>{{ date.slice(5, 7) }}<span>.</span>{{ date.slice(-2) }}</strong>
    <div><i v-for="n in 10" :key="n" :style="{ '--n': n }" /></div>
  </div>
</template>
<style>
.event-date {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  align-items: flex-start;
  flex-direction: column;
  justify-content: space-between;
  aspect-ratio: 2.24;
  width: 100%;
  border-radius: 14px;
  background: #e6ecf1;
  color: #354d68;
  padding: 6%;
  container-type: inline-size;
}
.event-date strong {
  font-size: 16cqw;
  line-height: 1.05;
  letter-spacing: -0.06em;
  font-weight: 620;
}
.event-date small {
  font-size: 3.7cqw;
  display: flex;
  gap: 10px;
  font-weight: 610;
}
.event-date span {
  opacity: 0.62;
}
.event-date > div {
  position: absolute;
  inset: 0;
  z-index: -1;
  transition: translate 0.6s var(--ease-out);
}
.event-date i {
  position: absolute;
  width: 50%;
  aspect-ratio: 1;
  border-radius: 100%;
  border: 1px solid currentColor;
  right: calc(var(--n) * 3% - 33%);
  top: calc(var(--n) * 3% - 20%);
  opacity: 0.34;
  transform: rotate(calc(var(--n) * 3deg));
}
.event-meetup,
.event-robot {
  background: #f4eee6;
  color: #6f523d;
}
.event-meetup i,
.event-robot i {
  border-radius: 15%;
}
.event-hackathon,
.event-report {
  background: #2e4355;
  color: #f3f0e8;
}
.event-hackathon i,
.event-report i {
  transform: rotate(48deg);
  border-radius: 4px;
  right: calc(var(--n) * 3% - 39%);
  top: calc(var(--n) * -1% + 16%);
}
a:hover .event-date > div {
  translate: -4% -3%;
}
</style>
