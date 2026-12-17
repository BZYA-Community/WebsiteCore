<!-- A short, editable list of text values. -->
<template>
  <div class="s-dynamic">
    <div v-for="(_, index) in list" :key="index" class="row"><SInput :value="list[index]" :placeholder="placeholder" :aria-label="`${placeholder} ${index + 1}`" :disabled="disabled" @update:value="(v) => update(index, v)" /><SButton icon variant="plain" tone="danger" :disabled="disabled || list.length <= min" :aria-label="t('common.delete')" @click="emit('update:value', list.filter((_, i) => i !== index))"><i-ph-minus-circle /></SButton></div>
    <SButton v-if="list.length < max" variant="tinted" size="sm" :disabled="disabled" @click="emit('update:value', [...list, ''])"><template #icon><i-ph-plus-bold /></template>{{ addLabel || t('common.add') }}</SButton>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue';
import SInput from './SInput.vue';
const props = withDefaults(defineProps<{ value?: string[]; min?: number; max?: number; placeholder?: string; addLabel?: string; disabled?: boolean }>(), { value: () => [], min: 0, max: 99, placeholder: '', addLabel: '' });
const emit = defineEmits<{ 'update:value': [value: string[]] }>();
const { t } = useI18n();
const list = computed(() => props.value ?? []);
const update = (index: number, next: string) => emit('update:value', list.value.map((item, i) => (i === index ? next : item)));
</script>
<style>.s-dynamic { display: grid; gap: 8px; justify-items: start; } .s-dynamic > .row { width: 100%; }</style>
