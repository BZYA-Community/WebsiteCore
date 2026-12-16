<!-- What is coming up. The next event is the poster; everything after it is a line in the calendar. -->
<template>
  <SPage class="events" :title="t('events.title')" :large="false">
    <section class="ev-poster" :class="{ 'is-empty': !lead }" data-plane="solid">
      <template v-if="lead">
        <b class="ev-day num" aria-hidden="true">{{ dayNumber(lead.starts_on) }}</b>
        <div class="ev-poster-text">
          <p class="ev-when"><b>{{ countdown(lead) }}</b>{{ eventSpan(lead.starts_on, lead.ends_on, locale) }}</p>
          <h1><router-link :to="to(lead)">{{ lead.title }}</router-link></h1>
          <p v-if="lead.summary">{{ lead.summary }}</p>
          <div class="row wrap"><SButton variant="prominent" size="lg" :to="to(lead)">{{ t(lead.signed_up ? 'events.joined' : 'events.look') }}<i-ph-arrow-right-bold /></SButton><SButton v-if="canEdit" variant="gray" size="lg" @click="edit()"><template #icon><i-ph-plus-bold /></template>{{ t('events.create') }}</SButton></div>
        </div>
      </template>
      <div v-else class="ev-poster-text">
        <h1 class="lift"><span>{{ t(loading ? 'events.title' : 'events.none') }}</span></h1>
        <p v-if="!loading">{{ t('events.noneHint') }}</p>
        <SButton v-if="canEdit && !loading" variant="prominent" size="lg" @click="edit()"><template #icon><i-ph-plus-bold /></template>{{ t('events.create') }}</SButton>
      </div>
    </section>
    <div class="ev-sheet" data-plane-cover>
      <SSegmented class="ev-tabs" :value="tab" :options="tabs" :label="t('events.title')" @update:value="(next) => change(next as EventTab)" />
      <SEmpty v-if="failed && !list.length" :title="t('home.loadFailed')"><template #action><SButton variant="tinted" @click="load(1)">{{ t('common.retry') }}</SButton></template></SEmpty>
      <p v-else-if="!loading && !rows.length" class="ev-quiet">{{ t(tab === 'past' ? 'events.noPast' : 'events.noMore') }}</p>
      <ol v-else class="ev-list">
        <li v-for="(event, i) in rows" :key="event.id" v-reveal :class="{ 'is-cancelled': event.cancelled }" :style="{ '--i': i % 6 }">
          <router-link :to="to(event)">
            <time :datetime="new Date(event.starts_on * 1000).toISOString()"><b class="num">{{ dayNumber(event.starts_on) }}</b><span>{{ monthName(event.starts_on, locale) }}<br>{{ weekday(event.starts_on, locale) }}</span></time>
            <div><h2>{{ event.title }}</h2><p>{{ t(`events.kind.${event.kind}`) }}<template v-if="event.location"> · {{ event.location }}</template></p></div>
            <p class="ev-state"><b v-if="event.cancelled">{{ t('events.cancelled') }}</b><b v-else-if="event.signed_up">{{ t('events.joined') }}</b><span v-if="event.signup_count">{{ t('events.people', event.signup_count) }}</span></p>
            <i-ph-arrow-right-bold class="ev-go" aria-hidden="true" />
          </router-link>
        </li>
      </ol>
      <SInfinite v-if="list.length" :loading="loading" :finished="list.length >= total" :error="failed" quiet @load="load(failed ? page : page + 1)" />
    </div>
    <event-editor v-if="editing" v-model:show="showEditor" @saved="(event) => router.push(to(event))" />
  </SPage>
</template>

<script setup lang="ts">
import '@/design/events.css';
import { computed, defineAsyncComponent, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { getEvents, type EventItem } from '@/api/events';
import { useStoreUser } from '@/store/user';
import { dayNumber, daysUntil, eventSpan, monthName, weekday } from '@/utils/event-time';

const EventEditor = defineAsyncComponent(() => import('@/components/event-editor.vue'));
type EventTab = 'next' | 'past';
const { t, locale } = useI18n();
const router = useRouter();
const storeUser = useStoreUser();
const canEdit = computed(() => storeUser.hasPermission('content.manage'));
const tab = ref<EventTab>('next');
const tabs = computed(() => [{ value: 'next', label: t('events.tab.next') }, { value: 'past', label: t('events.tab.past') }]);
const list = ref<EventItem[]>([]);
const lead = ref<EventItem>();
const total = ref(0);
const page = ref(1);
const loading = ref(true);
const failed = ref(false);
let turn = 0;
async function load(next: number) {
  const mine = ++turn;
  const past = tab.value === 'past';
  loading.value = true;
  failed.value = false;
  page.value = next;
  try {
    const res = await getEvents(past, next, 20);
    if (mine !== turn) return;
    list.value = next > 1 ? [...list.value, ...res.items] : res.items;
    total.value = res.total;
    // The poster stays while the list below changes.
    if (!past && next === 1) lead.value = res.items.find((event) => !event.cancelled);
  } catch { if (mine === turn) failed.value = true; } finally { if (mine === turn) loading.value = false; }
}
const rows = computed(() => (tab.value === 'next' ? list.value.filter((event) => event.id !== lead.value?.id) : list.value));
function change(next: EventTab) { tab.value = next; list.value = []; void load(1); }
const to = (event: EventItem) => ({ name: 'event', query: { id: event.id } });
function countdown(event: EventItem) {
  const days = daysUntil(event.starts_on);
  return event.starts_on * 1000 <= Date.now() ? t('events.now') : days === 0 ? t('events.today') : days === 1 ? t('events.tomorrow') : t('events.inDays', { n: days });
}
const editing = ref(false);
const showEditor = ref(false);
const edit = () => { editing.value = true; showEditor.value = true; };
onMounted(() => load(1));
watch(() => storeUser.userInfo.id, () => load(1));
</script>

<style>
.events.s-page { padding-bottom: 72px; } .ev-poster { position: relative; display: grid; grid-template-columns: minmax(0, auto) minmax(0, 1fr); align-items: end; gap: clamp(24px, 5vw, 88px); min-height: clamp(440px, 68svh, 700px); margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + 32px) calc(50vw - 50%) clamp(32px, 4vw, 60px); overflow: clip; background: var(--accent); } .ev-poster.is-empty { grid-template-columns: minmax(0, 1fr); }
.ev-day { margin-left: -0.05em; font: 800 clamp(12rem, 33vw, 32rem) / 0.76 var(--font-display); letter-spacing: -0.08em; animation: ev-rise 900ms var(--tide) both; }
.ev-poster-text { display: grid; justify-items: start; gap: 18px; max-width: 720px; font: 500 clamp(1.0625rem, 1rem + 0.4vw, 1.375rem) / 1.5 var(--font); } .ev-poster h1 { font: 800 clamp(2.5rem, 1.4rem + 4vw, 5.25rem) / 1.04 var(--font-display); letter-spacing: -0.045em; text-wrap: balance; overflow-wrap: anywhere; } .ev-poster h1 a { color: inherit; } .ev-poster .s-btn.is-prominent { background-image: linear-gradient(#fff, #fff); } .ev-poster .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
.ev-sheet { position: relative; background: var(--surface); } .ev-tabs.s-seg { display: flex; padding-top: 14px; border-bottom: 1px solid var(--label); } .ev-tabs.s-seg button { min-height: 56px; font: 650 1.1875rem / 1.2 var(--font-display); }
.ev-list { margin: 0; padding: 0; list-style: none; } .ev-list > li { border-bottom: 1px solid var(--line); } .ev-list > li > a { display: grid; grid-template-columns: clamp(150px, 20vw, 290px) minmax(0, 1fr) auto 32px; align-items: center; gap: clamp(16px, 3vw, 48px); padding: clamp(18px, 2vw, 28px) 0; color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 520ms var(--tide), padding 520ms var(--tide); }
.ev-list time { display: flex; align-items: center; gap: 14px; font: 500 0.9375rem / 1.4 var(--font); } .ev-list time b { min-width: 1.1em; font: 800 clamp(3rem, 2rem + 3vw, 5rem) / 0.9 var(--font-display); letter-spacing: -0.06em; } .ev-list h2 { font: 700 clamp(1.375rem, 1.1rem + 1vw, 2rem) / 1.24 var(--font-display); letter-spacing: -0.03em; overflow-wrap: anywhere; } .ev-list div p, .ev-state { margin-top: 4px; color: var(--label-2); font: 500 1rem / 1.5 var(--font); } .ev-state { display: grid; justify-items: end; margin: 0; } .ev-state b { color: var(--label); font-weight: 650; } .ev-go { font-size: 22px; transition: transform 520ms var(--tide); } .ev-list li.is-cancelled :is(h2, time b) { text-decoration: line-through; text-decoration-thickness: 2px; color: var(--label-3); }
@media (hover: hover) { .ev-list > li > a:hover { padding-right: 20px; padding-left: 20px; background-size: 100% 100%; } .ev-list > li > a:hover .ev-go { transform: translateX(8px); } }
@media (max-width: 821px) { .ev-poster { grid-template-columns: minmax(0, 1fr); align-content: end; gap: 26px; min-height: 560px; } .ev-day { font-size: 68vw; } .ev-list > li > a { grid-template-columns: auto minmax(0, 1fr); } .ev-list time span { display: none; } .ev-list time b { min-width: 1.2em; } .ev-state { grid-column: 2; justify-items: start; } .ev-go { display: none; } }
</style>
