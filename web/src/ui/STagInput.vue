<!-- Free-form tags: type and press Enter. -->
<template>
  <div class="s-taginput" @click="field?.focus()">
    <STag v-for="(tag, index) in list" :key="tag" tone="accent" large :closable="!disabled" :close-label="`${t('common.delete')} ${tag}`" @close="emit('update:value', list.filter((_, i) => i !== index))">{{ tag }}</STag>
    <input v-if="!max || list.length < max" ref="field" v-model="draft" :placeholder="list.length ? '' : placeholder" :disabled="disabled" v-bind="$attrs" @keydown.enter.prevent="add" @blur="add" @keydown.delete="draft || disabled || emit('update:value', list.slice(0, -1))">
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import STag from './STag.vue';
defineOptions({ inheritAttrs: false });
const props = withDefaults(defineProps<{ value?: string[]; max?: number; placeholder?: string; disabled?: boolean }>(), { value: () => [], max: 0, placeholder: '' });
const emit = defineEmits<{ 'update:value': [value: string[]] }>();
const { t } = useI18n();
const field = ref<HTMLInputElement | null>(null);
const draft = ref('');
const list = computed(() => props.value ?? []);
function add() { const tag = draft.value.trim(); draft.value = ''; if (tag && !list.value.includes(tag)) emit('update:value', [...list.value, tag]); }
</script>
<style>
.s-taginput { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; min-height: var(--control-lg); padding: 8px 0; border-bottom: 1px solid var(--line-strong); cursor: text; } .s-taginput:focus-within { border-color: var(--label); } .s-taginput input { flex: 1; min-width: 90px; height: 30px; border: 0; outline: 0; background: none; font: var(--text-callout); }
</style>
