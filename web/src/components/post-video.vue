<template>
  <div v-if="videos.length" class="post-videos" :class="{ 'is-full': full }" @click.stop><video-player v-for="video in videos" :key="video.id" :src="video.content" /></div>
</template>

<script setup lang="ts">
import VideoPlayer from '@/components/video-player.vue';

withDefaults(
  defineProps<{
    videos: Item.PostItemProps[];
    full?: boolean;
  }>(),
  {
    videos: () => [],
    full: false,
  },
);
</script>

<style>.post-videos { display: grid; gap: 10px; grid-template-columns: minmax(0, 1fr); }</style>
