<!--
  Collections as a shelf of square-cut spines. Pointing at one slides the books
  after it aside and its contents come out from behind the spine. On narrow
  screens the shelf is a list of very large titles.
-->
<template>
  <div ref="root" class="shelves" :class="{ 'is-list': !main.desktopModelShow }" :style="{ '--spine': `${spine}px`, '--open': `${panel}px` }">
    <template v-if="main.desktopModelShow">
      <ul v-for="(row, r) in rows" :key="r" class="shelf" :aria-label="t('columns.collections')" :data-plane-cover="r ? undefined : ''">
        <li v-for="(item, i) in row" :key="item.id" class="book column-row" :class="[`tone-${tones[(i + r) % 3]}`, { 'is-open': openAt(r) === i, 'is-aside': i > openAt(r) }]" :style="{ '--i': i, '--tall': `${100 - (item.id * 7 % 5) * 3.5}%` }" @pointerenter="aim($event, r, i)" @pointerleave="cancel">
          <button type="button" class="book-spine" :aria-expanded="openAt(r) === i" :aria-controls="`book-${item.id}`" @click="open(r, i)"><span class="book-name" :style="{ '--n': units(item.title) }">{{ item.title }}</span><small>{{ item.user?.nickname || item.user?.username }}</small></button>
          <div :id="`book-${item.id}`" class="book-inside" :inert="openAt(r) !== i">
            <header><span>{{ item.user?.nickname || item.user?.username }}</span><time>{{ formatPrettyDate(item.published_on) }}</time><span v-if="item.official" class="story-mark"><i-ph-seal-check-fill aria-hidden="true" />{{ t('columns.official') }}</span></header>
            <SImage v-if="item.cover" class="book-picture" :src="item.cover" plain />
            <h2><router-link :to="readLink(item.id)" @click="sharedColumn = item"><column-type :text="item.title" :min="28" :max="44" :max-lines="3" /></router-link></h2>
            <p v-if="item.summary" class="book-summary">{{ item.summary }}</p>
            <ol v-if="pages[item.id]?.length" class="book-list"><li v-for="entry in pages[item.id].slice(0, item.cover && panel < 780 ? 3 : 5)" :key="entry.id"><router-link :to="readLink(entry.id, item.id)" @click="sharedColumn = entry"><span class="truncate">{{ entry.title }}</span></router-link></li></ol>
            <SButton class="book-go" size="lg" variant="prominent" :to="readLink(item.id)" :aria-label="`${t('columns.openCollection')} ${item.title}`" @click="sharedColumn = item">{{ t('columns.openCollection') }}<i-ph-arrow-right-bold aria-hidden="true" /></SButton>
          </div>
        </li>
      </ul>
    </template>
    <column-story v-for="(item, i) in main.desktopModelShow ? [] : items" :key="item.id" :item="item" layout="row" :data-plane-cover="i ? undefined : ''" />
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { ColumnItem } from '@/api/columns';
import { formatPrettyDate } from '@/utils/formatTime';
import { useStoreMain } from '@/store/main';
import ColumnStory from './column-story.vue';
import ColumnType from './column-type.vue';
import { readLink, readQuietly, sharedColumn } from './shared';
const props = defineProps<{ items: ColumnItem[] }>();
const { t } = useI18n();
const main = useStoreMain();
const tones = ['ink', 'white', 'green'];

/* Spines and one open book always fill the shelf exactly. */
const root = ref<HTMLElement | null>(null);
const width = ref(0);
const THIN = 76, WIDE = 168;
const least = computed(() => Math.min(600, width.value * 0.5));
const perShelf = computed(() => Math.max(3, Math.min(10, Math.floor((width.value - least.value) / THIN))));
const rows = computed(() => Array.from({ length: Math.ceil(props.items.length / perShelf.value) }, (_, r) => props.items.slice(r * perShelf.value, (r + 1) * perShelf.value)));
const spine = computed(() => Math.floor(Math.max(THIN, Math.min(WIDE, (width.value - least.value) / Math.max(1, Math.min(perShelf.value, props.items.length))))));
const panel = computed(() => Math.max(0, width.value - spine.value * Math.min(perShelf.value, props.items.length)));
let sized: ResizeObserver | undefined;
onMounted(() => { if (!root.value) return; width.value = root.value.clientWidth; sized = new ResizeObserver(() => { width.value = root.value?.clientWidth ?? 0; }); sized.observe(root.value); });

/** Length of a title on its spine, in full-width characters. */
const units = (title: string) => Math.max(4, [...title].reduce((sum, letter) => sum + (letter.charCodeAt(0) > 0x2e80 ? 1 : 0.66), 0) * 1.02);

const opened = ref<Record<number, number>>({});
const openAt = (row: number) => opened.value[row] ?? 0;
watch([() => props.items, perShelf], () => { opened.value = {}; });
// Crossing the shelf should not open every book on the way.
let timer = 0;
const cancel = () => window.clearTimeout(timer);
function open(row: number, at: number) { cancel(); opened.value[row] = at; }
function aim(event: PointerEvent, row: number, at: number) { if (event.pointerType !== 'mouse') return; cancel(); timer = window.setTimeout(() => open(row, at), 110); }
onBeforeUnmount(() => { cancel(); sized?.disconnect(); });

// The first titles inside an open book. They are a preview, so a failure simply leaves them out.
const pages = ref<Record<number, ColumnItem[]>>({});
watch(() => main.desktopModelShow ? rows.value.map((row, r) => row[openAt(r)]?.id) : [], (ids) => {
  for (const id of ids) {
    if (!id || pages.value[id]) continue;
    pages.value[id] = [];
    readQuietly<{ items: ColumnItem[] }>('/v1/column/entries', { id }).then((result) => { pages.value[id] = result.items; }).catch(() => { delete pages.value[id]; });
  }
}, { immediate: true });
</script>
<style>
.shelves { display: grid; flex: 1; gap: clamp(56px, 6vw, 96px); min-width: 0; grid-template-columns: minmax(0, 1fr); }
.shelf { position: relative; display: flex; align-items: flex-end; height: max(500px, calc(100svh - var(--nav-h) - 150px)); max-height: 780px; overflow: clip; border-bottom: 3px solid var(--label); }
.book { position: relative; flex: none; width: var(--spine); height: var(--tall); z-index: var(--i); transition: transform 760ms var(--tide); } .book.is-aside { transform: translateX(var(--open)); }
.tone-ink { --paper: var(--label); --ink: #fff; } .tone-white { --paper: #fff; --ink: var(--label); } .tone-green { --paper: var(--mint-400); --ink: var(--label); }
.book-spine { position: relative; z-index: 1; display: flex; flex-direction: column; align-items: center; justify-content: space-between; gap: 20px; width: 100%; height: 100%; padding: 24px 0 22px; color: var(--ink); background: var(--paper); } .book-spine:focus-visible { outline-color: var(--ink); outline-offset: -8px; }
.book-name { flex: 1; min-height: 0; overflow: hidden; writing-mode: vertical-rl; font: 700 clamp(1.25rem, min(calc(var(--spine) * 0.34), calc((min(max(500px, 100svh - var(--nav-h) - 150px), 780px) * 0.86 - 130px) / var(--n))), 2.25rem) / 1.15 var(--font-display); letter-spacing: -0.01em; text-align: start; text-overflow: ellipsis; white-space: nowrap; transition: transform 620ms var(--ease-out); } .book-spine small { flex: none; max-height: 24%; overflow: hidden; writing-mode: vertical-rl; font: 600 0.875rem / 1.3 var(--font); white-space: nowrap; } @media (hover: hover) { .book:not(.is-open):hover .book-name { transform: translateY(14px); } }
.book-inside { position: absolute; top: 0; bottom: 0; left: 100%; display: flex; flex-direction: column; width: var(--open); padding: 24px clamp(24px, 3.2vw, 52px) 30px; overflow: hidden; color: var(--ink); background: var(--paper); container: book / inline-size; clip-path: inset(0 100% 0 0); visibility: hidden; transition: clip-path 760ms var(--tide), visibility 0s 760ms; } .is-open > .book-inside { clip-path: inset(0); visibility: visible; transition-delay: 0s; }
.book-inside > header { display: flex; flex-wrap: wrap; gap: 4px 18px; font: 600 1rem / 1.5 var(--font); } .book-inside > header + h2 { margin-top: auto; } .s-image.book-picture { flex: 1 1 0; min-height: 80px; margin-top: 22px; } .book-inside h2 { margin-top: 28px; text-wrap: nowrap; } .book-inside h2 a { color: inherit; } .book-summary { display: -webkit-box; flex: none; max-width: 34em; margin-top: 18px; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 3; line-clamp: 3; white-space: pre-line; overflow-wrap: anywhere; }
.book-list { flex: 0 1 auto; min-height: 0; margin-top: 26px; overflow: hidden; border-top: 1px solid var(--ink); counter-reset: page; } .book-list li { border-bottom: 1px solid color-mix(in srgb, var(--ink) 24%, transparent); counter-increment: page; } .book-list a { display: flex; align-items: baseline; gap: 18px; min-height: 48px; padding: 12px 0; color: inherit; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; font: 600 1.0625rem / 1.4 var(--font); transition: background-size 420ms var(--ease-out), padding 420ms var(--ease-out), color 160ms ease; } .book-list a::before { content: counter(page); min-width: 1.2em; font-variant-numeric: tabular-nums; } .tone-green .book-list a { --accent: #fff; } .book-list a:is(:hover, :focus-visible) { padding-inline: 14px; color: var(--label); background-size: 100% 100%; outline-offset: -3px; }
.book-go { align-self: flex-start; flex: none; margin-top: 28px; } .tone-ink .book-go.s-btn { color: var(--label); background: var(--accent); }
/* Few books leave a wide page: the picture takes its right half. */
@container book (min-width: 780px) { .s-image.book-picture { position: absolute; top: 0; right: 0; bottom: 0; width: 44cqw; height: 100%; margin: 0; } .book-inside > :is(header, h2, .book-summary, .book-list) { width: calc(50cqw - 16px); } .book-inside > .book-picture + h2 { margin-top: auto; } }
@media (max-height: 860px) { @container book (max-width: 779px) { .s-image.book-picture { display: none; } .book-inside > .book-picture + h2 { margin-top: auto; } } }
.shelves.is-list { gap: 0; border-top: 1px solid var(--label); } .is-list .is-row { border-color: var(--label); background-image: linear-gradient(#fff, #fff); }
</style>
