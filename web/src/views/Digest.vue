<!--
  One issue of the weekly digest, read like a front page: the week number is the
  masthead, the first post leads, the rest are numbered. Editors arrange it in place.
-->
<template>
  <SPage class="digest" :class="{ 'is-editing': editing }" :title="heading" :large="false">
    <template v-if="issue">
      <header class="dg-open" data-plane="solid">
        <p class="dg-week"><span>{{ t('digest.title') }}</span><span class="num">{{ weekSpan(issue.week_on, locale) }}</span><STag v-if="!issue.published_on" tone="orange">{{ t('digest.draft') }}</STag></p>
        <b class="dg-number num" aria-hidden="true">{{ weekNumber(issue.week_on) }}</b>
        <template v-if="editing"><input v-model="draft.title" class="dg-title" :maxlength="80" :placeholder="t('digest.titlePlaceholder')" :aria-label="t('digest.titlePlaceholder')"><SInput v-model:value="draft.intro" type="textarea" :maxlength="1000" :placeholder="t('digest.introPlaceholder')" :input-props="{ 'aria-label': t('digest.introPlaceholder') }" /></template>
        <template v-else><h1>{{ heading }}</h1><p v-if="issue.intro" class="dg-intro">{{ issue.intro }}</p></template>
      </header>

      <div class="dg-sheet" data-plane-cover>
        <div v-if="canEdit" class="dg-desk">
          <template v-if="editing"><p>{{ t('digest.editHint') }}</p><SButton variant="plain" tone="neutral" :disabled="saving" @click="editing = false">{{ t('common.cancel') }}</SButton><SButton variant="gray" :loading="saving" @click="save(!!issue.published_on)">{{ t('common.save') }}</SButton><SButton v-if="!issue.published_on" variant="prominent" :disabled="!draft.items.length" :loading="saving" @click="save(true)">{{ t('digest.publish') }}</SButton></template>
          <template v-else><p>{{ t(issue.published_on ? 'digest.isPublic' : 'digest.isDraft') }}</p><SButton v-if="issue.published_on" variant="plain" tone="neutral" :loading="saving" @click="withdraw">{{ t('digest.withdraw') }}</SButton><SButton variant="prominent" @click="edit"><template #icon><i-ph-pencil-simple-bold /></template>{{ t('digest.edit') }}</SButton></template>
        </div>

        <TransitionGroup name="dg" tag="ol" class="dg-list">
          <li v-for="(item, i) in shown" :key="`${item.kind}${item.target_id}`" v-reveal :class="{ 'is-lead': i === 0 }">
            <component :is="editing ? 'div' : RouterLink" class="dg-item" :to="editing ? undefined : linkOf(item)">
              <SImage v-if="pictureOf(item)" plain class="dg-pic" :src="pictureOf(item)" :ratio="i === 0 ? '16 / 9' : '4 / 3'" alt="" />
              <span class="dg-n num" aria-hidden="true">{{ i + 1 }}</span>
              <div>
                <p class="dg-kind">{{ t(`digest.kind.${item.kind}`) }} · {{ authorOf(item) }}</p>
                <h2>{{ titleOf(item) }}</h2>
                <input v-if="editing" v-model="item.note" :maxlength="200" :placeholder="t('digest.notePlaceholder')" :aria-label="`${t('digest.notePlaceholder')} ${i + 1}`">
                <p v-else-if="item.note" class="dg-note">{{ item.note }}</p>
              </div>
            </component>
            <span v-if="editing" class="dg-tools"><SButton icon variant="plain" :disabled="i === 0" :aria-label="`${t('digest.up')} ${i + 1}`" @click="move(i, -1)"><i-ph-arrow-up-bold /></SButton><SButton icon variant="plain" :disabled="i === shown.length - 1" :aria-label="`${t('digest.down')} ${i + 1}`" @click="move(i, 1)"><i-ph-arrow-down-bold /></SButton><SButton icon variant="plain" tone="danger" :aria-label="`${t('common.delete')} ${i + 1}`" @click="draft.items.splice(i, 1)"><i-ph-x-bold /></SButton></span>
          </li>
        </TransitionGroup>
        <p v-if="!shown.length" class="ev-quiet">{{ t('digest.nothingLeft') }}</p>

        <nav v-if="others.length" class="dg-more" :aria-label="t('digest.earlier')"><h2>{{ t('digest.earlier') }}</h2><router-link v-for="other in others" :key="other.id" :to="{ name: 'digest', query: { id: other.id } }"><b class="num">{{ weekNumber(other.week_on) }}</b><span>{{ other.title || t('digest.issue', { n: weekNumber(other.week_on) }) }}<small>{{ weekSpan(other.week_on, locale) }}<template v-if="!other.published_on"> · {{ t('digest.draft') }}</template></small></span></router-link></nav>
      </div>
    </template>
    <div v-else-if="loading" class="evd-wait" aria-busy="true"><SSkeleton width="60%" :height="120" /><SSkeleton width="40%" :height="28" /></div>
    <SEmpty v-else :title="t('digest.empty')" :description="t('digest.emptyHint')"><template #action><SButton v-if="canEdit" variant="prominent" size="lg" :loading="saving" @click="gather">{{ t('digest.gather') }}</SButton><SButton v-else variant="tinted" :to="{ name: 'home' }">{{ t('home.backToFeed') }}</SButton></template></SEmpty>
  </SPage>
</template>

<script setup lang="ts">
import '@/design/events.css';
import { computed, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { RouterLink, useRoute, useRouter } from 'vue-router';
import { draftDigest, getDigest, getDigests, saveDigest, type DigestIssue, type DigestItem, type DigestPage } from '@/api/events';
import { useStoreUser } from '@/store/user';
import { weekNumber, weekSpan } from '@/utils/event-time';
import { mdPlainText } from '@/utils/md-text';

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();
const storeUser = useStoreUser();
const canEdit = computed(() => storeUser.hasPermission('content.manage'));
const issue = ref<DigestIssue>();
const items = ref<DigestItem[]>([]);
const issues = ref<DigestIssue[]>([]);
const loading = ref(true);
const heading = computed(() => issue.value?.title || (issue.value ? t('digest.issue', { n: weekNumber(issue.value.week_on) }) : t('digest.title')));
const others = computed(() => issues.value.filter((other) => other.id !== issue.value?.id));
function show(page: DigestPage) { issue.value = page.digest; items.value = page.items; editing.value = false; }
let turn = 0;
async function load() {
  if (route.name !== 'digest') return;
  const mine = ++turn;
  loading.value = true;
  void getDigests(1, 20).then((res) => { issues.value = res.items; }).catch(() => {});
  try { const page = await getDigest(Number(route.query.id) || 0); if (mine === turn) show(page); } catch { if (mine === turn) issue.value = undefined; } finally { if (mine === turn) loading.value = false; }
}

/* ---------- what an item shows ---------- */
const thumb = (size: string) => import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', size);
const pictureOf = (item: DigestItem) => {
  const src = item.project?.images[0] ?? item.post?.contents.find((content) => Number(content.type) === 3)?.content;
  return src ? src + thumb('w_1200,h_900') : '';
};
const linkOf = (item: DigestItem) => (item.kind === 'post' ? { name: 'post', query: { id: item.target_id } } : item.kind === 'project' ? { name: 'project', query: { id: item.target_id } } : { name: 'columns', query: { view: 'read', id: item.target_id } });
const authorOf = (item: DigestItem) => (item.post?.user ?? item.project?.creator ?? item.column?.user)?.nickname ?? '';
function titleOf(item: DigestItem) {
  if (item.project) return item.project.title;
  if (item.column) return item.column.title;
  const content = item.post?.contents.find((part) => [1, 2, 9].includes(Number(part.type)));
  const text = mdPlainText(((content?.content ?? '').split('\n').find((line) => line.trim()) ?? '').replace(/(^|\s)[#＃][^\s#＃]+/g, '$1')).replace(/\s+/g, ' ').trim();
  return text.length > 72 ? `${text.slice(0, 70)}…` : text || t('digest.picture');
}

/* ---------- arranging ---------- */
const editing = ref(false);
const saving = ref(false);
const draft = reactive<{ title: string; intro: string; items: DigestItem[] }>({ title: '', intro: '', items: [] });
const shown = computed(() => (editing.value ? draft.items : items.value));
function edit() { Object.assign(draft, { title: issue.value?.title ?? '', intro: issue.value?.intro ?? '', items: items.value.map((item) => ({ ...item })) }); editing.value = true; }
function move(from: number, by: number) { const [item] = draft.items.splice(from, 1); draft.items.splice(from + by, 0, item); }
async function send(work: () => Promise<DigestPage>, done?: string) {
  saving.value = true;
  try { show(await work()); if (done) window.$message.success(t(done)); void getDigests(1, 20).then((res) => { issues.value = res.items; }).catch(() => {}); } catch { /* the request layer has said why */ } finally { saving.value = false; }
}
const store = (from: { title: string; intro: string; items: DigestItem[] }, publish: boolean) => saveDigest({ id: issue.value!.id, title: from.title, intro: from.intro, publish, items: from.items.map(({ kind, target_id, note }) => ({ kind, target_id, note })) });
const save = (publish: boolean) => send(() => store(draft, publish), publish && !issue.value?.published_on ? 'digest.published' : undefined);
const withdraw = () => send(() => store({ title: issue.value!.title, intro: issue.value!.intro, items: items.value }, false));
const gather = () => send(async () => { const page = await draftDigest(); void router.replace({ name: 'digest', query: { id: page.digest.id } }); return page; });
watch(() => [route.query.id, storeUser.userInfo.id], (_now, before) => { if (before && issue.value && Number(route.query.id) === issue.value.id && editing.value) return; void load(); }, { immediate: true });
</script>

<style>
.digest.s-page { padding-bottom: 72px; } .dg-open { position: relative; display: grid; align-content: end; gap: 16px; min-height: clamp(400px, 62svh, 640px); margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + 36px) calc(50vw - 50%) clamp(30px, 4vw, 56px); overflow: clip; background: var(--accent); } .dg-open > :not(.dg-number) { position: relative; }
/* The number of the week fills the plane; the headline stands on it. */
.dg-number { position: absolute; top: calc(var(--nav-h) * 0.6); right: max(var(--gutter), calc(50vw - var(--content-max) / 2)); color: var(--accent-strong); font: 800 clamp(16rem, 42vw, 44rem) / 0.8 var(--font-display); letter-spacing: -0.08em; pointer-events: none; animation: ev-rise 900ms var(--tide) both; } .dg-week { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 18px; font: 600 1rem / 1.5 var(--font); }
.dg-open h1, .dg-title { max-width: 12em; font: 800 clamp(2.75rem, 1.2rem + 6vw, 7rem) / 1.02 var(--font-display); letter-spacing: -0.05em; text-wrap: balance; overflow-wrap: anywhere; } .dg-title { width: 100%; max-width: none; border: 0; border-bottom: 2px solid var(--label); outline: 0; color: var(--label); background: none; } .dg-intro { max-width: 36em; font: 500 clamp(1.0625rem, 1rem + 0.4vw, 1.375rem) / 1.6 var(--font); white-space: pre-wrap; }
.dg-sheet { position: relative; background: var(--surface); } .dg-desk { position: sticky; z-index: 20; top: var(--nav-h); display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 14px 0; border-bottom: 1px solid var(--label); background: var(--surface); } .dg-desk p { flex: 1 1 220px; color: var(--label-2); }
/* Set in columns like a newspaper, so words and pictures of any height leave no holes. */
.dg-list { position: relative; columns: 2; column-gap: clamp(24px, 4vw, 64px); margin: 0; padding: clamp(32px, 4vw, 64px) 0; list-style: none; } .dg-list > li { display: flex; align-items: flex-start; gap: 12px; break-inside: avoid; padding-bottom: clamp(36px, 4.4vw, 68px); } .dg-item { display: grid; flex: 1; grid-template-columns: 2.2em minmax(0, 1fr); align-content: start; gap: 18px 0; min-width: 0; color: var(--label); } .dg-pic { grid-column: 1 / -1; } .dg-n { font: 800 2rem / 1 var(--font-display); letter-spacing: -0.04em; } .dg-item > div { display: grid; gap: 6px; min-width: 0; } .dg-list > li:not(:has(.dg-pic)) .dg-item { padding-top: 20px; border-top: 1px solid var(--label); }
.dg-item h2 { font: 700 clamp(1.375rem, 1.1rem + 1vw, 2rem) / 1.28 var(--font-display); letter-spacing: -0.03em; text-wrap: pretty; overflow-wrap: anywhere; } a.dg-item h2 { justify-self: start; background: linear-gradient(var(--accent), var(--accent)) 0 92% / 0% 0.34em no-repeat; -webkit-box-decoration-break: clone; box-decoration-break: clone; transition: background-size 620ms var(--tide); } @media (hover: hover) { a.dg-item:hover h2 { background-size: 100% 0.34em; } } .dg-kind { color: var(--label-3); font: 500 0.9375rem / 1.4 var(--font); } .dg-note { color: var(--label-2); font: 400 1.0625rem / 1.6 var(--font); } .dg-item input { width: 100%; min-height: 44px; border: 0; border-bottom: 1px solid var(--line-strong); outline: 0; color: var(--label); background: none; font: 400 1.0625rem / 1.5 var(--font); } .dg-item input:focus { border-color: var(--label); }
.dg-list > li.is-lead { column-span: all; } .dg-list > li.is-lead h2 { font-size: clamp(2rem, 1.2rem + 2.6vw, 4rem); line-height: 1.08; letter-spacing: -0.045em; } .dg-list > li.is-lead .dg-n { font-size: clamp(2rem, 1.2rem + 2.6vw, 4rem); } .digest.is-editing .dg-list { columns: 1; } .digest.is-editing .dg-list > li { padding-bottom: 28px; } .digest.is-editing .dg-pic { display: none; } .dg-tools { display: flex; flex: none; } .dg-move { transition: transform 520ms var(--ease-out); } .dg-leave-active { position: absolute !important; opacity: 0; }
.dg-more { display: grid; padding-top: 28px; border-top: 1px solid var(--label); } .dg-more h2 { padding-bottom: 12px; font: var(--text-title-2); } .dg-more a { display: flex; align-items: center; gap: 24px; padding: 12px 0; border-bottom: 1px solid var(--line); color: var(--label); } .dg-more a b { min-width: 1.6em; font: 800 2.5rem / 1 var(--font-display); letter-spacing: -0.05em; } .dg-more a span { font: 600 1.125rem / 1.4 var(--font); } .dg-more a:hover span { text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 4px; } .dg-more small { display: block; color: var(--label-3); font: 500 0.9375rem / 1.5 var(--font); }
@media (max-width: 821px) { .dg-list { columns: 1; } .digest.is-editing .dg-list > li { display: block; } .dg-tools { justify-content: flex-end; } .dg-number { top: 0.1em; font-size: 62vw; } .dg-desk { top: 0; padding-top: calc(10px + var(--safe-t)); } }
</style>
