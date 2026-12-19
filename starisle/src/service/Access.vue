<script setup lang="ts">
import { groupName } from './operations';
import { computed, ref } from 'vue';
import { useRoute } from 'vue-router';
import { notify } from '../store';
import { t } from '../locales';
import { api, can, identity, me, problem, type PublicUser } from './client';
import Author from './Author.vue';
import Dialog from '../components/Dialog.vue';
type Group = {
  id: number;
  key: string;
  name: string;
  description: string;
  permissions: string[];
};
type Access = {
  user: PublicUser;
  permissions: string[];
  groups: Group[];
  group_ids: number[];
  assignable_ids: number[];
  revision: string;
  editable: boolean;
};
const route = useRoute();
const staff = computed(() => can('identity.manage') || can('user.manage'));
const open = ref(true);
const target = ref(String(route.query.access || '')),
  busy = ref(false),
  error = ref(''),
  editing = ref(false);
const data = ref<Access>(),
  selected = ref<number[]>([]),
  confirm = ref(false);
import { labels } from './operations';
const names = (keys: string[]) =>
  keys.map((p) => labels.value[p] || p).join(t('identity.separator'));
const granted = computed(
  () =>
    data.value?.groups.filter((g) => data.value?.group_ids.includes(g.id)) ||
    [],
);
const changes = computed(
  () =>
    data.value?.groups.filter(
      (g) =>
        data.value?.group_ids.includes(g.id) !== selected.value.includes(g.id),
    ) || [],
);
const policyNote = (permissions: string[]) =>
  !permissions.includes('content.review') &&
  ['identity.manage', 'site.manage', 'user.manage'].some((p) =>
    permissions.includes(p),
  );
function cancel() {
  editing.value = false;
  selected.value = [...(data.value?.group_ids || [])];
}
async function inspect() {
  if (busy.value || !staff.value) return;
  const lookup = target.value.trim();
  if (!lookup) return;
  busy.value = true;
  error.value = '';
  data.value = undefined;
  editing.value = false;
  try {
    // Require an exact account name. Never suggest or enumerate student accounts.
    const id = /^[1-9][0-9]{0,15}$/.test(lookup)
      ? Number(lookup)
      : (
          await api<{ id: number }>(
            'user/profile?username=' +
              encodeURIComponent(lookup.replace(/^@/, '')),
          )
        ).id;
    if (!Number.isSafeInteger(id) || id <= 0) {
      error.value = t('identity.memberNotFound');
      return;
    }
    const next = await api<Access>('admin/identity/access?user_id=' + id);
    data.value = next;
    selected.value = [...next.group_ids];
  } catch (e) {
    error.value = problem(e);
  } finally {
    busy.value = false;
  }
}
async function save() {
  const old = data.value;
  if (busy.value || !old?.editable || !changes.value.length) return;
  busy.value = true;
  try {
    await api('admin/user/identity', {
      user_id: old.user.id,
      expected_policy: old.revision,
      group_ids: selected.value,
    });
    notify(t('identity.membershipsUpdated'));
  } catch (e) {
    notify(problem(e));
  } finally {
    busy.value = false;
    confirm.value = false;
    await inspect();
  }
}
if (route.query.access && staff.value) void inspect();
</script>
<template>
  <details
    class="core-panel access-panel"
    :open="open"
    @toggle="open = ($event.currentTarget as HTMLDetailsElement).open"
  >
    <summary>{{ staff ? t('identity.accountsAndGroups') : t('identity.myAccess') }}</summary>
    <h3>{{ t('identity.myEffectivePermissions') }}</h3>
    <div class="grants">
      <span v-for="key in identity.permissions" :key="key" :title="key">{{ labels[key] || key }}</span>
    </div>
    <p class="muted" v-if="policyNote(identity.permissions)">
      {{
        t('identity.yourAdministrativeRoleExcludesManualReview')
      }}
    </p>
    <template v-if="staff">
      <form @submit.prevent="inspect" class="access-search">
        <label class="field"
          >{{ t('identity.inspectAccess')
          }}<input
            name="user_id"
            required
            autocomplete="off"
            v-model.trim="target"
            maxlength="65"
            :disabled="busy"
            @input="data = undefined"
            :placeholder="t('identity.userIdOrExactUsername')"
        /></label>
        <button class="btn primary" :disabled="!target || busy">{{ t('identity.inspect') }}</button>
      </form>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="access-info" v-if="data">
        <div class="spread">
          <Author :author="data.user" :stamp="'#' + data.user.id" />
          <button class="btn border edit-access" v-if="data.editable && !editing" @click="editing = true">
            {{ t('identity.editGroups') }}
          </button>
          <small v-else-if="!data.editable" class="muted">{{
            data.user.id === me.id
              ? t('identity.cannotChangeYourOwnAccess')
              : t('common.readOnly')
          }}</small>
        </div>
        <h3>{{ t('identity.assignedGroups') }}</h3>
        <div class="grants" v-if="granted.length">
          <span v-for="g in granted" :key="g.id">{{ groupName(g) }}</span>
        </div>
        <p v-else class="muted">{{ t('identity.none') }}</p>
        <h3>{{ t('identity.effectivePermissions') }}</h3>
        <div class="grants effective">
          <span v-for="key of data.permissions" :title="key" :key="key">{{ labels[key] || key }}</span>
        </div>
        <p class="muted" v-if="policyNote(data.permissions)">
          {{
            t('identity.accountSiteOrGroupAdministrationExcludesManual')
          }}
        </p>
        <form v-if="editing && data.editable" class="selection" @submit.prevent="confirm = true">
          <label
            v-for="g in data.groups.filter((group) => !['guest', 'member'].includes(group.key))"
            :key="g.id"
            :class="{ locked: !data.assignable_ids.includes(g.id) }"
          >
            <input
              type="checkbox"
              v-model="selected"
              :data-group="g.key"
              :value="g.id"
              :disabled="!data.assignable_ids.includes(g.id) || busy"
            />
            <span
              ><strong>{{ groupName(g) }}</strong
              ><small>{{ names(g.permissions) }}</small></span
            >
          </label>
          <div class="actions">
            <button class="btn primary" :disabled="!changes.length || busy">
              {{ t('identity.reviewChanges') }}
            </button>
            <button class="btn border" type="button" @click="cancel">{{ t('common.cancel') }}</button>
          </div>
        </form>
      </div>
    </template>
    <Dialog v-if="confirm && data" :title="t('identity.confirmChanges')" @close="confirm = false">
      <Author :author="data.user" :stamp="'#' + data.user.id" />
      <div v-for="g of changes" :key="g.id" class="submission-row">
        <strong>{{ groupName(g) }}</strong> {{ selected.includes(g.id) ? t('identity.grant') : t('common.remove') }}
      </div>
      <p class="access-warning">
        {{
          t('identity.changesTakeEffectImmediatelyRemovingPublishingPrivileges')
        }}
      </p>
      <button :disabled="busy" class="btn primary confirm-access" @click="save">
        {{ t('identity.confirmChange') }}
      </button>
    </Dialog>
  </details>
</template>
<style scoped>
.access-panel h3 {
  margin: 20px 0 10px;
  font-size: 15px;
  font-weight: 550;
}
.grants {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
}
.grants span {
  font-size: 13px;
  padding: 4px 8px;
  color: var(--action);
  border-radius: 6px;
  background: var(--accent);
}
.access-search {
  display: flex;
  align-items: flex-end;
  gap: 14px;
  margin: 22px 0;
  max-width: 500px;
}
.access-search label {
  margin: 0;
  flex: 1;
  min-width: 0;
}
.access-info {
  padding: 20px;
  border: 1px solid var(--edge);
  border-radius: 16px;
}
.selection {
  margin-top: 14px;
}
.selection label {
  display: flex;
  gap: 14px;
  align-items: center;
  border-top: 1px solid var(--edge);
  padding: 14px 0;
  cursor: pointer;
}
.selection .locked {
  color: var(--muted);
  cursor: default;
}
.selection label > input {
  width: 18px;
  height: 18px;
  flex: none;
}
.selection label > span {
  display: grid;
  font-size: 15px;
  gap: 4px;
}
.selection small {
  color: var(--muted);
  overflow-wrap: anywhere;
}
.selection .actions,
.access-warning {
  margin: 18px 0;
}
</style>
