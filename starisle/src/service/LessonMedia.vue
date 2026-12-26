<script setup lang="ts">
import type { useLessonMedia } from '../composables/useLessonMedia';
import { watchedAll } from '../data/playback';
import { t } from '../locales';
import VideoPlayer from '../components/VideoPlayer.vue';

const props = defineProps<{
  media: ReturnType<typeof useLessonMedia>;
  title: string;
  busy: boolean;
}>();
const {
  materials,
  links,
  videos,
  video,
  signing,
  openMaterial,
  firstClip,
  advance,
  clipIndex,
  mediaKey,
} = props.media;
</script>
<template>
  <div v-if="materials.length" class="core-form">
    <button
      v-for="m in links"
      :key="m.id"
      class="text-link"
      :disabled="signing || busy"
      @click="openMaterial(m)"
    >
      <Icon name="download-simple" />{{ m.name }}
    </button>
    <button
      v-if="firstClip && !video && !signing"
      class="text-link play-lecture"
      @click="openMaterial(firstClip)"
    >
      <Icon name="play-circle" />{{
          t('courseWatch.playLecture')
      }}
    </button>
    <div v-if="!video && signing && videos.length" class="lesson-video" role="status">
      <div class="video-message"><i class="spinner" />{{ t('courseWatch.buffering') }}</div>
    </div>
    <VideoPlayer
      v-if="video"
      streaming
      :ticket="video.ticket"
      :part="videos.length > 1"
      :resume-at="video.resumeAt"
      :record-id="video.record"
      :source="video.source"
      :title="title"
      :playback-rate="video.rate"
      :continue-playing="video.rate !== undefined"
      @ended="advance"
      @retry="(rate, second) => video && openMaterial(video.material, rate, second)"
    />
    <div v-if="video && videos.length > 1" class="lecture-parts">
      <span>{{ t('courseWatch.continuousPlayback') }} · {{ clipIndex + 1 }} / {{ videos.length }}</span>
      <div role="group" :aria-label="t('courseWatch.lectureProgress')">
        <button
          v-for="(clip, i) in videos"
          :key="clip.id"
          :class="{ seen: watchedAll(mediaKey(clip)) }"
          :aria-label="t('courseWatch.partIndex', { index: i + 1 })"
          :disabled="signing"
          :aria-current="clipIndex === i ? 'step' : undefined"
          @click="openMaterial(clip)"
        >
          <Icon v-if="watchedAll(mediaKey(clip))" name="check-circle-fill" />{{ i + 1 }}
        </button>
      </div>
    </div>
  </div>
</template>
