<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { t, en, account } from '../state'
import { today, dateKey, shift, chain, activityLog, sayingFor } from '../data/study'
import { trophies, bestTrophy, nextTrophy } from '../data/points'
const best = computed(() => Math.max(chain.value.record, account.value.streakRecord))
const selected = ref(today.value)
const line = computed(() => sayingFor(selected.value))
watch(today, (day, last) => {
  if (selected.value === last) selected.value = day
})
const month = computed(() => selected.value.slice(0, 7) + '-01')
const first = computed(() => new Date(month.value + 'T12:00:00'))
const title = computed(() =>
  first.value.toLocaleDateString(en.value ? 'en-US' : 'zh-CN', { month: 'long', year: 'numeric' }),
)
const week = computed(() => t('一 二 三 四 五 六 日', 'Mo Tu We Th Fr Sa Su').split(' '))
const cells = computed(() => {
  const offset = (first.value.getDay() + 6) % 7
  const rows: string[] = []
  for (let i = 0; i < offset; i++) rows.push('')
  for (let day = month.value; day.slice(0, 7) === month.value.slice(0, 7); day = shift(day, 1)) rows.push(day)
  return rows
})
function turn(n: number) {
  const d = new Date(first.value)
  d.setMonth(d.getMonth() + n)
  const date = dateKey(d)
  selected.value = date.slice(0, 7) === today.value.slice(0, 7) ? today.value : date
}
const label = (day: string) =>
  activityLog.value.has(day)
    ? sayingFor(day)
      ? t('已打卡', 'Checked in')
      : t('历史活跃', 'Previous activity')
    : chain.value.frozen.has(day)
      ? t('已冻结', 'Protected')
      : t('无记录', 'No activity')
</script>
<template>
  <div class="activity-area">
    <section class="calendar-panel">
      <header class="spread">
        <h2>{{ title }}</h2>
        <div class="row">
          <button class="text-link" @click="selected = today">{{ t('今天', 'Today') }}</button>
          <button class="icon-btn" @click="turn(-1)" :aria-label="t('上个月', 'Previous month')">
            <Icon name="caret-left" />
          </button>
          <button
            class="icon-btn"
            @click="turn(1)"
            :disabled="month.slice(0, 7) === today.slice(0, 7)"
            :aria-label="t('下个月', 'Next month')"
          >
            <Icon name="caret-right" />
          </button>
        </div>
      </header>
      <div class="month-grid">
        <span v-for="w in week" :key="w">{{ w }}</span>
        <template v-for="(d, i) in cells" :key="i">
          <button
            v-if="d"
            :aria-label="d + ' · ' + label(d)"
            :title="d + ' · ' + label(d)"
            :aria-pressed="d === selected"
            :aria-current="d === today ? 'date' : undefined"
            :disabled="d > today"
            :class="{ active: activityLog.has(d), ice: chain.frozen.has(d) }"
            @click="selected = d"
          >
            {{ Number(d.slice(-2)) }}<Icon v-if="chain.frozen.has(d)" name="snowflake" />
          </button>
          <span v-else />
        </template>
      </div>
      <div class="calendar-detail" aria-live="polite">
        <strong
          >{{ selected }} <span>{{ label(selected) }}</span></strong
        >
        <p v-if="line">{{ t(line[0]) }} · {{ t(line[1]) }}</p>
        <p v-if="chain.frozen.has(selected)">
          {{
            t(
              '自动使用 1 张冻结卡。当天保留连胜，不增加天数和积分。',
              'One freeze protected this streak. No days or points added.',
            )
          }}
        </p>
        <p v-else-if="!activityLog.has(selected)">
          {{
            selected === today
              ? t('今天还没打卡，点击上方按钮领取每日一言。', 'Check in above to reveal today’s quote.')
              : t('当天没有打卡记录。', 'No check-in on this date.')
          }}
        </p>
      </div>
    </section>
    <section class="trophy-panel">
      <div class="spread">
        <h2>{{ t('连胜奖杯', 'Streak trophies') }}</h2>
        <span class="muted">{{ t('最长 ' + best + ' 天', 'Best · ' + best + ' days') }}</span>
      </div>
      <p v-if="bestTrophy" class="honor">
        <Icon name="trophy-fill" /> {{ t('已获称号', 'Title') }} · {{ t(bestTrophy.title) }}
      </p>
      <div class="trophy-grid">
        <div v-for="cup of trophies" :key="cup.days" :class="{ won: best >= cup.days }">
          <span class="cup"
            ><Icon :name="best >= cup.days ? 'trophy-fill' : 'trophy'" /><Icon
              v-if="best >= cup.days"
              name="star-four"
          /></span>
          <strong>{{ t(cup.title) }}</strong>
          <small v-if="best >= cup.days">{{ t(cup.days + ' 天 · 已获得', cup.days + 'd · Earned') }}</small>
          <small v-else>{{ t('连续 ' + cup.days + ' 天', cup.days + ' day streak') }}</small>
        </div>
      </div>
      <div v-if="nextTrophy" class="toward-next">
        <div class="spread">
          <span>{{
            t(
              '距离「' + t(nextTrophy.title) + '」还有 ' + (nextTrophy.days - chain.count) + ' 天',
              nextTrophy.days - chain.count + ' days until ' + t(nextTrophy.title),
            )
          }}</span
          ><span>{{ chain.count }} / {{ nextTrophy.days }}</span>
        </div>
        <div class="progress"><i :style="{ width: (chain.count / nextTrophy.days) * 100 + '%' }" /></div>
      </div>
      <p class="activity-guide">
        {{
          t(
            '每天打卡领取一言，增加 1 点活跃度。按设备当地日期计算，每天限一次。课程、创作和活动单独计入积分。已获得的称号和奖杯永久保留。',
            'Check in once per local day for a quote and 1 activity point. Lessons, publishing and programs earn separate points. Titles and trophies are yours to keep.',
          )
        }}
      </p>
      <div class="activity-links row">
        <router-link to="/courses" class="text-link"
          ><Icon name="graduation-cap" />{{ t('学课程', 'Courses') }}</router-link
        >
        <router-link to="/write" class="text-link"
          ><Icon name="note-pencil" />{{ t('写文章', 'Write') }}</router-link
        >
        <router-link to="/projects/new" class="text-link"
          ><Icon name="stack" />{{ t('发项目', 'Publish') }}</router-link
        >
      </div>
    </section>
  </div>
</template>
<style scoped>
.activity-area {
  display: grid;
  grid-template-columns: minmax(310px, 0.95fr) 1.05fr;
  gap: clamp(32px, 5vw, 78px);
  font-size: 14px;
}
.activity-area h2 {
  font-size: 19px;
  line-height: 38px;
  letter-spacing: -0.02em;
}
.calendar-panel header .row {
  gap: 3px;
}
.calendar-panel .text-link {
  margin-right: 9px;
}
.month-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 9px 4px;
  justify-items: center;
  text-align: center;
  margin: 18px -6px 24px;
  font-variant-numeric: tabular-nums;
}
.month-grid > span {
  font-size: 12px;
  color: var(--muted);
  margin: 0 0 5px;
}
.month-grid button {
  position: relative;
  width: min(100%, 38px);
  aspect-ratio: 1;
  line-height: 1;
  display: grid;
  place-content: center;
  border-radius: 50%;
  transition:
    background-color 0.18s,
    outline-color 0.18s;
  outline: 1px solid transparent;
  outline-offset: 2px;
}
.month-grid button:disabled {
  color: #8a909c;
}
.month-grid .active {
  background: #faecdc;
  color: #884f1c;
  font-weight: 650;
}
.month-grid .ice {
  background: #e2eef9;
  color: #305a85;
}
.month-grid .ice .icon {
  position: absolute;
  right: -3px;
  bottom: -1px;
  font-size: 15px;
  background: white;
  border-radius: 50%;
}
.month-grid button:hover:enabled,
.month-grid [aria-pressed='true'] {
  outline-color: var(--link);
}
.month-grid [aria-current='date'] {
  background: #253f5a;
  color: white;
}
.month-grid [aria-current='date'].active {
  background: #985e27;
}
.calendar-detail {
  line-height: 1.7;
  padding-top: 18px;
  border-top: 1px solid var(--edge);
}
.calendar-detail span {
  margin-left: 7px;
  color: var(--link);
  font-size: 13px;
}
.calendar-detail p,
.activity-guide {
  font-size: 13px;
  color: var(--muted);
  margin-top: 6px;
  line-height: 1.8;
}
.trophy-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px 10px;
  text-align: center;
  margin: 24px 0 22px;
}
.cup {
  display: grid;
  place-items: center;
  width: 62px;
  height: 62px;
  position: relative;
  margin: 0 auto 9px;
  border-radius: 50%;
  background: #f4f5f7;
  color: #949da7;
  border: 1px solid #e4e7ed;
  outline: 1px dashed #cdd3d9;
  outline-offset: -6px;
  font-size: 28px;
}
.cup .icon + .icon {
  position: absolute;
  top: 1px;
  right: 1px;
  color: #97601e;
  fill: currentColor;
  background: white;
  border-radius: 50%;
  font-size: 14px;
}
.trophy-grid strong,
.trophy-grid small {
  display: block;
}
.trophy-grid strong {
  font-size: 14px;
}
.trophy-grid small {
  color: var(--muted);
  font-size: 12px;
  margin-top: 3px;
}
.won .cup {
  color: #995718;
  background: linear-gradient(140deg, #fff9f0, #f5dfc2);
  border-color: #e4bf8c;
  outline-color: #c79b61;
  animation: rise 0.6s var(--ease-out);
}
.won strong,
.honor {
  color: #945417;
}
.honor {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  margin-top: 5px;
}
.toward-next {
  font-size: 13px;
  margin: 20px 0;
}
.toward-next .progress {
  margin-top: 10px;
  height: 5px;
}
.activity-links {
  gap: 20px;
  margin-top: 16px;
  flex-wrap: wrap;
}
@media (max-width: 1000px) {
  .activity-area {
    gap: 30px;
  }
  .trophy-grid {
    gap: 22px 6px;
  }
}
@media (max-width: 740px) {
  .activity-area {
    grid-template-columns: 1fr;
  }
  .calendar-panel {
    max-width: 490px;
    width: 100%;
    margin: auto;
  }
  .month-grid {
    gap: 8px 4px;
  }
  .trophy-panel {
    border-top: 1px solid var(--edge);
    padding-top: 22px;
  }
}
@media (max-width: 410px) {
  .trophy-grid strong {
    font-size: 13px;
  }
  .activity-links {
    gap: 12px;
  }
  .activity-links a {
    font-size: 13px;
  }
  .month-grid button {
    width: min(100%, 34px);
  }
}
</style>
