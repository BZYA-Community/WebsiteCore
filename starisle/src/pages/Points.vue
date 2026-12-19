<script setup lang="ts">
import RewardCatalog from '../service/RewardCatalog.vue';
import { supportsOps } from '../service/operations';
import { connected } from '../service/env';
import { getWallet, wallet, paying, can } from '../service/client';
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { notify, localize } from '../store';
import { t } from '../locales';
import { activeToday, chain } from '../data/study';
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
} from '../data/points';
import Dialog from '../components/Dialog.vue';
import ActivityCalendar from '../components/ActivityCalendar.vue';
import StudyStreak from '../components/StudyStreak.vue';
import Rank from '../components/Rank.vue';
const route = useRoute();
const tabs = computed(
  () =>
    [
      ['activity', t('points.checkIns')],
      ['ledger', t('points.history')],
      ['redeem', t('points.redeemLabel')],
      ['rules', t('points.rules')],
    ] as const,
);
const tab = computed(
  () => tabs.value.find((x) => x[0] === route.query.tab)?.[0] || 'activity',
);
const rules = computed(
  () =>
    [
      [t('points.coursesLabel'), t('points.courseRules')],
      [t('points.publishing'), t('points.publicationRules')],
      [t('points.likesShares'), t('points.engagementRules')],
      [t('points.programs'), t('points.programRules')],
      [t('points.checkInStreaks'), t('points.streakRules')],
      [t('points.pointsLevels'), t('points.levelRules')],
    ] as const,
);
const confirming = ref(false);
const full = computed(() => chain.value.stock >= FREEZE_LIMIT);
const available = computed(
  () =>
    balance.value >= FREEZE_PRICE &&
    !full.value &&
    (!connected || (can('community.interact') && !paying.value)),
);
async function buy() {
  if (connected) {
    if (!available.value) return;
    if (await getWallet('freeze')) {
      confirming.value = false;
      notify(t('points.streakFreezeAdded'));
    }
    return;
  }
  confirming.value = false;
  if (purchaseCard()) notify(t('points.streakFreezeAdded'));
  else notify(t('points.balanceOrStockChangedPleaseTryAgain'));
}
const shown = ref(15);
watch(tab, () => {
  confirming.value = false;
  shown.value = 15;
});
</script>
<template>
  <section class="content wallet">
    <header class="page-head">
      <h1>{{ t('points.points') }}</h1>
      <router-link to="/profile" class="text-link"
        ><Icon name="user-circle" />{{ t('common.profile') }}</router-link
      >
    </header>
    <div v-if="connected && !wallet" class="empty">
      <p>
        {{
          can('post.view')
            ? t('points.loadingPoints')
            : t('points.thisAccountDoesNotHaveAccess')
        }}
      </p>
      <button class="text-link" @click="getWallet()" v-if="can('post.view')">{{ t('common.retry') }}</button>
    </div>
    <template v-else>
      <section class="wallet-overview">
        <router-link to="/points?tab=redeem" class="funds">
          <span><Icon name="coins" />{{ t('points.available') }}</span>
          <strong>{{ balance }}</strong>
          <small>{{ t('points.redeemPoints') }}<Icon name="arrow-right" /></small>
        </router-link>
        <router-link class="wallet-level" to="/points?tab=rules">
          <div class="spread">
            <Rank /><span>{{ t('points.earned') }} {{ earned }}</span>
          </div>
          <div class="progress"><i :style="{ width: tierPercent + '%' }" /></div>
          <small>{{
            nextTier
              ? t('points.pointsMoreToLevel', { points: nextTier.min - earned, level: localize(nextTier.name) })
              : t('points.highestLevelReached')
          }}</small>
        </router-link>
        <router-link to="/points?tab=activity" class="active-stat">
          <span><Icon name="fire-fill" />{{ t('points.checkInStreak') }}</span>
          <strong
            >{{ chain.count }} <em>{{ t('points.day', chain.count) }}</em></strong
          >
          <small>{{
            bestTrophy
              ? localize(bestTrophy.title)
              : activeToday
                ? t('points.checkedInToday')
                : t('points.checkInToday')
          }}</small>
        </router-link>
      </section>
      <nav class="menu-tabs" :aria-label="t('points.points')">
        <router-link
          v-for="[key, label] in tabs"
          :key="key"
          :to="'/points?tab=' + key"
          :aria-current="tab === key ? 'page' : undefined"
          :class="{ active: tab === key }"
          >{{ label }}</router-link
        >
      </nav>
      <div :key="tab" class="wallet-body enter">
        <template v-if="tab === 'activity'">
          <StudyStreak center />
          <ActivityCalendar />
          <router-link to="/points?tab=redeem" class="ice-link"
            ><Icon name="snowflake" /><span
              >{{ t('points.freezeCard') }} ·
              {{ t('points.countInStock', { count: chain.stock }) }}</span
            ><span class="text-link">{{ t('points.redeem') }} <Icon name="caret-right" /></span
          ></router-link>
        </template>
        <template v-else-if="tab === 'ledger'">
          <p class="subnote">
            {{
              t('points.newestDatesFirstLikesAndSharesAre')
            }}
          </p>
          <ul class="ledger">
            <li v-for="row in ledger.slice(0, shown)" :key="row.id">
              <time>{{ row.day || t('points.previous') }}</time
              ><strong>{{ row.label }}</strong>
              <router-link v-if="row.path" :to="row.path"
                >{{ row.detail }} <Icon name="arrow-up-right" /></router-link
              ><span v-else>{{ row.detail }}</span>
              <b :class="{ negative: row.amount < 0 }">{{ row.amount > 0 ? '+' : '' }}{{ row.amount }}</b>
            </li>
          </ul>
          <p class="empty" v-if="!ledger.length">
            {{
              t('points.completeLessonWriteStoryOrShareProject')
            }}
          </p>
          <button class="btn soft" v-if="shown < ledger.length" @click="shown += 15">
            {{ t('points.showMore') }}
          </button>
        </template>
        <div v-else-if="tab === 'redeem'" class="exchange">
          <div class="freeze-product">
            <div class="snowmark"><Icon name="snowflake" /></div>
            <div>
              <h2>{{ t('points.freezeCard') }}</h2>
              <p>
                {{
                  t('points.oneCardAutomaticallyProtectsOneMissedDay')
                }}
              </p>
              <span>{{ t('points.inStock') }} {{ chain.stock }} / {{ FREEZE_LIMIT }}</span>
            </div>
            <div class="price">
              <strong>{{ t('points.pricePointsEach', { price: FREEZE_PRICE }) }}</strong>
              <button class="btn primary" :disabled="!available" @click="confirming = true">
                {{
                  full
                    ? t('common.limitReached')
                    : available
                      ? t('points.getOne')
                      : t('points.needShortfallMore', { shortfall: FREEZE_PRICE - balance })
                }}
              </button>
            </div>
          </div>
          <p class="subnote">
            {{
              t('points.appliesFromDayPurchaseUsageSettledNext')
            }}
          </p>
          <h2>{{ t('points.apiCreditsAndMerchandise') }}</h2>
          <RewardCatalog v-if="supportsOps" />
          <div v-else class="empty">{{ t('points.nothingAvailableYet') }}</div>
          <Dialog
            v-if="confirming"
            :title="t('points.getAStreakFreeze')"
            @close="confirming = false"
          >
            <p>
              {{
                t('points.spendPricePointsOnOneCardYou', { price: FREEZE_PRICE, remaining: balance - FREEZE_PRICE })
              }}
            </p>
            <p class="subnote">
              {{
                t('points.usedAutomaticallyOnMissedDayCannotRestore')
              }}
            </p>
            <div class="confirm-actions row">
              <button class="btn soft" @click="confirming = false">{{ t('common.cancel') }}</button
              ><button class="btn primary" :disabled="!available" @click="buy">
                {{ t('points.confirm') }}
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
              <strong>Lv.{{ i + 1 }} {{ localize(rank.name) }}</strong
              ><span>{{ t('points.pointsPts', { points: rank.min }) }}</span>
            </div>
          </div>
          <dl>
            <div v-for="[title, body] of rules" :key="title">
              <dt>{{ title }}</dt>
              <dd>{{ body }}</dd>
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
