<!-- Who holds this review, until when, and everything that happened to it so far. -->
<template>
  <section v-if="task" class="rv-task">
    <dl class="rv-facts">
      <div><dt>{{ t('adminAudit.task.assignee') }}</dt><dd>{{ task.assignee_id ? person(task.assignee_id) : t('adminAudit.task.unassigned') }}</dd></div>
      <div v-if="task.deadline_on"><dt>{{ t('adminAudit.task.deadline') }}</dt><dd :class="{ 'is-late': late }">{{ formatTime(task.deadline_on) }}<small v-if="task.state === 'pending'">{{ late ? t('adminAudit.task.overdue') : formatRelativeTime(task.deadline_on) }}</small></dd></div>
      <div><dt>{{ t('adminAudit.task.revisionLabel') }}</dt><dd>{{ t('adminAudit.task.revision', { revision: task.revision }) }}</dd></div>
    </dl>
    <h3>{{ t('adminAudit.task.history') }}</h3>
    <div v-if="loading && !history.length" class="rv-trail-wait"><SSkeleton width="58%" /><SSkeleton width="42%" /></div>
    <div v-else-if="failed && !history.length" class="rv-trail-failed"><span>{{ t('adminAudit.task.historyFailed') }}</span><SButton size="sm" variant="tinted" @click="showHistory">{{ t('common.retry') }}</SButton></div>
    <ol v-else class="rv-trail">
      <li v-for="row in shown" :key="row.id" :class="`is-${toneOf(row)}`">
        <div><p><b>{{ eventText(row) }}</b><span>{{ row.actor_id ? person(row.actor_id) : t('adminAudit.task.system') }}</span><span v-if="row.from_assignee_id && row.to_assignee_id && row.from_assignee_id !== row.to_assignee_id">{{ t('adminAudit.task.transferText', { from: person(row.from_assignee_id), to: person(row.to_assignee_id) }) }}</span><span v-else-if="row.event === 'assigned'">{{ t('adminAudit.task.toPerson', { name: person(row.to_assignee_id) }) }}</span><span v-if="row.revision !== task.revision">{{ t('adminAudit.task.revision', { revision: row.revision }) }}</span></p><p v-if="row.reason && !['cancelled', 'ai_unassigned', 'operator_override'].includes(row.event)" class="rv-trail-reason">{{ row.reason }}</p></div>
        <time>{{ formatTime(row.created_on) }}</time>
      </li>
    </ol>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useStoreUser } from '@/store/user';
import { request } from '@/utils/request';
import { formatRelativeTime, formatTime } from '@/utils/formatTime';
interface ReviewEvent { id: number; event: string; actor_id: number; from_assignee_id: number; to_assignee_id: number; reason: string; revision: number; created_on: number }
const props = defineProps<{ task?: Api.Admin.NetReq.ReviewTask; /** name of the person who submitted it */ author?: string }>();
const { t } = useI18n();
const storeUser = useStoreUser();
const loading = ref(false);
const failed = ref(false);
const history = ref<ReviewEvent[]>([]);
let historyRevision = 0;
async function showHistory() {
  if (!props.task) return;
  const revision = ++historyRevision;
  loading.value = true; failed.value = false;
  try {
    const items = (await request<unknown, { items: ReviewEvent[] }>({ method: 'get', url: '/v1/admin/audit/history', params: { task_id: props.task.id } })).items || [];
    if (revision === historyRevision) history.value = items;
  } catch { if (revision === historyRevision) failed.value = true; /* Request errors retain the last loaded history. */ }
  finally { if (revision === historyRevision) loading.value = false; }
}
// Skimming with J/K should not request the history of every item passed on the way.
let timer = 0;
watch(() => [props.task?.id, props.task?.revision, props.task?.state, props.task?.assignee_id], ([id], last) => {
  if (id !== last?.[0]) history.value = [];
  historyRevision++;
  loading.value = !!id;
  window.clearTimeout(timer);
  timer = window.setTimeout(showHistory, 220);
}, { immediate: true });
onBeforeUnmount(() => { window.clearTimeout(timer); historyRevision++; });

const shown = computed(() => [...history.value].reverse());
const late = computed(() => props.task?.state === 'pending' && !!props.task.deadline_on && props.task.deadline_on * 1000 < Date.now());
const person = (id: number) => (id === storeUser.userInfo.id ? t('adminAudit.task.me') : (id === props.task?.author_id && props.author) || `#${id}`);
const eventText = (row: ReviewEvent) => {
  switch (row.event) {
    case 'submitted': return t('adminAudit.event.submitted');
    case 'superseded': return t('adminAudit.event.superseded');
    case 'assigned': return t('adminAudit.event.assigned');
    case 'timeout': return t('adminAudit.event.timeout');
    case 'ineligible': return t('adminAudit.event.ineligible');
    case 'operator_override': return t('adminAudit.event.override');
    case 'cancelled': return t('adminAudit.event.cancelled');
    case 'ai_unassigned': return t('adminAudit.event.aiTakeover');
    // Decisions without an actor were made by automatic review.
    case 'approve': return t(row.actor_id ? 'adminAudit.event.approve' : 'adminAudit.event.aiApprove');
    case 'reject': return t(row.actor_id ? 'adminAudit.event.reject' : 'adminAudit.event.aiReject');
    default: return row.event;
  }
};
const toneOf = (row: ReviewEvent) => row.event === 'approve' ? 'good' : row.event === 'reject' ? 'bad' : ['timeout', 'ineligible'].includes(row.event) ? 'warn' : 'plain';
</script>

<style>
.rv-task { margin-top: 28px; font: var(--text-subhead); } .rv-facts > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 0 12px; padding: 10px 0; border-top: 1px solid var(--line); } .rv-facts > div:first-child { border-color: var(--label); } .rv-facts dt { color: var(--label-3); } .rv-facts dd { font-weight: 600; text-align: end; font-variant-numeric: tabular-nums; } .rv-facts small { display: block; color: var(--label-3); font: var(--text-footnote); } .rv-facts .is-late, .rv-facts .is-late small { color: var(--red); }
.rv-task h3 { margin: 28px 0 10px; font: 600 0.875rem / 1.4 var(--font); letter-spacing: 0; } .rv-trail-wait { display: grid; gap: 10px; } .rv-trail-failed { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; color: var(--label-2); }
/* One line runs down through everything that happened, newest first. */
.rv-trail li { position: relative; padding: 0 0 18px 18px; } .rv-trail li::before { content: ''; position: absolute; top: 4px; bottom: -4px; left: 0; width: 1px; background: var(--line-strong); transform-origin: 0 0; animation: rv-trail 620ms var(--tide) both; } .rv-trail li:is(.is-good, .is-bad, .is-warn)::before { width: 3px; background: var(--label); } .rv-trail li.is-good::before { background: var(--accent-strong); } .rv-trail li:last-child { padding-bottom: 0; } .rv-trail li:last-child::before { bottom: 3px; } @keyframes rv-trail { from { transform: scaleY(0); } }
.rv-trail p { display: flex; flex-wrap: wrap; gap: 0 8px; } .rv-trail b { font-weight: 600; } .rv-trail span, .rv-trail time { color: var(--label-3); } .rv-trail time { font: var(--text-footnote); font-variant-numeric: tabular-nums; } .rv-trail .rv-trail-reason { margin: 2px 0; color: var(--label-2); overflow-wrap: anywhere; }
</style>
