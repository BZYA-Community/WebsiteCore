<template>
  <ul class="post-links"><li v-for="link in shown" :key="link.id"><a :href="link.content" target="_blank" rel="noopener noreferrer" @click.stop><span><b class="truncate">{{ link.host }}</b><small class="truncate">{{ link.content }}</small></span><i-ph-arrow-up-right-bold /></a></li></ul>
</template>

<script setup lang="ts">
import { computed } from 'vue';
const props = withDefaults(defineProps<{ links: Item.PostItemProps[] }>(), { links: () => [] });
const host = (url: string) => { try { return new URL(url).hostname.replace(/^www\./, ''); } catch { return url; } };
const shown = computed(() => props.links.map((link) => ({ id: link.id, content: link.content, host: host(link.content) })));
</script>

<style>
.post-links { display: grid; grid-template-columns: minmax(0, 1fr); } .post-links a { display: flex; align-items: center; gap: 16px; min-height: 56px; padding: 10px 0; border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); color: var(--label); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 360ms var(--ease-out), padding 420ms var(--ease-out); } .post-links li + li a { border-top: 0; } .post-links a > span { flex: 1; min-width: 0; } .post-links b, .post-links small { display: block; } .post-links b { font: 600 1rem / 1.4 var(--font); } .post-links small { color: var(--label-3); font: var(--text-footnote); } .post-links a > svg { flex: none; font-size: 18px; transition: transform 420ms var(--ease-out); } @media (hover: hover) { .post-links a:hover { padding-inline: 12px; background-size: 100% 100%; } .post-links a:hover small { color: var(--label); } .post-links a:hover > svg { transform: translate(3px, -3px); } }
</style>
