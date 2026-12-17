<!-- Small "are you sure" popover. #trigger = the button; default slot = question. -->
<template>
  <SPopover ref="pop" :width="280" side="top">
    <template #trigger><slot name="trigger" /></template>
    <div class="s-confirm"><p><slot /></p><div class="row end"><SButton size="sm" variant="gray" @click="emit('negative-click'); pop?.close()">{{ negativeText || t('common.cancel') }}</SButton><SButton size="sm" variant="prominent" :tone="danger ? 'danger' : 'accent'" @click="emit('positive-click'); pop?.close()">{{ positiveText || t('common.confirm') }}</SButton></div></div>
  </SPopover>
</template>
<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import SButton from './SButton.vue';
import SPopover from './SPopover.vue';
withDefaults(defineProps<{ positiveText?: string; negativeText?: string; danger?: boolean }>(), { positiveText: '', negativeText: '', danger: true });
const emit = defineEmits<{ 'positive-click': []; 'negative-click': [] }>();
const { t } = useI18n();
const pop = ref<InstanceType<typeof SPopover> | null>(null);
</script>
<style>.s-confirm { display: grid; gap: 14px; }</style>
