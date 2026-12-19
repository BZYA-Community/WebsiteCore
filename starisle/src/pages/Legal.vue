<script setup lang="ts">
import { useRoute } from 'vue-router'
import { t } from '../state'
import Agreement from '../components/Agreement.vue'
const route = useRoute()
</script>
<template>
  <article class="content" style="max-width: 920px">
    <header class="page-head">
      <h1>{{ t('协议与保护', 'Terms and safety') }}</h1>
    </header>
    <Agreement :initial="String(route.query.tab || 'terms')" />
  </article>
</template>
