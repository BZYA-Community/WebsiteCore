<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { t } from '../state'
import { api, can, day, problem, routeFor } from './client'
import { sameOriginMedia } from './env'
import { category, mayReview, reviewStatus, taskText, type Row } from './reviewing'
import { queueChange } from './updates'
import ReviewActions from './ReviewActions.vue'
import Author from './Author.vue'
import RichText from '../components/RichText.vue'
import { storySlots } from '../data/markdown'
const route = useRoute(),
  router = useRouter()
const id = Number(route.params.id)
const revision = Number(route.query.rev || 0)
const fromHistory = route.query.tab === 'history'
const back = {
  path: '/review',
  query: { tab: fromHistory ? 'history' : 'manual', filter: route.query.filter, page: route.query.page },
}
const row = ref<Row>(),
  busy = ref(false),
  error = ref(''),
  failed = ref(false),
  editing = ref(false)
const stale = ref(false)
const stop = new AbortController()
onBeforeUnmount(() => stop.abort())
const pictures = computed(() => row.value?.images.map((src) => sameOriginMedia(src)) || [])
const inline = computed(() =>
  Object.entries(row.value?.image_slots || {})
    .map(([slot, index]) => ({ slot: Number(slot), url: pictures.value[index - 1] }))
    .filter((i) => i.url),
)
const extras = computed(() => {
  const slots = storySlots(row.value?.body || '')
  const used = new Set(inline.value.filter((p) => slots.has(p.slot)).map((p) => p.url))
  return pictures.value.filter((src) => src && !used.has(src))
})
const missing = computed(() => failed.value || pictures.value.some((x) => !x))
const destination = computed(() => {
  const r = row.value
  if (!r?.reference_id || r.unavailable) return ''
  if (r.task.kind === 'column_comment') return '/columns/' + r.reference_id
  if (['comment', 'reply'].includes(r.task.kind)) return routeFor(r.reference_kind || 'post', r.reference_id)
  if (['course_question', 'course_answer'].includes(r.task.kind))
    return can('course.view') ? '/learn/' + r.reference_id : ''
  if (r.outcome === 'approve' && ['post', 'project', 'paper', 'column'].includes(r.category))
    return routeFor(r.category === 'column' ? 'article' : r.category, r.reference_id)
  return ''
})
async function read(quiet = false) {
  if (busy.value) return
  if (!Number.isSafeInteger(id) || id <= 0 || !Number.isSafeInteger(revision) || revision < 0) {
    error.value = t('无效的审核链接。', 'Invalid review link.')
    return
  }
  busy.value = true
  if (!quiet) {
    error.value = ''
    failed.value = false
    row.value = undefined
  }
  try {
    const r = await api<{ items: Row[] }>(
      'admin/audit/manual?task_id=' + id + '&revision=' + revision,
      undefined,
      stop.signal,
    )
    if (stop.signal.aborted) return
    const item = r.items.find((x) => x.task.id === id && (!revision || x.task.revision === revision))
    if (quiet && editing.value) {
      stale.value = true
      return
    }
    if (item?.task.revision !== row.value?.task.revision) failed.value = false
    row.value = item
    error.value = item
      ? ''
      : t(
          '该版本已更新、已处理，或当前账号无权查阅。',
          'This version has changed, has been handled or is unavailable to your account.',
        )
  } catch (e) {
    if (!stop.signal.aborted) error.value = problem(e)
  } finally {
    busy.value = false
  }
}
watch([queueChange, editing, busy], ([version, active, loading], [previous]) => {
  if (version !== previous) stale.value = true
  if (stale.value && !active && !loading && row.value?.task.state === 'pending') {
    stale.value = false
    void read(true)
  }
})
void read()
</script>
<template>
  <section class="content review-detail">
    <header class="detail-head spread">
      <router-link :to="back" class="text-link return-link"
        ><Icon name="arrow-left" />{{
          fromHistory ? t('返回审核记录', 'Review log') : t('返回人工待审', 'Manual review')
        }}</router-link
      >
      <router-link v-if="destination" class="text-link" :to="destination"
        >{{ t('查看原文', 'View original') }}<Icon name="arrow-up-right"
      /></router-link>
    </header>
    <div v-if="busy && !row" class="core-skeleton" aria-busy="true"><i /><i /></div>
    <div v-else-if="error" class="core-empty" role="alert">
      <p>{{ error }}</p>
      <button class="btn soft" @click="read()">{{ t('重新加载', 'Reload') }}</button>
    </div>
    <div class="review-layout" v-else-if="row">
      <article class="review-reading">
        <div class="type-row row">
          <span class="core-kind">{{ category(row.category) }}</span
          ><span v-if="pictures.length"
            ><Icon name="images" />{{ t(pictures.length + ' 张图', pictures.length + ' images') }}</span
          >
        </div>
        <h1>{{ row.title || category(row.category) + t('审核', ' review') }}</h1>
        <Author :author="row.author" :stamp="day(row.task.created_on)" />
        <p v-if="row.unavailable" class="muted review-text">
          {{ t('原始内容已变更或不再可用。', 'The original content has changed or is unavailable.') }}
        </p>
        <div v-else class="review-evidence" @error.capture="failed = true">
          <div v-if="row.tags?.length" class="review-tags">
            <span v-for="tag in row.tags" class="core-kind" :key="tag">{{ tag }}</span>
          </div>
          <p v-if="taskText(row)" :class="row.body ? 'review-meta' : 'review-text'">
            <b v-if="row.body && row.task.kind === 'column'">{{ t('摘要', 'Summary') }} · </b
            >{{ taskText(row) }}
          </p>
          <div v-if="row.body" class="review-copy">
            <RichText :body="row.body" :images="inline" />
            <details class="review-source">
              <summary>{{ t('查看原始 Markdown', 'View Markdown source') }}</summary>
              <pre>{{ row.body }}</pre>
            </details>
          </div>
          <div v-if="extras.length" class="review-images">
            <a
              v-for="(picture, i) in extras"
              :key="picture"
              :href="picture"
              target="_blank"
              rel="noopener noreferrer"
              class="review-picture"
            >
              <img :src="picture" :alt="t('待审图片', 'Submitted image') + ' ' + (i + 1)" />
            </a>
          </div>
          <p v-if="row.other_media" class="muted">
            {{
              t(
                '投稿含其他媒体或外部引用，请核实后再做决定。',
                'Other media or external references need verification before a decision.',
              )
            }}
          </p>
        </div>
      </article>
      <aside
        class="verdict-panel"
        :class="{ actionable: mayReview(row) }"
        :aria-label="t('审核操作', 'Review actions')"
      >
        <div class="verdict-overview">
          <h2>{{ row.task.state === 'pending' ? t('审核意见', 'Review') : t('审核结果', 'Decision') }}</h2>
          <p class="status-line">
            <Icon
              :name="mayReview(row) ? 'shield-check' : row.outcome === 'approve' ? 'check-circle' : 'eye'"
            />{{ reviewStatus(row) }}
          </p>
          <p v-if="row.task.handoff_reason" class="explanation">
            <strong>{{ t('AI 转人工', 'AI escalation') }}</strong
            >{{ row.task.handoff_reason }}
          </p>
          <p v-if="row.feedback" class="explanation">
            <strong>{{ t('审核意见', 'Feedback') }}</strong
            >{{ row.feedback }}
          </p>
          <p v-if="mayReview(row)" class="guide">
            {{
              t(
                '核对完整内容后再决定。拒绝时请给出具体的修改建议。',
                'Check the whole submission. If rejecting, explain what to change.',
              )
            }}
          </p>
        </div>
        <p v-if="missing" class="issue" role="alert">
          {{ t('图片未能完整加载，暂不可通过。', 'Some images are missing. Approval paused.')
          }}<button class="text-link" @click="read()">{{ t('重试', 'Retry') }}</button>
        </p>
        <ReviewActions
          :row="row"
          :missing="missing"
          detail
          @editing="editing = $event"
          @done="router.replace(back)"
        />
      </aside>
    </div>
  </section>
</template>
<style scoped>
.review-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 0 0 12px;
}
.review-detail {
  max-width: 1160px;
  overflow-wrap: anywhere;
}
.detail-head {
  margin-bottom: 26px;
  flex-wrap: wrap;
  gap: 12px;
}
.review-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(221px, 22vw, 280px);
  gap: clamp(26px, 4vw, 60px);
  align-items: start;
}
.review-reading {
  min-width: 0;
  max-width: 740px;
}
.type-row {
  gap: 14px;
  font-size: 13px;
  color: var(--muted);
}
.type-row span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.review-reading h1 {
  font-size: clamp(24px, 2.4vw, 34px);
  line-height: 1.48;
  letter-spacing: -0.018em;
  margin: 14px 0 18px;
}
.review-reading :deep(.byline) {
  font-size: 14px;
}
.review-evidence {
  margin: 22px 0;
  border-top: 1px solid var(--edge);
  padding: 20px 0;
}
.review-text,
.review-meta,
.review-source pre,
.explanation {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.82;
}
.review-meta {
  font-size: 14px;
  color: var(--muted);
  margin: 0 0 20px;
}
.review-source {
  margin: 32px 0 14px;
  border-top: 1px solid var(--edge);
  font-size: 13px;
}
.review-source summary {
  cursor: pointer;
  padding: 16px 0;
  color: var(--action);
}
.review-source pre {
  padding: 16px;
  border-radius: 10px;
  background: var(--wash);
}
.review-images {
  display: grid;
  gap: 12px;
  grid-template-columns: repeat(auto-fit, minmax(min(190px, 100%), 1fr));
  margin: 20px 0;
}
.review-images img {
  max-width: 100%;
  max-height: 65vh;
  border-radius: 10px;
  object-fit: contain;
  display: block;
}
.verdict-panel {
  position: sticky;
  top: 30px;
  background: white;
  border: 1px solid var(--edge);
  border-radius: 16px;
  padding: 20px;
  display: grid;
  gap: 16px;
}
.verdict-panel h2 {
  font-size: 18px;
  margin: 0 0 12px;
}
.status-line {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--action);
  font-size: 14px;
  font-weight: 600;
}
.guide,
.explanation,
.issue {
  color: var(--muted);
  line-height: 1.7;
  font-size: 13px;
}
.guide,
.explanation {
  padding-top: 14px;
}
.explanation strong {
  display: block;
  font-weight: 600;
  color: var(--ink);
  margin-bottom: 4px;
}
.verdict-overview {
  max-height: 53vh;
  overflow: auto;
}
.issue {
  color: #9b4737;
}
.core-empty p {
  margin-bottom: 16px;
}
@media (max-width: 860px) {
  .review-layout {
    display: flex;
    flex-direction: column;
    gap: 20px;
    align-items: stretch;
  }
  .review-reading {
    display: contents;
  }
  .review-evidence {
    order: 2;
    margin: 0;
  }
  .verdict-panel {
    display: contents;
  }
  .verdict-overview {
    order: 1;
    background: var(--wash);
    border-radius: 12px;
    padding: 14px 16px;
    max-height: none;
  }
  .verdict-overview h2,
  .guide {
    display: none;
  }
  .explanation {
    padding-top: 6px;
  }
  .explanation strong {
    margin-right: 5px;
    display: inline;
  }
  .verdict-panel :deep(.review-actions),
  .verdict-panel :deep(.locked-note),
  .issue {
    order: 3;
    position: sticky;
    bottom: 0;
    z-index: 2;
    background: white;
    padding: 12px 0 max(12px, env(safe-area-inset-bottom));
    border-top: 1px solid var(--edge);
  }
  .issue {
    bottom: 66px;
    order: 3;
  }
  .review-reading h1 {
    margin: 0;
  }
}
</style>
