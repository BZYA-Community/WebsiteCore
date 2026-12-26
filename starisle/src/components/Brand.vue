<script setup lang="ts">
import { state } from '../store';
import Mark from '../brand/brand-mark.vue';
import Word from '../brand/brand-word.vue';
</script>
<template>
  <router-link class="brand" :to="state.role ? '/home' : '/'" aria-label="星屿 Starisle"
    ><Mark /><Word /><span>Starisle</span></router-link
  >
</template>
