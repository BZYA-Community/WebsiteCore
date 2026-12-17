<!-- iOS inset-grouped list. Children: <SListRow>. -->
<template>
  <section class="s-list-group">
    <h2 v-if="title" class="s-list-title">{{ title }}</h2>
    <div class="s-list"><slot /></div>
    <p v-if="footer || $slots.footer" class="s-list-foot"><slot name="footer">{{ footer }}</slot></p>
  </section>
</template>
<script setup lang="ts">
withDefaults(defineProps<{ title?: string; footer?: string }>(), { title: '', footer: '' });
</script>
<style>
.s-list-group { min-width: 0; } .s-list-title { margin: 0 0 10px; font: var(--text-title-3); } .s-list { border-top: 1px solid var(--label); } .s-list-foot { margin: 10px 0 0; color: var(--label-3); font: var(--text-footnote); }
</style>
