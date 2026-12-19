<script setup lang="ts">
import { computed } from 'vue'
import { memberPath } from '../data/profile'
import { connected } from '../service/env'
import { t } from '../state'
const props = defineProps<{ id?: number; name?: string }>()
const path = computed(() =>
  props.id == null
    ? '/profile'
    : connected
      ? props.id > 0
        ? '/members/' + props.id
        : ''
      : memberPath(props.id),
)
</script>
<template>
  <router-link
    v-if="path"
    :to="path"
    class="person-link"
    :aria-label="name ? t('查看 ' + name + ' 的主页', 'View ' + name + '’s profile') : undefined"
    @click.stop
    ><slot
  /></router-link>
  <span v-else class="person-link"><slot /></span>
</template>
<style>
.person-link {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  position: relative;
  min-width: 0;
  max-width: 100%;
  vertical-align: middle;
}
a.person-link {
  z-index: 1;
  border-radius: 5px;
}
a.person-link:is(:hover, :focus-visible) {
  color: var(--link);
  text-decoration: underline;
  text-underline-offset: 0.22em;
}
.person-link .art.people {
  flex-shrink: 0;
}
</style>
