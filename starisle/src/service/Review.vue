<script setup lang="ts">
import ReportInbox from './ReportInbox.vue';
import { useRoute, useRouter } from 'vue-router';
import { ref, computed, watch } from 'vue';
import { queueChange, reviews, manualCount, myReports } from './updates';
import { t } from '../locales';
import { api, day, problem, can } from './client';
import { sameOriginMedia } from './env';
import Author from './Author.vue';
import ReviewActions from './ReviewActions.vue';
import {
  type Row,
  category,
  mayReview,
  reviewStatus,
  taskText,
  viewReason,
} from './reviewing';
const inbox = ref<InstanceType<typeof ReportInbox>>();
function reviewSource(row: Row) {
  const { task } = row;
  if (!task.ai_required) {
    return task.handoff_reason
      ? t('adminAudit.escalatedToStaff')
      : t('adminAudit.humanReview');
  }
  if (task.state !== 'pending') return row.model || t('adminAudit.aiReview');
  return row.attempts ? t('adminAudit.retryPending') : t('adminAudit.inReview');
}
const hasManual = computed(
  () => can('content.review') || can('audit.view_all'),
);
const hasHistory = computed(() => can('audit.view_all'));
const tabs = computed(() => [
  ...(hasManual.value ? [['manual', t('common.manualReview')]] : []),
  ...(can('content.manage') ? [['reports', t('adminAudit.reports')]] : []),
  ...(hasHistory.value ? [['history', t('adminAudit.reviewLog')]] : []),
]);
const count = (key: string) =>
  key === 'manual'
    ? manualCount.value
    : key === 'reports'
      ? reviews.value.reports
      : 0;
const route = useRoute(),
  router = useRouter();
const preferred = computed(
  () =>
    tabs.value.find(([key]) => key === route.query.tab)?.[0] ||
    tabs.value[0]?.[0] ||
    'manual',
);
const queue = ref(preferred.value),
  error = ref(''),
  busy = ref(false),
  page = ref(fromPage()),
  total = ref(0);
const list = ref<Row[]>([]),
  filter = ref(fromFilter());
const unavailable = ref(new Set<number>());
function fromPage() {
  const n = Number(route.query.page);
  return Number.isSafeInteger(n) && n >= 1 && n <= 10000 ? n : 1;
}
function fromFilter() {
  const val = String(route.query.filter || '');
  return ['handoff', 'profile', 'discussion', 'publication'].includes(val)
    ? val
    : '';
}
const longForm = (r: Row) =>
  ['column', 'project', 'paper'].includes(r.category) ||
  r.task.kind === 'column' ||
  !!r.body ||
  r.text.length > 350 ||
  r.images.length > 1 ||
  r.other_media;
const cover = (r: Row) => (r.images[0] ? sameOriginMedia(r.images[0]) : '');
const missing = (r: Row) =>
  r.images.some((x) => !sameOriginMedia(x)) || unavailable.value.has(r.task.id);
const editing = ref(false);
const goTo = (id: number, rev: number) => ({
  path: '/review/' + id,
  query: {
    tab: queue.value,
    rev,
    filter: filter.value || undefined,
    page: page.value > 1 ? page.value : undefined,
  },
});
function snippet(row: Row) {
  const text = taskText(row) || row.body || '';
  return text
    .replace(/!\[[^\]\n]*\]\(#asset-\d+\)/g, '')
    .replace(/\s+/g, ' ')
    .trim()
    .slice(0, 170);
}
function done() {
  editing.value = false;
  needsRefresh = false;
  void load();
}
let needsRefresh = false;
async function load(tab = queue.value, n = page.value) {
  if (busy.value) return;
  needsRefresh = false;
  if (tab === 'reports') {
    queue.value = 'reports';
    list.value = [];
    total.value = 0;
    error.value = '';
    if (inbox.value) await inbox.value.refresh();
    return;
  }
  busy.value = true;
  queue.value = tab;
  page.value = n;
  total.value = 0;
  list.value = [];
  unavailable.value.clear();
  error.value = '';
  try {
    const read = (n: number) =>
      api<{ items: Row[]; total: number }>(
        'admin/audit/manual?filter=' +
          (tab === 'history' ? 'history' : filter.value) +
          '&page=' +
          n,
      );
    let result = await read(n);
    if (n > 1 && result.total <= (n - 1) * 20) {
      page.value = Math.ceil(result.total / 20) || 1;
      result = await read(page.value);
    }
    list.value = result.items;
    total.value = result.total;
  } catch (e) {
    error.value = problem(e);
  } finally {
    busy.value = false;
  }
}
watch([preferred, busy], ([target, working]) => {
  if (!working && target !== queue.value) {
    editing.value = false;
    filter.value = fromFilter();
    void load(target, fromPage());
  }
});
// Leave the active decision and its draft reason intact. A queue update
// received while editing must still be fetched if the moderator cancels.
watch(
  [queueChange, busy, editing],
  ([version, working, editing], [previous]) => {
    if (version !== previous) needsRefresh = true;
    if (needsRefresh && !working && !editing) void load();
  },
);
function choose(key: string) {
  if (queue.value === key) return void load(key, 1);
  void router.replace({ path: '/review', query: { tab: key } });
}
void load();
</script>
<template>
  <section class="content core-review">
    <header class="page-head">
      <h1>{{ t('common.review') }}</h1>
      <button class="btn border" :disabled="busy" @click="load()">
        <Icon name="arrows-clockwise" />{{ t('common.refresh') }}
      </button>
    </header>
    <nav class="menu-tabs">
      <button
        v-for="[key, name] in tabs"
        :key="key"
        :aria-label="name"
        :aria-description="count(key) ? t('adminAudit.countPending', { count: count(key) }) : undefined"
        :class="{ active: queue === key }"
        :disabled="busy"
        @click="choose(key)"
      >
        {{ name }}<span v-if="count(key)" class="nav-counter">{{ count(key) }}</span>
        <small v-else-if="key === 'reports' && myReports" class="muted">{{ myReports }}</small>
      </button>
    </nav>
    <div v-if="queue === 'manual'" class="manual-tools">
      <p class="muted">
        {{
          t('adminAudit.onlySubmissionsThatNeedPersonIncludingAi')
        }}
      </p>
      <select
        :disabled="busy"
        v-model="filter"
        @change="load('manual', 1)"
        :aria-label="t('adminAudit.filterReviews')"
      >
        <option value="">{{ t('adminAudit.allManualReviews') }}</option>
        <option value="handoff">{{ t('adminAudit.aiEscalations') }}</option>
        <option value="publication">{{ t('adminAudit.publications') }}</option>
        <option value="discussion">{{ t('adminAudit.discussions') }}</option>
        <option value="profile">{{ t('adminAudit.profileChanges') }}</option>
      </select>
    </div>
    <ReportInbox v-if="queue === 'reports' && can('content.manage')" ref="inbox" />
    <div v-else-if="busy" class="core-skeleton"><i /><i /></div>
    <div v-else-if="error" role="alert" class="core-empty">{{ error }}</div>
    <section v-else-if="queue === 'history'" class="decision-log">
      <p v-if="!list.length" class="core-empty">{{ t('adminAudit.noReviewsYet') }}</p>
      <article v-for="entry of list" :key="entry.task.id" class="review-row task-link">
        <div class="spread">
          <span
            >{{ category(entry.category) }} ·
            <router-link v-if="entry.author?.id" class="log-author" :to="'/members/' + entry.author?.id">{{
              entry.author?.nickname || entry.author?.username
            }}</router-link
            ><template v-else>{{ t('adminAudit.unknownAccount') }}</template></span
          >
          <strong class="core-kind">{{ reviewStatus(entry) }}</strong>
        </div>
        <router-link class="log-link" :to="goTo(entry.task.id, entry.task.revision)">
          <span>{{ entry.title || snippet(entry) || category(entry.category) }}</span
          ><Icon name="arrow-right" />
        </router-link>
        <p class="muted">
          {{ day(entry.task.created_on) }} ·
          {{ reviewSource(entry) }}
          <template v-if="entry.task.handoff_reason"> · {{ entry.task.handoff_reason }}</template>
        </p>
      </article>
    </section>
    <div v-else-if="!list.length" class="core-empty">
      <Icon name="check-circle" />{{ t('adminAudit.noPendingReviews') }}
    </div>
    <article
      v-for="row in queue === 'manual' ? list : []"
      :key="row.task.id"
      class="review-row task-link"
      :class="{ 'long-form': longForm(row) }"
    >
      <div class="spread task-head">
        <Author :author="row.author" :stamp="day(row.task.created_on)" />
        <span class="core-kind">{{ category(row.category) }} · {{ reviewStatus(row) }}</span>
      </div>
      <router-link :to="goTo(row.task.id, row.task.revision)" class="task-open">
        <div class="summary">
          <h2 v-if="row.title">{{ row.title }}</h2>
          <p v-if="snippet(row)" :class="{ brief: longForm(row) }">
            {{ longForm(row) ? snippet(row) : taskText(row) }}
          </p>
          <div class="task-hints">
            <span v-if="row.task.handoff_reason">{{ t('adminAudit.aiEscalation') }}</span>
            <span v-if="row.images.length"
              ><Icon name="images" />{{ t('common.countImages', { count: row.images.length }) }}</span
            >
            <span class="open-label"
              >{{
                longForm(row)
                  ? mayReview(row)
                    ? t('adminAudit.readReview')
                    : t('adminAudit.readInFull')
                  : t('adminAudit.viewDetails')
              }}<Icon name="arrow-right"
            /></span>
          </div>
        </div>
        <img
          v-if="cover(row)"
          class="review-avatar"
          :class="{ portrait: row.task.kind === 'avatar' }"
          :src="cover(row)"
          :alt="t('adminAudit.submittedImage')"
          @error="unavailable.add(row.task.id)"
        />
      </router-link>
      <p v-if="longForm(row) && !mayReview(row)" class="readonly">{{ viewReason(row) }}</p>
      <template v-if="!longForm(row)">
        <p v-if="missing(row)" class="readonly">
          {{ t('adminAudit.imageUnavailableOpenDetailsToRetry') }}
        </p>
        <ReviewActions :row="row" :missing="missing(row)" @editing="editing = $event" @done="done" />
      </template>
    </article>
    <nav class="actions" v-if="total > 20">
      <button class="btn border" :disabled="page === 1" @click="load(queue, page - 1)">
        {{ t('adminAudit.previous') }}</button
      ><span>{{ page }}</span>
      <button class="btn border" :disabled="page * 20 >= total" @click="load(queue, page + 1)">
        {{ t('adminAudit.next') }}
      </button>
    </nav>
  </section>
</template>
<style scoped>
.manual-tools,
.task-head {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: space-between;
}
.manual-tools {
  margin: 20px 0 8px;
}
.manual-tools p {
  font-size: 14px;
  line-height: 1.6;
  flex: 1 1 320px;
}
.manual-tools select {
  font: inherit;
  color: var(--action);
  font-size: 14px;
  padding: 9px 12px;
  background: white;
  border: 1px solid var(--edge);
  border-radius: 10px;
}

.task-link {
  position: relative;
  overflow-wrap: anywhere;
}
.task-head {
  font-size: 13px;
}
.task-head .core-kind {
  font-size: 12px;
}
.task-head :deep(a),
.task-link :deep(.review-actions),
.log-author {
  position: relative;
  z-index: 2;
}
.task-open,
.log-link {
  display: flex;
  align-items: center;
  gap: 18px;
  margin-top: 14px;
  justify-content: space-between;
}
.task-open::after,
.log-link::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 1;
}
.task-open:focus-visible::after,
.log-link:focus-visible::after {
  outline: 2px solid var(--action);
  outline-offset: 3px;
  border-radius: 8px;
}
.log-link {
  font-weight: 600;
}
.task-open h2 {
  font-size: 19px;
  line-height: 1.55;
  margin: 0;
}
.task-open p {
  margin: 0 0 9px;
}
.task-open .brief {
  margin: 5px 0 8px;
  font-size: 14px;
  color: var(--muted);
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}
.task-open:hover h2,
.task-open:hover .open-label,
.log-author:hover,
.log-link:hover {
  color: var(--action);
  text-decoration: underline;
  text-underline-offset: 4px;
}
.task-hints,
.task-hints span {
  display: flex;
  align-items: center;
  gap: 5px;
}
.task-hints {
  color: var(--muted);
  font-size: 13px;
  gap: 16px;
  flex-wrap: wrap;
}
.open-label {
  color: var(--action);
  font-weight: 600;
}
.task-hints .icon {
  flex-shrink: 0;
}
.review-avatar {
  width: 134px;
  aspect-ratio: 1.6;
  object-fit: cover;
  border: 1px solid var(--edge);
  border-radius: 10px;
  flex-shrink: 0;
}
.review-avatar.portrait {
  width: 72px;
  aspect-ratio: 1;
  object-fit: contain;
}
.review-row .readonly,
.review-row :deep(.locked-note) {
  color: var(--muted);
  font-size: 13px;
  margin: 10px 0 0;
}
.decision-log > .muted {
  font-size: 14px;
  margin-top: 18px;
}
.decision-log .review-row p {
  font-size: 13px;
  margin: 10px 0 0;
}
@media (max-width: 600px) {
  .core-review .menu-tabs {
    gap: 14px;
  }
  .core-review .menu-tabs button {
    font-size: 14px;
    white-space: nowrap;
  }
  .review-avatar {
    width: 80px;
    aspect-ratio: 1;
  }
  .task-open {
    gap: 12px;
    align-items: flex-start;
  }
  .task-open h2 {
    font-size: 16px;
  }
  .task-hints {
    column-gap: 12px;
    row-gap: 5px;
  }
  .task-head {
    gap: 8px;
  }
}
</style>
