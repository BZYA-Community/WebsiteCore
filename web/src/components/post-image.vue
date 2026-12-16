<!-- Photo mosaic: one tall picture, or a grid that always fills its box. -->
<template>
  <div v-if="imgs.length" class="mosaic" :class="`n-${Math.min(imgs.length, 9)}`" @click.stop><SImage v-for="(img, i) in imgs" :key="img.id" :style="i === 0 && heroName ? { viewTransitionName: heroName } : undefined" :src="img.content === defaultImg ? img.content : img.content + thumbnail" :full="img.content" :group="full" @error="img.content !== defaultImg && (img.content = defaultImg)" /></div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
const props = withDefaults(defineProps<{ imgs: Pick<Item.PostItemProps, 'id' | 'content'>[]; /** shared-element name for the leading picture */ heroName?: string }>(), { imgs: () => [], heroName: '' });
const defaultImg = import.meta.env.VITE_DEFAULT_TWEET_IMAGE_404;
const thumbnail = computed(() => (props.imgs.length === 1 ? import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', 'w_900,h_620') : import.meta.env.VITE_TWEET_IMAGE_THUMBNAIL.replace('w_300,h_300', 'w_600,h_600')));
const full = computed(() => props.imgs.map((img) => img.content));
</script>
<style>
.mosaic { display: grid; grid-template-columns: repeat(6, 1fr); gap: 3px; overflow: hidden; } .mosaic > * { grid-column: span 2; aspect-ratio: 1; } .mosaic.n-1 > * { grid-column: 1 / -1; aspect-ratio: 4 / 3; } .mosaic:is(.n-2, .n-4) > * { grid-column: span 3; } .mosaic.n-2 > * { aspect-ratio: 3 / 4; }
/* One picture leads, the rest run underneath like a contact strip. */
.mosaic.n-3 > * { grid-column: span 3; aspect-ratio: 4 / 3; } .mosaic:is(.n-3, .n-4, .n-6, .n-7) > :first-child { grid-column: 1 / -1; aspect-ratio: 4 / 3; } .mosaic.n-4 > :not(:first-child) { grid-column: span 2; } .mosaic.n-6 > :nth-child(n + 2):nth-child(-n + 3) { grid-column: span 3; aspect-ratio: 4 / 3; } .mosaic:is(.n-5, .n-8) > :nth-child(-n + 2) { grid-column: span 3; aspect-ratio: 4 / 5; }
</style>
