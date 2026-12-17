<template>
    <SPage class="aset" :title="t('adminSettings.title')">
        <template #heading>
            <div class="aset-head">
                <h1 class="lift"><span>{{ t('adminSettings.title') }}</span></h1>
                <SSearch v-if="panes.length" v-model:value="query" :placeholder="t('adminSettings.search.placeholder')" />
            </div>
        </template>

        <div v-if="loading && !schemaItems.length" class="aset-layout" aria-busy="true">
            <div class="aset-nav aset-nav-ghost"><SSkeleton v-for="n in 6" :key="n" :width="`${58 - (n % 3) * 9}%`" :height="22" /></div>
            <div class="aset-main"><div v-for="n in 7" :key="n" class="aset-row is-short" :style="{ '--i': n }"><div class="aset-ghost"><SSkeleton width="38%" :height="20" /><SSkeleton width="62%" :height="14" /></div><SSkeleton :width="n % 3 ? 52 : 200" :height="30" /></div></div>
        </div>

        <template v-else>
            <SEmpty v-if="loadFailed || (!schemaItems.length && !panes.length)" class="aset-fail" :title="t(loadFailed ? 'adminSettings.loadFailed' : 'adminSettings.empty')" :description="t(loadFailed ? 'adminSettings.loadFailedHint' : 'adminSettings.emptyHint')">
                <template #action><SButton variant="prominent" :loading="loading" @click="loadSettings">{{ t('common.retry') }}</SButton></template>
            </SEmpty>

            <div v-if="panes.length" class="aset-layout">
                <nav ref="navEl" class="aset-nav" :aria-label="t('adminSettings.nav.label')">
                    <button v-for="(pane, index) in panes" :key="pane.value" type="button" class="aset-nav-item" :class="{ 'is-extra': pane.extra, 'is-first-extra': pane.extra && !panes[index - 1]?.extra }" :aria-current="!searchText && pane.value === activePane ? 'page' : undefined" @click="openPane(pane.value)">
                        <span>{{ pane.label }}</span><sup v-if="pane.changes" class="num" :aria-label="t('adminSettings.bar.changes', { count: pane.changes })">{{ pane.changes }}</sup>
                    </button>
                    <span class="aset-nav-line" :style="navLine" aria-hidden="true" />
                </nav>
                <div class="aset-tabs">
                    <SSegmented :value="searchText ? '' : activePane" :options="paneTabs" :label="t('adminSettings.nav.label')" @update:value="openPane" />
                </div>

                <div class="aset-main">
                    <SNotice v-if="hasPendingRestart && activePane !== PANE_PENDING && !searchText" tone="orange" class="aset-notice">
                        {{ t('adminSettings.alert.pendingRestart', { count: pendingItems.length }) }}
                        <template #action><SButton v-if="pendingItems.length" size="sm" variant="gray" @click="openPane(PANE_PENDING)">{{ t('adminSettings.alert.review') }}</SButton></template>
                    </SNotice>

                    <div v-if="storeUser.userInfo.is_operator" v-show="!searchText && activePane === PANE_OPS"><admin-ops-tools /></div>

                    <Transition name="aset-pane" mode="out-in">
                        <div :key="searchText ? 'search' : activePane" class="aset-sections">
                            <h2 class="sr-only">{{ searchText ? t('common.search') : activePaneLabel }}</h2>
                            <p v-if="searchText && visibleCount" class="aset-count" role="status">{{ t('adminSettings.search.result', { count: visibleCount }) }}</p>
                            <SEmpty v-if="searchText && !visibleCount" :title="t('adminSettings.search.empty', { query: query.trim() })" :description="t('adminSettings.search.emptyHint')">
                                <template #action><SButton variant="prominent" @click="query = ''">{{ t('adminSettings.search.clear') }}</SButton></template>
                            </SEmpty>
                            <SNotice v-if="!searchText && activePane === PANE_INACTIVE" tone="neutral" class="aset-notice">{{ t('adminSettings.hint.inactivePane') }}</SNotice>

                            <section v-for="section in visibleSections" :key="section.id" class="aset-section" :aria-labelledby="`section-${section.id}`">
                                <header class="aset-section-head">
                                    <h3 :id="`section-${section.id}`" class="lift"><span>{{ section.label }}</span></h3>
                                    <span v-if="showGroupName" class="aset-group">{{ section.group }}</span>
                                    <STag v-if="section.key === 'sms_aliyun'" :tone="section.items[0]?.schema.active ? 'accent' : 'neutral'">{{ section.items[0]?.schema.active ? t('adminSettings.tag.smsConfigured') : t('adminSettings.tag.inactive') }}</STag>
                                    <STag v-else-if="section.inactive">{{ t('adminSettings.tag.inactive') }}</STag>
                                    <span v-if="section.mode" class="aset-mode">{{ applyModeLabel(section.mode as SchemaItem['apply_mode']) }}</span>
                                </header>

                                <div class="aset-rows">
                                    <div v-for="(entry, index) in section.items" :id="`setting-${entry.schema.key}`" :key="entry.schema.key" class="aset-row" :style="{ '--i': index }" :class="{ 'is-dirty': changedKeys.has(entry.schema.key), 'is-short': entry.schema.type === 'bool' || !isEditable(entry.schema), 'is-long': isEditable(entry.schema) && !entry.schema.secret && (entry.schema.type === 'string_list' || useTextarea(entry.schema)) }" role="group" :aria-labelledby="`label-${entry.schema.key}`">
                                        <div class="aset-text">
                                            <div class="aset-label">
                                                <span :id="`label-${entry.schema.key}`">{{ settingLabel(entry.schema) }}</span>
                                                <button type="button" class="aset-info" :aria-label="t('adminSettings.label.details', { label: settingLabel(entry.schema) })" :aria-expanded="expanded.has(entry.schema.key)" @click="toggleDetails(entry.schema.key)"><i-ph-info-fill v-if="expanded.has(entry.schema.key)" /><i-ph-info v-else /></button>
                                                <STag v-if="entry.value?.pending_restart" tone="orange">{{ t('adminSettings.tag.pendingRestart') }}</STag>
                                                <STag v-if="!section.mode && isEditable(entry.schema)">{{ applyModeLabel(entry.schema.apply_mode) }}</STag>
                                                <STag v-if="entry.value?.source === 'override'" tone="accent">{{ sourceLabel(entry.value?.source) }}</STag>
                                                <STag v-if="entry.schema.secret" :tone="(entry.value?.configured ?? entry.schema.bootstrap_configured) ? 'accent' : 'neutral'"><template #icon><i-ph-key-fill /></template>{{ t('adminSettings.tag.secret') }}<template v-if="isEditable(entry.schema)"> · {{ currentStatusText(entry) }}</template></STag>
                                            </div>
                                            <p class="aset-desc">{{ settingDescription(entry.schema) }}</p>
                                        </div>

                                        <div class="aset-control">
                                            <span v-if="!isEditable(entry.schema)" class="aset-fixed"><i-ph-lock-simple-fill aria-hidden="true" /><span class="sr-only">{{ t('adminSettings.tag.readonly') }}</span><span>{{ currentStatusText(entry) }}</span></span>
                                            <SInput v-else-if="entry.schema.secret" v-model:value="secretDraftValues[entry.schema.key]" type="password" autocomplete="new-password" :aria-labelledby="`label-${entry.schema.key}`" :disabled="saving" :placeholder="t('adminSettings.placeholder.secretInput')" />
                                            <SSwitch v-else-if="entry.schema.type === 'bool'" :value="!!draftValues[entry.schema.key]" :aria-labelledby="`label-${entry.schema.key}`" :disabled="saving" @update:value="draftValues[entry.schema.key] = $event" />
                                            <STagInput v-else-if="entry.schema.type === 'string_list'" :value="(draftValues[entry.schema.key] as string[])" :aria-labelledby="`label-${entry.schema.key}`" :disabled="saving" :placeholder="t('adminSettings.placeholder.listInput')" @update:value="draftValues[entry.schema.key] = $event" />
                                            <SSelect v-else-if="hasOptions(entry.schema)" v-model:value="draftValues[entry.schema.key]" :options="settingOptions(entry.schema)" :aria-labelledby="`label-${entry.schema.key}`" :disabled="saving" />
                                            <SNumber v-else-if="entry.schema.type === 'int' || entry.schema.type === 'float'" :value="(draftValues[entry.schema.key] as number | null)" :precision="entry.schema.type === 'float' ? 4 : 0" :step="entry.schema.type === 'float' ? 0.01 : 1" :aria-labelledby="`label-${entry.schema.key}`" :aria-invalid="hasInvalidNumber(entry.schema) || undefined" :disabled="saving" @update:value="draftValues[entry.schema.key] = $event" />
                                            <SInput v-else :value="(draftValues[entry.schema.key] as string)" :type="useTextarea(entry.schema) ? 'textarea' : 'text'" :autosize="useTextarea(entry.schema) ? { minRows: 3, maxRows: 6 } : undefined" :aria-labelledby="`label-${entry.schema.key}`" :disabled="saving" :placeholder="t('adminSettings.placeholder.inputValue')" @update:value="draftValues[entry.schema.key] = $event" />
                                        </div>

                                        <p v-if="rowHint(entry)" class="aset-hint" :class="{ 'is-error': hasInvalidNumber(entry.schema) }">{{ rowHint(entry) }}<template v-if="showEffectiveValue(entry)"> {{ t('adminSettings.label.currentEffective') }}: {{ formatValue(entry.value?.effective_value, entry.schema) }}</template></p>

                                        <Transition name="expand">
                                            <div v-if="expanded.has(entry.schema.key)" class="aset-more"><div>
                                                <dl>
                                                    <div><dt>{{ t('adminSettings.label.key') }}</dt><dd><code>{{ entry.schema.key }}</code></dd></div>
                                                    <div><dt>{{ t('adminSettings.label.mode') }}</dt><dd>{{ applyModeLabel(entry.schema.apply_mode) }}</dd></div>
                                                    <div><dt>{{ t('adminSettings.label.source') }}</dt><dd>{{ sourceLabel(entry.value?.source) }}</dd></div>
                                                    <div><dt>{{ t('adminSettings.label.currentStatus') }}</dt><dd>{{ currentStatusText(entry) }}</dd></div>
                                                    <div><dt>{{ t('adminSettings.label.bootstrapBaseline') }}</dt><dd>{{ bootstrapStatusText(entry.schema) }}</dd></div>
                                                    <div v-if="showEffectiveValue(entry)"><dt>{{ t('adminSettings.label.currentEffective') }}</dt><dd>{{ formatValue(entry.value?.effective_value, entry.schema) }}</dd></div>
                                                </dl>
                                                <p>{{ editorHintText(entry) }}</p>
                                            </div></div>
                                        </Transition>
                                    </div>
                                </div>
                                <p v-if="section.key === 'sms_aliyun' && !section.items[0]?.schema.active" class="aset-foot">{{ t('adminSettings.hint.smsInactive') }}</p>
                            </section>
                        </div>
                    </Transition>
                </div>
            </div>

            <admin-float-bar :show="changedSchemas.length > 0" :label="t('adminSettings.bar.region')">
                <SPopover side="top" align="start" width="min(440px, calc(100vw - 32px))">
                    <template #trigger>
                        <button type="button" class="abar-text aset-bar-text" :aria-label="t('adminSettings.bar.review')">
                            <span role="status">{{ t('adminSettings.bar.changes', { count: changedSchemas.length }) }}<i-ph-caret-up-bold aria-hidden="true" /></span>
                            <small v-if="restartChangeCount">{{ t('adminSettings.bar.restart', { count: restartChangeCount }) }}</small>
                        </button>
                    </template>
                    <template #default="{ close }">
                        <ul class="aset-changes">
                            <li v-for="schema in changedSchemas" :key="schema.key">
                                <button type="button" @click="close(); revealSetting(schema.key)"><b>{{ settingLabel(schema) }}</b><small>{{ changePreview(schema) }}</small></button>
                                <SButton icon size="sm" variant="plain" tone="neutral" :disabled="saving" :aria-label="t('adminSettings.bar.revertOne', { label: settingLabel(schema) })" @click="revertSetting(schema)"><i-ph-arrow-counter-clockwise-bold /></SButton>
                            </li>
                        </ul>
                    </template>
                </SPopover>
                <SButton variant="plain" tone="neutral" :disabled="saving" @click="handleReset">{{ t('adminSettings.action.resetUnsaved') }}</SButton>
                <SButton variant="prominent" :loading="saving" :disabled="loading" @click="handleSave">{{ t('adminSettings.action.saveConfig') }}</SButton>
            </admin-float-bar>
        </template>
    </SPage>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { onBeforeRouteLeave, useRoute, useRouter } from "vue-router";
import { getSiteProfile } from "@/api/site";
import { useStoreProfile } from "@/store/profile";
import { useStoreUser } from "@/store/user";
import AdminOpsTools from "@/components/admin-ops-tools.vue";
import { useDialog } from "@/ui";
import { Api } from "@/utils/request";
import { useI18n } from 'vue-i18n';
const { t, te } = useI18n();
const route = useRoute();
const router = useRouter();
const dialog = useDialog();

type SettingPrimitive = string | number | boolean | string[] | null;
type SchemaItem = Api.Admin.NetReq.SettingsSchemaItem;
type ValueItem = Api.Admin.NetReq.SettingsValueItem;
type ViewItem = {
    schema: SchemaItem;
    value?: ValueItem;
};
type GroupedSection = {
    key: string;
    label: string;
    items: ViewItem[];
};
type GroupedDomain = {
    key: string;
    label: string;
    sections: GroupedSection[];
    itemCount: number;
};

const groupLabelMap = computed<Record<string, string>>(() => ({
    web: t('adminSettings.group.web'),
    app: t('adminSettings.group.app'),
    search: t('adminSettings.group.search'),
    storage: t('adminSettings.group.storage'),
    notifications: t('adminSettings.group.notifications'),
    payments: t('adminSettings.group.payments'),
    audit: t('adminSettings.group.audit'),
}));

const sectionLabelMap = computed<Record<string, string>>(() => ({
    profile: t('adminSettings.section.profile'),
    github_oauth: t('adminSettings.section.githubOAuth'),
    general: t('adminSettings.section.general'),
    limits: t('adminSettings.section.limits'),
    bridge: t('adminSettings.section.bridge'),
    meili: t('adminSettings.section.meili'),
    zinc: t('adminSettings.section.zinc'),
    common: t('adminSettings.section.common'),
    local_oss: t('adminSettings.section.localOss'),
    minio: t('adminSettings.section.minio'),
    s3: t('adminSettings.section.s3'),
    alioss: t('adminSettings.section.alioss'),
    cos: t('adminSettings.section.cos'),
    huawei_obs: t('adminSettings.section.huaweiObs'),
    sms_aliyun: t('adminSettings.section.smsAliyun'),
    alipay: t('adminSettings.section.alipay'),
}));

const storeProfile = useStoreProfile();
const storeUser = useStoreUser();

const loading = ref(false);
const loadFailed = ref(false);
const saving = ref(false);
const hasPendingRestart = ref(false);
const schemaItems = ref<SchemaItem[]>([]);
const valueItems = ref<ValueItem[]>([]);
const draftValues = reactive<Record<string, SettingPrimitive>>({});
const initialDraftValues = reactive<Record<string, SettingPrimitive>>({});
const secretDraftValues = reactive<Record<string, string>>({});

const valueMap = computed(() => {
    const map: Record<string, ValueItem> = {};
    for (const item of valueItems.value) {
        map[item.key] = item;
    }
    return map;
});

const activeDomains = computed(() => buildDomains(true));
const inactiveDomains = computed(() => buildDomains(false));
const inactiveItemCount = computed(() => {
    return inactiveDomains.value.reduce((count, domain) => count + domain.itemCount, 0);
});

const showInMainForm = (schema: SchemaItem) => schema.active || schema.section === "sms_aliyun";

const buildDomains = (active: boolean): GroupedDomain[] => {
    const domains: GroupedDomain[] = [];
    const domainMap: Record<string, GroupedDomain> = {};

    for (const schema of schemaItems.value) {
        if (showInMainForm(schema) !== active) {
            continue;
        }

        if (!domainMap[schema.group]) {
            domainMap[schema.group] = {
                key: schema.group,
                label: groupLabel(schema.group),
                sections: [],
                itemCount: 0,
            };
            domains.push(domainMap[schema.group]);
        }

        const domain = domainMap[schema.group];
        let section = domain.sections.find((item) => item.key === schema.section);
        if (!section) {
            section = {
                key: schema.section,
                label: sectionLabel(schema.section),
                items: [],
            };
            domain.sections.push(section);
        }

        section.items.push({
            schema,
            value: valueMap.value[schema.key],
        });
        domain.itemCount++;
    }

    return domains;
};

const replaceRecord = <T>(target: Record<string, T>, next: Record<string, T>) => {
    for (const key of Object.keys(target)) {
        delete target[key];
    }
    for (const [key, value] of Object.entries(next)) {
        target[key] = value;
    }
};

const prettifyKey = (value: string) => {
    return value
        .split("_")
        .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
        .join(" ");
};

const groupLabel = (group: string) => {
    return groupLabelMap.value[group] ?? prettifyKey(group);
};

const sectionLabel = (section: string) => {
    return sectionLabelMap.value[section] ?? prettifyKey(section);
};

// The server names settings in one language; known keys get a localized label.
const settingLabel = (schema: SchemaItem) => {
    const key = `adminSettings.field.${schema.key}.label`;
    return te(key) ? t(key) : schema.label;
};

const settingDescription = (schema: SchemaItem) => {
    const key = `adminSettings.field.${schema.key}.desc`;
    return te(key) ? t(key) : schema.description;
};

const isEditable = (schema: SchemaItem) => {
    return showInMainForm(schema) && !schema.readonly && schema.apply_mode !== "bootstrap_only";
};

const hasOptions = (schema: SchemaItem) => {
    return !!schema.options && schema.options.length > 0;
};

const settingOptions = (schema: SchemaItem) => {
    return (schema.options ?? []).map((option) => {
        const key = `adminSettings.option.${option.value}`;
        return { label: te(key) ? t(key) : option.label, value: option.value as string | number };
    });
};

const sourceLabel = (source?: string) => {
    return source === "override" ? t('adminSettings.source.override') : t('adminSettings.source.bootstrap');
};

const applyModeLabel = (applyMode: SchemaItem["apply_mode"]) => {
    switch (applyMode) {
        case "live":
            return t('adminSettings.mode.live');
        case "restart_required":
            return t('adminSettings.mode.restartRequired');
        case "bootstrap_only":
            return t('adminSettings.mode.bootstrapOnly');
        default:
            return applyMode;
    }
};

const fallbackValueForType = (schema: SchemaItem): SettingPrimitive => {
    switch (schema.type) {
        case "bool":
            return false;
        case "int":
        case "float":
            return null;
        case "string_list":
            return [];
        default:
            return "";
    }
};

const normalizeDraftValue = (
    schema: SchemaItem,
    value: SettingPrimitive
): SettingPrimitive => {
    if (value === undefined) {
        return fallbackValueForType(schema);
    }

    switch (schema.type) {
        case "bool":
            return Boolean(value);
        case "int":
        case "float":
            if (value === null || value === "") {
                return null;
            }
            return typeof value === "number" ? value : Number(value);
        case "string_list":
            return Array.isArray(value)
                ? value.filter((item): item is string => typeof item === "string")
                : [];
        default:
            return typeof value === "string" ? value : String(value ?? "");
    }
};

const extractDraftValue = (schema: SchemaItem): SettingPrimitive => {
    const current = valueMap.value[schema.key];
    if (schema.secret) {
        return fallbackValueForType(schema);
    }
    if (current?.value !== undefined) {
        return normalizeDraftValue(schema, current.value as SettingPrimitive);
    }
    if (current?.effective_value !== undefined) {
        return normalizeDraftValue(schema, current.effective_value as SettingPrimitive);
    }
    if (schema.bootstrap_value !== undefined) {
        return normalizeDraftValue(schema, schema.bootstrap_value as SettingPrimitive);
    }
    return fallbackValueForType(schema);
};

const rebuildDraftState = () => {
    const nextDrafts: Record<string, SettingPrimitive> = {};
    const nextInitialDrafts: Record<string, SettingPrimitive> = {};
    const nextSecretDrafts: Record<string, string> = {};

    for (const schema of schemaItems.value) {
        if (schema.secret) {
            nextSecretDrafts[schema.key] = "";
            continue;
        }

        const draftValue = extractDraftValue(schema);
        nextDrafts[schema.key] = draftValue;
        nextInitialDrafts[schema.key] = draftValue;
    }

    replaceRecord(draftValues, nextDrafts);
    replaceRecord(initialDraftValues, nextInitialDrafts);
    replaceRecord(secretDraftValues, nextSecretDrafts);
};

const formatValue = (value: unknown, schema?: SchemaItem) => {
    if (value === null || value === undefined) {
        return t('adminSettings.value.notSet');
    }
    if (typeof value === "boolean") {
        return value ? t('adminSettings.value.enabled') : t('adminSettings.value.disabled');
    }
    if (typeof value === "number") {
        if (schema?.type === "float") {
            return `${value}`;
        }
        return `${value}`;
    }
    if (Array.isArray(value)) {
        return value.length > 0 ? value.join(", ") : t('adminSettings.value.notSet');
    }
    const option = schema && settingOptions(schema).find((item) => item.value === value);
    if (option) {
        return option.label;
    }
    const text = String(value).trim();
    return text.length > 0 ? text : t('adminSettings.value.notSet');
};

const configuredText = (configured?: boolean) => {
    return configured ? t('adminSettings.status.configured') : t('adminSettings.status.notConfigured');
};

const currentConfiguredValue = (entry: ViewItem) => {
    if (entry.value?.value !== undefined) {
        return entry.value.value;
    }
    if (entry.value?.effective_value !== undefined) {
        return entry.value.effective_value;
    }
    if (entry.schema.bootstrap_value !== undefined) {
        return entry.schema.bootstrap_value;
    }
    return null;
};

const currentStatusText = (entry: ViewItem) => {
    if (entry.schema.secret) {
        return configuredText(
            entry.value?.configured ?? entry.schema.bootstrap_configured
        );
    }
    return formatValue(currentConfiguredValue(entry), entry.schema);
};

const bootstrapStatusText = (schema: SchemaItem) => {
    if (schema.secret) {
        return configuredText(schema.bootstrap_configured);
    }
    return formatValue(schema.bootstrap_value, schema);
};

const showEffectiveValue = (entry: ViewItem) => {
    return (
        !entry.schema.secret &&
        entry.value?.pending_restart &&
        entry.value.effective_value !== undefined &&
        entry.value.value !== undefined &&
        entry.value.effective_value !== entry.value.value
    );
};

const useTextarea = (schema: SchemaItem) => {
    return schema.key.includes("private_key");
};

const editorHintText = (entry: ViewItem) => {
    if (!entry.schema.active) {
        if (entry.schema.section === "sms_aliyun") {
            return entry.value?.pending_restart
                ? t('adminSettings.hint.pendingRestart')
                : t('adminSettings.hint.smsInactive');
        }
        return t('adminSettings.hint.inactiveItem');
    }
    if (entry.schema.secret) {
        if (!isEditable(entry.schema)) {
            return t('adminSettings.hint.secretReadonly');
        }
        return t('adminSettings.hint.secretEditable');
    }
    if (entry.schema.apply_mode === "bootstrap_only" || entry.schema.readonly) {
        return t('adminSettings.hint.bootstrapOnly');
    }
    if (entry.value?.pending_restart) {
        return t('adminSettings.hint.pendingRestart');
    }
    if (entry.schema.apply_mode === "restart_required") {
        return t('adminSettings.hint.restartRequired');
    }
    return t('adminSettings.hint.live');
};

const refreshPublicSiteProfile = async (updatedKeys: string[]) => {
    if (!updatedKeys.some((key) => key.startsWith("web_profile."))) {
        return;
    }

    try {
        const profile = await getSiteProfile();
        storeProfile.updateSiteProfile(profile);
    } catch (_err) {
        // do nothing
    }
};

const loadSettings = async () => {
    loading.value = true;
    loadFailed.value = false;
    try {
        const [schemaResp, valuesResp] = await Promise.all([
            Api.v1.admin.get.settings.schema(),
            Api.v1.admin.get.settings.values(),
        ]);
        schemaItems.value = schemaResp.items;
        valueItems.value = valuesResp.items;
        hasPendingRestart.value = valuesResp.has_pending_restart;
        rebuildDraftState();
    } catch (_err) {
        loadFailed.value = true;
    } finally {
        loading.value = false;
    }
};

// The pending change for one setting, or null when its draft matches what is saved.
const changedItem = (schema: SchemaItem): Api.Admin.NetParams.SettingValueInput | null => {
    if (!isEditable(schema)) {
        return null;
    }

    // Secrets are never echoed back: an empty field keeps the stored value.
    if (schema.secret) {
        const secretValue = (secretDraftValues[schema.key] ?? "").trim();
        return secretValue.length > 0 ? { key: schema.key, value: secretValue } : null;
    }

    const nextValue = normalizeDraftValue(schema, draftValues[schema.key]);
    const initialValue = normalizeDraftValue(schema, initialDraftValues[schema.key]);

    if (schema.type === "string") {
        const nextText = String(nextValue ?? "").trim();
        const initialText = String(initialValue ?? "").trim();
        return nextText !== initialText ? { key: schema.key, value: nextText } : null;
    }

    if (schema.type === "string_list") {
        const nextList = Array.isArray(nextValue) ? nextValue : [];
        const initialList = Array.isArray(initialValue) ? initialValue : [];
        return JSON.stringify(nextList) !== JSON.stringify(initialList)
            ? { key: schema.key, value: nextList }
            : null;
    }

    return nextValue !== initialValue
        ? { key: schema.key, value: nextValue as string | number | boolean | string[] }
        : null;
};

const hasInvalidNumber = (schema: SchemaItem) => {
    if (!isEditable(schema) || schema.secret || (schema.type !== "int" && schema.type !== "float")) {
        return false;
    }
    const value = normalizeDraftValue(schema, draftValues[schema.key]);
    return value === null || Number.isNaN(value);
};

const collectChangedItems = (): Api.Admin.NetParams.SettingValueInput[] | null => {
    normalizeDependentDrafts();

    const items: Api.Admin.NetParams.SettingValueInput[] = [];

    for (const schema of schemaItems.value) {
        if (hasInvalidNumber(schema)) {
            window.$message.warning(t('adminSettings.msg.invalidNumber', { label: settingLabel(schema) }));
            void revealSetting(schema.key);
            return null;
        }
        const item = changedItem(schema);
        if (item) {
            items.push(item);
        }
    }

    return items;
};

const numericDraftValue = (key: string): number | null => {
    const schema = schemaItems.value.find((item) => item.key === key);
    if (!schema) {
        return null;
    }
    const value = normalizeDraftValue(schema, draftValues[key]);
    if (typeof value !== "number" || Number.isNaN(value)) {
        return null;
    }
    return value;
};

const setNumericDraftIfPresent = (key: string, nextValue: number) => {
    if (!(key in draftValues)) {
        return;
    }
    draftValues[key] = nextValue;
};

const normalizeDependentDrafts = () => {
    const maxTweetLength = numericDraftValue("web_profile.default_tweet_max_length");
    if (maxTweetLength !== null) {
        const webEllipsis = numericDraftValue("web_profile.tweet_web_ellipsis_size");
        const mobileEllipsis = numericDraftValue("web_profile.tweet_mobile_ellipsis_size");
        if (webEllipsis !== null && webEllipsis > maxTweetLength) {
            setNumericDraftIfPresent("web_profile.tweet_web_ellipsis_size", maxTweetLength);
        }
        if (mobileEllipsis !== null && mobileEllipsis > maxTweetLength) {
            setNumericDraftIfPresent("web_profile.tweet_mobile_ellipsis_size", maxTweetLength);
        }
    }

    const maxPageSize = numericDraftValue("app.max_page_size");
    const defaultPageSize = numericDraftValue("app.default_page_size");
    if (maxPageSize !== null && defaultPageSize !== null && defaultPageSize > maxPageSize) {
        setNumericDraftIfPresent("app.default_page_size", maxPageSize);
    }
};

const handleReset = () => {
    rebuildDraftState();
    window.$message.info(t('adminSettings.msg.reverted'));
};

const revertSetting = (schema: SchemaItem) => {
    if (schema.secret) {
        secretDraftValues[schema.key] = "";
    } else {
        draftValues[schema.key] = initialDraftValues[schema.key];
    }
};

const handleSave = async () => {
    if (saving.value || loading.value) {
        return;
    }

    const items = collectChangedItems();
    if (!items) {
        return;
    }
    if (items.length === 0) {
        window.$message.info(t('adminSettings.msg.noChanges'));
        return;
    }

    saving.value = true;
    try {
        const resp = await Api.v1.admin.post.settings.save({ items });
        valueItems.value = resp.items;
        hasPendingRestart.value = resp.has_pending_restart;
        rebuildDraftState();
        await refreshPublicSiteProfile(resp.updated_keys);
        window.$message.success(t('adminSettings.msg.saveSuccess', { count: resp.updated_keys.length }));
    } catch (_err) {
        // do nothing
    } finally {
        saving.value = false;
    }
};

/* ---------- what is on screen ---------- */
type VisibleSection = GroupedSection & { id: string; group: string; mode: string; inactive: boolean };
const PANE_PENDING = "pending-restart";
const PANE_INACTIVE = "inactive";
const PANE_OPS = "ops";

const query = ref("");
const searchText = computed(() => query.value.trim().toLowerCase());
const expanded = reactive(new Set<string>());
const changedSchemas = computed(() => schemaItems.value.filter((schema) => changedItem(schema) !== null));
const changedKeys = computed(() => new Set(changedSchemas.value.map((schema) => schema.key)));
const restartChangeCount = computed(() => changedSchemas.value.filter((schema) => schema.apply_mode === "restart_required").length);
const pendingItems = computed(() => valueItems.value.filter((item) => item.pending_restart));

const panes = computed(() => {
    const changesIn = (domain: GroupedDomain) => domain.sections.reduce((count, section) =>
        count + section.items.filter((item) => changedKeys.value.has(item.schema.key)).length, 0);
    return [
        ...activeDomains.value.map((domain) => ({ value: domain.key, label: domain.label, changes: changesIn(domain), extra: false })),
        ...(hasPendingRestart.value && pendingItems.value.length ? [{ value: PANE_PENDING, label: t('adminSettings.nav.pending'), changes: 0, extra: true }] : []),
        ...(inactiveItemCount.value ? [{ value: PANE_INACTIVE, label: t('adminSettings.inactiveTitle'), changes: 0, extra: true }] : []),
        ...(storeUser.userInfo.is_operator ? [{ value: PANE_OPS, label: t('adminSettings.nav.ops'), changes: 0, extra: true }] : []),
    ];
});
const paneTabs = computed(() => panes.value.map((pane) => ({ value: pane.value, label: pane.label, count: pane.changes || undefined })));
const activePane = computed(() => {
    const wanted = String(route.query.group ?? "");
    return panes.value.some((pane) => pane.value === wanted) ? wanted : panes.value[0]?.value ?? "";
});
const activePaneLabel = computed(() => panes.value.find((pane) => pane.value === activePane.value)?.label ?? "");

// One line marks the open group and travels to the next.
const navEl = ref<HTMLElement | null>(null);
const navLine = ref<Record<string, string>>({ opacity: "0" });
let navSized: ResizeObserver | undefined;
const placeNavLine = () => {
    const word = navEl.value?.querySelector<HTMLElement>("[aria-current] > span");
    const item = word?.parentElement;
    navLine.value = word && item
        ? { opacity: "1", width: `${word.offsetWidth}px`, transform: `translateY(${item.offsetTop + item.offsetHeight - 7}px)` }
        : { ...navLine.value, opacity: "0" };
};
watch(navEl, (next) => {
    navSized?.disconnect();
    if (next) {
        navSized = new ResizeObserver(placeNavLine);
        navSized.observe(next);
    }
});
watch([activePane, searchText, panes], placeNavLine, { flush: "post" });

const openPane = async (pane: string | number) => {
    query.value = "";
    await router.replace({ query: { ...route.query, group: String(pane) } });
    window.scrollTo({ top: 0 });
};

const toVisible = (domain: GroupedDomain, inactive: boolean): VisibleSection[] => domain.sections.map((section) => {
    // One shared mode is stated once in the header instead of on every row.
    const modes = new Set(section.items.filter((item) => isEditable(item.schema)).map((item) => item.schema.apply_mode));
    return { ...section, id: `${inactive ? "off-" : ""}${domain.key}-${section.key}`, group: domain.label, inactive, mode: modes.size === 1 ? [...modes][0] : "" };
});
const allSections = computed(() => [
    ...activeDomains.value.flatMap((domain) => toVisible(domain, false)),
    ...inactiveDomains.value.flatMap((domain) => toVisible(domain, true)),
]);
const keepItems = (keep: (entry: ViewItem, section: VisibleSection) => boolean) => allSections.value
    .map((section) => ({ ...section, items: section.items.filter((entry) => keep(entry, section)) }))
    .filter((section) => section.items.length > 0);

const showGroupName = computed(() => !!searchText.value || [PANE_PENDING, PANE_INACTIVE].includes(activePane.value));
const visibleSections = computed(() => {
    if (searchText.value) {
        return keepItems(({ schema }, section) => [settingLabel(schema), settingDescription(schema), schema.label, schema.key, section.label, section.group]
            .some((text) => text.toLowerCase().includes(searchText.value)));
    }
    if (activePane.value === PANE_PENDING) {
        return keepItems((entry) => !!entry.value?.pending_restart);
    }
    if (activePane.value === PANE_INACTIVE) {
        return inactiveDomains.value.flatMap((domain) => toVisible(domain, true));
    }
    return activeDomains.value.filter((domain) => domain.key === activePane.value).flatMap((domain) => toVisible(domain, false));
});
const visibleCount = computed(() => visibleSections.value.reduce((count, section) => count + section.items.length, 0));

const toggleDetails = (key: string) => {
    if (!expanded.delete(key)) {
        expanded.add(key);
    }
};

const rowHint = (entry: ViewItem) => {
    if (hasInvalidNumber(entry.schema)) {
        return t('adminSettings.hint.numberRequired');
    }
    const limit = dependentLimits.value[entry.schema.key];
    if (limit !== undefined) {
        return t('adminSettings.hint.clamp', { limit });
    }
    return entry.value?.pending_restart ? t('adminSettings.hint.pendingRestart') : "";
};

// normalizeDependentDrafts() lowers these on save; say so before it happens.
const dependentLimits = computed(() => {
    const limits: Record<string, number> = {};
    for (const [key, limitKey] of [
        ["web_profile.tweet_web_ellipsis_size", "web_profile.default_tweet_max_length"],
        ["web_profile.tweet_mobile_ellipsis_size", "web_profile.default_tweet_max_length"],
        ["app.default_page_size", "app.max_page_size"],
    ]) {
        const value = numericDraftValue(key);
        const limit = numericDraftValue(limitKey);
        if (value !== null && limit !== null && value > limit) {
            limits[key] = limit;
        }
    }
    return limits;
});

const revealSetting = async (key: string) => {
    const domain = activeDomains.value.find((item) => item.sections.some((section) => section.items.some((entry) => entry.schema.key === key)));
    if (domain) {
        await openPane(domain.key);
    }
    // The previous pane fades out before this row exists.
    let row: HTMLElement | null = null;
    for (let frame = 0; frame < 40 && !row; frame++) {
        await new Promise((resolve) => requestAnimationFrame(resolve));
        row = document.getElementById(`setting-${key}`);
    }
    row?.scrollIntoView({ block: "center" });
    row?.querySelector<HTMLElement>("input, textarea, .s-select, .s-switch")?.focus({ preventScroll: true });
};

const changePreview = (schema: SchemaItem) => schema.secret
    ? t('adminSettings.bar.secretChanged')
    : `${formatValue(initialDraftValues[schema.key], schema)} → ${formatValue(draftValues[schema.key], schema)}`;

/* ---------- unsaved work is never lost silently ---------- */
onBeforeRouteLeave(() => {
    if (changedSchemas.value.length === 0) {
        return true;
    }
    return new Promise<boolean>((resolve) => {
        dialog.warning({
            title: t('adminSettings.leave.title'),
            content: t('adminSettings.leave.content', { count: changedSchemas.value.length }),
            positiveText: t('adminSettings.leave.discard'),
            negativeText: t('adminSettings.leave.stay'),
            onPositiveClick: () => resolve(true),
            onNegativeClick: () => resolve(false),
        });
    });
});
const warnBeforeUnload = (event: BeforeUnloadEvent) => {
    if (changedSchemas.value.length > 0) {
        event.preventDefault();
    }
};
const saveShortcut = (event: KeyboardEvent) => {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "s") {
        event.preventDefault();
        // Number fields commit on change, so leave the field first.
        (document.activeElement as HTMLElement | null)?.blur();
        void nextTick(handleSave);
    }
};
watch(pendingItems, (items) => {
    if (!items.length && route.query.group === PANE_PENDING) {
        void openPane(activeDomains.value[0]?.key ?? "");
    }
});

onMounted(async () => {
    window.addEventListener("beforeunload", warnBeforeUnload);
    window.addEventListener("keydown", saveShortcut);
    await loadSettings();
});
onBeforeUnmount(() => {
    navSized?.disconnect();
    window.removeEventListener("beforeunload", warnBeforeUnload);
    window.removeEventListener("keydown", saveShortcut);
});
</script>

<style>
.aset { --side: clamp(216px, 31.5%, 372px); --gap: clamp(32px, 4vw, 64px); }
/* Title and search share a baseline; the search line starts on the form's left edge. */
.aset-head { display: flex; flex-wrap: wrap; align-items: flex-end; gap: 12px var(--gap); padding: clamp(36px, 6vw, 88px) 0 clamp(36px, 4.4vw, 68px); } .aset-head h1 { min-width: var(--side); font: var(--text-large-title); } .aset-head .s-search { flex: 1 1 420px; width: auto; }
.aset-head .s-input { min-height: 68px; border-color: var(--label); font: 600 clamp(1.25rem, 1rem + 0.9vw, 1.75rem) / 1.3 var(--font-display); letter-spacing: -0.02em; } .aset-head .s-input input { height: auto; } .aset-head .s-input-fix { color: var(--label); font-size: 1em; } .aset-head .s-input-btn { width: 44px; height: 44px; margin-right: -10px; font-size: 22px; }
.aset-layout { display: grid; grid-template-columns: var(--side) minmax(0, 1fr); align-items: start; align-content: start; gap: var(--gap); min-height: 70vh; }

.aset-nav { position: sticky; top: calc(var(--nav-h) + 20px); display: grid; justify-items: start; max-height: calc(var(--view-h-full) - 40px); overflow: hidden auto; scrollbar-width: none; } .aset-nav-ghost { gap: 26px; padding-top: 14px; }
.aset-nav-item { display: flex; align-items: flex-start; gap: 5px; min-height: 52px; padding: 8px 2px 12px 0; color: var(--label-3); text-align: start; font: 700 1.5rem / 1.3 var(--font-display); letter-spacing: -0.025em; transition: color 220ms ease; } .aset-nav-item sup { margin-top: 2px; font: 700 0.875rem / 1 var(--font); letter-spacing: 0; color: var(--label); }
.aset-nav-item.is-extra { min-height: 44px; font-size: 1.0625rem; font-weight: 600; letter-spacing: -0.01em; } .aset-nav-item.is-first-extra { margin-top: 22px; }
.aset-nav-item[aria-current], .aset-nav-item:hover { color: var(--label); } .aset-nav-item:focus-visible { outline-offset: -2px; }
.aset-nav-line { position: absolute; top: 0; left: 0; height: 3px; background: var(--label); transition: transform 620ms var(--tide), width 620ms var(--tide), opacity 160ms ease; pointer-events: none; }
.aset-tabs { display: none; }

.aset-main { min-width: 0; } .aset-main > .aset-notice, .aset-sections > .aset-notice { margin-bottom: 28px; }
.aset-sections { min-width: 0; } .aset-section + .aset-section { margin-top: clamp(56px, 6vw, 96px); } .aset-count { margin-bottom: 28px; color: var(--label-2); font: var(--text-body); }
/* The heading stays under the navigation while its settings pass by. */
.aset-section-head { position: sticky; z-index: 3; top: var(--nav-h); display: flex; align-items: baseline; gap: 14px; padding: 12px 0 18px; border-bottom: 1px solid var(--label); background: var(--surface); } .aset-section-head h3 { min-width: 0; font: var(--text-title-1); letter-spacing: -0.035em; } .aset-group { color: var(--label-2); font: var(--text-body); }
.aset-mode { margin-left: auto; flex: none; color: var(--label-2); font: var(--text-callout); }

/* An edited setting is under water until it is saved. */
.aset-row { position: relative; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 340px); align-items: center; gap: 0 clamp(24px, 4vw, 72px); min-height: 104px; margin: 0 -20px; padding: 24px 20px; scroll-margin: 180px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 620ms var(--ease-out); }
.aset-row.is-dirty { background-size: 100% 100%; } .aset-row.is-dirty:has(+ .is-dirty) { box-shadow: 0 1px var(--accent); } .aset-row.is-dirty :is(.aset-desc, .aset-hint, .aset-info, .aset-fixed, .aset-more dt, .aset-more p) { color: var(--label); } .aset-row.is-dirty .s-tag { background: rgb(255 255 255 / 0.62); color: var(--label); } .aset-row.is-dirty :is(.s-input, .s-select, .s-number, .s-taginput) { border-color: var(--label); } .aset-row.is-dirty .s-switch.is-on { background: var(--label); }
.aset-row + .aset-row::before { content: ''; position: absolute; top: 0; right: 20px; left: 20px; height: 1px; background: var(--line); transform-origin: 0 50%; animation: s-draw 900ms var(--tide) both; animation-delay: calc(min(var(--i, 0), 9) * 55ms); } .aset-row.is-dirty::before, .aset-row.is-dirty + .aset-row::before { background: transparent !important; } .aset-row.is-dirty + .aset-row.is-dirty::before { background: var(--label) !important; opacity: 0.28; }
.aset-row.is-short { grid-template-columns: minmax(0, 1fr) minmax(0, max-content); } .aset-row.is-long { grid-template-columns: minmax(0, 1fr); } .aset-row.is-long .aset-control { margin-top: 14px; justify-items: stretch; }
.aset-label { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; font: 650 1.1875rem / 1.4 var(--font); letter-spacing: -0.015em; } .aset-label .s-tag { letter-spacing: 0; }
.aset-info { position: relative; display: grid; place-items: center; width: 26px; height: 26px; margin: -2px 0 -2px -4px; border-radius: 50%; color: var(--label-3); font-size: 18px; } .aset-info::after { content: ''; position: absolute; inset: -9px; } .aset-info:hover, .aset-info[aria-expanded='true'] { color: var(--label); }
.aset-desc { max-width: 38em; margin-top: 5px; color: var(--label-3); font: var(--text-callout); text-wrap: pretty; }
.aset-control { display: grid; justify-items: end; min-width: 0; } .aset-control .s-number { width: 204px; } .aset-control .s-number input { font: 700 1.375rem / 1 var(--font-display); letter-spacing: -0.02em; font-variant-numeric: tabular-nums; } .aset-control .s-number button { color: var(--label); } .aset-control .s-number input[aria-invalid] { box-shadow: inset 0 -2px 0 var(--red); } .aset-control .s-select { font: 600 1.0625rem / 1.4 var(--font); }
.aset-fixed { display: flex; align-items: baseline; justify-content: flex-end; gap: 8px; max-width: 360px; color: var(--label-2); font: 600 1.0625rem / 1.45 var(--font); text-align: end; } .aset-fixed svg { flex: none; align-self: center; color: var(--label-3); font-size: 14px; }
.aset-hint { grid-column: 1 / -1; margin-top: 12px; color: var(--orange); font: 500 0.9375rem / 1.45 var(--font); } .aset-hint.is-error, .aset-row.is-dirty .aset-hint.is-error { color: #9d1616; }
.aset-more { grid-column: 1 / -1; display: grid; } .aset-more dl { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px 28px; padding-top: 24px; } .aset-more dt { color: var(--label-3); font: var(--text-footnote); } .aset-more dd { margin-top: 2px; font: 600 0.9375rem / 1.5 var(--font); } .aset-more code { font: 0.875rem / 1.5 var(--font-mono); } .aset-more p { margin-top: 18px; color: var(--label-2); font: var(--text-callout); }
.aset-foot { margin-top: 16px; color: var(--label-3); font: var(--text-callout); } .aset-ghost { display: grid; gap: 10px; } .aset-ghost + .s-skeleton { justify-self: end; }

.aset-bar-text { min-height: 52px; } .aset-bar-text span { display: inline-flex; align-items: center; gap: 10px; } .aset-bar-text svg { font-size: 0.6em; transition: rotate 460ms var(--ease-out); } .aset-bar-text[data-state='open'] svg { rotate: 180deg; } .aset-bar-text small { display: block; margin-top: 2px; color: var(--accent); font: 500 0.875rem / 1.4 var(--font); letter-spacing: 0; }
.aset-changes { max-height: min(400px, 50dvh); margin: -16px; overflow: auto; } .aset-changes li { display: flex; align-items: center; gap: 4px; padding-right: 12px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 320ms var(--ease-out); } .aset-changes li + li { border-top: 1px solid var(--line); } .aset-changes li:hover { background-size: 100% 100%; } .aset-changes li > button:first-child { flex: 1; min-width: 0; padding: 14px 8px 14px 20px; text-align: start; } .aset-changes li > button:first-child:focus-visible { outline-offset: -2px; } .aset-changes b { display: block; font: 600 1rem / 1.4 var(--font); } .aset-changes small { display: block; color: var(--label-2); font: var(--text-subhead); }
.aset-pane-leave-active { transition: opacity 90ms ease; } .aset-pane-leave-to { opacity: 0; }

@media (max-width: 960px) {
  .aset-head h1 { min-width: 0; flex-basis: 100%; } .aset-head { padding-bottom: 20px; } .aset-layout { grid-template-columns: minmax(0, 1fr); gap: 28px; } .aset-nav:not(.aset-nav-ghost) { display: none; } .aset-nav-ghost { position: static; display: none; }
  .aset-tabs { position: sticky; z-index: 5; top: var(--nav-h); display: block; margin: 0 calc(var(--gutter) * -1); padding: var(--safe-t) var(--gutter) 0; border-bottom: 1px solid var(--line); background: var(--surface); } .aset-tabs .s-seg { display: flex; max-width: none; margin: 0 calc(var(--gutter) * -1); padding: 0 var(--gutter); } .aset-tabs .s-seg button { font-size: 1.0625rem; } .aset-section-head { position: static; padding-top: 0; }
}
@media (max-width: 700px) {
  .aset-head { padding-top: calc(28px + var(--safe-t)); } .aset-head .s-search { flex-basis: 100%; } .aset-head .s-input { min-height: 56px; }
  .aset-row { min-height: 88px; padding-block: 20px; } .aset-row:not(.is-short) { grid-template-columns: minmax(0, 1fr); } .aset-row:not(.is-short) .aset-control { margin-top: 12px; justify-items: stretch; } .aset-row.is-short { gap: 0 20px; } .aset-fixed { max-width: 40vw; }
  .aset-control .s-number { width: 100%; } .aset-label { font-size: 1.0625rem; } .aset-more dl { grid-template-columns: 1fr 1fr; } .aset-section-head { flex-wrap: wrap; gap: 4px 12px; }
  .aset-bar-text { font-size: 1.125rem; } .aset-bar-text small { font-size: 0.8125rem; }
}
</style>
