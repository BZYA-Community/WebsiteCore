<!--
  The part of a post people take part in: a poll, a question, a call for
  teammates, or the project an update belongs to. Lines that fill with green;
  nothing has a box around it. `full` is the post's own page.
-->
<template>
  <section class="panel" :class="[`is-${spec.kind}`, { 'is-full': full, 'is-closed': state?.closed }]" :aria-label="t(`panel.kind.${spec.kind}`)" @click.stop @keydown.enter.stop>
    <template v-if="spec.kind === 'poll'">
      <ul class="poll" :role="showing ? undefined : spec.multiple ? 'group' : 'radiogroup'" :aria-label="t('panel.kind.poll')">
        <li v-for="(option, i) in spec.options" :key="i">
          <div v-if="showing" class="poll-row is-result" :class="{ 'is-lead': counts[i] === top && top > 0 }">
            <i class="poll-fill" :style="{ transform: `scaleX(${share(i)})`, transitionDelay: `${i * 70}ms` }" />
            <span>{{ option }}<i-ph-check-bold v-if="state?.voted?.includes(i)" :aria-label="t('panel.yourVote')" /></span><b class="num">{{ Math.round(share(i) * 100) }}%</b>
          </div>
          <button v-else type="button" class="poll-row" :role="spec.multiple ? 'checkbox' : 'radio'" :aria-checked="picked.includes(i)" :disabled="busy" @click="pick(i)"><i class="poll-fill" :style="{ transform: `scaleX(${picked.includes(i) ? 1 : 0})` }" /><span>{{ option }}</span><i-ph-check-bold v-if="picked.includes(i)" /></button>
        </li>
      </ul>
      <footer class="panel-foot">
        <p>{{ t('panel.voters', state?.voters ?? 0) }}<template v-if="spec.multiple && !showing"> · {{ t('panel.multiple') }}</template><template v-if="limit"> · {{ limit }}</template></p>
        <Transition name="pop"><SButton v-if="!showing && picked.length" variant="prominent" :loading="busy" @click="vote">{{ t('panel.vote') }}</SButton></Transition>
        <SButton v-if="full && mine && state && !state.closed" variant="plain" tone="neutral" @click="finishPoll">{{ t('panel.closePoll') }}</SButton>
      </footer>
    </template>

    <template v-else-if="spec.kind === 'question'">
      <p class="ask"><i-ph-check-circle-fill v-if="solved" /><i-ph-question-bold v-else /><b>{{ t(solved ? 'panel.solved' : 'panel.unsolved') }}</b><span v-if="full && !solved">{{ t(mine ? 'panel.askOwnerHint' : 'panel.askHint') }}</span><button v-if="full && solved" type="button" class="tide-link" @click="emit('answer', state?.answer_id ?? 0)">{{ t('panel.seeAnswer') }}</button></p>
    </template>

    <template v-else-if="spec.kind === 'team'">
      <ul class="roles">
        <li v-for="(role, i) in spec.roles" :key="i" :class="{ 'is-full-up': taken(i) >= role.seats }">
          <b>{{ role.name }}</b>
          <span class="role-people"><SAvatar v-for="member in membersOf(i)" :key="member.id" :src="member.user?.avatar" :name="member.user?.nickname" :size="28" /><i v-for="n in Math.min(6, role.seats - taken(i))" :key="n" aria-hidden="true" /></span>
          <span class="role-count num">{{ taken(i) }}/{{ role.seats }}</span>
          <SButton v-if="full && canApply && taken(i) < role.seats" :variant="joining === i ? 'gray' : 'prominent'" :aria-expanded="joining === i" @click="startJoin(i)">{{ t(joining === i ? 'common.cancel' : 'panel.join') }}</SButton>
        </li>
      </ul>
      <Transition name="expand"><div v-if="joining >= 0"><form class="join" @submit.prevent="join">
        <SInput v-model:value="note" type="textarea" :maxlength="300" :placeholder="t('panel.joinPlaceholder', { role: spec.roles?.[joining]?.name ?? '' })" :input-props="{ 'aria-label': t('panel.joinNote') }" />
        <SButton type="submit" variant="prominent" size="lg" :loading="busy">{{ t('panel.joinSend') }}</SButton>
      </form></div></Transition>
      <footer class="panel-foot">
        <p v-if="state?.mine && state.mine.status !== 3" class="team-mine"><b>{{ t(`panel.applied.${state.mine.status}`) }}</b><SButton v-if="full && state.mine.status < 2" variant="plain" tone="neutral" :loading="busy" @click="leave">{{ t(state.mine.status ? 'panel.leaveTeam' : 'panel.withdraw') }}</SButton></p>
        <p v-else>{{ t(state?.closed ? 'panel.teamClosed' : 'panel.teamOpen') }}<template v-if="limit"> · {{ limit }}</template><template v-if="!full && mine && state?.waiting"> · <b>{{ t('panel.waiting', state.waiting) }}</b></template></p>
        <router-link v-if="state?.project_id && state.project_title" class="panel-project" :to="{ name: 'project', query: { id: state.project_id } }"><span>{{ t('panel.becameProject', { name: state.project_title }) }}</span><i-ph-arrow-right-bold /></router-link>
      </footer>
      <team-desk v-if="full && mine && state" :post-id="postId" :spec="spec" :state="state" @change="wantPanel(postId, true)" />
    </template>

    <router-link v-else-if="state?.project_id" class="panel-project is-update" :to="{ name: 'project', query: { id: state.project_id } }"><i-ph-rocket-launch-fill /><span>{{ state.project_title }}</span><b v-if="spec.version" class="num">{{ spec.version }}</b><i-ph-arrow-right-bold /></router-link>
  </section>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { applyTeam, closePanel, votePanel, withdrawTeam, type PanelSpec, type PanelState } from '@/api/community';
import { keepStates, panelStates, wantPanel } from '@/composables/usePanels';
import { useDialog } from '@/ui';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import { formatDate } from '@/utils/formatTime';

const TeamDesk = defineAsyncComponent(() => import('@/components/team-desk.vue'));

const props = defineProps<{ postId: number; ownerId: number; spec: PanelSpec; full?: boolean }>();
const emit = defineEmits<{ answer: [commentId: number] }>();
const { t } = useI18n();
const dialog = useDialog();
const storeUser = useStoreUser();
const storeMain = useStoreMain();
const state = computed(() => panelStates.get(props.postId));
const mine = computed(() => storeUser.userInfo.id > 0 && storeUser.userInfo.id === props.ownerId);
const solved = computed(() => !!state.value?.answer_id);
// What a viewer may see depends on who they are.
watch(() => [props.postId, storeUser.userInfo.id], (_now, before) => wantPanel(props.postId, props.full || !!before), { immediate: true });

const limit = computed(() => {
  const end = props.spec.closes_on;
  if (!end || state.value?.closed) return state.value?.closed ? t('panel.over') : '';
  const hours = (end * 1000 - Date.now()) / 3_600_000;
  if (hours <= 0) return t('panel.over');
  return hours < 24 ? t('panel.hoursLeft', { n: Math.max(1, Math.round(hours)) }) : t('panel.until', { date: formatDate(end) });
});

/** Signs in first where that is all that is missing. */
function ready() {
  if (!storeUser.userLogined) { storeMain.triggerAuthKey('signin'); storeMain.triggerAuth(true); return false; }
  if (!storeUser.hasPermission('community.interact')) { window.$message.warning(t('panel.noPermission')); return false; }
  return true;
}
const busy = ref(false);
async function send(action: () => Promise<{ items: PanelState[] }>) {
  if (busy.value) return false;
  busy.value = true;
  try { keepStates((await action()).items); return true; } catch { wantPanel(props.postId, true); return false; } finally { busy.value = false; }
}

/* ---------- poll ---------- */
const picked = ref<number[]>([]);
const showing = computed(() => !!state.value?.counts);
const counts = computed(() => state.value?.counts ?? []);
const top = computed(() => Math.max(0, ...counts.value));
const share = (i: number) => (state.value?.voters ? (counts.value[i] ?? 0) / state.value.voters : 0);
function pick(i: number) {
  if (!ready()) return;
  if (props.spec.multiple) picked.value = picked.value.includes(i) ? picked.value.filter((item) => item !== i) : [...picked.value, i];
  else picked.value = picked.value.includes(i) ? [] : [i];
}
const vote = () => send(() => votePanel(props.postId, picked.value));
const finishPoll = () => dialog.info({ title: t('panel.closePoll'), content: t('panel.closePollHint'), positiveText: t('panel.closePoll'), negativeText: t('common.cancel'), onPositiveClick: async () => { await send(() => closePanel(props.postId, true)); } });

/* ---------- team ---------- */
const membersOf = (role: number) => (state.value?.members ?? []).filter((member) => member.role === role);
const taken = (role: number) => membersOf(role).length;
const canApply = computed(() => !!state.value && !state.value.closed && !mine.value && (!state.value.mine || state.value.mine.status === 3));
const joining = ref(-1);
const note = ref('');
function startJoin(role: number) {
  if (joining.value === role) { joining.value = -1; return; }
  if (ready()) joining.value = role;
}
async function join() {
  if (await send(() => applyTeam(props.postId, joining.value, note.value))) { joining.value = -1; note.value = ''; window.$message.success(t('panel.joinSent')); }
}
const leave = () => dialog.warning({
  title: t(state.value?.mine?.status ? 'panel.leaveTeam' : 'panel.withdraw'), content: t(state.value?.mine?.status ? 'panel.leaveHint' : 'panel.withdrawHint'),
  positiveText: t('common.confirm'), negativeText: t('common.cancel'), onPositiveClick: async () => { await send(() => withdrawTeam(props.postId)); },
});
</script>

<style>
.panel { display: grid; grid-template-columns: minmax(0, 1fr); cursor: default; } .panel.is-full { max-width: 720px; }
.panel-foot { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 18px; min-height: 48px; color: var(--label-3); font: 500 0.875rem / 1.5 var(--font); } .panel-foot > p { flex: 1 1 auto; } .panel-foot b { color: var(--label); font-weight: 650; }
/* A poll: each answer is a line of the page, and votes are the tide coming in over it. */
.poll, .roles { margin: 0; padding: 0; list-style: none; } .poll { border-top: 1px solid var(--label); } .poll-row { position: relative; display: flex; align-items: center; gap: 14px; width: 100%; min-height: 52px; padding: 8px 12px; border-bottom: 1px solid var(--line); overflow: hidden; isolation: isolate; text-align: left; font: 600 1.0625rem / 1.4 var(--font); } .poll-row > span { flex: 1; min-width: 0; overflow-wrap: anywhere; } .poll-row > span svg { display: inline-block; margin-left: 8px; font-size: 0.85em; vertical-align: -0.08em; }
.poll-fill { position: absolute; z-index: -1; inset: 0; background: var(--accent); transform: scaleX(0); transform-origin: 0 50%; transition: transform 760ms var(--tide); } .poll-row.is-result .poll-fill { background: var(--mint-100); } .poll-row.is-lead .poll-fill { background: var(--accent); } .poll-row > b { font: 700 1.0625rem / 1.2 var(--font-display); } button.poll-row .poll-fill { transition-duration: 420ms; }
@media (hover: hover) { button.poll-row:hover:not(:disabled) { background: var(--mint-50); } } button.poll-row:focus-visible { outline-offset: -3px; }
.panel.is-full .poll-row { min-height: 64px; padding: 10px 16px; font-size: 1.1875rem; }
.ask { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; min-height: 32px; font: 500 1rem / 1.5 var(--font); } .ask > svg { font-size: 22px; } .ask b { font-weight: 650; } .ask > span { flex-basis: 100%; color: var(--label-3); } .ask .tide-link { min-height: 32px; font-weight: 600; } .panel.is-full .ask { padding: 14px 0; border-top: 1px solid var(--label); border-bottom: 1px solid var(--line); }
/* A team: seats are rings on a line, people sit in them. */
.roles { border-top: 1px solid var(--label); } .roles li { display: flex; align-items: center; gap: 14px; min-height: 52px; padding: 6px 0; border-bottom: 1px solid var(--line); } .roles b { flex: 1; min-width: 0; overflow-wrap: anywhere; font: 650 1.0625rem / 1.4 var(--font-display); } .role-people { display: flex; align-items: center; gap: 5px; } .role-people > i { width: 28px; height: 28px; border: 2px dotted var(--label-4); border-radius: 50%; } .role-count { min-width: 2.2em; color: var(--label-3); font: 600 0.9375rem / 1.2 var(--font); text-align: right; } .roles li.is-full-up b { color: var(--label-3); }
.panel.is-full .roles li { min-height: 72px; gap: 20px; } .panel.is-full .roles b { font-size: 1.375rem; letter-spacing: -0.02em; } .panel.is-closed .role-people > i { display: none; }
.join { display: grid; gap: 14px; justify-items: start; padding: 18px 0 8px; } .join > :first-child { width: 100%; } .team-mine { display: flex; align-items: center; gap: 12px; }
.panel-project { display: inline-flex; align-items: center; gap: 10px; min-height: 44px; color: var(--label); font: 600 1rem / 1.4 var(--font); } .panel-project > span { border-bottom: 2px solid var(--accent); } .panel-project > svg:last-child { transition: transform 420ms var(--ease-out); } .panel-project:hover > svg:last-child { transform: translateX(4px); } .panel-project.is-update { justify-self: start; } .panel-project b { padding: 2px 7px; background: var(--accent); font: 650 0.875rem / 1.4 var(--font); }
.post.is-long .panel { --line: rgb(14 21 13 / 0.22); } .post.is-long .poll-fill, .post.is-long .poll-row.is-lead .poll-fill { background: var(--accent-strong); } .post.is-long .panel-foot { color: var(--label); }
@media (max-width: 821px) { .panel.is-full .roles li { flex-wrap: wrap; gap: 6px 14px; padding: 12px 0; } .panel.is-full .roles b { flex-basis: 50%; font-size: 1.1875rem; } .panel.is-full .poll-row { min-height: 58px; padding: 8px 12px; font-size: 1.0625rem; } }
</style>
