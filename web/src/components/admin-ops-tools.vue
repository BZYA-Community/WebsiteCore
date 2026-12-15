<template>
    <n-card :title="t('opsTools.title')" size="small" class="ops-card">
        <div class="ops-row">
            <div>
                <div class="ops-name">{{ t('opsTools.cache.title') }}</div>
                <div class="ops-description">{{ t('opsTools.cache.description') }}</div>
            </div>
            <n-button secondary :loading="refreshing" :disabled="refreshing" @click="refreshCache">
                {{ t('opsTools.cache.action') }}
            </n-button>
        </div>
        <div class="ops-row">
            <div>
                <div class="ops-name">{{ t('opsTools.sql.title') }}</div>
                <div class="ops-description">
                    {{ t(sqlEnabled ? 'opsTools.sql.description' : 'opsTools.sql.disabled') }}
                </div>
            </div>
            <n-button secondary :disabled="!sqlEnabled" @click="sqlOpen = true">
                {{ t('opsTools.sql.open') }}
            </n-button>
        </div>
    </n-card>

    <n-modal
        v-model:show="sqlOpen"
        preset="card"
        :title="t('opsTools.sql.title')"
        :mask-closable="false"
        :closable="!running"
        :close-on-esc="!running"
        class="sql-dialog"
    >
        <n-space vertical :size="12">
            <n-radio-group v-model:value="mode" name="ops-sql-mode" :disabled="running">
                <n-radio-button value="read">{{ t('opsTools.sql.read') }}</n-radio-button>
                <n-radio-button value="write">{{ t('opsTools.sql.write') }}</n-radio-button>
            </n-radio-group>
            <sql-workbench-editor v-if="sqlOpen" v-model="statement" :label="t('opsTools.sql.statement')" />
            <n-space justify="end">
                <n-popconfirm v-if="mode === 'write'" @positive-click="execute('write')">
                    <template #trigger>
                        <n-button type="warning" :loading="running" :disabled="!statement.trim() || running">
                            {{ t('opsTools.sql.execute') }}
                        </n-button>
                    </template>
                    {{ t('opsTools.sql.confirm') }}
                </n-popconfirm>
                <n-button
                    v-else
                    type="primary"
                    :loading="running"
                    :disabled="!statement.trim() || running"
                    @click="execute('read')"
                >
                    {{ t('opsTools.sql.execute') }}
                </n-button>
            </n-space>
            <n-alert v-if="failure" type="error" role="alert">
                {{ failure }}
            </n-alert>
            <template v-if="result">
                <div role="status" class="ops-description">
                    {{ t('opsTools.sql.result', { returned: result.rows.length, affected: result.rows_affected }) }}
                    <span v-if="result.truncated">{{ t('opsTools.sql.truncated') }}</span>
                </div>
                <div v-if="result.columns.length" class="sql-table" tabindex="0">
                    <n-table size="small" :single-line="false">
                        <thead>
                            <tr>
                                <th v-for="(column, index) in result.columns" :key="index" scope="col">
                                    {{ column }}
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr v-for="(row, index) in result.rows" :key="index">
                                <td v-for="(cell, column) in row" :key="column">
                                    <i v-if="cell === null">NULL</i>
                                    <span v-else>{{ cell }}</span>
                                </td>
                            </tr>
                        </tbody>
                    </n-table>
                </div>
            </template>
        </n-space>
    </n-modal>
</template>

<script setup lang="ts">
import { defineAsyncComponent, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useMessage } from 'naive-ui';
import { request } from '@/utils/request';

const SqlWorkbenchEditor = defineAsyncComponent(() => import('./sql-workbench-editor.vue'));
const { t } = useI18n();
const message = useMessage();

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

onMounted(async () => {
    try {
        const status = await request<never, { sql_enabled: boolean }>({ url: '/v1/admin/ops' });
        sqlEnabled.value = status.sql_enabled;
    } catch {
        // The request wrapper displays the error.
    }
});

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

<style scoped>
.ops-card {
    margin-block-end: 16px;
}

.ops-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding-block: 10px;
}

.ops-row + .ops-row {
    border-block-start: 1px solid var(--n-border-color);
}

.ops-name {
    font-weight: 600;
}

.ops-description {
    opacity: 0.8;
    font-size: 0.9em;
}

.sql-dialog {
    width: min(840px, calc(100vw - 28px));
}

.sql-table {
    max-height: 260px;
    overflow: auto;
}

.sql-table td {
    min-width: 5rem;
    max-width: 32rem;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
}
</style>
