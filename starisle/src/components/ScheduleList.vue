<script setup lang="ts">
import { computed } from 'vue';
import { localize } from '../store';
import { t } from '../locales';
import {
  schedule,
  status,
  programTime,
  urgency,
  attended,
  useProgramClock,
  type Program,
} from '../data/programs';
const props = defineProps<{
  compact?: boolean;
  expanded?: boolean;
  entries?: Program[];
}>();
const now = useProgramClock();
const rows = computed(() =>
  (props.entries ?? schedule.value).filter(
    (p) => !props.compact || status(p, now.value) !== 'past',
  ),
);
const visible = computed(() =>
  props.compact ? rows.value.slice(0, props.expanded ? 3 : 2) : rows.value,
);
const date = (p: Program) =>
  props.compact
    ? new Intl.DateTimeFormat(t('common.enGb'), {
        timeZone: 'Asia/Shanghai',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        hourCycle: 'h23',
      }).format(new Date(p.starts))
    : programTime(p);
</script>
<template>
  <section class="agenda-list" :class="{ 'my-agenda': compact }" v-if="rows.length || !compact || expanded">
    <div v-if="compact" class="side-caption">
      <router-link to="/profile?tab=schedule"
        ><Icon name="calendar-dots" />{{ t('home.mySchedule') }}<Icon name="caret-right"
      /></router-link>
      <small>UTC+8</small>
    </div>
    <router-link
      v-for="p in visible"
      :key="p.id"
      :to="'/programs/' + p.id"
      class="agenda-entry"
      :class="{ 'profile-item': !compact }"
      :title="programTime(p)"
    >
      <div class="agenda-time">
        <span class="agenda-urgency" :class="'urgency-' + urgency(p, now).id">{{
          urgency(p, now).text
        }}</span>
        <time :datetime="p.starts">{{ date(p) }}</time>
        <span v-if="!compact && attended(p)" class="joined-mark confirmed"
          ><Icon name="check-circle-fill" />{{ t('common.attended') }}</span
        >
      </div>
      <strong>{{ localize(p.title) }}</strong>
    </router-link>
    <router-link v-if="rows.length > visible.length" to="/profile?tab=schedule" class="text-link agenda-more"
      >{{ t('home.fullSchedule') }}<Icon name="arrow-right"
    /></router-link>
    <p v-if="compact && !rows.length" class="agenda-none">
      {{ t('home.noUpcomingEvents') }} ·
      <router-link class="text-link" to="/programs">{{ t('home.programs') }}</router-link>
    </p>
    <div class="empty" v-else-if="!rows.length">
      <Icon name="calendar-dots" />
      <h2>{{ t('home.noProgramsOnYourSchedule') }}</h2>
      <router-link class="btn primary" to="/programs">{{ t('home.seePrograms') }}</router-link>
    </div>
  </section>
</template>
<style>
.agenda-list .side-caption,
.agenda-list .side-caption a,
.agenda-time {
  display: flex;
  align-items: center;
  gap: 7px;
}
.agenda-list .side-caption {
  justify-content: space-between;
}
.agenda-list .side-caption small {
  font-size: 11px;
  font-weight: 400;
}
.agenda-list .side-caption a:hover,
.agenda-entry:hover strong {
  color: var(--link);
}
.agenda-list .side-caption a .icon:last-child {
  font-size: 11px;
}
.agenda-entry {
  display: flex;
  flex-direction: column-reverse;
  gap: 7px;
  border-bottom: 1px solid var(--edge);
  padding: 22px 0;
}
.agenda-entry strong {
  line-height: 1.5;
  font-size: 17px;
  font-weight: 610;
  overflow-wrap: anywhere;
}
.agenda-time {
  gap: 8px;
  flex-wrap: wrap;
  font-size: 14px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.agenda-urgency {
  font-size: 12px;
  font-weight: 570;
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  border-radius: 5px;
  color: #4d6176;
  background: #eff3f6;
  line-height: 1.55;
}
.agenda-urgency.urgency-past {
  color: #626972;
  background: #f5f5f5;
}
.agenda-urgency.urgency-live {
  background: #f9e8e7;
  color: #983d32;
}
.agenda-urgency.urgency-soon {
  background: #fbf0de;
  color: #8e531a;
}
.agenda-urgency.urgency-near {
  background: #e5f1ef;
  color: #28615c;
}
.my-agenda .agenda-entry {
  border: 0;
  padding: 14px 0 0;
  gap: 5px;
}
.my-agenda .agenda-entry strong {
  font-size: 14px;
}
.my-agenda .agenda-time {
  font-size: 12px;
  gap: 4px 7px;
}
.my-agenda .agenda-urgency {
  font-size: 11px;
}
.agenda-more,
.agenda-none {
  margin-top: 14px;
  font-size: 13px;
}
.agenda-none {
  color: var(--muted);
}
</style>
