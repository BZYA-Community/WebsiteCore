<!-- Rendered excerpt. Plain prose is done in place; math, code and tables bring in the document renderer. -->
<template>
  <md-preview v-if="rich" :id="id" :model-value="source" theme="light" no-mermaid no-echarts no-html />
  <!-- eslint-disable-next-line vue/no-v-html -- mdLite escapes the source and emits only its own tags -->
  <div v-else class="md-editor-preview" v-html="mdLite(source)" />
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue';
import { mdLite } from '@/utils/md-lite';

const props = defineProps<{ source: string; id?: string }>();
const MdPreview = defineAsyncComponent(() => import('@/utils/md-render'));
const rich = computed(() => /\$[^$\n]+\$|\$\$|\\[([]|^\s*(?:```|~~~)|^\s*\|.*\|/m.test(props.source));
</script>
