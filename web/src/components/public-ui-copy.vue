<template>
    <n-button v-if="config" size="small" quaternary type="primary" @click="copyConfig">
        {{ t('customUI.copyFromProfile') }}
    </n-button>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useMessage } from 'naive-ui';
import copy from 'copy-to-clipboard';
import { getSharedCustomUI, type CustomUIConfig } from '@/api/custom-ui';

const props = defineProps<{ username: string }>();
const { t } = useI18n();
const message = useMessage();
const config = ref<CustomUIConfig | null>(null);

watch(() => props.username, async (username, _, onCleanup) => {
    config.value = null;
    if (!username) return;
    let cancelled = false;
    onCleanup(() => { cancelled = true; });
    try {
        const value = await getSharedCustomUI(username);
        if (!cancelled && value.shared) config.value = value.config;
    } catch { /* A failed lookup leaves the optional action hidden. */ }
}, { immediate: true });

function copyConfig() {
    if (config.value && copy(JSON.stringify(config.value, null, 2))) message.success(t('customUI.copied'));
}
</script>
