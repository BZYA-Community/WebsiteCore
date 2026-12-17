<!--
  The opening of a member's page: their name is the one large thing, their face
  pressed into it, and one of their own photographs beside it. Everything else
  is set quietly. While the white feed rises over the green plane the name
  floats on its edge, shrinking until it docks in the top bar.
-->
<template>
  <section ref="root" class="me-hero" :class="{ 'has-photo': photos.length }" :style="{ '--ink': `${box.ink}px` }" data-plane :aria-busy="loading || undefined">
    <div v-if="photos.length" ref="shot" class="me-shot"><SImage :key="photos[0].src" :src="photos[0].src" :full="photos[0].full" :group="photos.map((photo) => photo.full)" /></div>

    <div ref="stage" class="me-stage">
      <span v-if="loading" class="me-wait" aria-hidden="true" />
      <div v-else ref="word" class="me-word" :class="{ 'is-set': box.size, 'is-away': away }" :style="{ height: `${box.height}px`, fontSize: `${box.size || 100}px` }" @pointerleave="wet = -1">
        <h1 ref="name" :aria-label="user.nickname" :style="{ top: `${box.top}px`, left: `${box.left}px` }"><span v-for="(line, l) in box.lines" :key="l" class="me-line" aria-hidden="true"><span v-for="cell in line" :key="cell.at" class="me-cell" :class="{ 'is-wet': wet === cell.at }" :style="{ '--i': cell.at, marginInlineStart: cell.at && cell.at === box.split ? `${box.gap}px` : undefined }" @pointerenter="flood($event, cell.at)"><span class="me-ink">{{ cell.text }}</span><span v-if="photos.length" class="me-photo" :style="{ backgroundImage: `url('${photos[(cell.at + turn) % photos.length].src}')` }">{{ cell.text }}</span></span><i v-if="!l" class="me-base" /></span></h1>
        <button type="button" class="me-face" :style="{ width: `${box.face}px`, height: `${box.face}px`, left: `${box.faceX}px`, top: `${box.faceY}px` }" :aria-label="t('user.hero.viewAvatar', { name: user.nickname })" :disabled="!user.avatar" @pointerenter="wet = -1" @click="user.avatar && openViewer([user.avatar], 0, $event.currentTarget as HTMLElement)"><SAvatar :key="user.id" :src="user.avatar" :name="user.nickname" :size="box.face" /></button>
      </div>
    </div>

    <div v-if="!loading" class="me-about">
      <p class="me-handle"><b>@{{ user.username }}</b><STag v-if="showIdentityBadge(user.identity)" :tone="tone">{{ identityLabel(user.identity) }}</STag><span class="num">UID {{ user.id }}</span><span v-if="user.created_on > 0">{{ t('user.userPage.joinedDate', { date: formatDate(user.created_on) }) }}</span></p>
      <dl class="me-stats">
        <router-link v-for="stat in stats" :key="stat.type" :to="{ name: 'following', query: { s: user.username, n: user.nickname, t: stat.type } }"><dt>{{ stat.label }}</dt><dd><SCount :value="stat.value" /></dd></router-link>
        <div><dt>{{ t('user.userPage.tweets') }}</dt><dd><SCount :value="user.tweets_count || 0" /></dd></div>
      </dl>
      <div class="me-actions"><slot /></div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { photosOf, type Photo } from '@/composables/usePhotos';
import { prefersReducedMotion, type Tone } from '@/ui';
import { openViewer } from '@/ui/viewer';
import { formatDate } from '@/utils/formatTime';
import { identityLabel, identityTagType, showIdentityBadge } from '@/utils/identity';
import { Api } from '@/utils/request';

const props = defineProps<{ user: Item.ProfileUser; loading?: boolean }>();
const emit = defineEmits<{ sunk: [value: boolean] }>();
const { t } = useI18n();

const tone = computed<Tone>(() => ({ error: 'red', warning: 'orange', success: 'neutral', info: 'neutral', default: 'neutral' } as const)[identityTagType(props.user.identity)]);
// The API names these the other way round: `followings` counts the followers.
const stats = computed(() => [
  { type: 'follows', label: t('user.userPage.follows'), value: props.user.follows },
  { type: 'followings', label: t('user.userPage.followers'), value: props.user.followings },
]);

/* ---------- setting the name ---------- */
interface Cell { text: string; at: number }
const root = ref<HTMLElement | null>(null);
const stage = ref<HTMLElement | null>(null);
const word = ref<HTMLElement | null>(null);
const shot = ref<HTMLElement | null>(null);
const name = ref<HTMLElement | null>(null);
const box = reactive({ lines: [] as Cell[][], size: 0, ink: 0, top: 0, left: 0, height: 0, split: 0, gap: 0, face: 160, faceX: 0, faceY: 0 });
const wide = /[⺀-鿿가-힯豈-﫿\u{20000}-\u{3ffff}]/u;
const pen = document.createElement('canvas').getContext('2d');

/** Chinese characters stand alone; everything else keeps its own spacing and shaping. */
function cells(line: string, from: number): Cell[] {
  const parts: string[] = [];
  for (const char of line) { if (!wide.test(char) && parts.length && !wide.test(parts[parts.length - 1])) parts[parts.length - 1] += char; else parts.push(char); }
  return parts.map((text, i) => ({ text, at: from + i }));
}
function breakUp(text: string, count: number) {
  const chars = [...text]; const lines: string[] = [];
  for (let left = count; left > 0; left--) {
    let cut = Math.ceil(chars.length / left);
    // Between words when there are any, otherwise anywhere.
    const spaces = left > 1 ? chars.flatMap((char, i) => (char === ' ' ? [i] : [])) : [];
    if (spaces.length) cut = spaces.reduce((best, i) => (Math.abs(i - cut) < Math.abs(best - cut) ? i : best)) + 1;
    lines.push(chars.splice(0, cut).join('').trim());
  }
  return lines.filter(Boolean);
}
/** The drawn extent of a line in ems, so ink rather than font metrics meets the grid. */
function ink(line: string) {
  if (!pen || !name.value) return { width: line.length, left: 0, up: 0.8, down: 0.1 };
  pen.font = `800 200px ${getComputedStyle(name.value).fontFamily}`;
  const m = pen.measureText(line);
  return { width: (m.actualBoundingBoxRight + m.actualBoundingBoxLeft) / 200 + ([...line].length - 1) * spacing, left: m.actualBoundingBoxLeft / 200, up: m.actualBoundingBoxAscent / 200, down: m.actualBoundingBoxDescent / 200 };
}
const spacing = -0.035;
const leading = 1.02;

let run = 0;
function fit() {
  const area = stage.value; const text = props.user.nickname.trim() || props.user.username;
  if (!area || !word.value || !text) return;
  const W = area.clientWidth; const H = area.clientHeight;
  if (!W || !H) return;
  const narrow = window.innerWidth < 822;
  const least = narrow ? 48 : 84;
  let count = 1; let lines = [text]; let drawn = [ink(text)];
  while (count < 3 && W / Math.max(...drawn.map((m) => m.width)) < least) { count++; lines = breakUp(text, count); drawn = lines.map(ink); }
  const em = Math.max(...drawn.map((m) => m.width));
  const tall = drawn[0].up + drawn[drawn.length - 1].down + (lines.length - 1) * leading;
  const chars = [...text];
  const chinese = chars.length > 1 && chars.every((char) => wide.test(char));
  let at = 0;
  box.lines = lines.map((line) => { const list = cells(line, at); at += list.length; return list; });
  box.left = Math.max(...drawn.map((m) => m.left));
  box.split = 0; box.gap = 0;
  let size: number;
  if (!narrow && lines.length === 1 && em < 4.4) {
    // Few letters: the face takes a place in the row itself.
    const face = tall * 0.86; const lap = 0.03;
    size = Math.min(W / (em + face - (chinese ? 2 : 1) * lap), H / tall);
    const high = size * tall;
    if (chinese) {
      box.split = Math.floor(chars.length / 2);
      const gap = W - em * size;
      box.gap = gap;
      box.face = Math.min(high, gap + 2 * lap * size);
      box.faceX = ink(chars.slice(0, box.split).join('')).width * size + (gap - box.face) / 2;
      box.faceY = (high - box.face) / 2;
    } else {
      box.face = high * 0.94;
      box.faceX = Math.min(W - box.face, (em - lap) * size);
      box.faceY = high - box.face;
    }
    box.height = high; box.top = 0;
  } else {
    // A long name keeps the row; the face rests on its end.
    const smallest = narrow ? 104 : 140; const lap = chinese ? 0.16 : 0.22;
    size = Math.min(W / em, (H - smallest) / Math.max(0.1, tall - lap));
    const over = Math.max(size * lap, narrow ? 14 : 24);
    const high = size * tall;
    box.face = Math.min(H - high + over, narrow ? 116 : 190);
    box.height = high + box.face - over; box.top = box.face - over;
    box.faceX = Math.min(W - box.face, em * size - box.face * 0.5); box.faceY = 0;
  }
  box.size = size; box.ink = size * tall;
  box.left *= size;
  // The baseline is only known once the new size is on the page; set it from this run's own start.
  const start = box.top; const mine = ++run;
  void nextTick(() => {
    if (mine !== run) return;
    const base = name.value?.querySelector<HTMLElement>('.me-base');
    if (base) box.top = start + (drawn[0].up - base.offsetTop / parseFloat(getComputedStyle(base).fontSize)) * size;
    place();
  });
}

/* ---------- pointing at the name shows more of their photographs, inside the letters ---------- */
const photos = ref<Photo[]>([]);
const wet = ref(-1);
const turn = ref(0);
const still = prefersReducedMotion();
let asked = '';
async function loadPhotos() {
  const { username, tweets_count: posts } = props.user;
  if (props.loading || !username || asked === username) return;
  asked = username; photos.value = [];
  if (!posts) return;
  try {
    const res = await Api.v1.user.get.posts({ username, style: 'post', page: 1, page_size: 20 });
    const urls = await photosOf(res.list, 8, 1200);
    if (asked !== username || !urls.length) return;
    // Oldest first: the newest one is already right below, in the feed.
    photos.value = urls.reverse();
  } catch { /* The name stays ink. */ }
}
function flood(event: PointerEvent, at: number) {
  if (event.pointerType !== 'mouse') return;
  if (wet.value === -1) turn.value++;
  wet.value = at;
}

/* ---------- floating on the rising page, then docking in the bar ---------- */
const away = ref(false);
let frame = 0;
function place() {
  const hero = root.value; const el = word.value;
  if (!hero) return;
  const dock = parseFloat(getComputedStyle(hero).paddingTop);
  const level = hero.offsetHeight - window.scrollY;
  const next = !props.loading && level <= dock + 2;
  if (next !== away.value) { away.value = next; emit('sunk', next); }
  // Stacked, the picture drains away ahead of the rising name, so the two never cross.
  if (shot.value) shot.value.style.clipPath = window.innerWidth < 822 && window.scrollY > 0 ? `inset(0 0 ${window.scrollY}px)` : '';
  if (!el || !stage.value || !box.height) return;
  const top = stage.value.offsetTop + el.offsetTop;
  const bottom = top + box.height;
  const gap = 12;
  const move = Math.min(1, Math.max(0, (bottom + gap - level) / (bottom + gap - dock)));
  if (still) return;
  const indent = hero.parentElement?.querySelector('.s-back') ? (window.innerWidth < 822 ? 60 : 100) : 0;
  const high = box.height + (36 - box.height) * move;
  const y = Math.min(bottom, level - gap) - high;
  el.style.transform = move ? `translate(${move * indent}px, ${y - top}px) scale(${high / box.height})` : '';
}
const onScroll = () => { cancelAnimationFrame(frame); frame = requestAnimationFrame(place); };

const sized = new ResizeObserver(fit);
watch(stage, (next, last) => { if (last) sized.unobserve(last); if (next) sized.observe(next); });
watch(() => [props.user.nickname, props.loading], () => nextTick(() => { fit(); place(); }));
watch(() => [props.user.username, props.user.tweets_count, props.loading], () => { void loadPhotos(); }, { immediate: true });
onMounted(() => {
  if (stage.value) sized.observe(stage.value);
  fit(); place();
  void document.fonts.ready.then(fit);
  // Letters outside the first subset bring their own font file.
  document.fonts.addEventListener('loadingdone', fit);
  window.addEventListener('scroll', onScroll, { passive: true });
});
onBeforeUnmount(() => { asked = ''; document.fonts.removeEventListener('loadingdone', fit); sized.disconnect(); cancelAnimationFrame(frame); window.removeEventListener('scroll', onScroll); });
</script>

<style>
.me-page { --bar: 60px; } .me-page.s-page { padding-bottom: 0; overflow-x: clip; }
.me-hero { position: sticky; top: 0; display: grid; grid-template-columns: minmax(0, 13fr) minmax(0, 11fr); grid-template-rows: minmax(0, 1fr) auto; gap: 0 clamp(32px, 4vw, 64px); height: clamp(560px, 74svh, 740px); margin: calc((var(--nav-h) + var(--bar)) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + var(--bar)) calc(50vw - 50%) clamp(28px, 3vw, 44px); overflow: clip; background: var(--accent); }
/* Their picture runs to the edge of the window and down into the page. */
.me-shot { grid-column: 2; grid-row: 1 / 3; margin: calc(var(--bar) * -1) calc(50% - 50vw) calc(clamp(28px, 3vw, 44px) * -1) 0; margin-right: calc(var(--gutter) * -1); min-height: 0; } .me-shot .s-image { height: 100%; }
.me-stage { position: relative; display: flex; grid-column: 1; align-items: flex-end; min-width: 0; min-height: 0; }
/* Waiting is a line that travels. */
.me-wait { width: 100%; height: 3px; background: var(--label); transform-origin: 0 50%; animation: me-wait 1.5s var(--tide) infinite; } @keyframes me-wait { from { transform: scaleX(0); } 50% { transform: none; } 50.1% { transform-origin: 100% 50%; } to { transform: scaleX(0); transform-origin: 100% 50%; } }

.me-word { position: relative; width: 100%; transform-origin: 0 0; visibility: hidden; will-change: transform; } .me-word.is-set { visibility: visible; } .me-word.is-away { visibility: hidden; }
.me-word h1 { position: absolute; margin: 0; font-family: var(--font-display); font-size: 1em; font-weight: 800; line-height: 1.02; letter-spacing: -0.035em; white-space: pre; } .me-line { display: block; } .me-base { display: inline-block; width: 0; height: 0; }
/* Each letter comes up from behind the waterline. */
.me-cell { position: relative; display: inline-block; clip-path: inset(-0.2em -0.2em -0.12em); } .me-ink { display: inline-block; } .is-set .me-ink { animation: s-lift 1100ms var(--ease-out) calc(var(--i) * 90ms) both; }
.me-photo { position: absolute; inset: -0.2em 0; padding: 0.2em 0; color: transparent; background: center / cover no-repeat; -webkit-background-clip: text; background-clip: text; clip-path: inset(100% 0 0); transition: clip-path 620ms var(--ease-out); pointer-events: none; } .me-cell.is-wet .me-photo { clip-path: inset(0); transition: clip-path 900ms var(--tide); }
.me-face { position: absolute; display: grid; font-size: 16px; line-height: 1; border-radius: 50%; cursor: zoom-in; animation: me-face 1200ms var(--tide) 260ms both; } .me-face .s-avatar { width: 100%; height: 100%; transition: transform 620ms var(--ease-out); } .me-face:hover .s-avatar { transform: scale(1.03); } .me-face:disabled { cursor: default; } @keyframes me-face { from { clip-path: circle(0 at 50% 100%); } to { clip-path: circle(72% at 50% 50%); } } .me-face:focus-visible { outline-offset: 6px; }

.me-about { display: grid; grid-column: 1; gap: 6px; padding-top: clamp(22px, 2.4vw, 34px); } .me-handle { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 18px; font: 500 1rem / 1.5 var(--font); } .me-handle b { font-weight: 650; overflow-wrap: anywhere; } .me-handle .s-tag { margin-left: -8px; color: #fff; background: var(--label); }
.me-stats { display: flex; flex-wrap: wrap; gap: 0 26px; } .me-stats > * { display: inline-flex; flex-direction: row-reverse; align-items: center; gap: 6px; min-height: 44px; color: var(--label); font: 500 1rem / 1.4 var(--font); } .me-stats dd { font-weight: 700; } .me-stats a dt { background: linear-gradient(var(--label), var(--label)) 0 100% / 0% 2px no-repeat; transition: background-size 420ms var(--ease-out); } .me-stats a:hover dt { background-size: 100% 2px; }
.me-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin-top: 10px; } .me-hero .s-btn.is-prominent { --accent: #fff; } .me-hero .s-btn.is-gray.is-icon { background: none; box-shadow: inset 0 0 0 1.5px var(--line-strong); } .me-hero .s-btn.is-gray.is-icon:hover { box-shadow: inset 0 0 0 1.5px var(--label); }

@media (max-width: 821px) {
  .me-page { --bar: calc(56px + var(--safe-t)); }
  .me-hero { display: flex; flex-direction: column; height: auto; padding-bottom: 26px; }
  .me-shot { flex: none; height: 30svh; margin: 0 calc(50% - 50vw) calc(var(--ink) + 12px - 250px); margin-right: calc(var(--gutter) * -1); margin-left: calc(var(--gutter) * -1); } .has-photo .me-face .s-avatar { box-shadow: 0 0 0 4px var(--accent); }
  .me-stage { flex: none; height: 250px; } .me-hero:not(.has-photo) .me-stage { height: 270px; } .me-about { padding-top: 20px; gap: 4px; } .me-handle { gap: 2px 14px; font-size: 0.9375rem; } .me-handle .s-tag { margin-left: -4px; }
}
</style>
