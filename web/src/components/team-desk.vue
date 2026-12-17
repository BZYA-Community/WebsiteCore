<!-- For whoever started the call: who wants in, and what happens next. -->
<template>
  <div class="desk">
    <template v-if="rows.length">
      <h3>{{ t('panel.applicants') }}</h3>
      <TransitionGroup name="list" tag="ul">
        <li v-for="row in rows" :key="row.id" :class="{ 'is-out': row.status === 2 }">
          <router-link :to="{ name: 'user', query: { s: row.user?.username } }"><SAvatar :src="row.user?.avatar" :name="row.user?.nickname" :size="44" /></router-link>
          <div><p><router-link :to="{ name: 'user', query: { s: row.user?.username } }">{{ row.user?.nickname }}</router-link><span>{{ spec.roles?.[row.role]?.name }}</span></p><p v-if="row.note" class="desk-note">{{ row.note }}</p></div>
          <span v-if="row.status === 0" class="desk-acts"><SButton variant="gray" :disabled="busy > 0" @click="decide(row, false)">{{ t('panel.decline') }}</SButton><SButton variant="prominent" :loading="busy === row.id" :disabled="busy > 0 && busy !== row.id" @click="decide(row, true)">{{ t('panel.accept') }}</SButton></span>
          <span v-else class="desk-acts is-done">{{ t(`panel.decided.${row.status}`) }}<SButton v-if="row.status === 1" variant="plain" tone="neutral" :disabled="busy > 0" @click="remove(row)">{{ t('panel.removeMember') }}</SButton></span>
        </li>
      </TransitionGroup>
    </template>
    <p v-else-if="loaded" class="desk-none">{{ t('panel.noApplicants') }}</p>
    <footer>
      <SButton v-if="state.members?.length && !state.project_id && projectsOn" variant="prominent" size="lg" :to="{ name: 'projects', query: { team: postId } }">{{ t('panel.startProject') }}<i-ph-arrow-right-bold /></SButton>
      <SButton v-if="!state.project_id && !expired" variant="gray" size="lg" @click="toggle">{{ t(state.closed ? 'panel.reopenTeam' : 'panel.closeTeam') }}</SButton>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { closePanel, decideTeam, getTeamApplications, type PanelSpec, type PanelState, type TeamApplication } from '@/api/community';
import { keepStates } from '@/composables/usePanels';
import { useStoreProfile } from '@/store/profile';
import { useDialog } from '@/ui';

const props = defineProps<{ postId: number; spec: PanelSpec; state: PanelState }>();
const emit = defineEmits<{ change: [] }>();
const { t } = useI18n();
const dialog = useDialog();
const projectsOn = computed(() => useStoreProfile().profile.projectsEnabled);
const expired = computed(() => !!props.spec.closes_on && props.spec.closes_on * 1000 <= Date.now());
const rows = ref<TeamApplication[]>([]);
const loaded = ref(false);
const busy = ref(0);
const load = () => getTeamApplications(props.postId).then((res) => { rows.value = res.items; loaded.value = true; }).catch(() => {});
watch(() => [props.postId, props.state.waiting], load, { immediate: true });

async function decide(row: TeamApplication, accept: boolean) {
  busy.value = row.id;
  try { await decideTeam(row.id, accept); } catch { /* the request layer has said why */ }
  await load();
  busy.value = 0;
  emit('change');
}
const remove = (row: TeamApplication) => dialog.warning({ title: t('panel.removeMember'), content: t('panel.removeHint', { name: row.user?.nickname ?? '' }), positiveText: t('common.confirm'), negativeText: t('common.cancel'), onPositiveClick: () => decide(row, false) });
const toggle = () => closePanel(props.postId, !props.state.closed).then((res) => keepStates(res.items)).catch(() => {});
</script>

<style>
.desk { display: grid; gap: 14px; margin-top: 20px; } .desk h3 { font: var(--text-title-3); } .desk ul { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--line); } .desk li { display: flex; align-items: center; gap: 14px; padding: 14px 0; border-bottom: 1px solid var(--line); } .desk li > div { flex: 1; min-width: 0; } .desk li p { font: 400 1rem / 1.5 var(--font); } .desk li p a { margin-right: 10px; color: var(--label); font-weight: 650; } .desk li p a:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 3px; } .desk li p span { color: var(--label-3); }
.desk .desk-note { margin-top: 2px; color: var(--label-2); white-space: pre-wrap; overflow-wrap: anywhere; } .desk-acts { display: flex; flex: none; align-items: center; gap: 8px; } .desk-acts.is-done { color: var(--label-3); font: 500 0.9375rem / 1.4 var(--font); } .desk li.is-out { opacity: 0.6; } .desk-none { color: var(--label-3); } .desk > footer { display: flex; flex-wrap: wrap; gap: 10px; }
@media (max-width: 821px) { .desk li { flex-wrap: wrap; align-items: flex-start; } .desk li > div { flex-basis: calc(100% - 60px); } .desk-acts { margin-left: 58px; } }
</style>
