<script setup lang="ts">
import { useConversation, type Target } from '../service/comments';
import { can } from '../service/client';
import { profilePerson } from '../data/people';

import { computed, ref, watch, nextTick, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { state, account, notify } from '../store';
import { t } from '../locales';
import { type FeedItem } from '../data/feed';
import { type Reply, publicReplies, cachedReplies } from '../data/discussion';
import { localPerson, localRoles } from '../data/people';
import CommentItem from './CommentItem.vue';
import CommentInput from './CommentInput.vue';
const props = defineProps<{
  item: FeedItem;
  focus?: boolean;
  target?: Target;
}>();
const emit = defineEmits<{ commented: [] }>();
const target = props.target || props.item.remote;
const source = target ? useConversation(target) : undefined;
const route = useRoute();
const router = useRouter();
const remote = ref<Reply[]>([]);
const sort = ref('popular');
const expanded = ref(new Set<string>());
const responding = ref<{ root: string; target: Reply }>();
const composer = ref<InstanceType<typeof CommentInput>>();
const list = ref<HTMLElement>();
const more = ref(6);
const selected = ref('');
const loading = ref(false);
const rows = computed(() => {
  if (source) return source.rows.value;
  const local = localRoles.value.flatMap((role) =>
    state[role].replies
      .filter((c) => c.key === props.item.key)
      .map((c) => ({ ...c, person: localPerson(role) })),
  );
  return [
    ...remote.value.map((c) => ({ ...c, person: profilePerson(c.person) })),
    ...local,
  ];
});
const threads = computed(() => {
  const map = new Map<
    string,
    { entry: Reply; children: Reply[]; score: number }
  >();
  const children: Reply[] = [];
  let root = '';
  // Older snapshots group replies directly after the top-level comment, before parent IDs were stored.
  for (const entry of rows.value) {
    if (
      entry.parentId ||
      (entry.replyTo && entry.id.startsWith('r-') && root)
    ) {
      children.push({ ...entry, parentId: entry.parentId || root });
    } else {
      root = entry.id;
      map.set(root, { entry, children: [], score: 0 });
    }
  }
  for (const child of children) {
    const thread = map.get(child.parentId!);
    if (thread) {
      const target = [thread.entry, ...thread.children].find(
        (c) => c.person.name === child.replyTo,
      );
      thread.children.push({
        ...child,
        replyToId: child.replyToId || target?.person.id,
      });
    } else map.set(child.id, { entry: child, children: [], score: 0 });
  }
  const sorted = [...map.values()];
  for (const thread of sorted) {
    const id = props.item.key + '/' + thread.entry.id;
    const votes =
      thread.entry.server?.likes ??
      localRoles.value.reduce((s, r) => s + (state[r].votes[id] || 0), 0);
    thread.score = votes + Math.min(thread.children.length, 3) * 0.25;
    thread.children.sort((a, b) => a.created - b.created);
  }
  return sorted.sort(
    (a, b) =>
      (sort.value === 'popular' ? b.score - a.score : 0) ||
      b.entry.created - a.entry.created,
  );
});
function signIn() {
  router.push({ path: '/login', query: { next: route.fullPath } });
}
function reply(root: string, target: Reply) {
  if (!state.role) return signIn();
  responding.value = { root, target };
}
function toggleAnswers(root: string) {
  if (expanded.value.has(root)) expanded.value.delete(root);
  else expanded.value.add(root);
}
async function locate(id: string) {
  const index = threads.value.findIndex(
    (r) => r.entry.id === id || r.children.some((c) => c.id === id),
  );
  if (index < 0) return;
  more.value = Math.max(more.value, index + 1);
  const root = threads.value[index].entry.id;
  if (root !== id) expanded.value.add(root);
  selected.value = id;
  await nextTick();
  const el = Array.from(
    list.value?.querySelectorAll<HTMLElement>('[data-comment-id]') || [],
  ).find((el) => el.dataset.commentId === id);
  el?.focus({ preventScroll: true });
  el?.scrollIntoView({ block: 'nearest' });
}
async function send(body: string, nested = false) {
  if (!state.role) {
    signIn();
    return false;
  }
  const parent = nested ? responding.value : undefined;
  if (source) {
    if (!(await source.send(body, parent?.target))) return false;
    emit('commented');
    if (parent) expanded.value.add(parent.root);
    responding.value = undefined;
    if (!nested) sort.value = 'time';
    return true;
  }
  const id = crypto.randomUUID();
  account.value.replies.push({
    id,
    body,
    key: props.item.key,
    created: Date.now(),
    parentId: parent?.root,
    replyTo: parent?.target.person.name,
    replyToId: parent?.target.person.id,
  });
  if (nested) responding.value = undefined;
  else sort.value = 'time';
  notify(t('comment.addedToMyActivity'));
  void locate(id);
  return true;
}
watch(
  () => props.item.postId,
  async (id, _, cleanup) => {
    if (source) return;
    remote.value = cachedReplies(id);
    if (!id) return;
    const abort = new AbortController();
    const timer = setTimeout(() => abort.abort(), 4500);
    cleanup(() => {
      clearTimeout(timer);
      abort.abort();
    });
    loading.value = true;
    const result = await publicReplies(id, abort.signal);
    clearTimeout(timer);
    if (!abort.signal.aborted) remote.value = result;
    loading.value = false;
  },
  { immediate: true },
);
if (source)
  watch(source.rows, () => {
    if (route.query.comment) void locate(String(route.query.comment));
  });
onMounted(() => {
  if (route.query.comment) void locate(String(route.query.comment));
  else if (props.focus) nextTick(() => composer.value?.focus());
});
watch(
  () => route.query.comment,
  (id) => {
    if (id) void locate(String(id));
  },
);
</script>
<template>
  <section class="comment-thread" ref="list" :aria-label="t('comment.comments')">
    <header class="thread-head">
      <h2>{{ t('comment.commentCount', rows.length) }}</h2>
      <label class="thread-sort"
        ><Icon name="sort-ascending" />
        <select v-model="sort" :aria-label="t('comment.sortComments')">
          <option value="popular">{{ t('comment.topComments') }}</option>
          <option value="time">{{ t('comment.newestFirst') }}</option>
        </select>
        <Icon name="caret-down" />
      </label>
      <button
        v-if="source"
        class="icon-btn"
        :aria-label="t('comment.refreshComments')"
        :disabled="source.loading.value"
        @click="source.load()"
      >
        <Icon name="arrows-clockwise" />
      </button>
    </header>
    <CommentInput v-if="state.role && (!source || can('comment.create'))" ref="composer" :submit="send" />
    <button v-else-if="!state.role" class="text-link invite-comment" @click="signIn">
      {{ t('comment.signInToComment') }}<Icon name="arrow-right" />
    </button>
    <p v-if="source?.error.value" role="alert">{{ source.error.value }}</p>
    <div v-else-if="(loading || source?.loading.value) && !rows.length" class="comment-loading">
      <i /><i />
    </div>
    <p v-else-if="!rows.length" class="muted no-comment">
      {{ t('comment.beTheFirstToComment') }}
    </p>
    <div v-for="{ entry, children } of threads.slice(0, more)" :key="entry.id" class="comment-group">
      <CommentItem
        :entry="entry"
        :thread="item.key"
        :author="item.person.id"
        :highlighted="entry.id === selected"
        @reply="reply(entry.id, entry)"
        @signin="signIn"
      >
        <CommentInput
          v-if="responding?.root === entry.id"
          :key="responding.target.id"
          :target="responding.target"
          :submit="(content) => send(content, true)"
          @cancel="responding = undefined"
        />
        <button
          v-if="children.length"
          class="show-replies"
          :aria-expanded="expanded.has(entry.id)"
          @click="toggleAnswers(entry.id)"
        >
          <Icon :name="expanded.has(entry.id) ? 'caret-up' : 'caret-down'" />
          {{
            expanded.has(entry.id)
              ? t('comment.hideReplies')
              : t('comment.replyCount', children.length)
          }}
        </button>
        <div v-if="children.length && expanded.has(entry.id)" class="children">
          <CommentItem
            v-for="child of children"
            :key="child.id"
            :entry="child"
            :thread="item.key"
            :author="item.person.id"
            :highlighted="child.id === selected"
            @reply="reply(entry.id, child)"
            @signin="signIn"
          />
        </div>
      </CommentItem>
    </div>
    <button
      v-if="source?.more.value && threads.length <= more"
      :disabled="source.loading.value"
      class="show-more btn border"
      @click="source.load(true)"
    >
      {{ t('comment.loadMoreComments') }}
    </button>
    <button v-if="threads.length > more" class="show-more btn border" @click="more += 10">
      {{ t('comment.showMoreComments') }} <Icon name="caret-down" />
    </button>
  </section>
</template>
<style scoped>
.comment-thread {
  margin-top: 38px;
  padding-top: 24px;
  border-top: 1px solid var(--edge);
  overflow-wrap: anywhere;
  text-align: left;
}
.thread-head {
  display: flex;
  align-items: center;
  gap: clamp(14px, 2.2vw, 28px);
  flex-wrap: wrap;
}
.comment-thread .thread-head h2 {
  font-size: 19px;
  line-height: 1.5;
  margin: 0;
  font-weight: 650;
  letter-spacing: -0.02em;
}
.thread-sort {
  display: flex;
  align-items: center;
  position: relative;
  gap: 3px;
  line-height: 1.6;
}
.thread-sort select {
  appearance: none;
  field-sizing: content;
  cursor: pointer;
  width: auto;
  font-weight: 540;
  min-height: 36px;
  background: none;
  border: none;
  font-size: 14px;
  color: var(--ink);
  padding: 5px 23px 5px 28px;
  border-radius: 8px;
}
.thread-sort select:hover {
  background: var(--wash);
}
.thread-sort .icon {
  pointer-events: none;
  position: absolute;
  left: 3px;
  font-size: 18px;
}
.thread-sort .icon:last-child {
  left: auto;
  right: 5px;
  font-size: 11px;
}
.comment-group {
  margin: 0 0 21px;
}
.invite-comment {
  margin: 14px 0 24px;
}
.show-replies {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-weight: 600;
  color: var(--link);
  padding: 7px 13px;
  min-height: 34px;
  border-radius: 18px;
  font-size: 13px;
  margin-left: -8px;
}
.show-replies:hover {
  background: var(--accent);
}
.children {
  display: grid;
  gap: 16px;
  margin-top: 12px;
}
.show-more {
  width: 100%;
  font-size: 14px;
}
.no-comment {
  font-size: 14px;
  margin: 22px 0;
}
.discussion .comment-thread {
  margin-top: 22px;
  padding-top: 14px;
}
.discussion .thread-head h2 {
  font-size: 16px;
}
.comment-loading i {
  height: 14px;
  display: block;
  border-radius: 4px;
  margin: 12px 0;
  background: linear-gradient(90deg, var(--wash), #e7edf2, var(--wash));
  background-size: 200% 100%;
  animation: shine 1.4s infinite;
}
.comment-loading i:last-child {
  width: 65%;
}
@media (max-width: 540px) {
  .comment-thread .thread-head h2 {
    font-size: 17px;
  }
  .thread-sort select {
    font-size: 13px;
  }
  .comment-thread {
    margin-top: 28px;
    padding-top: 18px;
  }
}
</style>
