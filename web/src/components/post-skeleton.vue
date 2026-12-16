<template>
  <div class="post-skeletons" aria-hidden="true"><div v-for="n in num" :key="n" class="s-card"><div class="row"><SSkeleton circle :width="42" :height="42" /><div class="stack" style="gap: 8px; flex: 1"><SSkeleton :width="120" /><SSkeleton :width="80" :height="11" /></div></div><div class="stack" style="gap: 10px; margin-top: 18px"><SSkeleton /><SSkeleton width="72%" /><SSkeleton v-if="n % 2" :height="170"  /></div></div></div>
</template>
<script setup lang="ts">withDefaults(defineProps<{ num?: number }>(), { num: 4 });</script>
<style>.post-skeletons { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(340px, 100%), 1fr)); gap: 48px clamp(28px, 3vw, 52px); align-items: start; }</style>
