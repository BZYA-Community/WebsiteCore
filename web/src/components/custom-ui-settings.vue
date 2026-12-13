<template>
    <div class="custom-ui-settings">
        <section class="official-example" :aria-label="t('customUI.officialName')">
            <div class="official-preview" aria-hidden="true">
                <span class="preview-sheet">
                    <span class="preview-mark" />
                    <span class="preview-rules" />
                </span>
            </div>
            <div class="official-summary">
                <h3>{{ t('customUI.officialName') }}</h3>
                <p>{{ t('customUI.officialDescription') }}</p>
            </div>
            <div class="custom-ui-actions official-actions">
                <n-button size="small" secondary type="primary" :disabled="saving || store.loading" @click="loadExample">
                    {{ t('customUI.loadExample') }}
                </n-button>
                <n-button size="small" quaternary @click="copyExample">
                    {{ t('customUI.copyExample') }}
                </n-button>
                <n-button size="small" quaternary tag="a" :href="exampleDownload" download="paper-appearance.json">
                    {{ t('customUI.downloadExample') }}
                </n-button>
            </div>
        </section>
        <div class="custom-ui-actions">
            <n-button secondary @click="copyPrompt">{{ t('customUI.copyPrompt') }}</n-button>
            <n-button quaternary @click="showGuide = !showGuide" :aria-expanded="showGuide">{{ t('customUI.guide') }}</n-button>
        </div>
        <section v-if="showGuide" class="custom-ui-guide">
            <p>{{ t('customUI.schemaVersion') }}</p>
            <p>{{ t('customUI.schemaFields') }}</p>
            <pre>{{ example }}</pre>
        </section>
        <div>
            <label class="file-label" for="custom-ui-file">{{ t('customUI.upload') }}</label>
            <input id="custom-ui-file" type="file" accept=".json,application/json" @change="readFile" />
        </div>
        <n-input ref="editor" v-model:value="source" type="textarea" class="config-editor" :autosize="{ minRows: 5, maxRows: 13 }"
            :placeholder="t('customUI.paste')" :input-props="{ 'aria-label': t('customUI.paste'), spellcheck: false }" />
        <n-alert v-if="invalid" type="error">{{ t('customUI.invalid') }}</n-alert>
        <n-checkbox v-model:checked="shared">{{ t('customUI.share') }}</n-checkbox>
        <div class="custom-ui-actions">
            <n-button type="primary" :loading="saving" :disabled="store.loading || !source.trim()" @click="apply">
                {{ t('customUI.apply') }}
            </n-button>
            <n-button :disabled="saving || store.loading || !store.preference.config" @click="reset">
                {{ t('customUI.reset') }}
            </n-button>
        </div>
    </div>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue';
import { useMessage, type InputInst } from 'naive-ui';
import { useI18n } from 'vue-i18n';
import copy from 'copy-to-clipboard';
import { customUIFileLimit, customUIFromJSON, type CustomUIConfig } from '@/api/custom-ui';
import exampleSource from '@/assets/ui-examples/paper-appearance.json?raw';
import exampleDownload from '@/assets/ui-examples/paper-appearance.json?url';
import { useStoreCustomUI } from '@/store/customUI';

const { t } = useI18n();
const message = useMessage();
const store = useStoreCustomUI();
const showGuide = ref(false);
const source = ref('');
const editor = ref<InputInst>();
const shared = ref(false);
const invalid = ref(false);
const saving = ref(false);
const example = exampleSource.trim();

watch(() => store.preference, (value) => {
    source.value = value.config ? JSON.stringify(value.config, null, 2) : '';
    shared.value = value.shared;
}, { immediate: true });
watch(source, () => { invalid.value = false; });

function loadExample() {
    source.value = example;
    invalid.value = false;
    void nextTick(() => editor.value?.focus());
}

function copyExample() {
    if (copy(example)) message.success(t('customUI.copied'));
}

function copyPrompt() {
    if (copy(`${t('customUI.prompt')}\n${t('customUI.schemaFields')}\n\n${example}`)) message.success(t('customUI.copied'));
}

async function readFile(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    try {
        if (file.size > customUIFileLimit) throw new Error('File too large');
        const text = await file.text();
        customUIFromJSON(text);
        source.value = text;
        invalid.value = false;
    } catch { invalid.value = true; }
}

async function persist(config: CustomUIConfig | null) {
    if (saving.value) return;
    saving.value = true;
    try {
        await store.save({ config, shared: Boolean(config && shared.value) });
        message.success(t('common.operationSuccess'));
    } catch { /* The API client reports errors. */ }
    finally { saving.value = false; }
}

function apply() {
    try { void persist(customUIFromJSON(source.value)); }
    catch { invalid.value = true; }
}

function reset() { void persist(null); }
</script>

<style scoped>
.custom-ui-settings { display: grid; gap: 14px; }
.custom-ui-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.official-example {
    align-items: center;
    background: var(--n-color);
    border: 1px solid var(--n-border-color);
    border-radius: 8px;
    display: grid;
    gap: 12px;
    grid-template-columns: 80px minmax(0, 1fr);
    padding: 12px;
}
.official-preview {
    align-items: center;
    aspect-ratio: 10 / 9;
    background: #26231f;
    border: 1px solid #756249;
    border-radius: 5px;
    display: grid;
    justify-items: center;
}
.preview-sheet {
    background: #fff9ed;
    border: 1px solid #b09366;
    display: grid;
    gap: 5px;
    padding: 7px 6px;
    width: 37px;
}
.preview-mark {
    border: 1px solid #89663f;
    height: 7px;
    justify-self: center;
    transform: rotate(45deg);
    width: 7px;
}
.preview-rules {
    background: repeating-linear-gradient(to bottom, #c6ad88 0 1px, transparent 1px 4px);
    height: 13px;
}
.official-summary h3 { font-size: 1rem; font-weight: 600; margin: 0 0 4px; }
.official-summary p { font-size: 0.86rem; line-height: 1.55; margin: 0; }
.official-actions { grid-column: 1 / -1; }
.config-editor :deep(textarea) { font-family: ui-monospace, Consolas, monospace; }
.file-label { display: block; margin-bottom: 6px; }
.custom-ui-guide { border: 1px solid var(--n-border-color, currentColor); border-radius: 8px; padding: 12px; }
.custom-ui-guide p:first-child { margin-top: 0; }
.custom-ui-guide pre { margin: 0; overflow: auto; }
</style>
