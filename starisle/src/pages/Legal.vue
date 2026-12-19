<script setup lang="ts">
import { useRoute } from 'vue-router';
import { t } from '../locales';
import Agreement from '../components/Agreement.vue';
const route = useRoute();
</script>
<template>
  <article class="content" style="max-width: 920px">
    <header class="page-head">
      <h1>{{ t('common.termsAndSafety') }}</h1>
    </header>
    <Agreement :initial="String(route.query.tab || 'terms')" />
  </article>
</template>
