<!-- A number whose digits roll when it changes. -->
<template><span class="s-count num"><Transition :name="up ? 'roll-up' : 'roll-down'" mode="out-in"><span :key="value">{{ prettyQuoteNum(value) }}</span></Transition></span></template>
<script setup lang="ts">
import { ref, watch } from 'vue';
import { prettyQuoteNum } from '@/utils/count';
const props = defineProps<{ value: number }>();
const up = ref(true);
watch(() => props.value, (next, last) => { up.value = next >= last; }, { flush: 'sync' });
</script>
<style>.s-count { display: inline-grid; overflow: hidden; line-height: 1.4; } .roll-up-enter-active, .roll-down-enter-active { transition: transform 320ms var(--spring), opacity 160ms ease; } .roll-up-leave-active, .roll-down-leave-active { transition: transform 110ms ease-in, opacity 110ms ease; } .roll-up-enter-from, .roll-down-leave-to { opacity: 0; transform: translateY(80%); } .roll-up-leave-to, .roll-down-enter-from { opacity: 0; transform: translateY(-80%); }</style>
