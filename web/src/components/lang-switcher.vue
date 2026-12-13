<template>
    <n-button
        ref="trigger"
        quaternary
        circle
        :size="size"
        :aria-label="t('sidebar.language')"
        :title="t('sidebar.language')"
        aria-haspopup="dialog"
        :aria-expanded="showDialog"
        @click="showDialog = true"
    >
        <template #icon>
            <n-icon :size="iconSize">
                <language-outline />
            </n-icon>
        </template>
    </n-button>
    <n-modal
        v-model:show="showDialog"
        preset="card"
        class="language-dialog"
        style="width: min(320px, calc(100vw - 32px))"
        :title="t('sidebar.language')"
        :aria-label="t('sidebar.language')"
        :closable="false"
        @after-leave="restoreFocus"
    >
        <div class="language-options">
            <n-button
                v-for="opt in localeOptions"
                :key="opt.value"
                secondary
                block
                :lang="opt.value"
                :aria-pressed="locale === opt.value"
                :type="locale === opt.value ? 'primary' : 'default'"
                @click="handleSetLocale(opt.value)"
            >
                {{ opt.label }}
            </n-button>
        </div>
        <template #footer>
            <div class="language-dialog-actions">
                <n-button quaternary @click="showDialog = false">{{ t('common.cancel') }}</n-button>
            </div>
        </template>
    </n-modal>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import type { ButtonInst } from 'naive-ui';
import { LanguageOutline } from '@vicons/ionicons5';
import { localeOptions, setLocale, type SupportedLocale } from '@/locales';

withDefaults(
    defineProps<{
        size?: 'tiny' | 'small' | 'medium' | 'large';
        iconSize?: number;
    }>(),
    {
        size: 'tiny',
        iconSize: undefined,
    },
);

const { t, locale } = useI18n();
const showDialog = ref(false);
const trigger = ref<ButtonInst | null>(null);

function handleSetLocale(loc: SupportedLocale) {
    setLocale(loc);
    showDialog.value = false;
}

function restoreFocus() {
    trigger.value?.focus();
}
</script>

<style scoped>
.language-options {
    display: grid;
    gap: 8px;
}

.language-dialog-actions {
    display: flex;
    justify-content: flex-end;
}
</style>
