<script setup lang="ts">
import { ref, computed } from 'vue';
import { api, can, wallet, getWallet, problem, day } from './client';
import { sameOriginMedia } from './env';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';

type Item = {
  id: number;
  name: string;
  description: string;
  image: string;
  category: 'api' | 'merch' | 'other';
  cost: number;
  per_user: number;
  stock: number;
  claimed: number;
  mine: number;
  active: boolean;
  revision: number;
};
type Order = {
  id: number;
  item_id: number;
  user_id: number;
  name: string;
  cost: number;
  state: 'pending' | 'cancelled' | 'fulfilled';
  created_on: number;
};
const props = defineProps<{ manage?: boolean }>();
const items = ref<Item[]>([]),
  orders = ref<Order[]>([]),
  form = ref<Item>(),
  choice = ref<Item>(),
  order = ref<Order>(),
  cancel = ref(false);
const sending = ref(false),
  loading = ref(false),
  more = ref(false),
  issue = ref(''),
  file = ref<File>(),
  preview = ref('');
const balance = computed(() => wallet.value?.balance || 0);
const token = ref('');
const kind = computed(() => ({
  merch: t('points.merchandise'),
  api: t('points.apiCredits'),
  other: t('common.other'),
}));
const stages = computed(() => ({
  pending: t('common.pending'),
  fulfilled: t('points.fulfilled'),
  cancelled: t('points.cancelledPointsRestored'),
}));
async function load(append = false) {
  loading.value = true;
  issue.value = '';
  try {
    const url =
      (props.manage ? 'admin/' : '') +
      'community/rewards?offset=' +
      (append ? orders.value.length : 0);
    const page = await api<{
      items: Item[];
      orders: Order[];
      has_more: boolean;
    }>(url);
    items.value = page.items;
    orders.value = append ? [...orders.value, ...page.orders] : page.orders;
    more.value = page.has_more;
  } catch (e) {
    issue.value = problem(e);
  } finally {
    loading.value = false;
  }
}
const remaining = (i: Item) => i.stock - i.claimed;
function status(i: Item) {
  if (!i.active) return t('points.unlisted');
  if (!remaining(i)) return t('points.soldOut');
  if (i.mine >= i.per_user) return t('points.limitReached');
  if (i.cost > balance.value) return t('points.notEnoughPoints');
  if (!can('community.interact')) return t('points.unavailable');
  return '';
}
function edit(row?: Item) {
  issue.value = '';
  file.value = undefined;
  form.value = row
    ? { ...row }
    : {
        id: 0,
        name: '',
        description: '',
        category: 'merch',
        stock: 1,
        per_user: 1,
        cost: 100,
        claimed: 0,
        mine: 0,
        image: '',
        active: false,
        revision: 0,
      };
  preview.value = sameOriginMedia(form.value.image);
}
function imageFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const selected = input.files?.[0];
  issue.value = '';
  if (!selected) return;
  if (
    !/^image\/(jpeg|png|webp)$/.test(selected.type) ||
    selected.size > 5 * 1024 * 1024
  ) {
    input.value = '';
    issue.value = t('points.selectPngJpgOrWebpUp5');
    return;
  }
  file.value = selected;
  const reader = new FileReader();
  reader.onload = () => {
    if (file.value === selected) preview.value = String(reader.result);
  };
  reader.readAsDataURL(selected);
}
function clear() {
  form.value = undefined;
  choice.value = undefined;
  order.value = undefined;
  file.value = undefined;
  preview.value = '';
  issue.value = '';
}
function decide(row: Order, refund: boolean) {
  issue.value = '';
  order.value = row;
  cancel.value = refund;
}
function clearImage() {
  preview.value = '';
  if (form.value) form.value.image = '';
  file.value = undefined;
}
function choose(item: Item) {
  issue.value = '';
  token.value = crypto.randomUUID();
  choice.value = item;
}
async function submit() {
  if (sending.value) return;
  issue.value = '';
  sending.value = true;
  try {
    if (form.value) {
      const r = form.value;
      if (file.value) {
        const data = new FormData();
        data.append('type', 'public/image');
        const f = file.value;
        data.append(
          'file',
          new Blob([await f.arrayBuffer()], { type: f.type }),
          'reward.' + (f.type === 'image/jpeg' ? 'jpg' : f.type.slice(6)),
        );
        const uploaded = await api<{ content: string }>('attachment', data);
        if (!uploaded.content) throw new Error();
        r.image = uploaded.content;
        file.value = undefined;
      }
      await api('admin/community/reward', r);
      notify(t('points.rewardSaved'));
    } else if (choice.value) {
      await api('community/redeem', {
        item_id: choice.value.id,
        revision: choice.value.revision,
        request_key: token.value,
      });
      await getWallet();
      notify(t('points.requestSubmittedSeeYourRedemptions'));
    } else if (order.value) {
      await api('admin/community/order', {
        id: order.value.id,
        state: cancel.value ? 'cancelled' : 'fulfilled',
      });
      await getWallet();
      notify(t('points.orderUpdated'));
    }
    clear();
    await load();
  } catch (e) {
    issue.value = problem(e);
  } finally {
    sending.value = false;
  }
}
void load();
</script>
<template>
  <section class="reward-catalog">
    <div class="spread manager-heading" v-if="manage">
      <div>
        <h2>{{ t('points.rewards') }}</h2>
        <p>
          {{
            t('points.membersSpendPointsRequestListedItemManagers')
          }}
        </p>
      </div>
      <button class="btn primary new-reward" @click="edit()">
        <Icon name="plus" />{{ t('points.newReward') }}
      </button>
    </div>
    <p role="alert" v-if="issue && !form && !choice && !order">
      {{ issue }} <button class="text-link" @click="load()">{{ t('common.refresh') }}</button>
    </p>
    <div class="core-skeleton" v-if="loading && !items.length"><i /><i /></div>
    <div class="empty" v-else-if="!items.length && !issue">
      {{ t('points.nothingAvailableYet') }}
    </div>
    <article v-for="r in items" :key="r.id" class="admin-row reward-line">
      <Art v-if="sameOriginMedia(r.image)" set="community" :index="r.image" :alt="r.name" />
      <div class="row-main">
        <strong>{{ r.name }}</strong>
        <p v-if="r.description">{{ r.description }}</p>
        <small
          >{{ kind[r.category] }} · {{ r.cost }} {{ t('common.points') }} · {{ t('points.left')
          }}{{ remaining(r) }} / {{ r.stock }} · {{ t('points.limit') }}{{ r.per_user }}</small
        >
      </div>
      <template v-if="manage"
        ><small>{{ r.active ? t('points.listed') : t('points.hidden') }}</small
        ><button class="btn border" @click="edit(r)">{{ t('common.edit') }}</button></template
      >
      <button v-else class="btn primary redeem" :disabled="!!status(r)" @click="choose(r)">
        {{ status(r) || t('points.redeemItem') }}
      </button>
    </article>
    <div class="spread order-head" v-if="orders.length || manage">
      <h2>{{ manage ? t('points.orders') : t('points.myRedemptions') }}</h2>
      <button class="text-link refresh-orders" :disabled="loading" @click="load()">
        <Icon name="arrows-clockwise" />{{ t('common.refresh') }}
      </button>
    </div>
    <p v-if="manage && !orders.length && !loading" class="muted">{{ t('points.noOrdersYet') }}</p>
    <article class="admin-row order-line" v-for="row in orders" :key="row.id">
      <div>
        <strong>{{ row.name }}</strong>
        <p>
          #{{ row.id }} · {{ day(row.created_on) }} · {{ row.cost }} {{ t('common.points') }}
          <router-link v-if="manage" class="text-link" :to="'/members/' + row.user_id"
            >@{{ row.user_id }}</router-link
          >
        </p>
        <small>{{ stages[row.state] }}</small>
      </div>
      <template v-if="manage && row.state === 'pending'">
        <button class="btn border cancel-order" @click="decide(row, true)">
          {{ t('points.refund') }}
        </button>
        <button class="btn primary fulfill-order" @click="decide(row, false)">
          {{ t('points.fulfill') }}
        </button>
      </template>
    </article>
    <button class="btn soft more" v-if="more" :disabled="loading" @click="load(true)">
      {{ t('points.moreOrders') }}
    </button>
    <Dialog
      v-if="form || choice || order"
      :title="
        form
          ? t('points.editReward')
          : choice
            ? t('points.confirmRedemption')
            : cancel
              ? t('points.refundPoints')
              : t('points.confirmFulfillment')
      "
      @close="!sending && clear()"
    >
      <form class="ops-form reward-form" @submit.prevent="submit">
        <template v-if="form">
          <div class="split">
            <label class="field"
              >{{ t('common.name') }}<input name="name" required maxlength="80" v-model.trim="form.name"
            /></label>
            <label class="field"
              >{{ t('points.category')
              }}<select v-model="form.category" name="category">
                <option v-for="(label, k) in kind" :key="k" :value="k">{{ label }}</option>
              </select></label
            >
          </div>
          <label class="field"
            >{{ t('common.description')
            }}<textarea rows="3" maxlength="800" v-model.trim="form.description" />
          </label>
          <div class="reward-image" v-if="can('content.upload')">
            <img v-if="preview" :src="preview" alt="" />
            <label class="field"
              >{{ t('points.imageOptional')
              }}<input
                name="picture"
                type="file"
                accept="image/webp,image/png,image/jpeg"
                @change="imageFile"
            /></label>
            <button class="text-link" type="button" v-if="preview" @click="clearImage">
              {{ t('common.remove') }}
            </button>
          </div>
          <div class="split">
            <label class="field"
              >{{ t('points.cost')
              }}<input name="cost" v-model.number="form.cost" type="number" min="1" max="1000000" required
            /></label>
            <label class="field"
              >{{ t('points.totalStock')
              }}<input
                name="stock"
                v-model.number="form.stock"
                type="number"
                :min="form.claimed"
                max="1000000"
                required
            /></label>
            <label class="field"
              >{{ t('points.limitPerMember')
              }}<input name="limit" v-model.number="form.per_user" type="number" min="1" max="10000" required
            /></label>
            <label class="flag"
              ><input type="checkbox" name="active" v-model="form.active" />{{
                t('points.listItem')
              }}</label
            >
          </div>
        </template>
        <template v-else-if="choice"
          ><strong>{{ choice.name }}</strong>
          <p>
            {{ t('points.remainingPoints') }} · {{ balance }} − {{ choice.cost }} =
            {{ balance - choice.cost }}
          </p>
          <p class="muted">
            {{
              t('points.pointsAreReservedUntilAdministratorFulfillsOrder')
            }}
          </p></template
        >
        <template v-else-if="order"
          ><strong>#{{ order.id }} · {{ order.name }}</strong>
          <p>
            {{
              cancel
                ? t('points.cancelOrderAndReleaseItsStockAnd')
                : t('points.confirmOnlyAfterDeliveryWillNotIssue')
            }}
          </p></template
        >
        <p v-if="issue" role="alert">{{ issue }}</p>
        <div class="actions">
          <button type="button" class="btn border" :disabled="sending" @click="clear">
            {{ t('common.cancel') }}</button
          ><button class="btn primary" :disabled="sending">
            {{ form ? t('common.save') : t('common.confirm') }}
          </button>
        </div>
      </form>
    </Dialog>
  </section>
</template>
<style>
.reward-image {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.reward-line .art,
.reward-image img {
  width: 64px;
  height: 64px;
  border-radius: 10px;
  object-fit: contain;
}
.reward-image label {
  flex: 1;
}
.reward-line > div p {
  white-space: pre-line;
}
.reward-catalog .order-head {
  margin-top: 36px;
}
.reward-catalog .order-head h2 {
  margin: 0;
}
.order-line p .text-link {
  margin-left: 10px;
}
.reward-line small {
  display: block;
}
@media (max-width: 520px) {
  .reward-line {
    flex-wrap: wrap;
  }
  .reward-line .art {
    height: 44px;
    width: 44px;
  }
  .reward-line .row-main {
    flex-basis: 65%;
  }
  .reward-line .btn {
    margin-left: auto;
  }
}
</style>
