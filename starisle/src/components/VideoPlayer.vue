<script setup lang="ts">
import { computed, ref, onBeforeUnmount, watch as observe } from 'vue';
import { account } from '../store';
import { t } from '../locales';
import { captureVideo, watchedAll } from '../data/playback';
const props = defineProps<{
  source?: string;
  missing?: boolean;
  recordId: string;
  title: string;
  streaming?: boolean;
  continuePlaying?: boolean;
  playbackRate?: number;
  part?: boolean;
  resumeAt?: number;
  ticket?: number;
}>();
const player = ref<HTMLVideoElement>();
const pending = ref(true);
const error = ref(false);
const key = computed(() => props.recordId);
let recordKey = key.value;
let lastAttempt = 0;
let playingRate = 1;
observe(
  () => props.ticket,
  (ticket, old) => {
    if (!ticket || !old || !player.value) return;
    // Retain the video element, volume and fullscreen state while switching clips.
    captureVideo(recordKey, player.value);
    const same = recordKey === key.value;
    recordKey = key.value;
    if (!same) lastAttempt = 0;
    pending.value = true;
    error.value = false;
    if (player.value.src === props.source) player.value.load();
  },
);
const watch = computed(() => account.value.watched[key.value]);
const coverage = computed(() => {
  if (watchedAll(key.value)) return 100;
  if (!watch.value) return 0;
  const seen = watch.value.ranges.reduce((n, [a, b]) => n + b - a, 0);
  return Math.min(99, Math.floor((100 * seen) / watch.value.duration));
});
function onPlaying() {
  pending.value = false;
  rememberRate();
}
function rememberRate() {
  if (player.value?.readyState) playingRate = player.value.playbackRate;
}
function fillGap() {
  const first = watch.value?.ranges[0];
  void jump(first && first[0] <= 0.08 ? Math.max(0, first[1] - 0.2) : 0);
}
onBeforeUnmount(() => {
  if (player.value) captureVideo(recordKey, player.value);
});
const emit = defineEmits<{
  ended: [rate: number];
  at: [second: number];
  retry: [rate: number, second: number];
}>();
async function jump(second: number) {
  const el = player.value;
  if (!el || error.value) return;
  el.currentTime = second;
  try {
    await el.play();
  } catch {
    // Playback can be interrupted by a navigation or the browser's media settings.
    if (el.error) error.value = true;
    pending.value = false;
  }
}
defineExpose({ jump });
function restore() {
  const el = player.value;
  if (props.streaming) pending.value = false;
  if (el && props.playbackRate) el.playbackRate = props.playbackRate;
  if (el && props.continuePlaying) {
    void jump(
      props.resumeAt && props.resumeAt < el.duration
        ? Math.max(0, props.resumeAt - 0.35)
        : 0,
    );
    return;
  }
  const at = account.value.seconds[key.value];
  if (el && at > 0 && at < el.duration - 1) el.currentTime = at;
}
function record() {
  const el = player.value;
  if (el && !el.ended) {
    const second = Math.floor(el.currentTime);
    emit('at', second);
    if (
      el.currentTime > 0 &&
      (account.value.seconds[key.value] !== second || el.paused)
    ) {
      captureVideo(key.value, el);
      account.value.seconds[key.value] = second;
    }
  }
}
function fail() {
  // Some course recordings outlast a signed URL. Re-authorize once on
  // stream failure and resume from the last played second, with a cooldown.
  const now = Date.now();
  if (
    props.streaming &&
    now - lastAttempt > 30000 &&
    player.value?.error?.code !== 3
  ) {
    lastAttempt = now;
    retry();
  }
  error.value = true;
  pending.value = false;
}
function retry() {
  if (props.streaming) {
    emit('retry', playingRate, account.value.seconds[recordKey] || 0);
    return;
  }
  error.value = false;
  pending.value = true;
  player.value?.load();
}
function finish() {
  account.value.seconds[key.value] = 0;
  if (player.value) captureVideo(key.value, player.value, true);
  if (watchedAll(key.value)) emit('ended', player.value?.playbackRate || 1);
}
</script>
<template>
  <div class="lesson-video" :aria-busy="pending">
    <video
      v-if="source"
      ref="player"
      controls
      controlslist="nodownload"
      playsinline
      :preload="streaming ? 'metadata' : 'auto'"
      :aria-label="title"
      :src="source"
      @pause="record"
      @timeupdate="record"
      @loadedmetadata="restore"
      @canplay="pending = false"
      @playing="onPlaying"
      @ratechange="rememberRate"
      @waiting="pending = true"
      @ended="finish"
      @error="fail"
    />
    <div class="video-message" v-if="error || missing">
      <p>{{ t('courseWatch.playbackUnavailable') }}</p>
      <button class="btn primary" v-if="!missing" @click="retry">{{ t('common.retry') }}</button>
    </div>
    <div class="video-message" v-else-if="pending" role="status">
      <i class="spinner" /> {{ t('courseWatch.buffering') }}
    </div>
  </div>
  <div class="coverage">
    <span>{{
      part
        ? t('courseWatch.watchedCoverageOfThisPart', { coverage })
        : t('courseWatch.watchedCoverage', { coverage })
    }}</span>
    <button v-if="watch?.ended && coverage < 100" class="text-link" @click="fillGap">
      {{ t('courseWatch.watchSkippedSections') }} <Icon name="play-fill" />
    </button>
  </div>
</template>
<style>
.lesson-video {
  position: relative;
  aspect-ratio: 16/9;
  background: #0b142a;
  border-radius: 13px;
  overflow: hidden;
}
.lesson-video video {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.video-message {
  position: absolute;
  inset: 0;
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 14px;
  color: white;
  background: #0b142add;
}
.coverage {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 12px;
  color: var(--muted);
  font-size: 13px;
}
.coverage .text-link {
  font-size: 13px;
}
</style>
