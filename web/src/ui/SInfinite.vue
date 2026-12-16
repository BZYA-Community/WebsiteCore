<!-- Calls `load` whenever the list end comes into view. -->
<template>
  <div ref="end" class="s-infinite" aria-live="polite"><button v-if="error" type="button" class="hash-link" @click="emit('load')">{{ t('common.retry') }}</button><SSpinner v-else-if="loading" :size="22" /><span v-else-if="finished && !quiet" class="s-infinite-end">{{ endText || t('common.noMore') }}</span></div>
</template>
<script setup lang="ts">
import { onActivated, onBeforeUnmount, onDeactivated, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import SSpinner from './SSpinner.vue';
const props = withDefaults(defineProps<{ loading?: boolean; finished?: boolean; error?: boolean; endText?: string; quiet?: boolean }>(), { endText: '' });
const emit = defineEmits<{ load: [] }>();
const { t } = useI18n();
const end = ref<HTMLElement | null>(null);
let seen = false; let paused = false;
const maybe = () => { if (seen && !paused && !props.loading && !props.finished && !props.error) emit('load'); };
const observer = new IntersectionObserver(([entry]) => { seen = entry.isIntersecting; maybe(); }, { rootMargin: '600px 0px' });
onMounted(() => { if (end.value) observer.observe(end.value); });
onActivated(() => { paused = false; }); onDeactivated(() => { paused = true; });
// After a page lands the sentinel may still be visible; the observer alone would not fire again.
watch(() => props.loading, (busy) => { if (!busy) requestAnimationFrame(maybe); });
onBeforeUnmount(() => observer.disconnect());
</script>
<style>.s-infinite { display: grid; place-items: center start; min-height: 96px; padding: 28px 0; color: var(--label-3); font: 500 1rem / 1.5 var(--font); } .s-infinite-end { animation: s-fade 600ms ease both; }</style>
