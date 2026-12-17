<template>
  <SPage class="ausr" :title="t('adminUsers.pageTitle')">
    <template #heading>
      <div class="ausr-plane" data-plane>
        <h1 class="lift" data-plane-cover><span>{{ t('adminUsers.pageTitle') }}</span></h1>
        <p class="ausr-count" :class="{ 'is-waiting': !figure.ready }" role="status">
          <span class="sr-only">{{ figure.value }}</span>
          <span class="ausr-digits" aria-hidden="true" :style="{ '--n': Math.max(2, digits.length) }"><span v-for="digit in digits" :key="digit.place"><i :style="{ '--d': digit.value }"><b v-for="n in 10" :key="n">{{ n - 1 }}</b></i></span></span>
          <span class="ausr-unit">{{ figure.label }}</span>
        </p>
        <SSegmented v-if="storeUser.hasPermission('user.manage') && storeUser.hasPermission('identity.manage')" v-model:value="tab" class="ausr-tabs" :options="tabs" :label="t('adminUsers.tabs.label')" />
      </div>
    </template>

    <section v-if="storeUser.hasPermission('user.manage')" v-show="tab === 'users'">
      <div class="ausr-filters">
        <SSearch v-model:value="keyword" :placeholder="t('adminUsers.searchPlaceholder')" @search="searchUsers" />
        <div class="ausr-range">
          <SDateRange :value="registeredRange" :start-placeholder="t('adminUsers.registeredFrom')" :end-placeholder="t('adminUsers.registeredTo')" :aria-label="t('adminUsers.registeredRange')" @update:value="setRange" />
        </div>
        <SButton variant="prominent" size="lg" :loading="loading" @click="searchUsers">{{ t('common.search') }}</SButton>
      </div>

      <SEmpty v-if="loadFailed && !users.length" :title="t('adminUsers.loadFailed')" :description="t('adminUsers.loadFailedHint')"><template #action><SButton variant="prominent" @click="loadUsers">{{ t('common.retry') }}</SButton></template></SEmpty>
      <SEmpty v-else-if="!loading && !users.length" :title="t('adminUsers.empty')" :description="t('adminUsers.emptyHint')"><template #action><SButton variant="prominent" @click="clearFilters">{{ t('adminUsers.clearFilters') }}</SButton></template></SEmpty>
      <div v-else-if="!users.length" class="ausr-ghosts" aria-busy="true"><div v-for="n in 8" :key="n" class="ausr-ghost"><SSkeleton circle :width="44" :height="44" /><SSkeleton width="24%" :height="22" /><SSkeleton width="16%" :height="16" /><SSkeleton width="12%" :height="16" /></div></div>
      <STable v-else class="ausr-table" :columns="columns" :data="users" :row-key="(row: UserItem) => row.id" :loading="loading" :checked-row-keys="checkedRowKeys" @update:checked-row-keys="checkedRowKeys = $event as number[]">
        <template #user="{ row }">
          <button type="button" class="ausr-who" @click="openDetail(row)"><SAvatar :name="row.nickname || row.username" :size="44" /><span><b class="truncate">{{ row.nickname || row.username }}</b><small class="truncate">@{{ row.username }}<i> · UID {{ row.id }}</i></small></span></button>
        </template>
        <template #phone="{ row }"><span v-if="row.phone">{{ row.phone }}</span><span v-else class="ausr-none">{{ t('adminUsers.phoneNone') }}</span></template>
        <template #identity_groups="{ row }"><span class="ausr-ids" :class="{ 'is-op': row.is_operator }"><span v-for="name in identityNames(row)" :key="name">{{ name }}</span></span></template>
        <template #status="{ row }"><span v-if="row.status === 1">{{ t('adminUsers.statusNormal') }}</span><STag v-else tone="red">{{ t('adminUsers.statusBanned') }}</STag></template>
        <template #created_on="{ row }">{{ formatTime(row.created_on) }}</template>
        <template #actions="{ row }">
          <span class="ausr-actions">
            <SButton size="sm" variant="plain" tone="neutral" @click="openDetail(row)">{{ t('adminUsers.actionDetail') }}</SButton>
            <SMenu v-if="canModify(row)" :options="rowMenu(row)" @select="runRowMenu($event, row)"><SButton size="sm" icon :aria-label="t('adminUsers.moreActions', { name: row.nickname || row.username })"><i-ph-dots-three-bold /></SButton></SMenu>
          </span>
        </template>
      </STable>

      <footer class="ausr-foot">
        <SButton v-if="storeUser.hasPermission('user.manage') && userInfo.is_operator" variant="gray" :loading="exportingPhones" @click="exportPhones"><template #icon><i-ph-download-simple /></template>{{ t('adminUsers.exportPhones') }}</SButton>
        <SPagination v-if="users.length" :page="pagination.page" :page-size="pagination.pageSize" :item-count="pagination.itemCount" :page-sizes="pagination.pageSizes" :disabled="loading" show-always @update:page="changePage" @update:page-size="changePageSize" />
      </footer>
    </section>

    <div v-if="storeUser.hasPermission('identity.manage')" v-show="tab === 'groups'"><identity-groups :groups="groups" @changed="refreshGroups" /></div>

    <admin-float-bar v-if="storeUser.hasPermission('identity.manage')" :show="tab === 'users' && checkedUsers.length > 0" :label="t('adminUsers.batchIdentity')">
      <span class="abar-text" role="status">{{ t('adminUsers.selectedCount', { count: checkedUsers.length }) }}</span>
      <SButton variant="plain" tone="neutral" @click="checkedRowKeys = []">{{ t('adminUsers.clearSelection') }}</SButton>
      <SButton variant="prominent" :disabled="loading" @click="openBatchMembership">{{ t('adminUsers.batchIdentity') }}</SButton>
    </admin-float-bar>

    <SSheet v-model:show="batchOpen" :title="t('adminUsers.batchIdentity')" :width="640" :closable="!batchSaving" :mask-closable="!batchSaving">
      <form id="batch-identity" class="stack" @submit.prevent="saveBatchMembership">
        <div>
          <p class="ausr-lead">{{ t('adminUsers.batchTargets', { count: batchUsers.length }) }}</p>
          <ul class="ausr-batch"><li v-for="user in batchUsers" :key="user.id">{{ user.nickname || user.username }}<sup class="num">{{ user.id }}</sup></li></ul>
        </div>
        <fieldset class="ausr-field">
          <legend>{{ t('identity.membership') }}</legend>
          <div class="ausr-groups">
            <SCheckbox v-for="option in groupOptions" :key="option.value" :checked="batchGroups.includes(option.value)" :disabled="option.disabled || batchSaving" @update:checked="batchGroups = toggled(batchGroups, option.value, $event)">
              {{ option.label }}<small v-if="option.disabled">{{ t('adminUsers.groupLocked') }}</small>
            </SCheckbox>
            <p v-if="!groupOptions.length" class="footnote">{{ t(groupsFailed ? 'adminUsers.groupsFailed' : 'adminUsers.noGroups') }} <SButton v-if="groupsFailed" size="sm" variant="plain" @click="loadGroups">{{ t('common.retry') }}</SButton></p>
          </div>
        </fieldset>
        <SNotice :tone="batchGroups.length ? 'blue' : 'orange'">{{ batchGroups.length ? t('adminUsers.batchHelp') : t('adminUsers.batchRemoveAll') }}</SNotice>
      </form>
      <template #footer>
        <SButton :disabled="batchSaving" @click="batchOpen = false">{{ t('common.cancel') }}</SButton>
        <SButton type="submit" form="batch-identity" variant="prominent" :loading="batchSaving" :disabled="!batchUsers.length">{{ t('adminUsers.applyBatch') }}</SButton>
      </template>
    </SSheet>

    <SSheet v-model:show="showDetail" class="ausr-sheet" placement="side" :width="560" :title="t('adminUsers.detailTitle')" :closable="!membershipSaving" :mask-closable="!membershipSaving">
      <div v-if="detail" class="ausr-detail" :aria-busy="detailLoading">
        <div class="ausr-hero">
          <SAvatar :name="detail.nickname || detail.username" :size="72" />
          <div :key="detail.id"><h3 class="lift"><span>{{ detail.nickname || detail.username }}</span></h3><p>@{{ detail.username }}</p></div>
          <SButton variant="prominent" :to="{ name: 'user', query: { s: detail.username } }">{{ t('adminUsers.viewProfile') }}</SButton>
        </div>
        <div class="ausr-facts">
          <SListRow :title="t('adminUsers.drawer.labelUid')" :value="String(detail.id)" />
          <SListRow :title="t('adminUsers.drawer.labelPhone')" :value="detail.phone || t('adminUsers.phoneNone')" />
          <SListRow :title="t('identity.membership')"><template #value><span class="ausr-ids"><span v-for="name in identityNames(detail)" :key="name">{{ name }}</span></span></template></SListRow>
          <SListRow :title="t('adminUsers.drawer.labelStatus')"><template #value><span v-if="detail.status === 1">{{ t('adminUsers.statusNormal') }}</span><STag v-else tone="red">{{ t('adminUsers.statusBanned') }}</STag></template></SListRow>
          <SListRow :title="t('adminUsers.drawer.labelCreatedOn')" :value="formatTime(detail.created_on)" />
        </div>

        <section v-if="storeUser.hasPermission('identity.manage')" class="ausr-member">
          <h3>{{ t('identity.membership') }}</h3>
          <p v-if="detail.is_operator">{{ t('identity.operatorSeparate') }}</p>
          <template v-else>
            <p>{{ detail.id === userInfo.id ? t('identity.selfReadonly') : t('identity.membershipHelp') }}</p>
            <div class="ausr-groups">
            <SCheckbox v-for="option in groupOptions" :key="option.value" :checked="selectedGroups.includes(option.value)" :disabled="option.disabled || detail.id === userInfo.id || membershipSaving || detailLoading" @update:checked="selectedGroups = toggled(selectedGroups, option.value, $event)">
              {{ option.label }}<small v-if="option.disabled">{{ t('adminUsers.groupLocked') }}</small>
            </SCheckbox>
            <p v-if="!groupOptions.length" class="footnote">{{ t(groupsFailed ? 'adminUsers.groupsFailed' : 'adminUsers.noGroups') }} <SButton v-if="groupsFailed" size="sm" variant="plain" @click="loadGroups">{{ t('common.retry') }}</SButton></p>
          </div>
            <SButton variant="prominent" :disabled="detail.id === userInfo.id || !membershipDirty || detailLoading" :loading="membershipSaving" @click="saveMembership">{{ t('common.save') }}</SButton>
          </template>
        </section>

        <section v-if="canModify(detail)" class="ausr-member">
          <h3>{{ t('adminUsers.accountActions') }}</h3>
          <div class="ausr-danger">
            <SButton :tone="detail.status === 1 ? 'danger' : 'accent'" @click="changeStatus(detail)">{{ detail.status === 1 ? t('adminUsers.actionBan') : t('adminUsers.actionUnban') }}</SButton>
            <SButton tone="danger" @click="deleteUser(detail)">{{ t('adminUsers.dialog.deleteUser') }}</SButton>
          </div>
        </section>
      </div>
    </SSheet>
  </SPage>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useDialog, type TableColumn } from '@/ui';
import Prohibit from '~icons/ph/prohibit';
import Restore from '~icons/ph/arrow-counter-clockwise';
import Trash from '~icons/ph/trash';
import { formatTime } from '@/utils/formatTime';
import { useStoreUser } from '@/store/user';
import { Api, request } from '@/utils/request';
import { getIdentityGroups, setUserIdentity, setUsersIdentity, type IdentityGroup } from '@/api/identity';
import IdentityGroups from '@/components/identity-groups.vue';
import { isAssignableIdentityGroup as assignable } from '@/utils/permissions';

type UserItem = Api.Admin.NetReq.UserItem;
const { t } = useI18n();
const storeUser = useStoreUser();
const { userInfo } = storeToRefs(storeUser);
const dialog = useDialog();
const keyword = ref('');
const registeredRange = ref<[number, number] | null>(null);
const loading = ref(false);
const loadFailed = ref(false);
const exportingPhones = ref(false);
const users = ref<UserItem[]>([]);
const groups = ref<IdentityGroup[]>([]);
const groupsFailed = ref(false);
const detail = ref<UserItem>();
const detailLoading = ref(false);
const showDetail = ref(false);
const membershipSaving = ref(false);
const selectedGroups = ref<number[]>([]);
const checkedRowKeys = ref<number[]>([]);
const checkedUsers = computed(() => users.value.filter(user => checkedRowKeys.value.includes(user.id)));
const batchOpen = ref(false);
const batchSaving = ref(false);
const batchUsers = ref<UserItem[]>([]);
const batchGroups = ref<number[]>([]);
const pagination = reactive({ page: 1, pageSize: 10, itemCount: 0, pageSizes: [10, 25, 50, 100] });
const mayAssignGroup = (group: IdentityGroup) => {
  const defaultReviewer = group.builtin && group.key === 'reviewer' &&
    group.permissions.length === 1 && group.permissions[0] === 'content.review';
  return (defaultReviewer && storeUser.hasPermission('user.manage')) ||
    group.permissions.every(permission => storeUser.hasPermission(permission));
};
const groupOptions = computed(() => groups.value.filter(assignable).map((group) => ({ label: group.name, value: group.id, disabled: !mayAssignGroup(group) })));
const identityNames = (user: UserItem) => user.is_operator ? [t('user.identity.operator')] : (user.identity_groups || []).map((group) => group.name);
const accountName = (user: UserItem) => `${user.nickname || user.username} (@${user.username}, UID ${user.id})`;
const canModify = (user: UserItem) => user.id !== userInfo.value.id && (!user.is_operator || userInfo.value.is_operator);
const canAssign = (user: UserItem) => user.id !== userInfo.value.id && !user.is_operator &&
  (user.identity_groups || []).filter(assignable).every(mayAssignGroup);
let listRevision = 0;
let detailRevision = 0;

async function loadUsers() {
  if (!storeUser.hasPermission('user.manage')) return;
  const revision = ++listRevision;
  loading.value = true;
  loadFailed.value = false;
  checkedRowKeys.value = [];
  try {
    const end = registeredRange.value ? new Date(registeredRange.value[1]) : undefined;
    end?.setHours(23, 59, 59, 999);
    const response = await Api.v1.admin.get.user.list({
      keyword: keyword.value.trim(), page: pagination.page, page_size: pagination.pageSize,
      registered_from: registeredRange.value ? Math.floor(registeredRange.value[0] / 1000) : undefined,
      registered_to: end ? Math.floor(end.getTime() / 1000) : undefined,
    });
    if (revision !== listRevision) return;
    users.value = response.list || [];
    pagination.itemCount = response.pager?.total_rows || 0;
  } catch { if (revision === listRevision) loadFailed.value = true; /* Request interceptor reports the failure. */ }
  finally { if (revision === listRevision) loading.value = false; }
}
async function exportPhones() {
  if (!userInfo.value.is_operator || exportingPhones.value) return;
  exportingPhones.value = true;
  try {
    const { blob, filename } = await request<never, { blob: Blob; filename: string }>({
      method: 'get',
      url: '/v1/admin/user/phones/export',
      responseType: 'arraybuffer',
      transformResponse: [(data: ArrayBuffer, headers) => {
        const mime = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';
        if (String(headers.get('content-type')).split(';', 1)[0] === mime) {
          const attachment = String(headers.get('content-disposition'));
          const filename = attachment.match(/filename="?(registered-user-phones-\d{8}-\d{6}\.xlsx)"?(?:;|$)/i)?.[1] || 'registered-user-phones.xlsx';
          return { data: { blob: new Blob([data], { type: mime }), filename } };
        }
        // Keep JSON errors in the standard request error flow.
        try {
          const error = JSON.parse(new TextDecoder().decode(data));
          if (+error?.code) return error;
        } catch { /* The server did not return a JSON error. */ }
        return { code: -1 };
      }],
    });
    if (!userInfo.value.is_operator) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch { /* Request interceptor reports the failure. */ }
  finally { exportingPhones.value = false; }
}
async function refreshGroups() {
  if (!storeUser.hasPermission('identity.manage')) return;
  await loadGroups();
  await loadUsers();
}
async function loadGroups() {
  groupsFailed.value = false;
  try { groups.value = (await getIdentityGroups()).groups || []; }
  catch { groupsFailed.value = true; /* Keep the last successful catalog. */ }
}
function searchUsers() { pagination.page = 1; void loadUsers(); }
function setRange(range: [number, number] | null) { registeredRange.value = range; searchUsers(); }
function clearFilters() { keyword.value = ''; setRange(null); }
function changePage(page: number) { pagination.page = page; void loadUsers(); }
function changePageSize(size: number) { pagination.pageSize = size; searchUsers(); }
function openBatchMembership() {
  batchUsers.value = checkedUsers.value.filter(canAssign);
  batchGroups.value = [];
  batchOpen.value = batchUsers.value.length > 0;
}
async function saveBatchMembership() {
  if (batchSaving.value || !batchUsers.value.length) return;
  batchSaving.value = true;
  try {
    await setUsersIdentity(batchUsers.value.map(user => user.id), batchGroups.value);
    batchOpen.value = false;
    await loadUsers();
    window.$message.success(t('common.operationSuccess'));
  } catch { /* Retain the selection for retry; the server rolls back the whole batch. */ }
  finally { batchSaving.value = false; }
}
async function openDetail(user: UserItem) {
  detail.value = user;
  selectedGroups.value = (user.identity_groups || []).filter(assignable).map((group) => group.id);
  showDetail.value = true;
  await refreshDetail();
}
async function refreshDetail() {
  if (!detail.value) return;
  const id = detail.value.id, revision = ++detailRevision;
  detailLoading.value = true;
  try {
    const fresh = await Api.v1.admin.get.user.detail({ id });
    // Another user may have been opened while this one was loading.
    if (revision !== detailRevision) return;
    detail.value = fresh;
    selectedGroups.value = (fresh.identity_groups || []).filter(assignable).map((group) => group.id);
  } catch { /* Retain the list's user summary. */ }
  finally { if (revision === detailRevision) detailLoading.value = false; }
}
const membershipDirty = computed(() => {
  const current = (detail.value?.identity_groups || []).filter(assignable).map((group) => group.id);
  return current.length !== selectedGroups.value.length || current.some((id) => !selectedGroups.value.includes(id));
});
const toggled = (list: number[], id: number, on: boolean) => on ? [...new Set([...list, id])] : list.filter((item) => item !== id);
async function saveMembership() {
  if (!detail.value || detail.value.is_operator || detail.value.id === userInfo.value.id) return;
  membershipSaving.value = true;
  try {
    await setUserIdentity(detail.value.id, selectedGroups.value);
    await refreshDetail();
    await loadUsers();
    window.$message.success(t('common.operationSuccess'));
  } catch { /* Keep the selected groups for retry. */ }
  finally { membershipSaving.value = false; }
}
function changeStatus(user: UserItem) {
  const banning = user.status === 1;
  const name = user.nickname || user.username, account = accountName(user);
  dialog.warning({
    title: banning ? t('adminUsers.dialog.banTitle', { name }) : t('adminUsers.dialog.unbanTitle', { name }),
    content: banning ? t('adminUsers.dialog.banContent', { account }) : t('adminUsers.dialog.unbanContent', { account }),
    positiveText: banning ? t('adminUsers.actionBan') : t('adminUsers.actionUnban'), negativeText: t('common.cancel'),
    danger: banning,
    onPositiveClick: async () => {
      try {
        await Api.v1.admin.post.user.status({ id: user.id, status: banning ? 2 : 1 });
        await Promise.all([loadUsers(), showDetail.value && detail.value?.id === user.id ? refreshDetail() : undefined]);
        window.$message.success(t('common.operationSuccess'));
      } catch { return false; }
    },
  });
}
function deleteUser(user: UserItem) {
  dialog.warning({
    title: t('adminUsers.dialog.deleteTitle', { name: user.nickname || user.username }),
    content: t('adminUsers.dialog.deleteContent', { account: accountName(user) }),
    positiveText: t('common.delete'), negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        await Api.v1.admin.post.user.delete({ id: user.id });
        if (detail.value?.id === user.id) showDetail.value = false;
        pagination.page = Math.min(pagination.page, Math.max(1, Math.ceil((pagination.itemCount - 1) / pagination.pageSize)));
        await loadUsers();
        window.$message.success(t('adminUsers.dialog.deleted'));
      } catch { return false; }
    },
  });
}
const rowMenu = (user: UserItem) => [
  user.status === 1 ? { key: 'status', label: t('adminUsers.actionBan'), icon: Prohibit, danger: true } : { key: 'status', label: t('adminUsers.actionUnban'), icon: Restore },
  { key: 'delete', label: t('common.delete'), icon: Trash, danger: true },
];
function runRowMenu(key: string, user: UserItem) { if (key === 'delete') deleteUser(user); else changeStatus(user); }
const columns = computed<TableColumn<UserItem>[]>(() => [
  ...(storeUser.hasPermission('identity.manage') ? [{ type: 'selection' as const, width: 46, className: 'is-pick', disabled: (user: UserItem) => !canAssign(user) }] : []),
  { title: t('adminUsers.table.user'), key: 'user', className: 'is-user' },
  { title: t('adminUsers.drawer.labelUid'), key: 'id', width: 72, className: 'num is-uid' },
  { title: t('adminUsers.table.phone'), key: 'phone', width: 150, className: 'num is-phone' },
  { title: t('identity.membership'), key: 'identity_groups', width: 180, className: 'is-tags' },
  { title: t('adminUsers.table.status'), key: 'status', width: 90, className: 'is-tags is-status' },
  { title: t('adminUsers.table.createdOn'), key: 'created_on', width: 170, className: 'num is-date' },
  { title: t('adminUsers.table.actions'), key: 'actions', width: 148, className: 'is-actions' },
]);
const tab = ref(storeUser.hasPermission('user.manage') ? 'users' : 'groups');
const tabs = computed(() => [{ value: 'users', label: t('adminUsers.tabs.users') }, { value: 'groups', label: t('adminUsers.tabs.groups') }]);
/* ---------- the figure on the green plane: whatever the list below is showing ---------- */
const listed = ref(false);
const filtered = ref(false);
watch(loading, (busy) => { if (!busy && !loadFailed.value) { listed.value = true; filtered.value = !!(keyword.value.trim() || registeredRange.value); } });
const figure = computed(() => tab.value === 'groups'
  ? { value: groups.value.length, label: t('adminUsers.unitGroups'), ready: groups.value.length > 0 }
  : { value: pagination.itemCount, label: t(filtered.value ? 'adminUsers.unitMatches' : 'adminUsers.unitUsers'), ready: listed.value });
// Keyed from the right, so the ones stay the ones while the number grows.
const digits = computed(() => [...String(figure.value.value)].map((char, index, all) => ({ place: all.length - index, value: Number(char) })));
onMounted(async () => {
  await Promise.all([loadUsers(), storeUser.hasPermission('identity.manage') ? loadGroups() : Promise.resolve()]);
});
</script>

<style>
/* Title on the left, the live figure standing on the edge of the plane. */
.ausr-plane { display: grid; grid-template-columns: auto minmax(0, 1fr); grid-template-rows: 1fr auto; gap: 20px 40px; margin: calc(var(--nav-h) * -1) calc(50% - 50vw) 0; padding: calc(var(--nav-h) + clamp(20px, 2.6vw, 40px)) calc(50vw - 50%) 0; overflow: clip; background: var(--accent); }
.ausr-plane h1 { align-self: start; font: var(--text-large-title); } .ausr-tabs.s-seg { grid-column: 1; gap: 34px; align-self: end; } .ausr-tabs.s-seg button { min-height: 64px; color: var(--label); font: 700 clamp(1.25rem, 1rem + 0.9vw, 1.75rem) / 1.2 var(--font-display); letter-spacing: -0.025em; } .ausr-tabs.s-seg button[aria-selected='false'] { opacity: 0.62; } .ausr-tabs.s-seg button:hover { opacity: 1; }
.ausr-count { display: flex; grid-column: 2; grid-row: 1 / 3; align-items: flex-end; justify-content: flex-end; gap: clamp(10px, 1.6vw, 24px); transition: opacity 200ms ease; } .ausr-count.is-waiting { opacity: 0; }
.ausr-digits { display: flex; height: 0.8em; overflow: clip; font: 800 clamp(9rem, min(25vw, 62vw / var(--n)), 23rem) / 1 var(--font-display); letter-spacing: 0; font-variant-numeric: tabular-nums; } .ausr-digits > span { margin-right: -0.04em; padding-right: 0.04em; } .ausr-digits > span + span { margin-left: -0.05em; } .ausr-digits i { display: block; margin-top: -0.12em; font-style: normal; transform: translateY(calc(var(--d) * -10%)); transition: transform 1100ms var(--tide); } .ausr-digits b { display: block; height: 1em; font-weight: inherit; } .ausr-count:not(.is-waiting) .ausr-digits { animation: s-unmask 900ms var(--tide) both; }
.ausr-unit { order: -1; padding-bottom: 22px; font: 700 1.125rem / 1.4 var(--font-display); white-space: nowrap; }

.ausr > section, .ausr > div:not(.abar) { padding-top: clamp(28px, 3vw, 48px); }
.ausr-filters { display: flex; align-items: flex-end; gap: 14px clamp(20px, 2.6vw, 40px); margin-bottom: clamp(32px, 3.4vw, 56px); } .ausr-filters .s-search { flex: 1 1 320px; } .ausr-filters .s-input { min-height: 56px; border-color: var(--label); font: 600 1.25rem / 1.3 var(--font-display); letter-spacing: -0.015em; } .ausr-filters .s-input input { height: auto; } .ausr-filters .s-input-fix { color: var(--label); } .ausr-filters .s-input-btn { width: 44px; height: 44px; margin-right: -8px; } .ausr-filters .s-daterange { min-height: 56px; border-color: var(--label); font: 500 1rem / 1.4 var(--font); }

/* The table runs past the column edges so that water can fill a whole row. */
.ausr-table { margin: 0 -20px; padding: 0 20px; border: 0 !important; overflow: visible !important; } .ausr-table .s-table { width: calc(100% + 40px); margin: 0 -20px; font: 500 1rem / 1.45 var(--font); } .ausr-table thead { background: linear-gradient(var(--label), var(--label)) 50% 100% / calc(100% - 40px) 1px no-repeat; } .ausr-table .s-table th { padding: 0 16px 12px 0; color: var(--label-2); font: 600 0.875rem / 1.4 var(--font); } .ausr-table .s-table td { height: 88px; padding: 12px 16px 12px 0; border: 0; } .ausr-table .s-table :is(th, td):first-child { padding-left: 20px; } .ausr-table .s-table :is(th, td):last-child { padding-right: 20px; }
.ausr-table .s-table tbody tr { background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat, linear-gradient(var(--line), var(--line)) 50% 100% / calc(100% - 40px) 1px no-repeat; transition: background-size 420ms var(--ease-out); } .ausr-table .s-table tbody tr.is-checked { background-size: 100% 100%, calc(100% - 40px) 1px; }
.ausr-table .s-check { display: flex; min-height: 0; padding: 0; }
.ausr-who { display: flex; align-items: center; gap: 16px; min-width: 0; min-height: 56px; max-width: 420px; text-align: start; transition: transform 420ms var(--ease-out); } .ausr-who > span:last-child { min-width: 0; } .ausr-who b { display: block; color: var(--label); font: 700 1.5rem / 1.2 var(--font-display); letter-spacing: -0.03em; } .ausr-who small { display: block; margin-top: 2px; color: var(--label-2); font: var(--text-subhead); } .ausr-who small i { display: none; font-style: normal; }
@media (hover: hover) { .ausr-table .s-table tbody tr:hover { background-size: 100% 100%, calc(100% - 40px) 1px; } .ausr-table tbody tr:hover .ausr-who { transform: translateX(8px); } } .ausr-table tbody tr:is(:hover, .is-checked) :is(td, small, .ausr-none) { color: var(--label); }
.ausr-none { color: var(--label-3); } .ausr-table td.num { white-space: nowrap; } .ausr-ids > span + span::before { content: '、'; } :lang(en) .ausr-ids > span + span::before { content: ', '; } .ausr-ids.is-op { font-weight: 700; }
.ausr-table .s-table th:last-child { padding-left: 20px; } .ausr-actions { display: inline-flex; width: 128px; align-items: center; gap: 4px; } .ausr-actions .s-btn { --h: 40px; font-size: 0.9375rem; } .ausr-actions .s-btn.is-icon { background: none; font-size: 22px; } .ausr-actions .s-btn:not(.is-icon) { color: var(--label); } @media (hover: hover) { .ausr-actions .s-btn.is-icon.is-gray:hover:not(:disabled) { background: rgb(14 21 13 / 0.1); } }
.ausr-ghosts { border-top: 1px solid var(--label); } .ausr-ghost { display: flex; align-items: center; gap: 24px; height: 88px; border-bottom: 1px solid var(--line); }
.ausr-foot .s-pages-size { border-radius: 0; } .ausr-foot { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-top: 24px; }

.ausr-lead { color: var(--label-2); font: var(--text-body); } .ausr-batch { display: flex; flex-wrap: wrap; gap: 2px 0.7em; max-height: 190px; margin: 10px 0 0; padding: 0; overflow-y: auto; list-style: none; font: 750 clamp(1.5rem, 1.2rem + 1vw, 2.25rem) / 1.25 var(--font-display); letter-spacing: -0.03em; } .ausr-batch sup { margin-left: 0.2em; color: var(--label-2); font: 600 0.75rem / 1 var(--font); letter-spacing: 0; vertical-align: 1em; }
.ausr-field { min-width: 0; margin: 12px 0 0; padding: 0; border: 0; } .ausr-field legend { margin-bottom: 12px; padding: 0; font: var(--text-title-3); }
.ausr-groups { display: grid; width: 100%; border-top: 1px solid var(--label); } .ausr-groups .s-check { align-items: center; gap: 14px; min-height: 60px; padding: 10px 0; border-bottom: 1px solid var(--line); background: linear-gradient(var(--accent), var(--accent)) 0 100% / 100% 0% no-repeat; font: 600 1.0625rem / 1.4 var(--font); transition: background-size 320ms var(--ease-out), padding 420ms var(--ease-out); } .ausr-groups .s-check:has(input:checked) { padding-inline: 14px; background-size: 100% 100%; } .ausr-groups small { display: block; font: var(--text-footnote); } .ausr-groups > p { padding: 16px 0; }

/* Full-height sheet: the person's name is the headline. */
.ausr-sheet .s-sheet-head { padding: 22px 32px 8px; background: var(--accent); } .ausr-sheet .s-sheet-title { font: 600 1rem / 1.4 var(--font); letter-spacing: 0; } .ausr-sheet .s-sheet-body { padding-top: 0; } .ausr-sheet .s-sheet-grab { background: var(--accent); margin-bottom: 0; }
.ausr-detail { display: grid; grid-template-columns: minmax(0, 1fr); gap: 44px; } .ausr-hero { display: grid; justify-items: start; gap: 22px; margin: 0 -32px -12px; padding: 22px 32px 32px; background: var(--accent); } .ausr-hero > div { width: 100%; min-width: 0; } .ausr-hero h3 { font: 800 clamp(2.5rem, 1.6rem + 3.4vw, 4.5rem) / 1.05 var(--font-display); letter-spacing: -0.045em; } .ausr-hero p { margin-top: 6px; font: 500 1.0625rem / 1.4 var(--font); }
.ausr-facts .s-row-value { color: var(--label); font: 600 1rem / 1.45 var(--font); font-variant-numeric: tabular-nums; } .ausr-facts .s-row { color: var(--label-2); }
.ausr-member { display: grid; justify-items: start; gap: 14px; } .ausr-member h3 { font: var(--text-title-2); letter-spacing: -0.025em; } .ausr-member > p { margin-top: -6px; color: var(--label-2); font: var(--text-callout); } .ausr-danger { display: flex; flex-wrap: wrap; gap: 10px; }

@media (max-width: 1180px) { .ausr-filters { flex-wrap: wrap; } .ausr-filters .s-search { flex-basis: 100%; } .ausr-range { flex: 1; } }
@media (min-width: 701px) and (max-width: 1180px) { .ausr-table .s-table :is(td.is-uid, th:nth-last-child(6)) { display: none; } .ausr-who { max-width: 260px; } .ausr-who small i { display: inline; } }
@media (min-width: 701px) and (max-width: 1000px) { .ausr-table .s-table :is(td.is-phone, th:nth-last-child(5)) { display: none; } }
@media (max-width: 700px) {
  .ausr-plane { grid-template-columns: minmax(0, 1fr) auto; margin-top: 0; padding-top: calc(28px + var(--safe-t)); } .ausr-plane h1 { grid-column: 1 / -1; grid-row: 1; } .ausr-count { grid-column: 2; grid-row: 2; flex-direction: column; align-items: flex-end; gap: 0; } .ausr-unit { padding-bottom: 8px; font-size: 1rem; } .ausr-digits { font-size: clamp(5rem, min(44vw, 92vw / var(--n)), 12rem); } .ausr-tabs.s-seg { grid-row: 2; gap: 22px; } :lang(en) .ausr-tabs.s-seg { gap: 14px; } :lang(en) .ausr-tabs.s-seg button { font-size: 1.0625rem; }
  .ausr-filters .s-daterange { display: flex; } .ausr-filters .s-daterange input { flex: 1; } .ausr-range { flex: 1 1 100%; } .ausr-filters > .s-btn { display: none; } .ausr-who small i { display: inline; }
  .ausr-filters { margin-bottom: 8px; } .ausr-actions { width: auto; } .ausr-ghosts { border-top: 0; } .ausr-table .s-table tbody { margin: 0 20px; } .ausr-table .s-table tbody tr { position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: 0 12px; margin: 0 -20px; padding: 16px 20px 10px; border: 0; }
  .ausr-table .s-table td, .ausr-table .s-table :is(td:first-child, td:last-child) { flex: none; height: auto; padding: 0; } .ausr-table .s-table td::before { content: none; } .ausr-table .s-table td.is-uid, .ausr-table .s-table td.is-phone:has(.ausr-none), .ausr-table .is-pick:has(input:disabled) { display: none; } .ausr-table .s-table td { color: var(--label-2); font-size: 0.9375rem; }
  .ausr-table .s-table td.is-pick { position: absolute; z-index: 1; top: 20px; right: 9px; } .ausr-table .is-pick .s-check { display: grid; place-items: center; width: 44px; height: 44px; } .ausr-table .s-table td.is-user { flex: 1 0 100%; padding-right: 52px; } .ausr-who { width: 100%; max-width: none; }
  .ausr-table .s-table td.is-tags:not(.is-status) { margin-left: 60px; } .ausr-table .s-table td.is-date { display: none; } .ausr-table .s-table td.is-actions { margin-left: auto; } .ausr-actions .s-btn { --h: 44px; } .ausr-actions .s-btn.is-icon { margin-right: -12px; }
  .ausr-foot { flex-direction: column-reverse; align-items: flex-start; } .ausr-foot .s-pages { justify-content: flex-start; } .ausr-sheet .s-sheet-head { padding: 8px 20px; } .ausr-hero { margin-inline: -20px; padding-inline: 20px; }
}
</style>
