<!-- One event: when, where, who is coming, and one thing to do. -->
<template>
  <SPage class="event-page" :title="event?.title || t('events.title')" :large="false" back :back-to="backTo">
    <template v-if="event && canEdit" #toolbar><SMenu :options="manage" @select="onManage"><SButton icon variant="plain" tone="neutral" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu></template>
    <SEmpty v-if="missing" :title="t('events.missing')"><template #action><SButton variant="prominent" :to="{ name: 'events' }">{{ t('events.all') }}</SButton></template></SEmpty>
    <template v-else-if="event">
      <header class="evd-open">
        <div class="evd-text">
          <p class="ev-when"><b>{{ event.cancelled ? t('events.cancelled') : t(`events.kind.${event.kind}`) }}</b></p>
          <h1 class="lift"><span>{{ event.title }}</span></h1>
          <p v-if="event.summary" class="evd-summary">{{ event.summary }}</p>
        </div>
        <SImage v-if="event.cover" class="evd-cover" :src="event.cover + size" :full="event.cover" :alt="event.title" ratio="4 / 3" />
      </header>
      <dl class="evd-facts">
        <div><dt>{{ t('events.when') }}</dt><dd>{{ eventSpan(event.starts_on, event.ends_on, locale) }}</dd></div>
        <div v-if="event.location"><dt>{{ t('events.where') }}</dt><dd>{{ event.location }}</dd></div>
        <div><dt>{{ t('events.coming') }}</dt><dd class="num"><SCount :value="event.signup_count" /><template v-if="event.capacity"> / {{ event.capacity }}</template></dd></div>
        <div v-if="event.signup_until && !over"><dt>{{ t('events.signupUntil') }}</dt><dd>{{ eventSpan(event.signup_until, 0, locale) }}</dd></div>
      </dl>
      <div class="evd-acts">
        <SButton v-if="event.signed_up && !over" variant="gray" size="lg" :loading="busy" :disabled="started" @click="leave"><template #icon><i-ph-check-bold /></template>{{ t('events.joined') }}</SButton>
        <SButton v-else-if="!over && !event.cancelled" variant="prominent" size="lg" :loading="busy" :disabled="!!blocked" @click="join">{{ blocked || t('events.join') }}</SButton>
        <p v-else-if="over" class="evd-over">{{ t('events.over') }}</p>
        <SButton v-if="!over && !event.cancelled" variant="gray" size="lg" :href="calendarUrl(event.id)"><template #icon><i-ph-calendar-plus-bold /></template>{{ t('events.calendar') }}</SButton>
        <SButton v-if="event.url" variant="plain" tone="neutral" size="lg" :href="event.url" target="_blank" rel="noopener noreferrer" @click="openLink">{{ t('events.website') }}<i-ph-arrow-up-right-bold /></SButton>
      </div>
      <section v-if="event.body" class="evd-part"><h2>{{ t('events.about') }}</h2><div @click="onBody"><md-preview :model-value="prepareMdRender(event.body)" theme="light" no-mermaid no-echarts no-html no-img-zoom-in /></div></section>
      <section v-if="event.people?.length" class="evd-part"><h2>{{ t('events.whoComes') }}</h2><ul class="evd-people"><li v-for="person in event.people" :key="person.id"><router-link :to="{ name: 'user', query: { s: person.username } }"><SAvatar :src="person.avatar" :name="person.nickname" :size="44" /><span class="truncate">{{ person.nickname }}</span></router-link></li><li v-if="event.signup_count > event.people.length" class="evd-rest num">+{{ event.signup_count - event.people.length }}</li></ul></section>
      <event-editor v-if="editing" v-model:show="showEditor" :event="event" @saved="(saved) => { event = saved; }" />
    </template>
    <div v-else class="evd-wait" aria-busy="true"><SSkeleton width="70%" :height="84" /><SSkeleton width="40%" :height="28" /></div>
  </SPage>
</template>

<script setup lang="ts">
import '@/design/events.css';
import { computed, defineAsyncComponent, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { calendarUrl, eventAction, getEvent, signUpEvent, type EventItem } from '@/api/events';
import { useStoreMain } from '@/store/main';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { useDialog, type MenuOption } from '@/ui';
import { eventSpan } from '@/utils/event-time';
import { openExternalLink } from '@/utils/external-link';
import { prepareMdRender } from '@/utils/md-text';
import Pencil from '~icons/ph/pencil-simple';
import Stop from '~icons/ph/prohibit';
import Again from '~icons/ph/arrow-counter-clockwise';
import Trash from '~icons/ph/trash';

const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));
const EventEditor = defineAsyncComponent(() => import('@/components/event-editor.vue'));
const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();
const dialog = useDialog();
const storeUser = useStoreUser();
const storeMain = useStoreMain();
const storeProfile = useStoreProfile();
const backTo = window.history.state?.back ? undefined : { name: 'events' };
const size = import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', 'w_1200,h_900');
const event = ref<EventItem>();
const missing = ref(false);
const canEdit = computed(() => storeUser.hasPermission('content.manage'));
const id = computed(() => Number(route.query.id));
async function load() {
  const wanted = id.value;
  if (route.name !== 'event') return;
  if (event.value?.id !== wanted) event.value = undefined;
  missing.value = false;
  try { const { item } = await getEvent(wanted); if (wanted === id.value) event.value = item; } catch { if (wanted === id.value && !event.value) missing.value = true; }
}
watch(() => [id.value, storeUser.userInfo.id], load, { immediate: true });

const now = () => Date.now() / 1000;
const started = computed(() => !!event.value && event.value.starts_on <= now());
const over = computed(() => !!event.value && event.value.ends_on <= now());
const blocked = computed(() => {
  const item = event.value;
  if (!item) return '';
  if (item.signup_until && item.signup_until <= now()) return t('events.closed');
  return item.capacity && item.signup_count >= item.capacity ? t('events.full') : '';
});
const busy = ref(false);
async function change(joining: boolean) {
  busy.value = true;
  try { event.value = (await signUpEvent(id.value, joining)).item; if (joining) window.$message.success(t('events.joinedToast')); } catch { void load(); } finally { busy.value = false; }
}
function join() {
  if (!storeUser.userLogined) { storeMain.triggerAuthKey('signin'); storeMain.triggerAuth(true); return; }
  if (!storeUser.hasPermission('community.interact')) { window.$message.warning(t('panel.noPermission')); return; }
  void change(true);
}
const leave = () => dialog.info({ title: t('events.leave'), content: t('events.leaveHint'), positiveText: t('events.leave'), negativeText: t('events.keep'), onPositiveClick: () => change(false) });
const follow = (href: string, e: Event) => { if (openExternalLink(router, href, { trustedDomains: storeProfile.profile.trustedExternalDomains })) e.preventDefault(); };
const openLink = (e: Event) => { if (event.value) follow(event.value.url, e); };
const onBody = (e: MouseEvent) => { const href = (e.target as HTMLElement).closest('a')?.getAttribute('href') ?? ''; if (/^https?:/.test(href)) follow(href, e); };

/* ---------- for whoever runs it ---------- */
const editing = ref(false);
const showEditor = ref(false);
const manage = computed<MenuOption[]>(() => [
  { key: 'edit', label: t('events.edit'), icon: Pencil },
  event.value?.cancelled ? { key: 'restore', label: t('events.restore'), icon: Again } : { key: 'cancel', label: t('events.cancel'), icon: Stop },
  { key: 'delete', label: t('common.delete'), icon: Trash, danger: true },
]);
function onManage(key: string) {
  if (key === 'edit') { editing.value = true; showEditor.value = true; return; }
  const action = key as 'cancel' | 'restore' | 'delete';
  const run = async () => { await eventAction(id.value, action); if (action === 'delete') void router.replace({ name: 'events' }); else await load(); };
  dialog.warning({ title: t(action === 'delete' ? 'events.deleteTitle' : `events.${action}`), content: t(`events.${action}Hint`), positiveText: t('common.confirm'), negativeText: t('common.cancel'), onPositiveClick: run });
}
</script>

<style>
.evd-open { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: clamp(24px, 5vw, 80px); margin: 0 calc(50% - 50vw); padding: clamp(36px, 6vw, 96px) calc(50vw - 50%) clamp(30px, 4vw, 56px); background: var(--accent); } .evd-text { display: grid; justify-items: start; gap: 18px; } .evd-text h1 { font: 800 clamp(2.75rem, 1.2rem + 6vw, 7rem) / 1.02 var(--font-display); letter-spacing: -0.05em; text-wrap: balance; overflow-wrap: anywhere; } .evd-summary { max-width: 34em; font: 500 clamp(1.125rem, 1rem + 0.5vw, 1.5rem) / 1.5 var(--font); } .evd-cover { width: clamp(280px, 34vw, 520px); }
.evd-facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 28px clamp(20px, 3vw, 48px); padding: 40px 0 8px; } .evd-facts > div { padding-top: 14px; border-top: 1px solid var(--label); } .evd-facts dt { color: var(--label-2); font: 500 0.9375rem / 1.5 var(--font); } .evd-facts dd { margin: 4px 0 0; font: 700 clamp(1.1875rem, 1rem + 0.6vw, 1.5rem) / 1.35 var(--font-display); letter-spacing: -0.02em; overflow-wrap: anywhere; }
.evd-acts { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 30px 0 clamp(30px, 5vw, 72px); } .evd-over { font: var(--text-title-3); color: var(--label-2); } .evd-part { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: 16px clamp(24px, 5vw, 80px); padding: 26px 0 clamp(40px, 5vw, 72px); border-top: 1px solid var(--label); } .evd-part h2 { font: var(--text-title-2); }
.evd-people { display: grid; grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); gap: 10px 24px; margin: 0; padding: 0; list-style: none; } .evd-people a { display: flex; align-items: center; gap: 12px; min-width: 0; min-height: 52px; color: var(--label); font: 600 1rem / 1.4 var(--font); } .evd-people a:hover span { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; } .evd-rest { align-self: center; font: 700 1.25rem / 1 var(--font-display); }
@media (max-width: 821px) { .evd-open, .evd-part { grid-template-columns: minmax(0, 1fr); } .evd-cover { width: 100%; } .evd-facts { grid-template-columns: minmax(0, 1fr); gap: 18px; } }
</style>
