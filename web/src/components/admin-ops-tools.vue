<template>
    <div class="ops">
        <h2 class="ops-title lift"><span>{{ t('opsTools.title') }}</span></h2>
        <div class="ops-rows">
            <div class="ops-row">
                <div class="ops-text">
                    <h3>{{ t('opsTools.cache.title') }}</h3>
                    <p>{{ t('opsTools.cache.description') }}</p>
                </div>
                <SButton size="lg" :loading="refreshing" @click="askRefreshCache">{{ t('opsTools.cache.action') }}</SButton>
            </div>
            <div class="ops-row">
                <div class="ops-text">
                    <h3>{{ t('opsTools.sql.title') }}</h3>
                    <p>{{ t(sqlEnabled ? 'opsTools.sql.description' : 'opsTools.sql.disabled') }}</p>
                </div>
                <SButton size="lg" variant="prominent" :disabled="!sqlEnabled" @click="sqlOpen = true">{{ t('opsTools.sql.open') }}</SButton>
            </div>
        </div>
    </div>

    <SSheet v-model:show="sqlOpen" :title="t('opsTools.sql.title')" :width="1120" :closable="!running" :mask-closable="false">
        <div class="stack">
            <div class="row between wrap">
                <SSegmented :value="mode" :options="modes" :disabled="running" :label="t('opsTools.sql.modeLabel')" @update:value="mode = $event as SQLMode" />
                <span v-if="mode === 'read'" class="footnote ops-keys">{{ t('opsTools.sql.hint') }}</span>
            </div>
            <Transition name="expand"><div v-if="mode === 'write'"><div><SNotice tone="orange">{{ t('opsTools.sql.writeWarning') }}</SNotice></div></div></Transition>
            <sql-workbench-editor
                v-if="sqlOpen" v-model="statement" :label="t('opsTools.sql.statement')"
                @keydown.capture.ctrl.enter.stop.prevent="mode === 'read' && execute('read')"
                @keydown.capture.meta.enter.stop.prevent="mode === 'read' && execute('read')"
            />
            <SNotice v-if="failure" tone="red">{{ failure }}</SNotice>
            <template v-if="result">
                <p role="status" class="ops-status">
                    {{ t('opsTools.sql.result', { returned: result.rows.length, affected: result.rows_affected }) }}
                    <span v-if="result.truncated">{{ t('opsTools.sql.truncated') }}</span>
                </p>
                <div v-if="result.columns.length" class="ops-result" tabindex="0" role="region" :aria-label="t('opsTools.sql.title')">
                    <table>
                        <thead><tr><th v-for="(column, index) in result.columns" :key="index" scope="col">{{ column }}</th></tr></thead>
                        <tbody>
                            <tr v-for="(row, index) in result.rows" :key="index">
                                <td v-for="(cell, column) in row" :key="column"><i v-if="cell === null" :aria-label="t('opsTools.sql.null')">NULL</i><template v-else>{{ cell }}</template></td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </template>
        </div>
        <template #footer>
            <SConfirm v-if="mode === 'write'" :positive-text="t('opsTools.sql.execute')" @positive-click="execute('write')">
                <template #trigger><SButton variant="prominent" tone="danger" :loading="running" :disabled="!statement.trim()">{{ t('opsTools.sql.execute') }}</SButton></template>
                {{ t('opsTools.sql.confirm') }}
            </SConfirm>
            <SButton v-else variant="prominent" :loading="running" :disabled="!statement.trim()" @click="execute('read')">{{ t('opsTools.sql.execute') }}</SButton>
        </template>
    </SSheet>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useDialog, useMessage } from '@/ui';
import { request } from '@/utils/request';

const SqlWorkbenchEditor = defineAsyncComponent(() => import('./sql-workbench-editor.vue'));
const { t } = useI18n();
const message = useMessage();
const dialog = useDialog();

type SQLMode = 'read' | 'write';
type SQLInput = { mode: SQLMode; statement: string; confirmed: boolean };
type SQLResult = { columns: string[]; rows: Array<Array<string | null>>; rows_affected: number; truncated: boolean };
type SQLFailure = { error: string; sqlstate?: string; position?: number };

const sqlEnabled = ref(false);
const refreshing = ref(false);
const sqlOpen = ref(false);
const mode = ref<SQLMode>('read');
const statement = ref('');
const running = ref(false);
const result = ref<SQLResult>();
const failure = ref('');
const modes = computed(() => [
    { value: 'read', label: t('opsTools.sql.read') },
    { value: 'write', label: t('opsTools.sql.write') },
]);

onMounted(async () => {
    try {
        const status = await request<never, { sql_enabled: boolean }>({ url: '/v1/admin/ops' });
        sqlEnabled.value = status.sql_enabled;
    } catch {
        // The request wrapper displays the error.
    }
});

function askRefreshCache() {
    dialog.warning({
        title: t('opsTools.cache.action'),
        content: t('opsTools.cache.confirm'),
        positiveText: t('opsTools.cache.action'),
        negativeText: t('common.cancel'),
        danger: false,
        onPositiveClick: () => { void refreshCache(); },
    });
}

async function refreshCache() {
    if (refreshing.value) return;
    refreshing.value = true;
    try {
        const status = await request<never, { keys_removed: number; ok: boolean }>({
            url: '/v1/admin/ops/cache/refresh',
            method: 'POST',
        });
        if (status.ok) message.success(t('opsTools.cache.success', { count: status.keys_removed }));
        else message.warning(t('opsTools.cache.partial', { count: status.keys_removed }));
    } catch {
        // The request wrapper displays the error.
    } finally {
        refreshing.value = false;
    }
}

async function execute(commandMode: SQLMode) {
    if (!statement.value.trim() || running.value) return;
    running.value = true;
    failure.value = '';
    result.value = undefined;
    try {
        const response = await request<SQLInput, SQLResult | SQLFailure>({
            url: '/v1/admin/ops/sql',
            method: 'POST',
            data: { mode: commandMode, statement: statement.value, confirmed: commandMode === 'write' },
        });
        if ('error' in response) {
            const reason = ['statement', 'role', 'columns', 'parameters', 'timeout', 'postgres'].includes(response.error)
                ? response.error
                : 'unavailable';
            failure.value = t(`opsTools.sql.errors.${reason}`, {
                code: response.sqlstate ?? '',
                position: response.position ?? 0,
            });
        } else {
            result.value = response;
        }
    } catch {
        failure.value = t('opsTools.sql.errors.unavailable');
    } finally {
        running.value = false;
    }
}
</script>

<style>
.ops-title { padding-bottom: 18px; border-bottom: 1px solid var(--label); margin: 12px 0 0; font: var(--text-title-1); letter-spacing: -0.035em; }
.ops-row { display: flex; align-items: center; gap: clamp(24px, 4vw, 72px); padding: 36px 0; border-bottom: 1px solid var(--line); } .ops-row .s-btn { flex: none; }
.ops-text { flex: 1; min-width: 0; } .ops-text h3 { font: 750 clamp(1.5rem, 1.2rem + 1vw, 2.125rem) / 1.2 var(--font-display); letter-spacing: -0.03em; } .ops-text p { max-width: 34em; margin-top: 8px; color: var(--label-2); font: var(--text-body); }
.ops-status { font: 600 1.0625rem / 1.5 var(--font); }
.ops-result { max-height: min(380px, 40dvh); overflow: auto; border-top: 1px solid var(--label); border-bottom: 1px solid var(--line); }
.ops-result table { min-width: 100%; font: 0.875rem / 1.5 var(--font-mono); } .ops-result th { position: sticky; top: 0; padding: 12px 28px 12px 0; background: var(--surface); box-shadow: 0 1px var(--line-strong); text-align: start; white-space: nowrap; font-weight: 700; }
.ops-result td { min-width: 5rem; max-width: 32rem; padding: 10px 28px 10px 0; border-top: 1px solid var(--line); vertical-align: top; white-space: pre-wrap; overflow-wrap: anywhere; } .ops-result tbody tr:hover { background: var(--accent); } .ops-result td i { color: var(--label-3); font-style: normal; } .ops-result tr:hover td i { color: var(--label); }
@media (max-width: 700px) { .ops-row { flex-direction: column; align-items: flex-start; gap: 18px; padding: 26px 0; } .ops-title { margin-top: 0; } }
@media (pointer: coarse) { .ops-keys { display: none; } }
</style>
