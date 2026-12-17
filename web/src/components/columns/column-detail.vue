<template>
  <div ref="root" class="col-read" :class="{ 'is-past': titlePassed || !heading || error, 'is-collection': heading?.kind === 'collection', 'has-rail': outline.length > 1 }">
    <SPage class="columns-page" :large="false" back :back-to="backTo" :back-label="t('columns.back')" :title="titlePassed ? heading?.title : ''">
      <template v-if="item && !error" #toolbar>
        <SPopover v-if="item.kind === 'article' && outline.length" align="end" :width="320"><template #trigger><SButton class="col-outline-open" icon size="lg" variant="plain" :aria-label="`${t('columns.contents')}，${t('columns.readingProgress', { n: progress })}`"><i-ph-list-bullets-bold /></SButton></template>
          <template #default="{ close }"><nav class="col-outline" :aria-label="t('columns.contents')"><p class="num">{{ t('columns.readingProgress', { n: progress }) }}</p><button v-for="(entry, i) in outline" :key="i" type="button" :class="{ 'is-on': i === current }" :style="{ '--depth': entry.depth }" :aria-current="i === current || undefined" @click="close(); jump(i)">{{ entry.text }}</button></nav></template>
        </SPopover>
        <SButton icon size="lg" variant="plain" :aria-label="t('columns.share')" @click="share"><i-ph-link-simple-bold /></SButton>
        <SButton v-if="canEdit" icon size="lg" variant="plain" :aria-label="t('columns.edit')" @click="edit"><i-ph-pencil-simple-bold /></SButton>
        <SMenu v-if="actions.length" :options="actions" :title="t('columns.manageMenu')" @select="runAction"><SButton icon size="lg" variant="plain" :aria-label="t('common.more')"><i-ph-dots-three-bold /></SButton></SMenu>
        <column-delete-button ref="deleter" bare :item="item" @deleted="afterDelete" />
      </template>

      <SEmpty v-if="error" :title="t('columns.listFailedTitle')" :description="t('columns.loadFailed')"><template #action><SButton variant="tinted" @click="load">{{ t('columns.retry') }}</SButton></template></SEmpty>
      <template v-else-if="heading">
        <header ref="planeEl" class="col-title" :class="{ 'has-cover': heading.cover }" data-plane>
          <div class="col-byline">
            <router-link :to="{ name: 'user', query: { s: heading.user?.username } }"><SAvatar :src="heading.user?.avatar" :name="authorName" :size="40" />{{ authorName }}</router-link>
            <span v-if="heading.official" class="story-mark"><i-ph-seal-check-fill aria-hidden="true" />{{ t('columns.official') }}</span>
            <template v-if="heading.kind === 'article'">
              <span>{{ t('columns.publishedAt') }} {{ formatPrettyTime(heading.published_on) }}</span>
              <span v-if="heading.updated_on > heading.published_on">{{ t('columns.updatedAt') }} {{ formatPrettyTime(heading.updated_on) }}</span>
              <span v-if="item">{{ t('columns.readingTime', { n: minutes }) }}</span>
            </template>
            <template v-else><span>{{ formatPrettyDate(heading.updated_on || heading.published_on) }}</span><span v-if="entries.length" class="num">{{ t('columns.entryCount', { n: entries.length }) }}</span></template>
          </div>
          <h1 ref="titleEl"><column-type :text="heading.title" whole :min="main.desktopModelShow ? 34 : 26" :max="main.desktopModelShow ? (heading.cover ? 60 : 80) : 40" :max-lines="heading.cover ? 4 : 3" /></h1>
          <div v-if="heading.kind === 'collection' && (heading.summary || entries.length || canOrganize)" class="col-title-foot">
            <p v-if="heading.summary" class="column-summary">{{ heading.summary }}</p>
            <div class="row wrap"><SButton v-if="entries.length" size="lg" variant="prominent" :to="readLink(entries[0].id, id)" @click="sharedColumn = entries[0]">{{ t('columns.startReading') }}</SButton><SButton v-if="canOrganize" size="lg" @click="organize">{{ t('columns.organize') }}</SButton></div>
          </div>
          <SImage v-if="heading.cover" class="col-title-cover" :src="heading.cover" :alt="heading.title" />
        </header>

        <div ref="paperEl" class="col-paper" data-plane-cover>
          <article v-if="heading.kind === 'collection'" class="col-volume">
            <div v-if="loading" class="col-wait" aria-busy="true"><SSkeleton v-for="n in 4" :key="n" :height="64" :width="`${80 - n * 8}%`" /></div>
            <SEmpty v-else-if="!entries.length" :title="t('columns.emptyEntries')" :description="t('columns.emptyEntriesText')"><template v-if="canOrganize" #action><SButton variant="tinted" @click="organize">{{ t('columns.organize') }}</SButton></template></SEmpty>
            <ol v-else class="collection-articles"><li v-for="(entry, i) in entries" :key="entry.id"><column-story :item="entry" layout="row" :index="i + 1" :from="id" /></li></ol>
          </article>
          <article v-else class="column-article-wrap">
            <div class="col-text">
              <nav v-if="outline.length > 1" class="col-rail" :aria-label="t('columns.contents')"><div class="col-outline"><i class="col-rail-line" :style="railLine" aria-hidden="true" /><button v-for="(entry, i) in outline" :key="i" :ref="(el) => { railItems[i] = el as HTMLElement }" type="button" :class="{ 'is-on': i === current }" :style="{ '--depth': entry.depth }" :aria-current="i === current || undefined" @click="jump(i)">{{ entry.text }}</button></div></nav>
              <div v-if="loading && !item" class="col-wait col-body" aria-busy="true"><SSkeleton v-for="n in 7" :key="n" :width="`${100 - n % 4 * 9}%`" :height="18" /></div>
              <div v-else-if="item" ref="bodyEl" class="col-body"><column-content :body="item.body" :attachments="item.attachments" :column-id="item.id" @rendered="readOutline" /></div>
            </div>
          </article>

          <section v-if="item?.kind === 'article'" class="column-discussion">
            <div class="col-talk-head"><h2>{{ t('columns.discussion') }}<SCount v-if="commentTotal" :value="commentTotal" /></h2><SSegmented :value="sort" :options="sorts" :label="t('columns.discussion')" @update:value="(value) => changeCommentSort(value as typeof sort)" /></div>
            <div class="col-talk">
              <SNotice v-if="item.locked && !user.hasPermission('comment.create')" tone="neutral">{{ t('comment.compose.placeholderLocked') }}</SNotice>
              <compose-comment :post-id="0" :column-id="id" :lock="item.locked ? 1 : 0" @post-success="resetComments" />
              <comment-item v-for="comment in comments" :key="`${sort}-${comment.id}-${commentVersion}`" :comment="comment" :post-user-id="item.user_id" :column-id="id" :locked="item.locked" @reload="resetComments" />
              <SNotice v-if="commentError" tone="red">{{ t('columns.commentsFailed') }}<template #action><SButton size="sm" variant="gray" @click="loadComments">{{ t('columns.retry') }}</SButton></template></SNotice>
              <SEmpty v-if="!commentLoading && !commentError && !comments.length" compact :description="t('post.postDetail.emptyComments')" />
              <SButton v-if="commentLoading || (!commentError && comments.length < commentTotal)" block variant="plain" :loading="commentLoading" @click="loadComments">{{ t('columns.more') }}</SButton>
            </div>
          </section>
          <router-link v-if="next" class="col-next" :to="readLink(next.id, nextFrom)" @click="sharedColumn = next">
            <span class="col-next-copy">
              <span class="col-next-top">{{ t(nextFrom ? 'columns.nextInCollection' : 'columns.nextArticle') }}</span>
              <b>{{ next.title }}</b>
              <span v-if="next.summary" class="story-summary">{{ summaryText(next.summary) }}</span>
              <span class="story-by"><SAvatar :src="next.user?.avatar" :name="next.user?.nickname || next.user?.username" :size="40" /><b>{{ next.user?.nickname || next.user?.username }}</b></span>
            </span>
            <SImage v-if="next.cover" :src="next.cover" plain /><i-ph-arrow-right v-else class="col-next-go" aria-hidden="true" />
          </router-link>
        </div>
      </template>
      <div v-else class="col-title col-title-wait" aria-busy="true"><i /></div>
    </SPage>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRouter, useRoute, type RouteLocationRaw } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { useStoreUser } from '@/store/user';
import {
  columnAction,
  columnEntries,
  getColumn,
  getColumnComments,
  type ColumnItem,
} from '@/api/columns';
import { useDialog, prefersReducedMotion, type MenuOption } from '@/ui';
import { mdPlainText } from '@/utils/md-text';
import { formatPrettyDate, formatPrettyTime } from '@/utils/formatTime';
import ColumnContent from './column-content.vue';
import ColumnDeleteButton from './column-delete-button.vue';
import ColumnStory from './column-story.vue';
import ColumnType from './column-type.vue';
import { readLink, readQuietly, sharedColumn, summaryText } from './shared';
import Organize from '~icons/ph/list-numbers';
import Lock from '~icons/ph/lock-simple';
import Unlock from '~icons/ph/lock-simple-open';
import Invite from '~icons/ph/seal-check';
import Takedown from '~icons/ph/prohibit';
import Trash from '~icons/ph/trash';
const props = defineProps<{ id: number; backTo?: RouteLocationRaw }>();
const { t } = useI18n();
const main = useStoreMain(),
  user = useStoreUser(),
  router = useRouter(),
  route = useRoute();
const item = ref<ColumnItem>(),
  entries = ref<ColumnItem[]>([]),
  loading = ref(true),
  error = ref(false);
const owner = computed(() => item.value?.user_id === user.userInfo.id);
const manager = computed(() => user.hasPermission('content.manage'));
const canEdit = computed(
  () =>
    user.hasPermission('column.publish') &&
    (!item.value?.curated || manager.value) &&
    (owner.value || (manager.value && item.value?.kind === 'collection')),
);
const canOrganize = computed(
  () =>
    item.value?.kind === 'collection' &&
    (!item.value.curated || manager.value) &&
    (manager.value || (owner.value && user.hasPermission('column.publish'))),
);
const heading = computed(() => item.value ?? (sharedColumn.value?.id === props.id ? sharedColumn.value : undefined));
const authorName = computed(() => heading.value?.user?.nickname || heading.value?.user?.username || '');
const minutes = computed(() => Math.max(1, Math.round(mdPlainText(item.value?.body || '').length / 450)));
const dialog = useDialog();
const deleter = ref<InstanceType<typeof ColumnDeleteButton> | null>(null);
const actions = computed<MenuOption[]>(() => {
  const row = item.value;
  if (!row) return [];
  const article = row.kind === 'article';
  const list: MenuOption[] = [];
  if (canOrganize.value) list.push({ key: 'organize', label: t('columns.organize'), icon: Organize });
  if (article && (canEdit.value || manager.value)) list.push({ key: row.locked ? 'unlock' : 'lock', label: t(row.locked ? 'columns.unlock' : 'columns.lock'), icon: row.locked ? Unlock : Lock });
  if (article && manager.value) list.push({ key: row.official ? 'uninvite' : 'invite', label: t(row.official ? 'columns.uninvite' : 'columns.invite'), icon: Invite });
  const removable = manager.value || (owner.value && !row.curated);
  if (list.length && removable) list.push({ key: 'line', type: 'divider' });
  if (manager.value) list.push({ key: 'takedown', label: t('columns.takedown'), icon: Takedown, danger: true });
  if (removable) list.push({ key: 'delete', label: t('columns.delete'), icon: Trash, danger: true });
  return list;
});
function runAction(key: string) {
  if (key === 'organize') organize();
  else if (key === 'delete') deleter.value?.open();
  else if (key === 'takedown') dialog.warning({ title: t('columns.takedown'), content: t('columns.confirmTakedown'), positiveText: t('columns.takedown'), negativeText: t('common.cancel'), onPositiveClick: () => remove('takedown') });
  else void action(key);
}

/* ---------- reading progress and contents ---------- */
const root = ref<HTMLElement | null>(null);
const planeEl = ref<HTMLElement | null>(null);
const paperEl = ref<HTMLElement | null>(null);
const titleEl = ref<HTMLElement | null>(null);
const bodyEl = ref<HTMLElement | null>(null);
const titlePassed = ref(false);
const progress = ref(0);
const current = ref(-1);
const outline = ref<{ text: string; depth: number }[]>([]);
// The contents' one line travels to the heading being read.
const railItems: (HTMLElement | null)[] = [];
const railLine = ref<Record<string, string>>({ opacity: '0' });
watch([current, outline], () => nextTick(() => {
  const el = railItems[current.value];
  railLine.value = el?.offsetHeight ? { transform: `translateY(${el.offsetTop}px) scaleY(${el.offsetHeight})` } : { opacity: '0' };
}));
let headings: HTMLElement[] = [];
let frame = 0;
async function readOutline() {
  await nextTick();
  if (!active) return;
  headings = [...(bodyEl.value?.querySelectorAll<HTMLElement>('.md-editor-preview > :is(h1, h2, h3, h4)') ?? [])].filter((node) => node.textContent?.trim());
  const levels = headings.map((node) => Number(node.tagName[1]));
  const top = Math.min(...levels);
  outline.value = headings.map((node, i) => ({ text: node.textContent?.trim() || '', depth: levels[i] - top }));
  measure();
}
function measure() {
  frame = 0;
  const view = window.innerHeight;
  // The title plane stays put while the paper slides over it; a plane taller than the window first scrolls to its end.
  if (planeEl.value) planeEl.value.style.top = `${Math.min(0, view - planeEl.value.offsetHeight)}px`;
  if (paperEl.value) titlePassed.value = paperEl.value.getBoundingClientRect().top <= (main.desktopModelShow ? 72 : 0);
  const box = bodyEl.value?.getBoundingClientRect();
  if (!box) return;
  const start = box.top + window.scrollY - view * 0.5;
  const read = window.scrollY - Math.max(0, start);
  const length = box.bottom + window.scrollY - view * 0.85 - Math.max(0, start);
  progress.value = length <= 0 ? (box.bottom <= view ? 100 : 0) : Math.round(Math.max(0, Math.min(1, read / length)) * 100);
  root.value?.style.setProperty('--read', String(progress.value / 100));
  current.value = headings.findLastIndex((node) => node.getBoundingClientRect().top < 190);
}
const onScroll = () => { frame ||= requestAnimationFrame(measure); };
function jump(index: number) {
  const node = headings[index];
  if (node) window.scrollTo({ top: node.getBoundingClientRect().top + window.scrollY - 164, behavior: prefersReducedMotion() ? 'auto' : 'smooth' });
}
watch(heading, () => nextTick(onScroll));
/* ---------- what to read next: the collection this article was opened from, otherwise the latest list ---------- */
const next = ref<ColumnItem>();
const nextFrom = ref(0);
async function loadNext() {
  const from = Number(route.query.from || 0);
  const after = (rows: ColumnItem[]) => { const at = rows.findIndex((row) => row.id === props.id); return at < 0 ? undefined : rows[at + 1]; };
  if (from) {
    try {
      const row = after((await readQuietly<{ items: ColumnItem[] }>('/v1/column/entries', { id: from })).items);
      if (!active) return;
      if (row) { next.value = row; nextFrom.value = from; return; }
    } catch { /* The collection may be gone; the latest list still offers something. */ }
  }
  try {
    const rows = (await readQuietly<{ items: ColumnItem[] }>('/v1/columns', { kind: 'article', page: 1, page_size: 20 })).items;
    if (active) next.value = after(rows) ?? rows.find((row) => row.id !== props.id);
  } catch { /* Only a suggestion; the article itself is unaffected. */ }
}
const sorts = computed(() => [
  { value: 'default', label: t('post.postDetail.sortRecommended') },
  { value: 'hots', label: t('post.postDetail.sortHot') },
  { value: 'newest', label: t('post.postDetail.sortNewest') },
]);
const sort = ref<'default' | 'hots' | 'newest'>('default');
const comments = ref<Item.CommentProps[]>([]),
  commentTotal = ref(0),
  commentLoading = ref(false),
  commentError = ref(false),
  commentVersion = ref(0);
let page = 1,
  revision = 0,
  active = true;
async function load() {
  loading.value = true;
  error.value = false;
  try {
    const result = await getColumn(props.id);
    if (!active) return;
    item.value = result.item;
    if (result.item.kind === 'collection') {
      const response = await columnEntries(props.id);
      if (active) entries.value = response.items;
    } else { if (!next.value) void loadNext(); await resetComments(); }
  } catch {
    if (active) error.value = true;
  } finally {
    if (active) loading.value = false;
  }
}
async function loadComments() {
  if (commentLoading.value) return;
  const current = revision;
  commentLoading.value = true;
  commentError.value = false;
  try {
    const result = await getColumnComments(props.id, sort.value, page);
    if (!active || current !== revision) return;
    comments.value.push(...result.items);
    commentTotal.value = result.total;
    page++;
    await nextTick();
    const target = route.query.comment_id;
    if (
      target &&
      !document.getElementById(`comment-${target}`) &&
      !document.getElementById(`reply-${target}`) &&
      comments.value.length < commentTotal.value
    ) {
      commentLoading.value = false;
      await loadComments();
    } else if (target)
      (
        document.getElementById(`comment-${target}`) ||
        document.getElementById(`reply-${target}`)
      )?.scrollIntoView({ block: 'center' });
  } catch {
    if (active && current === revision) commentError.value = true;
  } finally {
    if (active && current === revision) commentLoading.value = false;
  }
}
function changeCommentSort(value: typeof sort.value) {
  if (value === sort.value) return;
  sort.value = value;
  void resetComments();
}
async function resetComments() {
  revision++;
  page = 1;
  comments.value = [];
  commentTotal.value = 0;
  commentLoading.value = false;
  commentVersion.value++;
  await loadComments();
}
async function action(value: string) {
  try {
    await columnAction(props.id, value);
    if (active) await load();
  } catch {
    /* Preserve the current detail after a failed action. */
  }
}
async function remove(value: string) {
  try {
    await columnAction(props.id, value);
    if (active) await router.push({ name: 'columns' });
  } catch {
    /* Do not navigate away after a failed removal. */
  }
}
function afterDelete() {
  if (active) router.push({ name: 'columns' });
}
function edit() {
  router.push({
    name: 'columns',
    query: { view: 'edit', id: props.id, kind: item.value?.kind },
  });
}
function organize() {
  router.push({ name: 'columns', query: { view: 'entries', id: props.id } });
}
async function share() {
  try {
    await navigator.clipboard.writeText(window.location.href);
    window.$message.success(t('columns.copied'));
  } catch {
    window.$message.info(window.location.href);
  }
}
onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true });
  window.addEventListener('resize', onScroll, { passive: true });
  void load();
});
onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll);
  window.removeEventListener('resize', onScroll);
  cancelAnimationFrame(frame);
  active = false;
  revision++;
});
</script>
<style>
.col-read { --bar: 60px; --read: 0; } .col-read .s-page { --bleed: calc(50vw - 50%); padding-bottom: 0; } .col-read .s-page > .sr-only { display: none; } .col-read .s-page:has(> .s-empty) { padding-bottom: 120px; }
.col-read .s-topbar { margin: 0 calc(50% - 50vw); padding-inline: var(--bleed); } .col-read:not(.is-past) .s-topbar { background: none; } .col-read:not(.is-past) .s-topbar-title { opacity: 0; transform: translateY(14px); }
/* How far the article has been read: the bar's own line, filling up. */
.col-read .s-topbar::after { right: 0; left: 0; height: 4px; background: var(--label); transform: scaleX(var(--read)); transition: transform 160ms linear; } .col-read.is-collection .s-topbar::after { display: none; }
.col-outline-open svg { transform: none; }

/* The title, then the text: a plane no taller than it needs to be, so reading starts in the first window. White paper slides up over it. */
.col-title { --out: calc(50% - 50vw); position: sticky; z-index: 0; top: 0; display: flex; flex-direction: column; justify-content: space-between; gap: clamp(28px, 3.4vw, 52px); margin: calc((var(--nav-h) + var(--bar)) * -1) var(--out) 0; padding: calc(var(--nav-h) + var(--bar) + clamp(28px, 4vw, 60px)) var(--bleed) clamp(28px, 3vw, 44px); overflow: clip; background: var(--accent); } .col-title > h1 { order: -1; max-width: 100%; letter-spacing: inherit; } .col-title-foot { order: -1; }
.col-title-wait { min-height: 44svh; align-items: stretch; justify-content: flex-end; } .col-title-wait i { height: 3px; background: var(--label); transform-origin: 0 50%; animation: col-fill 1400ms var(--tide) infinite; }
.col-byline { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 28px; font: 500 1rem / 1.5 var(--font); } .col-byline a { display: inline-flex; align-items: center; gap: 12px; min-height: 44px; color: var(--label); font-weight: 700; } .col-byline a:hover { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; }
.col-title-foot { display: grid; justify-items: start; gap: 20px; } .column-summary { max-width: 38em; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 1.0625rem; } .col-title-foot .s-btn.is-gray { box-shadow: inset 0 0 0 1.5px var(--label); }
/* A cover takes the larger share and runs off the page. */
.col-title.has-cover { min-height: min(68svh, 640px); padding-right: calc(58vw + clamp(24px, 3vw, 48px)); } .s-image.col-title-cover { position: absolute; top: calc(var(--nav-h) + var(--bar)); right: 0; bottom: 0; width: 58vw; height: auto; background: var(--accent-strong); }

.col-paper { position: relative; z-index: 1; margin: 0 calc(50% - 50vw); padding: 0 var(--bleed); background: var(--surface); } .col-wait { display: grid; gap: 20px; }
.column-article-wrap { padding-top: calc(var(--bar) + 4px); }
.col-text { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, var(--reading-max)) minmax(0, 1fr); column-gap: clamp(24px, 3vw, 56px); } .col-body { grid-column: 2; min-width: 0; min-height: 30vh; }
.col-body .md-editor .md-editor-preview { font-size: 1.125rem; line-height: 1.95; } .col-body .md-editor-preview h1 { font-size: 1.875rem; font-weight: 700; letter-spacing: -0.03em; } .col-body .md-editor-preview h2 { margin-top: 2.1em; font-size: 1.625rem; font-weight: 700; letter-spacing: -0.025em; line-height: 1.3; } .col-body .md-editor-preview h3 { font-size: 1.25rem; font-weight: 650; } .col-body .md-editor-preview blockquote { padding: 4px 0; background: none; color: var(--label); font: 600 1.3125rem / 1.6 var(--font-display); letter-spacing: -0.015em; }
.col-outline { position: relative; display: grid; grid-template-columns: minmax(0, 1fr); } .col-outline p { padding: 0 0 8px; color: var(--label-3); font: var(--text-footnote); } .col-outline button { min-height: 40px; padding: 8px 0 8px calc(16px + var(--depth) * 14px); color: var(--label-3); text-align: start; font: 500 0.9375rem / 1.45 var(--font); overflow-wrap: anywhere; transition: color 200ms ease, transform 420ms var(--ease-out); } .col-outline button:hover { color: var(--label); transform: translateX(4px); } .col-outline button.is-on { color: var(--label); font-weight: 700; }
.s-popover .col-outline { max-height: min(60vh, 460px); overflow: auto; } .s-popover .col-outline button { min-height: 44px; padding-left: calc(var(--depth) * 14px); } .s-popover .col-outline button.is-on { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 100% no-repeat; padding-left: calc(10px + var(--depth) * 14px); }
.col-rail { display: none; grid-column: 1; } .col-rail .col-outline { position: sticky; top: calc(var(--nav-h) + var(--bar) + 40px); max-height: calc(100dvh - var(--nav-h) - 160px); overflow: auto; scrollbar-width: none; } .col-rail-line { position: absolute; top: 0; left: 0; width: 3px; height: 1px; background: var(--label); transform-origin: 0 0; transition: transform 620ms var(--tide), opacity 160ms ease; }
@media (min-width: 1180px) { .col-rail { display: block; } .has-rail .col-outline-open { display: none; } }
.column-discussion { display: grid; gap: 28px clamp(24px, 3vw, 56px); margin-top: clamp(72px, 9vw, 144px); padding: 28px 0 clamp(72px, 9vw, 144px); border-top: 1px solid var(--label); grid-template-columns: minmax(0, 1fr) minmax(0, var(--reading-max)) minmax(0, 1fr); } .col-talk-head { display: grid; align-content: start; gap: 14px; } .col-talk-head h2 { display: flex; align-items: flex-start; gap: 8px; font: var(--text-title-1); } .col-talk-head h2 > span { font: 600 1rem / 1.4 var(--font); } .col-talk-head .s-seg { gap: 20px; } .col-talk { display: grid; align-content: start; gap: 8px; grid-template-columns: minmax(0, 1fr); }

/* The way out: one quiet plane, the next story and who wrote it. */
.col-next { display: flex; align-items: stretch; justify-content: space-between; gap: clamp(24px, 4vw, 72px); min-height: 320px; margin: 0 calc(var(--bleed) * -1); padding-left: var(--bleed); color: var(--label); background: var(--accent); } .col-next-copy { display: flex; flex: 1; flex-direction: column; gap: 14px; min-width: 0; max-width: 46em; padding: clamp(28px, 3.4vw, 52px) 0; } .col-next-top { font: 600 1rem / 1.5 var(--font); } .col-next-copy > b { align-self: flex-start; background: linear-gradient(var(--label), var(--label)) 0 100% / 0% 3px no-repeat; font: 700 clamp(1.625rem, 1.2rem + 1.5vw, 2.5rem) / 1.25 var(--font-display); letter-spacing: -0.03em; overflow-wrap: anywhere; transition: background-size 620ms var(--tide); } .col-next .story-summary { -webkit-line-clamp: 2; line-clamp: 2; } .col-next .story-by { margin-top: auto; padding-top: 12px; } .col-next > .s-image { flex: none; width: 42vw; height: auto; background: var(--accent-strong); } .col-next-go { flex: none; align-self: center; margin-right: var(--bleed); font-size: 48px; transition: transform 520ms var(--ease-out); } .col-next:focus-visible { outline-offset: -10px; } @media (hover: hover) { .col-next:hover .col-next-copy > b { background-size: 100% 3px; } .col-next:hover > .col-next-go { transform: translateX(12px); } }

.col-volume { min-height: 60vh; padding: calc(var(--bar) + 12px) 0 clamp(72px, 9vw, 144px); }
@media (max-width: 1000px) { .col-text, .column-discussion { grid-template-columns: minmax(0, 1fr); } .col-body { grid-column: 1; width: 100%; max-width: var(--reading-max); margin: 0 auto; } .col-talk-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; } .col-text { display: block; } }
@media (max-width: 821px) {
  .col-read { --bar: calc(56px + var(--safe-t)); } .col-read .s-page { padding-bottom: calc(var(--tabbar-h) + var(--safe-b)); }
  .col-title { gap: 22px; padding-top: calc(var(--bar) + 20px); padding-bottom: 24px; } .col-byline { gap: 0 16px; font-size: 0.9375rem; } .col-title.has-cover { min-height: 0; padding-right: var(--bleed); } .s-image.col-title-cover { position: relative; top: auto; order: -2; width: 100vw; height: 46svh; margin: 0 calc(var(--bleed) * -1); } .col-title.has-cover { padding-top: var(--bar); }
  .col-body .md-editor .md-editor-preview { font-size: 1.0625rem; line-height: 1.85; } .col-body .md-editor-preview h2 { font-size: 1.4375rem; } .col-next { flex-direction: column-reverse; gap: 0; min-height: 0; padding: 0; } .col-next-copy { padding: 24px var(--bleed) 32px; } .col-next > .s-image { width: 100%; height: 56vw; } .col-next-go { display: none; }
}
</style>
