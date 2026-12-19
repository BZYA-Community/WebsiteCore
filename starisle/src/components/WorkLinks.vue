<script setup lang="ts">
import { computed, ref } from 'vue'
import { t, type Work } from '../state'
import { workLinks } from '../data/projects'
import Dialog from './Dialog.vue'

const props = defineProps<{ work: Pick<Work, 'type' | 'github' | 'url'> }>()
const links = computed(() => workLinks(props.work))
const leaving = ref('')
</script>
<template>
  <button
    v-for="link in links"
    :key="link.href"
    class="btn work-link"
    :title="link.href"
    @click="leaving = link.href"
  >
    <Icon :name="link.icon" />{{ link.label }}<Icon name="arrow-up-right" />
  </button>
  <Dialog
    v-if="leaving"
    :title="t('即将打开站外链接', 'Open an external website?')"
    @close="leaving = ''"
    @keydown.esc.stop
  >
    <p class="muted destination">{{ leaving }}</p>
    <div class="actions" style="margin-top: 22px">
      <button class="btn soft" @click="leaving = ''">{{ t('取消', 'Cancel') }}</button>
      <a class="btn" target="_blank" rel="noopener noreferrer" :href="leaving" @click="leaving = ''">{{
        t('继续', 'Continue')
      }}</a>
    </div>
  </Dialog>
</template>
<style scoped>
.destination {
  overflow-wrap: anywhere;
}
.work-link + .work-link {
  background: var(--accent);
  color: var(--action);
}
.work-link + .work-link:hover {
  color: var(--ink);
  background: var(--accent-strong);
}
</style>
