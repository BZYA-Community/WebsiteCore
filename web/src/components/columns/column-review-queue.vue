<template>
  <review-inbox
    v-model:selected="selected" :items="items" :present="present" :decide="decide" :can-decide="canDecide" :note="note" :loading="loading" :error="error" :acting="!!busy"
    :page="page" :page-size="20" :total="total" :reasons="phrases" :max-reason="255" @reload="load" @update:page="turn"
  >
    <template #empty><slot name="empty" /></template>
    <template #detail="{ item }">
      <template v-if="item.submission">
        <SSegmented v-if="item.column.published_on" v-model:value="version" class="rv-versions" :label="t('adminAudit.column.compare')" :options="[{ value: 'next', label: t('columns.reviewSubmission') }, { value: 'live', label: t('columns.reviewCurrent') }]" />
        <Transition name="fade" mode="out-in">
          <div :key="showing(item).key" class="rv-article">
            <SImage v-if="showing(item).cover" :src="showing(item).cover" :alt="showing(item).title" ratio="16 / 9" />
            <h2>{{ showing(item).title }}</h2>
            <p v-if="showing(item).summary" class="rv-article-summary">{{ summaryText(showing(item).summary) }}</p>
            <column-content :body="showing(item).body" :attachments="showing(item).attachments" :column-id="item.column.id" :submission-id="showing(item).submissionId" />
          </div>
        </Transition>
      </template>
      <template v-if="item.comment">
        <review-content :contents="commentContents(item.comment)" />
      </template>
    </template>
  </review-inbox>
</template>
<script setup lang="ts">
import { summaryText } from '@/components/columns/shared';
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useStoreUser } from '@/store/user';
import { mdPlainText } from '@/utils/md-text';
import {
  listColumnReviews,
  decideColumnReview,
  type ColumnComment,
  type ColumnReview,
} from '@/api/columns';
import ReviewContent from '@/components/review-content.vue';
import ReviewInbox, { type ReviewCard } from '@/components/review-inbox.vue';
import ColumnContent from './column-content.vue';
const emit = defineEmits<{ count: [total: number] }>();
const { t } = useI18n();
const router = useRouter();
const user = useStoreUser();
const items = ref<ColumnReview[]>([]),
  total = ref(0),
  page = ref(1),
  loading = ref(true),
  error = ref(false),
  busy = ref(0);
const selected = ref('');
const version = ref<string | number>('next');
watch(selected, () => { version.value = 'next'; });
const phrases = computed(() => [t('adminAudit.phrase.incomplete'), t('adminAudit.phrase.layout'), t('adminAudit.phrase.source'), t('adminAudit.phrase.ads'), t('adminAudit.phrase.privacy'), t('adminAudit.phrase.offTopic')]);
let listRevision = 0;
async function load() {
  const revision = ++listRevision;
  loading.value = true;
  error.value = false;
  try {
    const result = await listColumnReviews(page.value);
    if (revision !== listRevision) return;
    items.value = result.items || [];
    total.value = result.total;
    emit('count', result.total);
    const last = Math.max(1, Math.ceil(result.total / 20));
    if (!items.value.length && page.value > last) { page.value = last; await load(); }
  } catch {
    if (revision === listRevision) error.value = true;
  } finally {
    if (revision === listRevision) loading.value = false;
  }
}
function turn(next: number) { page.value = next; void load(); }
function canDecide(item: ColumnReview) {
  return (
    user.hasPermission('content.review') &&
    item.task.author_id !== user.userInfo.id &&
    (item.task.assignee_id === user.userInfo.id || user.userInfo.is_operator)
  );
}
function note(item: ColumnReview) {
  if (!user.hasPermission('content.review')) return t('adminAudit.note.noPermission');
  if (item.task.author_id === user.userInfo.id) return t('adminAudit.note.own');
  return item.task.assignee_id ? t('adminAudit.note.assigned', { id: item.task.assignee_id }) : t('adminAudit.note.unassigned');
}
async function decide(item: ColumnReview, action: string, reason: string) {
  if (busy.value || !canDecide(item)) return false;
  busy.value = item.task.id;
  try {
    await decideColumnReview(item, action, reason);
    window.$message.success(t('columns.reviewDone'));
    items.value = items.value.filter((row) => row.task.id !== item.task.id);
    void load();
    return true;
  } catch {
    // Retain the queue and entered reason; stale tasks can be refreshed.
    return false;
  } finally {
    busy.value = 0;
  }
}
function present(item: ColumnReview): ReviewCard {
  const author = item.comment?.user ?? item.column.user;
  const own = author?.id === item.task.author_id;
  const title = item.submission?.title || item.column.title;
  return {
    // A resubmission keeps its task but is new work to read.
    key: `${item.task.id}:${item.task.revision}`,
    name: (own && (author?.nickname || author?.username)) || `#${item.task.author_id}`,
    username: own ? author?.username : undefined,
    avatar: own ? author?.avatar : undefined,
    time: item.comment?.created_on || (item.submission as { created_on?: number } | undefined)?.created_on || item.column.updated_on,
    text: item.comment ? item.comment.content || t('adminAudit.noTextContent') : `${title} ${mdPlainText(item.submission?.summary || item.submission?.body || '')}`,
    label: t('adminAudit.column.task', { id: item.task.id }),
    thumb: item.submission?.cover || item.comment?.contents?.find((content) => content.type === 3)?.content,
    tags: [item.comment ? { label: t('columns.reviewComment') } : item.column.published_on ? { label: t('adminAudit.column.revision'), tone: 'blue' } : { label: t('adminAudit.column.first'), tone: 'accent' }],
    links: [
      ...(item.column.published_on ? [{ label: t('adminAudit.action.viewColumn'), href: router.resolve({ name: 'columns', query: { view: 'read', id: item.column.id } }).href }] : []),
      ...(own && author?.username ? [{ label: t('adminAudit.action.viewHome'), href: router.resolve({ name: 'user', query: { s: author.username } }).href }] : []),
    ],
    // This endpoint only lists open tasks and omits the fields that say so.
    task: { state: 'pending', assigned_on: 0, completed_on: 0, ...item.task } as Api.Admin.NetReq.ReviewTask,
  };
}
function showing(item: ColumnReview) {
  const live = version.value === 'live' && !!item.column.published_on;
  const source = live ? item.column : item.submission ?? item.column;
  return { key: live ? 'live' : 'next', title: source.title, summary: source.summary, body: source.body, cover: source.cover, attachments: source.attachments || [], submissionId: live ? undefined : item.submission?.id };
}
const commentContents = (comment: ColumnComment) => [
  ...(comment.content ? [{ id: 0, content: comment.content, type: 2, sort: -1 }] : []),
  ...(comment.contents || []).map((content, index) => ({ ...content, id: index + 1 })).filter((content) => content.type !== 2 || content.content !== comment.content),
];
onMounted(load);
defineExpose({ load });
</script>
<style>
/* The article as readers will open it: the cover runs to the edges of the stage, then the title. */
.rv-versions { margin: -12px 0 24px; } .rv-article { display: grid; gap: 22px; grid-template-columns: minmax(0, 1fr); } .rv-article > h2 { margin-top: 10px; font: 800 clamp(2.25rem, 9.2cqi, 5.5rem) / 1.06 var(--font-display); letter-spacing: -0.05em; } .rv-article-summary { max-width: 30em; color: var(--label-2); font: 500 1.125rem / 1.6 var(--font); } .rv-article > .column-content { max-width: var(--reading-max); margin-top: 14px; padding-top: 28px; border-top: 1px solid var(--label); } .rv-article .md-editor-preview { font-size: 1.125rem; }
</style>
