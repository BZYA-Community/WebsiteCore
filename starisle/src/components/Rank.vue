<script setup lang="ts">
import { tier, tierIndex } from '../data/points';
import { localize } from '../store';
</script>
<template>
  <span class="points-rank" :style="{ color: tier.color }"
    ><Icon name="medal-fill" />Lv.{{ tierIndex + 1 }} {{ localize(tier.name) }}</span
  >
</template>
<style>
.points-rank {
  font-size: 12px;
  line-height: 1.55;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  white-space: nowrap;
  vertical-align: middle;
}
.points-rank .icon {
  font-size: 15px;
}
</style>
