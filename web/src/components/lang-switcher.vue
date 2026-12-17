<template>
  <SMenu :title="t('sidebar.language')" :options="options" @select="(key) => setLocale(key as SupportedLocale)"><SButton icon variant="gray" tone="neutral" :aria-label="t('sidebar.language')"><i-ph-translate-bold /></SButton></SMenu>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { localeOptions, setLocale, type SupportedLocale } from '@/locales';
const { t, locale } = useI18n();
const options = computed(() => localeOptions.map((item) => ({ key: item.value, label: item.label, checked: item.value === locale.value })));
</script>
