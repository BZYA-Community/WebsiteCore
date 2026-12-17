<template>
    <div ref="wrapEl" class="video-player-wrap">
        <div ref="playerEl" class="video-player-box" :style="boxStyle"></div>
    </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type Artplayer from 'artplayer';

const props = withDefaults(
  defineProps<{
    src: string;
    poster?: string;
    /** Position in seconds to resume from after the URL is re-signed. */
    startAt?: number;
  }>(),
  {
    poster: '',
    startAt: 0,
  },
);

const emit = defineEmits<{
  (e: 'play'): void;
  /** Carries the position at failure so the caller can resume after re-signing. */
  (e: 'error', position: number): void;
}>();

const wrapEl = ref<HTMLDivElement>();
const playerEl = ref<HTMLDivElement>();
// 默认按16:9占位, 视频元数据加载后按实际比例重算(竖屏视频高度封顶居中)
const boxStyle = ref<{ width: string; height: string }>({ width: '100%', height: 'auto' });
let art: Artplayer | null = null;

// 播放器最大高度: 视口72%且不超过800px, 避免9:16竖屏视频把播放器撑出屏幕
const fitSize = () => {
  const wrap = wrapEl.value;
  if (!wrap) return;
  const containerW = wrap.clientWidth;
  const maxH = Math.min(window.innerHeight * 0.72, 800);
  const video = art?.video;
  const vw = video?.videoWidth || 0;
  const vh = video?.videoHeight || 0;
  let w = containerW;
  let h = (containerW * 9) / 16;
  if (vw > 0 && vh > 0) {
    h = (containerW * vh) / vw;
    if (h > maxH) {
      h = maxH;
      w = (h * vw) / vh;
    }
  } else if (h > maxH) {
    h = maxH;
  }
  // clientWidth is rounded; a full-width player must not leave a dark hairline at its edge.
  boxStyle.value = { width: w === containerW ? '100%' : `${Math.round(w)}px`, height: `${Math.ceil(h)}px` };
};

let loading = false;
let gone = false;
const initPlayer = async () => {
  if (!playerEl.value || !props.src || art || loading) return;
  fitSize();
  loading = true;
  const { default: Player } = await import('artplayer').finally(() => { loading = false; });
  // Unmounted, or the address was withdrawn, while the player was loading.
  if (gone || !playerEl.value || !props.src) return;
  // 注意: artplayer会校验option.poster必须为非空string, 为空时不能传该键
  const options: ConstructorParameters<typeof Artplayer>[0] = {
    container: playerEl.value,
    url: props.src,
    playbackRate: true,
    setting: true,
    fullscreen: true,
    fullscreenWeb: true,
    miniProgressBar: true,
    playsInline: true,
    theme: '#bff09d',
  };
  if (props.poster) {
    options.poster = props.poster;
  }
  art = new Player(options);
  art.on('play', () => emit('play'));
  // A signed URL can expire mid-playback (#227). Report where it stopped so the
  // caller can re-sign and resume instead of restarting the lecture.
  art.on('video:error', () => emit('error', art?.currentTime ?? 0));
  art.on('video:loadedmetadata', () => {
    fitSize();
    if (props.startAt > 0 && Number.isFinite(props.startAt) && art && Math.abs(art.currentTime - props.startAt) > 1) {
      const duration = art.duration;
      art.currentTime = Number.isFinite(duration) && duration > 0 ? Math.min(props.startAt, duration) : props.startAt;
    }
  });
};

watch(
  () => props.src,
  (src) => {
    if (!src) return;
    if (!art) {
      void initPlayer();
    } else {
      art.url = src;
    }
  },
);
watch(
  () => props.poster,
  (poster) => {
    if (art && poster) art.poster = poster;
  },
);

const onResize = () => fitSize();

// In a feed most videos are never reached; the player arrives with the first one that is.
let near: IntersectionObserver | undefined;
onMounted(() => {
  fitSize();
  near = new IntersectionObserver(([entry]) => { if (entry.isIntersecting) { near?.disconnect(); void initPlayer(); } }, { rootMargin: '400px 0px' });
  if (wrapEl.value) near.observe(wrapEl.value);
  window.addEventListener('resize', onResize);
});

onBeforeUnmount(() => {
  gone = true;
  near?.disconnect();
  window.removeEventListener('resize', onResize);
  art?.destroy();
  art = null;
});
</script>

<style>
.video-player-wrap { display: flex; justify-content: center; width: 100%; overflow: hidden; background: #0b1f15; isolation: isolate; } .video-player-box { width: 100%; }
</style>
