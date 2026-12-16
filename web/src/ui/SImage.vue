<!--
  Picture behind a green pane that lifts when it has loaded. Unless `plain` it opens in the viewer.
  A picture already seen this visit (say, on its card) is shown from memory at once while the larger file loads.
-->
<template>
  <component :is="plain ? 'span' : 'button'" class="s-image" :class="{ 'is-ready': ready, 'is-broken': broken, 'is-known': known }" :type="plain ? undefined : 'button'" :aria-label="plain ? undefined : alt || t('common.viewImage')" :style="{ aspectRatio: ratio || undefined, backgroundImage: known ? `url(${JSON.stringify(known)})` : undefined }" @click="!plain && zoom($event)"><img v-if="!broken" ref="img" :src="src" :alt="alt" loading="lazy" decoding="async" :style="{ objectFit: fit }" @load="loaded" @error="fail"><i-ph-image-broken-duotone v-else /></component>
</template>
<script lang="ts">
/** Original address → the rendition that is already in the browser. */
const seen = new Map<string, string>();
</script>
<script setup lang="ts">
import { onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { openViewer } from './viewer';
const props = withDefaults(defineProps<{ src: string; alt?: string; /** full-size image for the viewer */ full?: string; /** other full-size images it belongs to */ group?: string[]; ratio?: string; fit?: 'cover' | 'contain'; plain?: boolean }>(), { alt: '', full: '', group: undefined, ratio: '', fit: 'cover' });
const emit = defineEmits<{ error: [] }>();
const { t } = useI18n();
const ready = ref(false); const broken = ref(false); const img = ref<HTMLImageElement | null>(null);
const keyOf = () => (props.full || props.src).split('?')[0];
const known = ref(seen.get(keyOf()) ?? '');
function loaded() { ready.value = true; if (img.value?.currentSrc) seen.set(keyOf(), img.value.currentSrc); }
watch(() => props.src, () => { known.value = seen.get(keyOf()) ?? ''; broken.value = false; ready.value = false; });
onMounted(() => { if (img.value?.complete && img.value.naturalWidth) loaded(); });
function fail() { broken.value = true; emit('error'); }
function zoom(event: MouseEvent) { event.stopPropagation(); const full = props.full || props.src; const list = props.group?.length ? props.group : [full]; openViewer(list, Math.max(0, list.indexOf(full)), event.currentTarget as HTMLElement); }
</script>
<style>
.s-image { position: relative; display: block; width: 100%; overflow: hidden; background: var(--mint-200); } button.s-image { cursor: zoom-in; } .s-image img { width: 100%; height: 100%; transform: scale(1.06); transition: transform 900ms var(--ease-out); } .s-image.is-ready img { transform: none; }
/* A green pane lifts off the picture. (Clipping the <img> itself would stop it from ever lazy-loading.) */
.s-image::after { content: ''; position: absolute; inset: 0; background: var(--mint-200); transform-origin: 50% 0; transition: transform 560ms var(--tide); pointer-events: none; } .s-image.is-ready::after { transform: scaleY(0); }
.s-image.is-known { background-position: center; background-size: cover; } .s-image.is-known::after { display: none; } .s-image.is-known img { opacity: 0; transform: none; transition: opacity 260ms ease, transform 1400ms var(--ease-out); } .s-image.is-known.is-ready img { opacity: 1; }
.s-image.is-broken { display: grid; place-items: center; min-height: 80px; font-size: 32px; } .s-image.is-broken::after { display: none; } .s-image:focus-visible { outline-offset: -4px; } @media (hover: hover) { button.s-image.is-ready:hover img { transform: scale(1.04); } }
</style>
