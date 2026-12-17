<template>
  <section class="idg">
    <div class="idg-head">
      <p>{{ t('identity.help') }}</p>
      <SButton variant="prominent" size="lg" @click="editGroup()"><template #icon><i-ph-plus-bold /></template>{{ t('identity.create') }}</SButton>
    </div>

    <ul v-if="groups.length" class="idg-list">
      <li v-for="group in groups" :key="group.id" class="idg-row" :class="{ 'is-open': canManageGroup(group) }">
        <div class="idg-name"><button type="button" :disabled="!canManageGroup(group)" @click="editGroup(group)">{{ group.name }}</button><span v-if="group.builtin">{{ t('identity.builtin') }}</span></div>
        <div class="idg-main">
          <p v-if="groupDescription(group)" class="idg-desc">{{ groupDescription(group) }}</p>
          <p class="idg-perms clamp-2">{{ group.permissions.map((key) => permissionName(key, key)).join(' · ') }}</p>
          <p v-if="!canManageGroup(group)" class="idg-locked"><i-ph-lock-simple-fill />{{ t('identity.cannotManage') }}</p>
        </div>
        <p class="idg-count num">{{ t('identity.permissionCount', { count: group.permissions.length }) }}</p>
        <div class="idg-actions">
          <SButton v-if="!group.builtin" icon variant="plain" tone="danger" :disabled="!canManageGroup(group)" :aria-label="`${t('common.delete')} ${group.name}`" @click="askRemoveGroup(group)"><i-ph-trash /></SButton>
          <SButton :disabled="!canManageGroup(group)" @click="editGroup(group)">{{ t('common.edit') }}</SButton>
        </div>
      </li>
    </ul>
    <SEmpty v-else :title="t('identity.empty')" />

    <SDisclosure :title="t('identity.logs')" @toggle="$event && loadLogs()">
      <SLoading :show="logsLoading">
        <SEmpty v-if="logsFailed && !logs.length" compact :description="t('identity.logsFailed')"><template #action><SButton size="sm" variant="tinted" @click="loadLogs">{{ t('common.retry') }}</SButton></template></SEmpty>
        <SEmpty v-else-if="!logsLoading && !logs.length" compact :description="t('identity.logsEmpty')" />
        <ul v-else class="idg-logs">
          <li v-for="{ row, diff } in logRows" :key="row.id">
            <button type="button" @click="inspectLog(row)">
              <span class="idg-log-top"><b>{{ logActions[row.action] || row.action }}</b><span>{{ logTarget(row) }}</span><span v-if="row.action === 'user.status'">{{ logValue(row, row.before) }} → {{ logValue(row, row.after) }}</span></span>
              <span v-if="diff.added.length || diff.removed.length" class="idg-log-diff">
                <STag v-for="name in diff.added.slice(0, 4)" :key="`+${name}`" tone="accent"><template #icon><i-ph-plus-bold /></template>{{ name }}</STag>
                <STag v-for="name in diff.removed.slice(0, 4)" :key="`-${name}`" tone="red"><template #icon><i-ph-minus-bold /></template>{{ name }}</STag>
                <span v-if="Math.max(diff.added.length - 4, 0) + Math.max(diff.removed.length - 4, 0)" class="footnote">+{{ Math.max(diff.added.length - 4, 0) + Math.max(diff.removed.length - 4, 0) }}</span>
              </span>
              <span class="footnote num">{{ t('identity.actor') }} #{{ row.actor_id }} · {{ formatTime(row.created_on) }}</span>
            </button>
          </li>
        </ul>
      </SLoading>
      <SPagination :page="logPage" :page-size="10" :item-count="logTotal" :disabled="logsLoading" @update:page="changeLogPage" />
    </SDisclosure>
  </section>

  <SSheet v-model:show="showLog" :title="t('identity.logDetail')" :width="520">
    <template v-if="openLog">
      <SList>
        <SListRow :title="t('identity.action')" :value="logActions[openLog.action] || openLog.action" />
        <SListRow :title="t('identity.target')" :value="logTarget(openLog)" />
        <SListRow :title="t('identity.actor')" :value="`#${openLog.actor_id}`" />
        <SListRow :title="t('adminUsers.table.time')" :value="formatTime(openLog.created_on)" />
      </SList>
      <div class="idg-compare"><div><h3>{{ t('identity.before') }}</h3><p>{{ logValue(openLog, openLog.before) }}</p></div><div><h3>{{ t('identity.after') }}</h3><p>{{ logValue(openLog, openLog.after) }}</p></div></div>
    </template>
  </SSheet>

  <SSheet v-model:show="showEditor" class="idg-editor" placement="side" :width="760" :title="draft.id ? t('identity.edit') : t('identity.create')" :closable="!saving" :mask-closable="false">
    <form id="identity-form" class="idg-form" novalidate @submit.prevent="saveGroup">
      <SField :label="t('identity.name')" required>
        <SInput v-model:value="draft.name" :aria-label="t('identity.name')" :maxlength="100" :disabled="saving" />
      </SField>
      <SField :label="t('identity.key')" :hint="t('identity.keyHint')" required>
        <SInput v-model:value="draft.key" :aria-label="t('identity.key')" :disabled="!!draft.id || saving" :maxlength="64" autocapitalize="off" spellcheck="false" />
      </SField>
      <SField :label="t('identity.description')">
        <SInput v-model:value="draft.description" :aria-label="t('identity.description')" type="textarea" :maxlength="500" :disabled="saving" />
      </SField>

      <fieldset class="idg-perm" :disabled="saving || catalogLoading">
        <legend>{{ t('identity.permissions') }}</legend>
        <p class="footnote">{{ t('identity.permissionLocked') }}</p>
        <SNotice v-if="catalogFailed" tone="red">{{ t('identity.catalogFailed') }}<template #action><SButton size="sm" @click="loadCatalog">{{ t('common.retry') }}</SButton></template></SNotice>
        <div v-else-if="catalogLoading" class="stack"><SSkeleton v-for="n in 4" :key="n" :height="96" /></div>
        <section v-for="domain in permissionDomains" v-else :key="domain.key" class="idg-domain">
          <header :style="{ '--part': pickedIn(domain.items) / domain.items.length }">
            <SCheckbox :checked="allPicked(domain.items)" :indeterminate="pickedIn(domain.items) > 0 && !allPicked(domain.items)" :disabled="saving || !grantable(domain.items).length" :label="domainLabels[domain.key]" @update:checked="toggleDomain(domain.items, $event)" />
            <span class="idg-of num">{{ t('identity.selectedOf', { count: pickedIn(domain.items), total: domain.items.length }) }}</span>
          </header>
          <div class="idg-grid">
            <SCheckbox v-for="permission in domain.items" :key="permission.key" :checked="draft.permissions.includes(permission.key)" :disabled="saving || !storeUser.hasPermission(permission.key)" @update:checked="togglePermission(permission.key, $event)">
              {{ permissionName(permission.key, permission.name) }}<STag v-if="SENSITIVE.has(permission.key)" tone="orange">{{ t('identity.sensitive') }}</STag>
            </SCheckbox>
          </div>
        </section>
      </fieldset>
    </form>
    <template #footer>
      <SNotice v-if="validationError" tone="red" class="idg-error">{{ validationError }}</SNotice>
      <SButton :disabled="saving" @click="showEditor = false">{{ t('common.cancel') }}</SButton>
      <SButton type="submit" form="identity-form" variant="prominent" :loading="saving" :disabled="catalogLoading || !catalog.length">{{ t('common.save') }}</SButton>
    </template>
  </SSheet>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useDialog } from '@/ui';
import { deleteIdentityGroup, getIdentityLogs, getPermissionCatalog, saveIdentityGroup, type IdentityGroup, type IdentityLog, type PermissionItem } from '@/api/identity';
import { formatTime } from '@/utils/formatTime';
import { useStoreUser } from '@/store/user';

defineProps<{ groups: IdentityGroup[] }>();
const emit = defineEmits<{ changed: [] }>();
const { t, te } = useI18n();
const storeUser = useStoreUser();
const dialog = useDialog();
const canManageGroup = (group: IdentityGroup) => group.permissions.every((permission) => storeUser.hasPermission(permission));
const catalog = ref<PermissionItem[]>([]);
const catalogLoading = ref(false);
const catalogFailed = ref(false);
const saving = ref(false);
const showEditor = ref(false);
const validationError = ref('');
const draft = reactive({ id: undefined as number | undefined, key: '', name: '', description: '', permissions: [] as string[] });
const permissionName = (key: string, fallback: string) => {
  const label = `identity.permission.${key.replaceAll('.', '_')}`;
  return te(label) ? t(label) : fallback;
};
const DOMAINS: Record<string, string[]> = {
  community: ['post.view', 'post.create', 'comment.create', 'community.interact'],
  content: ['content.upload', 'image_host.upload', 'column.publish', 'content.publish_unreviewed', 'content.view_private', 'content.review', 'content.manage'],
  course: ['course.catalog', 'course.view', 'course.upload', 'course.manage_own', 'course.manage'],
  message: ['message.initiate', 'message.reply', 'profile.edit'],
  admin: ['user.manage', 'identity.manage', 'site.manage', 'audit.view_all'],
};
const SENSITIVE = new Set(['content.publish_unreviewed', 'content.view_private', 'content.manage', 'course.manage', 'user.manage', 'identity.manage', 'site.manage']);
const domainLabels = computed<Record<string, string>>(() => ({
  community: t('identity.domain.community'), content: t('identity.domain.content'), course: t('identity.domain.course'),
  message: t('identity.domain.message'), admin: t('identity.domain.admin'), other: t('identity.domain.other'),
}));
// Permissions this build does not know yet still show up, under "other".
const permissionDomains = computed(() => {
  const known = new Set(Object.values(DOMAINS).flat());
  const byKey = new Map(catalog.value.map((item) => [item.key, item]));
  return [
    ...Object.entries(DOMAINS).map(([key, keys]) => ({ key, items: keys.flatMap((name) => byKey.get(name) ?? []) })),
    { key: 'other', items: catalog.value.filter((item) => !known.has(item.key)) },
  ].filter((domain) => domain.items.length);
});
const pickedIn = (items: PermissionItem[]) => items.filter((item) => draft.permissions.includes(item.key)).length;
const grantable = (items: PermissionItem[]) => items.filter((item) => storeUser.hasPermission(item.key)).map((item) => item.key);
const allPicked = (items: PermissionItem[]) => grantable(items).length > 0 && grantable(items).every((key) => draft.permissions.includes(key));
function togglePermission(key: string, on: boolean) {
  draft.permissions = on ? [...new Set([...draft.permissions, key])] : draft.permissions.filter((item) => item !== key);
}
function toggleDomain(items: PermissionItem[], on: boolean) {
  for (const key of grantable(items)) togglePermission(key, on);
}
// The server seeds the built-in groups with English descriptions.
const seededDescriptions = computed<Record<string, [string, string]>>(() => ({
  guest: ['Automatic identity for anonymous and unverified visitors.', t('identity.builtinDesc.guest')],
  member: ['Automatic identity after contact verification.', t('identity.builtinDesc.member')],
  admin: ['Community administration; publication still requires review.', t('identity.builtinDesc.admin')],
  reviewer: ['Review assigned content; no user or identity administration.', t('identity.builtinDesc.reviewer')],
}));
const groupDescription = (group: IdentityGroup) => {
  const seeded = seededDescriptions.value[group.key];
  return seeded && group.description === seeded[0] ? seeded[1] : group.description;
};

function editGroup(group?: IdentityGroup) {
  Object.assign(draft, { id: group?.id, key: group?.key || '', name: group?.name || '', description: group?.description || '', permissions: [...(group?.permissions || [])] });
  validationError.value = '';
  showEditor.value = true;
}

async function saveGroup() {
  validationError.value = '';
  if (!draft.name.trim() || !/^[a-z][a-z0-9_]{0,63}$/.test(draft.key)) {
    validationError.value = t('identity.invalidGroup');
    return;
  }
  saving.value = true;
  try {
    await saveIdentityGroup({ ...draft, name: draft.name.trim(), description: draft.description.trim() });
    showEditor.value = false;
    await storeUser.loadSession(true);
    emit('changed');
    window.$message.success(t('common.operationSuccess'));
    await loadLogs();
  } catch {
    validationError.value = t('identity.saveFailed');
  } finally {
    saving.value = false;
  }
}

function askRemoveGroup(group: IdentityGroup) {
  dialog.warning({
    title: t('identity.deleteTitle', { name: group.name }),
    content: t('identity.deleteConfirm'),
    positiveText: t('common.delete'), negativeText: t('common.cancel'),
    onPositiveClick: () => removeGroup(group),
  });
}
async function removeGroup(group: IdentityGroup) {
  try {
    await deleteIdentityGroup(group.id);
    emit('changed');
    window.$message.success(t('common.operationSuccess'));
    await loadLogs();
  } catch { /* The API displays the error and keeps the group. */ }
}

const logs = ref<IdentityLog[]>([]);
const logsLoading = ref(false);
const logsFailed = ref(false);
const openLog = ref<IdentityLog>();
const showLog = ref(false);
const logPage = ref(1);
const logTotal = ref(0);
const logActions = computed<Record<string, string>>(() => ({
  'group.save': t('identity.actions.groupSave'),
  'group.delete': t('identity.actions.groupDelete'),
  'user.groups': t('identity.actions.membership'),
  'user.status': t('identity.actions.status'),
  'user.delete': t('identity.actions.userDelete'),
  'operator.bootstrap': t('identity.actions.bootstrap'),
}));
function snapshot(value: string): string {
  try {
    const parsed = JSON.parse(value);
    if (parsed === null) return '—';
    return (Array.isArray(parsed) ? parsed : [parsed]).map((item) => {
      if (!item || typeof item !== 'object') return String(item);
      const name = item.name || item.key || '';
      const permissions = Array.isArray(item.permissions)
        ? item.permissions.filter((key: unknown) => typeof key === 'string').map((key: string) => permissionName(key, key)).join(', ')
        : '';
      return permissions ? `${name}: ${permissions}` : name;
    }).join('; ') || '—';
  } catch { return value; }
}
const logTarget = (row: IdentityLog) => row.user_id ? t('identity.logUser', { id: row.user_id }) : t('identity.logGroup', { id: row.group_id });
const logValue = (row: IdentityLog, value: string) => row.action === 'user.status' && ['1', '2'].includes(value)
  ? t(value === '1' ? 'adminUsers.statusNormal' : 'adminUsers.statusBanned') : snapshot(value);
// What the entry granted and took away, so a reader need not compare two long lists.
function logDiff(row: IdentityLog): { added: string[]; removed: string[] } {
  const names = (value: string): string[] => {
    try {
      const parsed = JSON.parse(value);
      if (row.action === 'user.groups') return (Array.isArray(parsed) ? parsed : []).map((item) => item?.name || item?.key || String(item));
      if (row.action === 'group.save') return (parsed?.permissions || []).map((key: string) => permissionName(key, key));
    } catch { /* Shown verbatim in the detail sheet. */ }
    return [];
  };
  const before = names(row.before), after = names(row.after);
  return { added: after.filter((name) => !before.includes(name)), removed: before.filter((name) => !after.includes(name)) };
}
const logRows = computed(() => logs.value.map((row) => ({ row, diff: logDiff(row) })));
function inspectLog(row: IdentityLog) { openLog.value = row; showLog.value = true; }
async function loadLogs() {
  if (!storeUser.hasPermission('identity.manage')) return;
  logsLoading.value = true;
  logsFailed.value = false;
  try {
    const response = await getIdentityLogs(logPage.value);
    logs.value = response.list || [];
    logTotal.value = response.pager?.total_rows || 0;
  } catch {
    // Preserve the last successful page; the request interceptor reports errors.
    logsFailed.value = true;
  } finally { logsLoading.value = false; }
}
function changeLogPage(page: number) { logPage.value = page; void loadLogs(); }
async function loadCatalog() {
  catalogLoading.value = true;
  catalogFailed.value = false;
  try { catalog.value = (await getPermissionCatalog()).permissions || []; }
  catch { catalogFailed.value = true; }
  finally { catalogLoading.value = false; }
}
onMounted(loadCatalog);
</script>

<style>
.idg { display: grid; grid-template-columns: minmax(0, 1fr); gap: clamp(28px, 3vw, 44px); }
.idg-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 40px; } .idg-head p { max-width: 40em; color: var(--label-2); font: var(--text-body); text-wrap: pretty; } .idg-head .s-btn { flex: none; }
.idg-list { margin: 0; border-top: 1px solid var(--label); }
.idg-row { position: relative; display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr) 120px 132px; align-items: center; gap: 12px clamp(20px, 3vw, 48px); min-height: 136px; margin: 0 -20px; padding: 24px 20px; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; transition: background-size 420ms var(--ease-out); } .idg-row::after { content: ''; position: absolute; right: 20px; bottom: 0; left: 20px; height: 1px; background: var(--line); }
.idg-name { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 14px; min-width: 0; } .idg-name button { min-width: 0; min-height: 44px; color: var(--label); font: 800 clamp(2rem, 1.2rem + 2.2vw, 3.25rem) / 1.1 var(--font-display); letter-spacing: -0.04em; text-align: start; transition: transform 420ms var(--ease-out); } .idg-name span { color: var(--label-2); font: var(--text-subhead); }
.idg-main { min-width: 0; } .idg-desc { font: 500 1rem / 1.5 var(--font); } .idg-perms { margin-top: 6px; color: var(--label-3); font: var(--text-subhead); } .idg-locked { display: flex; align-items: center; gap: 6px; margin-top: 8px; color: var(--label-2); font: var(--text-subhead); }
.idg-count { font: 600 1rem / 1.4 var(--font); white-space: nowrap; } .idg-actions { display: flex; align-items: center; justify-content: flex-end; gap: 4px; }
@media (hover: hover) { .idg-row.is-open:hover { background-size: 100% 100%; } .idg-row.is-open:hover .idg-name button { transform: translateX(8px); } .idg-row.is-open:hover :is(.idg-perms, .idg-name span) { color: var(--label); } }
.idg-logs { margin: 0; } .idg-logs li { border-bottom: 1px solid var(--line); } .idg-logs button { display: grid; gap: 7px; width: 100%; padding: 18px 0; background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; text-align: start; font: var(--text-body); transition: background-size 320ms var(--ease-out), padding 420ms var(--ease-out); } .idg-logs button:hover { padding-inline: 16px; background-size: 100% 100%; } .idg-logs button:hover .footnote { color: var(--label); }
.idg-log-top { display: flex; flex-wrap: wrap; gap: 2px 14px; } .idg-log-top b { font-weight: 700; } .idg-log-diff { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
.idg-compare { display: grid; grid-template-columns: 1fr 1fr; gap: 28px; margin-top: 32px; } .idg-compare h3 { margin-bottom: 8px; padding-bottom: 8px; border-bottom: 1px solid var(--label); font: var(--text-title-3); } .idg-compare p { color: var(--label-2); font: var(--text-callout); }

.idg-form { display: grid; grid-template-columns: 1fr 1fr; gap: 26px 32px; } .idg-form > :nth-child(n + 3) { grid-column: 1 / -1; } .idg-form > .s-field:first-child .s-input { font: 700 1.5rem / 1.3 var(--font-display); letter-spacing: -0.025em; } .idg-form > .s-field:nth-child(2) .s-input { min-height: 48px; font: 500 1.0625rem / 1.4 var(--font-mono); } .idg-form > .s-field:first-child .s-input input, .idg-form > .s-field:nth-child(2) .s-input input { height: auto; min-height: 48px; }
.idg-perm { display: grid; grid-template-columns: minmax(0, 1fr); gap: 44px; min-width: 0; margin: 18px 0 0; padding: 0; border: 0; } .idg-perm legend { margin-bottom: 2px; padding: 0; font: var(--text-title-1); letter-spacing: -0.035em; } .idg-perm > .footnote { margin-bottom: -20px; font: var(--text-callout); }
/* The line under each domain is as long as what has been granted. */
.idg-domain header { position: sticky; z-index: 2; top: -6px; display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px 0; background: var(--surface); box-shadow: 0 1px var(--line-strong); } .idg-domain header::after { content: ''; position: absolute; right: 0; bottom: -2px; left: 0; height: 3px; background: var(--label); transform: scaleX(var(--part, 0)); transform-origin: 0 50%; transition: transform 620ms var(--tide); }
.idg-domain header .s-check { align-items: center; gap: 14px; min-height: 44px; font: var(--text-title-2); letter-spacing: -0.025em; } .idg-of { flex: none; font: 700 1.25rem / 1 var(--font-display); letter-spacing: -0.01em; }
.idg-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 0 32px; padding-top: 4px; } .idg-grid .s-check { align-items: center; gap: 14px; min-height: 56px; border-bottom: 1px solid var(--line); font: 500 1rem / 1.4 var(--font); } .idg-grid .s-check-label { min-width: 0; } .idg-grid .s-tag { margin-left: 8px; vertical-align: 1px; } .idg-grid .s-check:hover:not(.is-disabled) .s-check-box { box-shadow: inset 0 0 0 1.5px var(--label); }
.idg-error { flex: 1 0 100%; }
@media (max-width: 1100px) { .idg-row { grid-template-columns: minmax(0, 1fr) auto; } .idg-main { grid-row: 2; grid-column: 1; } .idg-count { grid-row: 1; grid-column: 2; } .idg-actions { grid-row: 2; grid-column: 2; } }
@media (max-width: 700px) { .idg-head { display: grid; justify-items: start; gap: 20px; } .idg-row { gap: 8px 16px; min-height: 0; padding-block: 20px; } .idg-main { grid-column: 1 / -1; } .idg-actions { grid-row: 3; grid-column: 1 / -1; justify-content: flex-start; flex-direction: row-reverse; justify-self: start; } .idg-form, .idg-grid, .idg-compare { grid-template-columns: minmax(0, 1fr); } .idg-compare { gap: 24px; } }
</style>
