<script setup lang="ts">
import { ref, onMounted, watch } from 'vue';
import { api, day, problem, routeFor, can } from './client';
import { notify } from '../store';
import { t } from '../locales';
import { reasons, reportType } from './reporting';
import Dialog from '../components/Dialog.vue';
type Report = {
  submitted_by_me?: boolean;
  id: number;
  target_id: number;
  reference_id?: number;
  reference_kind?: string;
  child?: boolean;
  kind: string;
  author_id: number;
  category: keyof ReturnType<typeof reasons> | 'moderator';
  excerpt: string;
  details: string;
  state: string;
  created_on: number;
  resolution: string;
  resolved_on: number;
  reviewer_id: number;
};
const list = ref<Report[]>([]),
  total = ref(0),
  offset = ref(0),
  closed = ref(false),
  busy = ref(false),
  error = ref('');
const selected = ref<Report>(),
  action = ref(''),
  reason = ref('');
function locationFor(r: Report) {
  if (['article', 'post', 'paper', 'project'].includes(r.kind))
    return routeFor(r.kind, r.target_id);
  if (r.kind === 'user') return '/members/' + r.target_id;
  if (!r.reference_id || !r.reference_kind) return '';
  const part = '?comment=' + (r.child ? 'r-' : 'c-') + r.target_id;
  if (r.reference_kind === 'course')
    return can('course.view') ? '/learn/' + r.reference_id + part : '';
  if (['article', 'post', 'project', 'paper'].includes(r.reference_kind))
    return routeFor(r.reference_kind, r.reference_id) + part;
  return '';
}
function resultName(state: string) {
  const names: Record<string, string> = {
    removed: t('adminAudit.removed'),
    handled: t('adminAudit.handled'),
    dismissed: t('adminAudit.dismissed'),
    stale: t('adminAudit.contentChanged'),
  };
  return names[state] || t('common.pending');
}
let needsRefresh = false;
function refresh() {
  if (selected.value || busy.value) {
    needsRefresh = true;
    return;
  }
  return load();
}
watch([selected, busy], () => {
  if (needsRefresh) void refresh();
});
async function load(done = closed.value, start = offset.value) {
  if (busy.value) return;
  needsRefresh = false;
  busy.value = true;
  closed.value = done;
  offset.value = Math.max(0, start);
  error.value = '';
  try {
    const page = await api<{ items: Report[]; total: number }>(
      'admin/community/reports?closed=' + done + '&offset=' + offset.value,
    );
    list.value = page.items;
    total.value = page.total;
  } catch (e) {
    list.value = [];
    error.value = problem(e);
  } finally {
    busy.value = false;
  }
}
function open(r: Report, choice: string) {
  selected.value = r;
  action.value = choice;
  reason.value = '';
  error.value = '';
}
function title() {
  return action.value === 'remove'
    ? t('adminAudit.removeReportedContent')
    : action.value === 'handle'
      ? t('adminAudit.recordDecision')
      : t('adminAudit.dismissReport');
}
async function submit() {
  if (!selected.value || !reason.value.trim() || busy.value) return;
  busy.value = true;
  try {
    const result = await api<{ state: string }>('admin/community/report', {
      id: selected.value.id,
      action: action.value,
      resolution: reason.value.trim(),
    });
    notify(
      result.state === 'stale'
        ? t('adminAudit.theContentChangedNothingWasRemoved')
        : resultName(result.state),
    );
  } catch (e) {
    notify(problem(e));
  } finally {
    busy.value = false;
    selected.value = undefined;
    await load(
      false,
      list.value.length === 1 ? offset.value - 30 : offset.value,
    );
  }
}
onMounted(() => load());
defineExpose({ refresh });
</script>
<template>
  <div class="report-inbox">
    <div class="row">
      <button class="pill" :class="{ active: !closed }" :disabled="busy" @click="load(false, 0)">
        {{ t('common.pending') }}</button
      ><button class="pill" :class="{ active: closed }" :disabled="busy" @click="load(true, 0)">
        {{ t('adminAudit.history') }}</button
      ><small class="muted">{{ t('adminAudit.totalReports', { total }) }}</small>
    </div>
    <div v-if="busy" class="core-skeleton"><i /><i /></div>
    <div v-else-if="error" class="core-empty" role="alert">{{ error }}</div>
    <div class="core-empty" v-else-if="!list.length">
      <Icon name="check-circle" />{{
        closed ? t('adminAudit.noDecisionsYet') : t('adminAudit.noPendingReports')
      }}
    </div>
    <article v-for="r in list" :key="r.id" class="ticket">
      <div class="spread">
        <div class="row">
          <span class="core-kind">{{ reportType(r.kind) }}</span
          ><strong>{{
            r.category === 'moderator' ? t('adminAudit.moderatorAction') : reasons()[r.category]
          }}</strong
          ><span class="muted">#{{ r.id }}</span>
        </div>
        <small class="muted">{{ day(r.created_on) }}</small>
      </div>
      <p v-if="r.details">{{ r.details }}</p>
      <blockquote>
        <router-link v-if="locationFor(r) && !closed" :to="locationFor(r)" class="report-original">
          <span>{{ r.excerpt || t('adminAudit.media') }}</span>
          <span class="text-link"
            >{{ r.kind === 'user' ? t('adminAudit.viewProfile') : t('adminAudit.viewOriginal') }}
            <Icon name="arrow-up-right"
          /></span>
        </router-link>
        <template v-else>{{ r.excerpt || t('adminAudit.media') }}</template>
      </blockquote>
      <p v-if="r.submitted_by_me" class="muted mine-report">
        {{ t('adminAudit.submittedByMe') }} ·
        {{ closed ? resultName(r.state) : t('adminAudit.waitingForAnotherModerator') }}
      </p>
      <p v-else-if="closed">
        <b>{{ resultName(r.state) }}</b> · {{ r.resolution }}
        <small class="muted">#{{ r.reviewer_id }} · {{ day(r.resolved_on) }}</small>
      </p>
      <div class="actions" v-else>
        <button class="btn border" @click="open(r, 'dismiss')">{{ t('adminAudit.dismiss') }}</button>
        <button v-if="r.kind !== 'user'" class="btn border remove" @click="open(r, 'remove')">
          {{ t('adminAudit.removeContent') }}
        </button>
        <button v-else class="btn primary" @click="open(r, 'handle')">
          {{ t('adminAudit.recordDecision') }}
        </button>
      </div>
    </article>
    <nav v-if="total > 30" class="actions">
      <button class="btn border" :disabled="!offset || busy" @click="load(closed, offset - 30)">
        {{ t('adminAudit.previous') }}</button
      ><button class="btn border" :disabled="offset + 30 >= total || busy" @click="load(closed, offset + 30)">
        {{ t('adminAudit.next') }}
      </button>
    </nav>
    <Dialog v-if="selected" :title="title()" @close="!busy && (selected = undefined)">
      <form class="core-form resolve-form" @submit.prevent="submit">
        <p v-if="action === 'remove'" class="muted">
          {{
            t('adminAudit.removesContentAndItsRepliesAndCloses')
          }}
        </p>
        <p v-if="action === 'handle'" class="muted">
          {{
            t('adminAudit.recordStepsTakenDoesNotDisableAccount')
          }}
        </p>
        <label class="field"
          >{{ t('adminAudit.decisionReason') }}<textarea maxlength="240" v-model="reason" required rows="4" /></label
        ><button class="btn primary" :disabled="busy || !reason.trim()">
          {{ t('adminAudit.confirm') }}
        </button>
      </form></Dialog
    >
  </div>
</template>
<style scoped>
.report-inbox {
  margin-top: 20px;
}
.ticket {
  padding: 24px 0;
  border-bottom: 1px solid var(--edge);
  overflow-wrap: anywhere;
}
.ticket blockquote {
  border-radius: 10px;
  background: #f4f7fa;
  margin: 14px 0;
  white-space: pre-wrap;
  line-height: 1.8;
  padding: 14px 18px;
}
.report-original {
  display: block;
  padding: 14px 18px;
  margin: -14px -18px;
  border-radius: inherit;
}
.report-original:hover,
.report-original:focus-visible {
  background: var(--wash);
  box-shadow: inset 0 0 0 1px var(--edge);
}
.ticket .text-link {
  display: flex;
  margin-top: 8px;
  font-size: 13px;
}
.ticket .remove {
  color: #9c4237;
}
.ticket .row,
.ticket .spread {
  flex-wrap: wrap;
}
.pill {
  color: #445b70;
  border-radius: 999px;
  padding: 7px 14px;
  background: #f3f5f7;
}
.pill.active {
  background: #e5edf6;
  color: #183858;
  font-weight: 550;
}
</style>
