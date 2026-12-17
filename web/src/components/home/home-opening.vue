<!--
  The opening of the home page: one picture from the community, one greeting,
  and a short quiet list of topics. Pointing at a topic turns the picture to it.
-->
<template>
  <section class="opening" data-plane :aria-label="t('home.mapLabel')">
    <div class="opening-copy">
      <h1 class="lift"><span>{{ title }}</span></h1>
      <button type="button" class="opening-write" @click="emit('compose')"><span>{{ t('home.composeHint') }}</span><i-ph-arrow-right /></button>
      <div class="opening-topics">
        <h2>{{ t('home.subtitle') }}</h2>
        <ul @pointerleave="leave">
          <li v-for="(topic, i) in topics.slice(0, 6)" :key="topic.tag" :style="{ '--i': i }"><router-link :to="{ name: 'home', query: { q: topic.tag, t: 'tag' } }" :aria-label="t('home.islandLabel', { tag: topic.tag, count: topic.quote_num })" :class="{ 'is-on': picked === topic.tag }" @pointerenter="pick($event, topic.tag)" @focus="show(topic.tag)" @blur="leave"><span class="truncate">{{ topic.tag }}</span><small class="num">{{ prettyQuoteNum(topic.quote_num) }}</small></router-link></li>
        </ul>
      </div>
    </div>

    <figure class="opening-stage" @pointerenter="held = true" @pointerleave="held = false" @focusin="held = true" @focusout="held = false">
      <div class="opening-frame" @pointerdown="down" @pointerup="up">
        <Transition :name="forward ? 'curtain' : 'curtain-back'"><router-link v-if="current" :key="current.src" class="opening-photo" :to="{ name: 'post', query: { id: current.id } }" :aria-label="`${current.name}: ${current.text}`" draggable="false" @click="open"><img :src="current.src" :alt="current.text" draggable="false" fetchpriority="high"></router-link></Transition>
      </div>
      <figcaption>
        <Transition name="caption" mode="out-in"><router-link v-if="current" :key="current.src" class="opening-caption" :to="{ name: 'post', query: { id: current.id } }"><SAvatar :src="current.avatar" :name="current.name" :size="36" /><span><b>{{ current.name }}</b><span class="clamp-2">{{ current.text }}</span></span></router-link></Transition>
        <div v-if="!picked && stories.length > 1" class="opening-pager">
          <button v-for="(story, i) in stories" :key="story.src" type="button" :aria-label="`${i + 1} / ${stories.length}`" :aria-current="i === index" @click="go(i)"><i :class="{ 'is-done': i < index, 'is-now': i === index, 'is-held': paused }" @animationend="go((index + 1) % stories.length)" /></button>
          <button type="button" class="opening-pause" :aria-label="t(stopped ? 'home.play' : 'home.pause')" @click="stopped = !stopped"><i-ph-play-fill v-if="stopped" /><i-ph-pause-fill v-else /></button>
        </div>
      </figcaption>
    </figure>
  </section>
</template>

<script setup lang="ts">
import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { getPosts } from '@/api/post';
import { prefersReducedMotion } from '@/ui';
import { prettyQuoteNum } from '@/utils/count';

interface Story { id: number; src: string; text: string; name: string; avatar: string }
defineProps<{ title: string; topics: Item.TagProps[] }>();
const emit = defineEmits<{ compose: [] }>();
const { t } = useI18n();

const stories = ref<Story[]>([]);
const index = ref(0);
const forward = ref(true);
const toStory = (post: Item.PostProps): Story | undefined => {
  const image = post.contents.find((item) => Number(item.type) === 3);
  if (!image) return undefined;
  const text = post.contents.filter((item) => [1, 2].includes(Number(item.type))).map((item) => item.content).join(' ').replace(/[#＃][^\s#＃]+/g, '').trim();
  // A rendition large enough for the stage on this screen, not the camera original.
  const wide = window.innerWidth * Math.min(window.devicePixelRatio || 1, 2);
  const size = import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', wide <= 900 ? 'w_800,h_600' : wide <= 1300 ? 'w_1200,h_900' : 'w_1600,h_1200');
  return { id: post.id, src: image.content + size, text: text || post.user.nickname, name: post.user.nickname, avatar: post.user.avatar };
};
// A picture is shown only once it is decoded, so the curtain never opens on nothing.
const ready = (src: string) => { const image = new Image(); image.src = src; return image.decode().then(() => true, () => false); };

async function load() {
  try {
    const res = await getPosts({ query: null, type: '', style: 'hots', page: 1, page_size: 20 });
    const found = (res.list ?? []).map(toStory).filter((story) => story !== undefined).slice(0, 5);
    if (found[0] && await ready(found[0].src)) stories.value = found.slice(0, 1);
    // One at a time, so they never compete with the pictures in the feed.
    for (const story of found.slice(1)) if (await ready(story.src)) stories.value.push(story);
  } catch { /* the greeting and topics stand on their own */ }
}
function go(next: number) { forward.value = next > index.value || (next === 0 && index.value === stories.value.length - 1); index.value = next; }

/* ---------- a topic borrows the stage ---------- */
const picked = ref('');
const album = reactive<Record<string, Story>>({});
const asked = new Set<string>();
let timer = 0;
async function show(tag: string) {
  if (!album[tag] && !asked.has(tag)) {
    asked.add(tag);
    try {
      const res = await getPosts({ query: tag, type: 'tag', style: 'newest', page: 1, page_size: 10 });
      const used = new Set([...stories.value.map((story) => story.src), ...Object.values(album).map((story) => story.src)]);
      const all = (res.list ?? []).map(toStory).filter((story) => story !== undefined);
      const story = all.find((item) => !used.has(item.src)) ?? all[0];
      if (story && await ready(story.src)) album[tag] = story;
    } catch { asked.delete(tag); }
  }
  forward.value = true;
  picked.value = tag;
}
function pick(event: PointerEvent, tag: string) {
  if (event.pointerType !== 'mouse') return;
  window.clearTimeout(timer);
  timer = window.setTimeout(() => void show(tag), 110);
}
function leave() { window.clearTimeout(timer); timer = window.setTimeout(() => { forward.value = false; picked.value = ''; }, 160); }
const current = computed(() => (picked.value && album[picked.value]) || stories.value[index.value]);

/* ---------- moving on: never under the pointer, never when asked not to ---------- */
const held = ref(false);
const away = ref(false);
const stopped = ref(prefersReducedMotion());
const paused = computed(() => held.value || away.value || stopped.value || Boolean(picked.value));
const visibility = () => { away.value = document.hidden; };
let startX = 0; let swiped = false;
const down = (event: PointerEvent) => { startX = event.clientX; swiped = false; };
const up = (event: PointerEvent) => {
  const moved = event.clientX - startX;
  if (Math.abs(moved) < 44 || stories.value.length < 2) return;
  swiped = true;
  go((index.value + (moved < 0 ? 1 : -1) + stories.value.length) % stories.value.length);
};
const open = (event: MouseEvent) => { if (swiped) event.preventDefault(); };
onMounted(() => { void load(); document.addEventListener('visibilitychange', visibility); });
onActivated(visibility);
onDeactivated(() => { away.value = true; });
onBeforeUnmount(() => { window.clearTimeout(timer); document.removeEventListener('visibilitychange', visibility); });
</script>

<style>
.opening { position: sticky; top: 0; display: grid; grid-template-columns: minmax(300px, 5fr) minmax(0, 8fr); gap: clamp(32px, 5vw, 88px); height: min(84svh, 820px); min-height: 560px; margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding-left: max(var(--gutter), calc(50vw - var(--page-w) / 2)); background: var(--accent); overflow: clip; }
.opening-copy { display: flex; flex-direction: column; min-width: 0; padding: calc(var(--nav-h) + clamp(20px, 4.5svh, 56px)) 0 clamp(24px, 4svh, 44px); } .opening-copy h1 { font: 750 clamp(2.25rem, 1.3rem + 2.5vw, 3.75rem) / 1.12 var(--font-display); letter-spacing: -0.035em; text-wrap: balance; }
.opening-write { display: flex; align-items: center; justify-content: space-between; gap: 16px; width: 100%; min-height: 56px; margin-top: clamp(12px, 2.4svh, 26px); border-bottom: 1.5px solid var(--label); text-align: start; font: 500 1.125rem / 1.4 var(--font); } .opening-write svg { flex: none; font-size: 22px; transition: transform 420ms var(--ease-out); } .opening-write:hover svg { transform: translateX(6px); }
.opening-topics { margin-top: auto; padding-top: 28px; } .opening-topics h2 { margin-bottom: 8px; font: 500 0.9375rem / 1.4 var(--font); letter-spacing: 0; } .opening-topics ul { display: grid; grid-template-columns: 1fr 1fr; align-content: start; column-gap: 28px; min-height: 147px; margin: 0; padding: 0; list-style: none; } .opening-topics li { animation: s-rise 480ms var(--ease-out) calc(80ms + var(--i) * 30ms) both; }
.opening-topics a { display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 48px; border-top: 1px solid rgb(14 21 13 / 0.2); color: var(--label); font: 600 1.125rem / 1.3 var(--font); background: linear-gradient(#fff, #fff) 0 100% / 100% 0% no-repeat; transition: background-size 320ms var(--ease-out), padding 420ms var(--ease-out); } .opening-topics small { font: 500 0.875rem / 1 var(--font); } .opening-topics a.is-on { padding-inline: 12px; background-size: 100% 100%; }
/* The picture starts under the navigation, which must stay readable over any photograph. */
.opening-stage { display: flex; flex-direction: column; min-width: 0; min-height: 0; padding-top: var(--nav-h); } .opening-frame { position: relative; flex: 1; min-height: 0; overflow: hidden; background: var(--accent-strong); touch-action: pan-y; } .opening-photo { position: absolute; inset: 0; } .opening-photo img { width: 100%; height: 100%; object-fit: cover; } .opening-photo:focus-visible { outline-offset: -5px; }
/* The next picture surfaces over the last one, settling as it arrives. */
.curtain-enter-active, .curtain-back-enter-active { z-index: 1; transition: clip-path 640ms var(--tide); } .curtain-enter-active img, .curtain-back-enter-active img { transition: transform 900ms var(--ease-out); } .curtain-leave-active, .curtain-back-leave-active { transition: transform 640ms var(--tide); } .curtain-enter-from { clip-path: inset(100% 0 0 0); } .curtain-back-enter-from { clip-path: inset(0 0 100% 0); } .curtain-enter-to, .curtain-back-enter-to { clip-path: inset(0); } .curtain-enter-from img, .curtain-back-enter-from img { transform: scale(1.14); } .curtain-leave-to { transform: translateY(-9%); } .curtain-back-leave-to { transform: translateY(9%); }
.opening-stage figcaption { display: flex; align-items: center; justify-content: space-between; gap: 32px; min-height: 92px; padding: 14px var(--gutter) 14px 0; } .opening-caption { display: flex; flex: 1; align-items: center; gap: 14px; min-width: 0; max-width: 46em; color: var(--label); font: 500 1rem / 1.5 var(--font); } .opening-caption b { display: block; font-size: 0.9375rem; } .opening-caption .clamp-2 { -webkit-line-clamp: 1; line-clamp: 1; } .caption-enter-active { transition: opacity 320ms ease 160ms, transform 520ms var(--ease-out) 160ms; } .caption-leave-active { transition: opacity 120ms ease; } .caption-enter-from { opacity: 0; transform: translateY(12px); } .caption-leave-to { opacity: 0; }
.opening-pager { display: flex; flex: none; align-items: center; gap: 6px; } .opening-pager button { position: relative; display: grid; align-items: center; width: 34px; height: 44px; } .opening-pager button::before { content: ''; grid-area: 1 / 1; height: 3px; background: rgb(14 21 13 / 0.22); } .opening-pager i { grid-area: 1 / 1; height: 3px; background: var(--label); transform: scaleX(0); transform-origin: 0 50%; } .opening-pager i.is-done { transform: none; } .opening-pager i.is-now { animation: opening-run 7s linear both; } .opening-pager i.is-held { animation-play-state: paused; } @keyframes opening-run { from { transform: scaleX(0); } to { transform: none; } } .opening-pager .opening-pause { width: 44px; place-items: center; font-size: 15px; } .opening-pager .opening-pause::before { display: none; }
@media (prefers-reduced-motion: reduce) { .opening-pager i.is-now { transform: none; animation: none !important; } .curtain-enter-from, .curtain-back-enter-from { clip-path: none; opacity: 0; } }
@media (max-width: 1100px) and (min-width: 822px) { .opening { grid-template-columns: minmax(270px, 4fr) minmax(0, 6fr); gap: 32px; } .opening-topics ul { grid-template-columns: 1fr; } .opening-topics li:nth-child(n + 5) { display: none; } .opening-caption { min-width: 0; } }
@media (max-width: 821px) { .opening { position: relative; display: flex; flex-direction: column; gap: 18px; height: auto; min-height: 0; padding: calc(78px + var(--safe-t)) 0 0; } .opening-copy { display: contents; } .opening-copy h1 { order: 0; padding: 0 var(--gutter); } .opening-write { display: none; } .opening-stage { order: 1; } .opening-frame { flex: none; aspect-ratio: 1 / 1; max-height: 56svh; } .opening-stage figcaption { flex-wrap: wrap; align-content: start; gap: 0 12px; min-height: 108px; padding: 12px var(--gutter) 0; } .opening-caption { flex: 1 1 100%; } .opening-topics { order: 2; margin: 0; padding: 0 0 22px; } .opening-topics h2 { padding: 0 var(--gutter); } .opening-topics ul { display: flex; gap: 22px; min-height: 48px; padding: 0 var(--gutter); overflow-x: auto; scrollbar-width: none; } .opening-topics li { flex: none; } .opening-topics a { gap: 5px; border: 0; } .opening-topics small { align-self: flex-start; margin-top: 12px; font-size: 0.6875rem; } }
</style>
