<!--
  Posts in balanced columns. Each post keeps its column once placed, so loading
  more or liking never makes cards jump.
-->
<template>
  <div ref="root" class="feed" :style="{ '--cols': columns.length }"><div v-for="(column, index) in columns" :key="index" class="feed-col"><div v-for="post in column" :key="post.id" v-reveal class="feed-cell"><slot :post="post" /></div></div></div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
const props = withDefaults(defineProps<{ posts: Item.PostProps[]; maxColumns?: number }>(), { maxColumns: 2 });
const root = ref<HTMLElement | null>(null); const width = ref(0);
const count = computed(() => Math.max(1, Math.min(props.maxColumns, Math.floor((width.value + 40) / 360))));
// Rough heights are enough to keep the columns level.
function estimate(post: Item.PostProps) {
  const w = Math.max(280, width.value / count.value - 40);
  let height = 130; let images = 0; let words = 0; let long = false;
  for (const item of post.contents ?? []) { const type = Number(item.type); if (type === 2) words += Math.min(400, item.content.length); else if (type === 9) { height += 300; long = true; } else if (type === 3) images++; else if (type === 4) height += w * 0.6; else height += 70; }
  // Same proportions as the mosaic in post-image.vue.
  const shape = [0, 0.75, 0.67, 1.13, 1.09, 1.0, 1.46, 1.42, 1.29, 1][Math.min(9, images)];
  const type = images || long ? 17 : words < 70 ? 33 : 22;
  return height + w * shape + Math.ceil((words * type) / w) * type * 1.5;
}
const columns = computed(() => { const n = count.value; const lists: Item.PostProps[][] = Array.from({ length: n }, () => []); const heights = new Array(n).fill(0); for (const post of props.posts) { const at = heights.indexOf(Math.min(...heights)); lists[at].push(post); heights[at] += estimate(post) + 20; } return lists; });
// Width is 0 while kept alive off screen; keep the last layout so a card can fly back to its place.
const sized = new ResizeObserver(([entry]) => { if (entry.contentRect.width) width.value = entry.contentRect.width; });
onMounted(() => { if (root.value) { width.value = root.value.clientWidth; sized.observe(root.value); } }); onBeforeUnmount(() => sized.disconnect());
</script>
<style>.feed { display: grid; grid-template-columns: repeat(var(--cols), minmax(0, 1fr)); gap: 0 clamp(28px, 3vw, 52px); align-items: start; } .feed-col { display: grid; gap: clamp(44px, 4vw, 68px); min-width: 0; grid-template-columns: minmax(0, 1fr); }</style>
