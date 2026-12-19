<script setup lang="ts">
import RewardCatalog from '../service/RewardCatalog.vue'
import { supportsOps } from '../service/operations'
import { connected } from '../service/env'
import { getWallet, wallet, paying, can } from '../service/client'
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { t, words as w, notify } from '../state'
import { activeToday, chain } from '../data/study'
import {
  balance,
  earned,
  recordPoints,
  tierPercent,
  tiers,
  tierIndex,
  nextTier,
  bestTrophy,
  ledger,
  purchaseCard,
  FREEZE_PRICE,
  FREEZE_LIMIT,
} from '../data/points'
import Dialog from '../components/Dialog.vue'
import ActivityCalendar from '../components/ActivityCalendar.vue'
import StudyStreak from '../components/StudyStreak.vue'
import Rank from '../components/Rank.vue'
const route = useRoute()
const tabs = [
  ['activity', w('打卡与奖杯', 'Check-ins')],
  ['ledger', w('积分明细', 'History')],
  ['redeem', w('积分兑换', 'Redeem')],
  ['rules', w('积分规则', 'Rules')],
] as const
const tab = computed(() => tabs.find((x) => x[0] === route.query.tab)?.[0] || 'activity')
const rules = [
  [
    w('学习课程', 'Courses'),
    w(
      '每个课节首次完成 +5，每门课最多计 15 节。默认首次通过结课测验 +30，全部完成 +60。管理员可为每门课调整测验和结课分值。',
      'Earn 5 per new lesson for up to 15 lessons per course. Defaults are 30 for a first quiz pass and 60 for graduation. Instructors can change these amounts.',
    ),
  ],
  [
    w('发布创作', 'Publishing'),
    w(
      '原创项目 +200，论文 +350，两类合计每天限 1 件。专栏文章每篇 +50，每天限 2 篇。重复内容、重复项目链接和同步到动态的副本不重复计分。',
      'Earn 200 for a project or 350 for a paper (one work per day) and 50 each for up to two stories. Duplicate content, repeated project links and feed copies do not earn extra points.',
    ),
  ],
  [
    w('获赞与分享', 'Likes and shares'),
    w(
      '项目、论文和文章每获他人点赞，作者 +10 分。每被他人分享一次，作者 +15 分。成功复制分享链接时记录分享。每人每篇每种操作只计一次，取消点赞会扣回 10 分。自己操作、闲聊和评论不计分。',
      'Authors get 10 per like and 15 per share from another person on a project, paper or story. A copied link counts as a share here. Once per person, action and work. Unliking reverses 10 points. Self-reactions, posts and comments earn none.',
    ),
  ],
  [
    w('参加活动', 'Programs'),
    w(
      '活动最高 +150，在管理员确认参与后按标注分值发放一次。仅报名不计分。',
      'Programs pay up to 150 once when an administrator confirms participation. Registration alone earns no points.',
    ),
  ],
  [
    w('连续打卡', 'Check-in streaks'),
    w(
      '每段连胜的第 3 天 +5，之后每满 7 天 +10。冻结日只保留进度。断签后重新累计天数，已获得的奖励保留。',
      'Earn 5 on day three of each streak and 10 on every seventh day. Frozen days preserve progress. A broken streak resets the count and keeps your rewards.',
    ),
  ],
  [
    w('积分与等级', 'Points and levels'),
    w(
      '兑换只消耗可用积分。等级按累计积分达到过的最高值计算，已解锁的称号会保留。',
      'Only the available balance is spent. Levels use your highest lifetime earnings. Unlocked titles stay with you.',
    ),
  ],
] as const
const confirming = ref(false)
const full = computed(() => chain.value.stock >= FREEZE_LIMIT)
const available = computed(
  () =>
    balance.value >= FREEZE_PRICE &&
    !full.value &&
    (!connected || (can('community.interact') && !paying.value)),
)
async function buy() {
  if (connected) {
    if (!available.value) return
    if (await getWallet('freeze')) {
      confirming.value = false
      notify(t('已兑换 1 张连胜冻结卡', 'Streak freeze added'))
    }
    return
  }
  confirming.value = false
  if (purchaseCard()) notify(t('已兑换 1 张连胜冻结卡', 'Streak freeze added'))
  else notify(t('可用积分或持有数量已变化，请重试。', 'Your balance or stock changed. Please try again.'))
}
const shown = ref(15)
watch(tab, () => {
  confirming.value = false
  shown.value = 15
})
</script>
<template>
  <section class="content wallet">
    <header class="page-head">
      <h1>{{ t('积分中心', 'Points') }}</h1>
      <router-link to="/profile" class="text-link"
        ><Icon name="user-circle" />{{ t('个人主页', 'Profile') }}</router-link
      >
    </header>
    <div v-if="connected && !wallet" class="empty">
      <p>
        {{
          can('post.view')
            ? t('正在加载积分记录', 'Loading points')
            : t('当前账号没有此权限。', 'This account does not have access.')
        }}
      </p>
      <button class="text-link" @click="getWallet()" v-if="can('post.view')">{{ t('重试', 'Retry') }}</button>
    </div>
    <template v-else>
      <section class="wallet-overview">
        <router-link to="/points?tab=redeem" class="funds">
          <span><Icon name="coins" />{{ t('可用积分', 'Available') }}</span>
          <strong>{{ balance }}</strong>
          <small>{{ t('去兑换', 'Redeem points') }}<Icon name="arrow-right" /></small>
        </router-link>
        <router-link class="wallet-level" to="/points?tab=rules">
          <div class="spread">
            <Rank /><span>{{ t('累计', 'Earned') }} {{ earned }}</span>
          </div>
          <div class="progress"><i :style="{ width: tierPercent + '%' }" /></div>
          <small>{{
            nextTier
              ? t(
                  '再获 ' + (nextTier.min - earned) + ' 分升至「' + t(nextTier.name) + '」',
                  nextTier.min - earned + ' more to ' + t(nextTier.name),
                )
              : t('已达最高等级', 'Highest level reached')
          }}</small>
        </router-link>
        <router-link to="/points?tab=activity" class="active-stat">
          <span><Icon name="fire-fill" />{{ t('连续打卡', 'Check-in streak') }}</span>
          <strong
            >{{ chain.count }} <em>{{ t('天', chain.count === 1 ? 'day' : 'days') }}</em></strong
          >
          <small>{{
            bestTrophy
              ? t(bestTrophy.title)
              : activeToday
                ? t('今日已打卡', 'Checked in today')
                : t('今日待打卡', 'Check in today')
          }}</small>
        </router-link>
      </section>
      <nav class="menu-tabs" :aria-label="t('积分中心', 'Points')">
        <router-link
          v-for="[key, label] in tabs"
          :key="key"
          :to="'/points?tab=' + key"
          :aria-current="tab === key ? 'page' : undefined"
          :class="{ active: tab === key }"
          >{{ t(label) }}</router-link
        >
      </nav>
      <div :key="tab" class="wallet-body enter">
        <template v-if="tab === 'activity'">
          <StudyStreak center />
          <ActivityCalendar />
          <router-link to="/points?tab=redeem" class="ice-link"
            ><Icon name="snowflake" /><span
              >{{ t('连胜冻结卡', 'Streak freeze') }} ·
              {{ t('持有 ' + chain.stock + ' 张', chain.stock + ' in stock') }}</span
            ><span class="text-link">{{ t('去兑换', 'Redeem') }} <Icon name="caret-right" /></span
          ></router-link>
        </template>
        <template v-else-if="tab === 'ledger'">
          <p class="subnote">
            {{
              t(
                '按日期倒序排列。获赞和分享按作品发布日期归集，显示当前有效分值。',
                'Newest dates first. Likes and shares are grouped by publication date.',
              )
            }}
          </p>
          <ul class="ledger">
            <li v-for="row in ledger.slice(0, shown)" :key="row.id">
              <time>{{ row.day || t('早期记录', 'Previous') }}</time
              ><strong>{{ row.label }}</strong>
              <router-link v-if="row.path" :to="row.path"
                >{{ row.detail }} <Icon name="arrow-up-right" /></router-link
              ><span v-else>{{ row.detail }}</span>
              <b :class="{ negative: row.amount < 0 }">{{ row.amount > 0 ? '+' : '' }}{{ row.amount }}</b>
            </li>
          </ul>
          <p class="empty" v-if="!ledger.length">
            {{
              t(
                '还没有积分记录。可以从学一节课、写文章或发布项目开始。',
                'Complete a lesson, write a story or share a project to get started.',
              )
            }}
          </p>
          <button class="btn soft" v-if="shown < ledger.length" @click="shown += 15">
            {{ t('显示更多', 'Show more') }}
          </button>
        </template>
        <div v-else-if="tab === 'redeem'" class="exchange">
          <div class="freeze-product">
            <div class="snowmark"><Icon name="snowflake" /></div>
            <div>
              <h2>{{ t('连胜冻结卡', 'Streak freeze') }}</h2>
              <p>
                {{
                  t(
                    '漏签一天，自动消耗一张，保住已有连胜。可连续使用，最多持有 2 张。',
                    'One card automatically protects one missed day during a streak. Cards can cover consecutive days. Hold up to two.',
                  )
                }}
              </p>
              <span>{{ t('已持有', 'In stock') }} {{ chain.stock }} / {{ FREEZE_LIMIT }}</span>
            </div>
            <div class="price">
              <strong>{{ t(FREEZE_PRICE + ' 积分 / 张', FREEZE_PRICE + ' points each') }}</strong>
              <button class="btn primary" :disabled="!available" @click="confirming = true">
                {{
                  full
                    ? t('已达上限', 'Limit reached')
                    : available
                      ? t('兑换一张', 'Get one')
                      : t(
                          '还差 ' + (FREEZE_PRICE - balance) + ' 分',
                          'Need ' + (FREEZE_PRICE - balance) + ' more',
                        )
                }}
              </button>
            </div>
          </div>
          <p class="subnote">
            {{
              t(
                '从兑换当天起生效，隔天自动结算。冻结日不增加活跃天数或积分，无法恢复已经中断的连胜。',
                'Applies from the day of purchase. Usage is settled the next day. It adds neither activity days nor points and cannot restore a broken streak.',
              )
            }}
          </p>
          <h2>{{ t('API 额度与学院周边', 'API credits and merchandise') }}</h2>
          <RewardCatalog v-if="supportsOps" />
          <div v-else class="empty">{{ t('暂无可兑换内容', 'Nothing available yet') }}</div>
          <Dialog
            v-if="confirming"
            :title="t('兑换连胜冻结卡', 'Get a streak freeze')"
            @close="confirming = false"
          >
            <p>
              {{
                t(
                  '使用 ' +
                    FREEZE_PRICE +
                    ' 积分兑换 1 张，兑换后剩余 ' +
                    (balance - FREEZE_PRICE) +
                    ' 积分。',
                  'Spend ' +
                    FREEZE_PRICE +
                    ' points on one card. You will have ' +
                    (balance - FREEZE_PRICE) +
                    ' left.',
                )
              }}
            </p>
            <p class="subnote">
              {{
                t(
                  '漏签时自动使用，无法补回已中断的连胜。',
                  'Used automatically on a missed day. It cannot restore a broken streak.',
                )
              }}
            </p>
            <div class="confirm-actions row">
              <button class="btn soft" @click="confirming = false">{{ t('取消', 'Cancel') }}</button
              ><button class="btn primary" :disabled="!available" @click="buy">
                {{ t('确认兑换', 'Confirm') }}
              </button>
            </div>
          </Dialog>
        </div>
        <template v-else>
          <div class="level-line">
            <div
              v-for="(rank, i) of tiers"
              :key="rank.min"
              :style="{ color: rank.color }"
              :class="{ current: i === tierIndex }"
            >
              <Icon :name="rank.min <= recordPoints ? 'medal-fill' : 'medal'" />
              <strong>Lv.{{ i + 1 }} {{ t(rank.name) }}</strong
              ><span>{{ t(rank.min + ' 分', rank.min + ' pts') }}</span>
            </div>
          </div>
          <dl>
            <div v-for="[title, body] of rules" :key="title[0]">
              <dt>{{ t(title) }}</dt>
              <dd>{{ t(body) }}</dd>
            </div>
          </dl>
        </template>
      </div>
    </template>
  </section>
</template>
<style scoped>
.wallet {
  max-width: 1190px;
}
.wallet-overview {
  display: grid;
  grid-template-columns: 0.8fr 1.4fr 1fr;
  align-items: center;
  padding: 26px 0;
  background: #f5f7f9;
  border-radius: 16px;
  margin-bottom: 23px;
}
.wallet-overview a {
  padding: 0 clamp(22px, 3vw, 47px);
  display: grid;
  gap: 4px;
}
.wallet-overview a + a {
  border-left: 1px solid #dce2e9;
}
.wallet-overview a:hover small {
  color: var(--link);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.wallet-overview a > span,
.wallet-overview small {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
}
.wallet-overview strong {
  font-size: 38px;
  font-weight: 670;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
  line-height: 1.3;
}
.wallet-overview strong em {
  font-style: normal;
  font-size: 16px;
}
.funds > span .icon {
  color: var(--link);
  font-size: 18px;
}
.wallet-overview .active-stat .icon {
  color: #af6825;
}
.wallet-overview small,
.wallet-level .spread > span:last-child,
.subnote,
.freeze-product p,
.ledger time {
  color: var(--muted);
  font-size: 13px;
  line-height: 1.75;
}
.wallet-level .points-rank {
  font-size: 15px;
}
.wallet-level .progress {
  margin: 10px 0 6px;
  height: 6px;
}
.wallet-level .spread {
  gap: 6px;
  flex-wrap: wrap;
}
.wallet-body {
  margin-top: 28px;
}
.ice-link {
  font-size: 14px;
  margin-top: 32px;
  padding: 18px 20px;
  border: 1px solid var(--edge);
  border-radius: 12px;
  display: flex;
  align-items: center;
  gap: 12px;
}
.ice-link > .icon {
  font-size: 24px;
  color: var(--link);
}
.ice-link .text-link {
  margin-left: auto;
}
.ice-link:hover {
  background: #f8fafb;
}
.ledger,
.wallet dl {
  margin: 18px 0;
  font-size: 14px;
}
.ledger li,
.wallet dl > div {
  display: grid;
  align-items: baseline;
  grid-template-columns: 108px 145px 1fr 46px;
  gap: 8px 16px;
  padding: 20px 0;
  border-bottom: 1px solid var(--edge);
}
.ledger li > a,
.ledger li > span {
  color: var(--muted);
}
.ledger li > a:hover {
  color: var(--link);
  text-decoration: underline;
}
.ledger li > b {
  color: #226454;
  text-align: right;
}
.ledger li > b.negative {
  color: var(--warm);
}
.freeze-product {
  display: grid;
  grid-template-columns: auto 1fr auto;
  gap: clamp(16px, 2.2vw, 32px);
  align-items: center;
  border: 1px solid var(--edge);
  border-radius: 14px;
  padding: 26px;
  margin-bottom: 14px;
}
.freeze-product p {
  margin: 6px 0 8px;
  font-size: 14px;
  max-width: 510px;
}
.freeze-product span {
  color: var(--link);
  font-size: 13px;
}
.price {
  text-align: center;
  font-size: 14px;
  display: grid;
  gap: 12px;
}
.snowmark {
  font-size: 52px;
  color: #456b92;
  background: linear-gradient(130deg, #f2f7fc, #dce7f1);
  display: grid;
  place-items: center;
  width: 95px;
  aspect-ratio: 1;
  border-radius: 50%;
}
.exchange h2 {
  font-size: 19px;
}
.exchange > h2 {
  margin: 50px 0 4px;
}
.exchange .empty {
  margin-top: 14px;
  border-radius: 14px;
  background: #fafafa;
  padding: 46px 16px;
}
.confirm-actions {
  justify-content: flex-end;
  gap: 12px;
  margin-top: 24px;
}
.dialog-body .subnote {
  margin-top: 8px;
}
.level-line {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 4px;
}
.level-line div {
  display: grid;
  padding: 16px 5px;
  gap: 5px;
  justify-items: center;
  font-size: 14px;
  border: 1px solid transparent;
  border-radius: 12px;
}
.level-line div.current {
  background: var(--wash);
  border-color: currentColor;
}
.level-line .icon {
  font-size: 28px;
}
.level-line span {
  font-size: 13px;
}
.wallet dl > div {
  grid-template-columns: 145px 1fr;
  line-height: 1.85;
}
.wallet dt {
  font-weight: 650;
}
.wallet dd {
  color: var(--muted);
}
@media (max-width: 760px) {
  .wallet-overview {
    grid-template-columns: 1fr 1fr;
    padding: 18px 0;
    row-gap: 16px;
    margin-bottom: 14px;
  }
  .wallet-overview a {
    padding: 0 20px;
  }
  .wallet-overview strong {
    font-size: 31px;
  }
  .wallet-overview .wallet-level {
    grid-column: 1/-1;
    grid-row: 2;
    border: none;
  }
  .wallet-level .progress {
    margin: 6px 0;
  }
  .wallet-body {
    margin-top: 22px;
  }
  .wallet .menu-tabs {
    gap: 0;
    justify-content: space-between;
  }
  .wallet .menu-tabs a {
    font-size: 14px;
  }
  .ledger li {
    grid-template-columns: 1fr auto;
    gap: 6px;
  }
  .ledger li time {
    grid-row: 3;
  }
  .ledger li > b {
    grid-column: 2;
    grid-row: 1;
  }
  .ledger li > a,
  .ledger li > span {
    grid-column: 1/-1;
  }
  .freeze-product {
    grid-template-columns: auto 1fr;
    padding: 18px;
  }
  .snowmark {
    width: 62px;
    font-size: 36px;
  }
  .price {
    grid-column: 1/-1;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .level-line {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
  }
  .level-line div {
    min-width: 30%;
    font-size: 13px;
  }
  .wallet dl > div {
    grid-template-columns: 1fr;
  }
  .ice-link {
    gap: 6px;
    padding: 14px 10px;
    font-size: 13px;
  }
  .ice-link .text-link {
    font-size: 13px;
    white-space: nowrap;
  }
}
@media (max-width: 370px) {
  .wallet .menu-tabs a {
    font-size: 12px;
  }
  .wallet-overview a {
    padding: 0 12px;
  }
  .wallet-overview small {
    font-size: 12px;
  }
  .wallet-overview a > span {
    font-size: 13px;
  }
  .ice-link > .icon {
    display: none;
  }
}
</style>
