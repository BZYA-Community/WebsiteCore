<script setup lang="ts">
import { connected } from '../service/env'
import { wallet, getWallet, paying, can } from '../service/client'
import { ref, watch } from 'vue'
import { week, currentStreak, activeToday, dailyLine, today, checkIn, activityLog } from '../data/study'
import { t } from '../state'
import Dialog from './Dialog.vue'
const props = defineProps<{ compact?: boolean; inline?: boolean; center?: boolean }>()
const open = ref(false)
const unlocked = ref(false)
watch(today, () => {
  open.value = false
  unlocked.value = false
})
async function claim() {
  if (connected) {
    if (!activeToday.value) {
      if (!can('community.interact') || paying.value || !(await getWallet('checkin'))?.checked) return
      unlocked.value = true
    }
  } else if (checkIn()) unlocked.value = true
  if (!props.inline && !props.center) open.value = true
}
</script>
<template>
  <div
    v-if="!connected || wallet"
    class="study-streak"
    :class="{ compact, 'daily-inline': inline, 'daily-center': center }"
  >
    <div class="streak-caption">
      <span v-if="center" class="daily-heading"
        ><Icon name="quotes" />{{ t('每日一言', 'Daily quote') }}</span
      >
      <router-link
        v-else
        to="/points?tab=activity"
        class="streak-link"
        :title="t('打卡日历与奖杯', 'Calendar and trophies')"
      >
        <Icon name="fire-fill" />
        <strong>{{
          inline
            ? t('连续打卡 ' + currentStreak + ' 天', currentStreak + '-day streak')
            : t('活跃 ' + currentStreak + ' 天', currentStreak + 'd streak')
        }}</strong>
        <Icon name="caret-right" />
      </router-link>
      <button
        v-if="!activeToday || (!inline && !center)"
        type="button"
        class="daily-claim"
        :disabled="connected && (paying || (!activeToday && !can('community.interact')))"
        :class="{ claimed: activeToday }"
        :title="activeToday ? t('查看每日一言', 'Show daily quote') : undefined"
        @click="claim"
      >
        <Icon v-if="activeToday" name="check-bold" />
        {{ activeToday ? t('已签', 'Done') : center ? t('打卡领取', 'Check in') : t('打卡', 'Check in') }}
      </button>
      <span v-else class="claimed"><Icon name="check-bold" />{{ t('已打卡', 'Done') }}</span>
    </div>
    <div v-if="inline || center" class="daily-content" aria-live="polite">
      <div v-if="dailyLine" :key="today" class="daily-line">
        <p>{{ t(dailyLine[0]) }}</p>
        <div>
          <cite>{{ t(dailyLine[1]) }}</cite
          ><span v-if="unlocked">{{ t('活跃度 +1', 'Activity +1') }}</span>
        </div>
      </div>
      <span v-else class="daily-hint">{{
        center
          ? t(
              '每天打卡一次，领取一言和 1 点活跃度。',
              'Check in each day to get a quote and 1 activity point.',
            )
          : t('领取每日一言 · 活跃度 +1', 'Daily quote · Activity +1')
      }}</span>
      <span v-if="center" class="total-activity"
        >{{ t('累计活跃度', 'Total activity') }}
        {{ connected ? (wallet?.total_checkins ?? activityLog.size) : activityLog.size }}</span
      >
    </div>
    <router-link
      v-if="!compact && !center"
      class="streak-week"
      to="/points?tab=activity"
      :aria-label="t('打卡日历与奖杯', 'Calendar and trophies')"
    >
      <span
        v-for="entry in week"
        :key="entry.day"
        :class="{ checked: entry.done, frozen: entry.frozen, today: entry.isToday }"
        :title="
          entry.day +
          ' · ' +
          (entry.done
            ? t('已打卡', 'Checked in')
            : entry.frozen
              ? t('已冻结', 'Protected')
              : t('未打卡', 'Missed'))
        "
      >
        <Icon v-if="entry.done" name="check-bold" /><Icon
          v-else-if="entry.frozen"
          name="snowflake"
        /><template v-else>{{ entry.label }}</template>
      </span>
    </router-link>
    <Dialog
      v-if="open && dailyLine"
      class="daily-dialog"
      :title="t('每日一言', 'Daily quote')"
      @close="open = false"
    >
      <div class="daily-line">
        <p>{{ t(dailyLine[0]) }}</p>
        <cite>{{ t(dailyLine[1]) }}</cite>
      </div>
      <div class="spread">
        <span
          ><Icon name="check-circle-fill" /> {{ t('已打卡 · 活跃度 +1', 'Checked in · Activity +1') }}</span
        >
        <router-link class="text-link" to="/points?tab=activity" @click="open = false"
          >{{ t('打卡记录', 'Calendar') }} <Icon name="arrow-right"
        /></router-link>
      </div>
    </Dialog>
  </div>
</template>
<style>
.study-streak {
  padding: 15px 7px;
  border-top: 1px solid var(--edge);
  margin: 12px 0;
  color: #414853;
  --daily-ink: #885020;
}
.streak-caption,
.streak-link,
.daily-heading,
.daily-claim,
.streak-caption .claimed,
.daily-line > div,
.daily-dialog .spread > span {
  display: flex;
  align-items: center;
  gap: 5px;
}
.streak-caption,
.daily-line > div {
  justify-content: space-between;
  font-size: 13px;
}
.streak-link {
  min-height: 33px;
  gap: 4px;
}
.streak-link strong {
  font-weight: 580;
  white-space: nowrap;
}
.streak-link > .icon:first-child {
  color: #b37538;
  font-size: 16px;
}
.streak-link > .icon:last-child {
  font-size: 11px;
  color: var(--muted);
}
.streak-link:hover strong {
  color: var(--link);
}
.daily-claim {
  flex: none;
  justify-content: center;
  min-height: 32px;
  padding: 5px 13px;
  border-radius: 20px;
  color: #fff;
  background: var(--action);
  font-weight: 590;
  transition:
    background 0.18s,
    transform 0.18s;
}
.daily-claim:hover {
  background: #1c354f;
}
.daily-claim:active {
  transform: scale(0.96);
}
.streak-caption .claimed,
.daily-dialog .spread > span {
  color: #20675f;
  font-size: 12px;
  font-weight: 560;
  background: transparent;
}
.daily-claim.claimed {
  padding: 4px 0 4px 3px;
}
.daily-claim.claimed:hover {
  text-decoration: underline;
}
.daily-heading {
  color: var(--daily-ink);
  font-size: 15px;
  font-weight: 610;
}
.daily-content {
  margin-top: 7px;
  line-height: 1.65;
  font-size: 13px;
}
.daily-line {
  animation: daily-in 0.45s var(--ease-out) both;
}
.daily-line p {
  font-size: 14px;
  font-weight: 520;
  color: var(--ink);
  text-wrap: pretty;
}
.daily-line div {
  flex-wrap: wrap;
  margin-top: 4px;
}
.daily-line cite,
.daily-hint,
.total-activity {
  color: var(--muted);
  font-size: 12px;
  font-style: normal;
}
.daily-line span {
  font-size: 12px;
  color: var(--daily-ink);
}
.daily-center {
  margin: 0 0 25px;
  padding: 18px 23px;
  border: 0;
  border-radius: 13px;
  background: #faf7f1;
}
.daily-center .daily-content {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.daily-center .daily-line p,
.daily-dialog .daily-line p {
  font-size: 17px;
}
.daily-center .daily-hint,
.daily-center cite,
.daily-center .total-activity {
  font-size: 14px;
}
.daily-dialog .daily-line {
  padding: 24px;
  background: #faf7f1;
  border-radius: 12px;
  margin: 20px 0 24px;
  line-height: 1.8;
}
.daily-dialog .daily-line cite {
  font-size: 14px;
  display: block;
  margin-top: 8px;
}
.streak-week {
  margin: 12px 0 0;
  display: flex;
  gap: 3px;
  justify-content: space-between;
  max-width: 280px;
}
.streak-week span {
  width: 20px;
  height: 20px;
  display: grid;
  place-content: center;
  font-size: 10px;
  color: #575f6b;
  font-variant-numeric: tabular-nums;
  border-radius: 50%;
  background: #edeff1;
}
.streak-week .today {
  outline: 1px solid #bf955f;
  color: #905520;
  background: #fff9f2;
}
.streak-week .checked {
  background: #985e27;
  color: white;
  outline: 0;
}
.streak-week .frozen {
  color: #305982;
  background: #e0ebf7;
  font-size: 13px;
}
.study-streak.compact {
  padding: 6px 0;
  border: 0;
  margin: 0;
}
.study-streak.compact .streak-caption {
  font-size: 12px;
  gap: 10px;
}
.compact .daily-claim {
  padding-inline: 10px;
}
.rail-bottom .daily-claim {
  font-size: 12px;
  padding-inline: 9px;
}
.rail-bottom .streak-link > .icon:last-child,
.compact .streak-link > .icon:last-child {
  display: none;
}
.rail-bottom .streak-caption {
  gap: 2px;
  flex-wrap: wrap;
}
.rail-bottom .daily-claim.claimed {
  padding-inline: 0;
}
@keyframes daily-in {
  from {
    opacity: 0;
    transform: translateY(4px);
    clip-path: inset(0 0 100% 0);
  }
  to {
    opacity: 1;
    transform: none;
    clip-path: inset(0);
  }
}
</style>
