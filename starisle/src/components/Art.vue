<script setup lang="ts">
import { avatarSource, sameOriginMedia } from '../service/env';
import { computed, ref, watch } from 'vue';
import { useAsset } from '../data/attachments';
import manifest from '../data/assets.json';
const props = defineProps<{
  set: 'courses' | 'community' | 'people' | 'editorial';
  index: string | number;
  alt?: string;
  label?: string;
}>();
const upload = useAsset(() =>
  typeof props.index === 'string' && props.index.startsWith('upload:')
    ? props.index.slice(7)
    : undefined,
);
const source = computed(() =>
  typeof props.index === 'string' && Object.hasOwn(manifest.sha256, props.index)
    ? './art/' + props.index
    : upload.url.value ||
      (props.set === 'people'
        ? avatarSource(props.index)
        : sameOriginMedia(props.index)),
);
const ready = ref(false);
const failed = ref(false);
const initials = computed(
  () => Array.from((props.label || '').trim())[0]?.toUpperCase() || '',
);
watch(source, () => {
  ready.value = failed.value = false;
});
</script>
<template>
  <span
    class="art"
    :class="[
      set,
      { ready, miss: failed || (!source && !upload.pending.value), uploaded: !!upload.url.value },
    ]"
  >
    <img
      v-if="!failed && source"
      :src="source"
      :alt="alt || ''"
      referrerpolicy="no-referrer"
      draggable="false"
      @load="ready = true"
      @error="failed = true"
    />
    <span v-else-if="initials" aria-hidden="true">{{ initials }}</span>
    <Icon
      v-else
      :name="
        set === 'people'
          ? 'user'
          : set === 'courses'
            ? 'graduation-cap'
            : set === 'community'
              ? 'cube'
              : 'newspaper'
      "
    />
  </span>
</template>
<style>
.art {
  display: grid;
  place-items: center;
  position: relative;
  overflow: hidden;
  background: #f6f8fa;
  isolation: isolate;
  flex: none;
  min-width: 0;
}
.art.courses {
  aspect-ratio: 16/9;
}
.art.community {
  aspect-ratio: 1.6;
}
.art.people {
  width: var(--face, 32px);
  height: var(--face, 32px);
  aspect-ratio: 1;
  border-radius: 50%;
}
.art img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: scale-down;
  opacity: 0;
  transition: opacity 0.38s;
}
.art.uploaded img {
  object-fit: cover;
}
.art.ready img {
  opacity: 1;
}
.art:not(.ready, .miss)::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(105deg, transparent 25%, #fff9, transparent 75%);
  animation: shine 1.4s linear infinite;
}
.art.miss {
  color: #3e5164;
  background: #e6ecf1;
  font-weight: 650;
}
.art.people.miss {
  font-size: calc(var(--face, 32px) * 0.44);
}
</style>
