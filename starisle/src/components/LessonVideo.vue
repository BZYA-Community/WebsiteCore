<script setup lang="ts">
import { computed, ref } from 'vue';
import { localize } from '../store';

import { type Course, type Unit, evidenceKey } from '../data/courses';
import { useAsset } from '../data/attachments';
import VideoPlayer from './VideoPlayer.vue';
const props = defineProps<{ course: Course; unit: Unit }>();
const emit = defineEmits<{ ended: []; at: [second: number] }>();
const key = computed(() => evidenceKey(props.course, props.unit));
const { url, missing } = useAsset(() => props.unit.asset?.id);
const format = document
  .createElement('video')
  .canPlayType('video/webm; codecs="vp9"')
  ? '.webm'
  : '.mp4';
const player = ref<InstanceType<typeof VideoPlayer>>();
defineExpose({ jump: (second: number) => player.value?.jump(second) });
</script>
<template>
  <VideoPlayer
    ref="player"
    :key="key"
    :record-id="key"
    :title="localize(unit.title)"
    :missing="missing"
    :source="unit.asset ? url : './art/lesson-' + course.id + format"
    @at="emit('at', $event)"
    @ended="emit('ended')"
  />
</template>
