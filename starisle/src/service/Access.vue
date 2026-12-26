<script setup lang="ts">
import {
  groupName,
  labels,
  permissionSections,
  permissionHints,
} from './operations';
import { badgeToken, type BadgeStyle } from '../data/catalog';
import Badge from '../components/Badge.vue';
import { computed, nextTick, ref } from 'vue';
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
  badge_style?: BadgeStyle;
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
const managing = computed(
  () => staff.value && (route.path === '/manage' || !!route.query.access),
);
const mayAssign = computed(() => can('identity.manage'));
const requestedId = Number(route.query.group);
const requested = ref<Group>();
const stamp = (u: PublicUser) =>
  (u.username ? '@' + u.username + ' · ' : '') + '#' + u.id;
const target = ref(String(route.query.access || '')),
  busy = ref(false),
  error = ref(''),
  editing = ref(false);
const resultPanel = ref<HTMLElement>();
const data = ref<Access>(),
  selected = ref<number[]>([]),
  confirm = ref(false);
const names = (keys: string[]) =>
  keys.map((p) => labels.value[p] || p).join(t('identity.separator'));
const granted = computed(
  () =>
    data.value?.groups.filter((g) => data.value?.group_ids.includes(g.id)) ||
    [],
);
const choices = computed(() =>
  (data.value?.groups || [])
    .filter((group) => !['guest', 'member'].includes(group.key))
    .sort(
      (a, b) => Number(b.id === requestedId) - Number(a.id === requestedId),
    ),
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
async function showRequest() {
  if (
    !mayAssign.value ||
    !Number.isSafeInteger(requestedId) ||
    requestedId <= 0
  )
    return;
  try {
    const { groups } = await api<{ groups: Group[] }>('admin/identity/groups');
    requested.value = groups.find(
      (g) => g.id === requestedId && !['guest', 'member'].includes(g.key),
    );
  } catch (e) {
    error.value = problem(e);
  }
}
async function inspect(preselect = true) {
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
    // A deep link can suggest one group. Always use the fresh server snapshot
    // for the actual selection and require a separate confirmation.
    if (
      preselect &&
      next.editable &&
      next.assignable_ids.includes(requestedId) &&
      !selected.value.includes(requestedId)
    ) {
      requested.value = next.groups.find((g) => g.id === requestedId);
      selected.value.push(requestedId);
      editing.value = true;
    }
    // Keep the verified account and the suggested group together on small screens.
    await nextTick();
    const panel = resultPanel.value;
    if (panel && panel.getBoundingClientRect().top > window.innerHeight / 2) {
      panel.scrollIntoView({ block: 'start' });
    }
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
    await inspect(false);
  }
}
if (route.query.access && staff.value) void inspect();
else if (managing.value && requestedId) void showRequest();
</script>
<template>
  <section class="access-panel">
    <template v-if="!managing">
      <div class="spread access-head">
        <h2>{{ t('identity.myAccess') }}</h2>
        <router-link
          v-if="staff"
          class="text-link manage-access"
          to="/manage?tab=access"
        >
          {{ t('identity.memberAccess') }} <Icon name="arrow-right" />
        </router-link>
      </div>
      <details class="self-access">
        <summary>
          {{ t('identity.myEffectivePermissions') }} · {{ identity.permissions.length }}
        </summary>
        <div
          class="self-grants"
          v-for="section in permissionSections(identity.permissions)"
          :key="section.title"
        >
          <strong>{{ section.title }}</strong>
          <div class="grants">
            <span
              v-for="key in section.keys"
              :title="permissionHints[key]"
              :key="key"
              >{{ labels[key] || key }}</span
            >
          </div>
        </div>
        <p class="muted" v-if="policyNote(identity.permissions)">
          {{ t('identity.yourAdministrativeRoleExcludesManualReview') }}
        </p>
      </details>
    </template>
    <template v-else>
      <div class="spread manager-heading">
        <div>
          <h2>
            {{
              mayAssign ? t('identity.membershipTitle') : t('identity.inspectAccess')
            }}
          </h2>
          <p>{{ mayAssign ? t('identity.accessHelp') : t('identity.readOnlyHelp') }}</p>
        </div>
        <router-link v-if="mayAssign" to="/manage?tab=groups" class="btn border">
          <Icon name="shield-check" /> {{ t('identity.manageGroups') }}
        </router-link>
      </div>
      <div class="requested" v-if="requested">
        <span>{{ t('identity.targetGroup') }}</span>
        <Badge :badge="badgeToken(requested.badge_style)" />
        <strong>{{ groupName(requested) }}</strong>
        <router-link
          class="icon-btn"
          to="/manage?tab=access"
          :aria-label="t('common.cancel')"
          ><Icon name="x"
        /></router-link>
      </div>
      <form @submit.prevent="inspect()" class="access-search">
        <label class="field"
          >{{ t('identity.searchMember')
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
        <button class="btn primary" :disabled="!target || busy">
          {{ t('identity.inspect') }}
        </button>
      </form>
      <p v-if="error" role="alert">{{ error }}</p>
      <div ref="resultPanel" class="access-info" v-if="data">
        <div class="spread access-head">
          <Author :author="data.user" :stamp="stamp(data.user)" />
          <button
            class="btn border edit-access"
            v-if="data.editable && !editing"
            @click="editing = true"
          >
            {{ t('identity.editGroups') }}
          </button>
          <small v-else-if="!data.editable" class="muted">{{
            data.user.id === me.id
              ? t('identity.cannotChangeYourOwnAccess')
              : data.user.is_operator
                ? t('identity.protectedMember')
                : mayAssign
                  ? t('identity.assignNotAllowed')
                  : t('common.readOnly')
          }}</small>
        </div>
        <p
          v-if="requested && data.group_ids.includes(requested.id)"
          class="muted membership-note"
        >
          {{ t('identity.alreadyMember') }}
        </p>
        <h3>{{ t('identity.assignedGroups') }}</h3>
        <div class="grants" v-if="granted.length">
          <span v-for="g in granted" :key="g.id"
            ><Badge :badge="badgeToken(g.badge_style)" /> {{ groupName(g) }}</span
          >
        </div>
        <p v-else class="muted">{{ t('identity.none') }}</p>
        <form
          v-if="editing && data.editable"
          class="selection"
          @submit.prevent="confirm = true"
        >
          <label
            v-for="g in choices"
            :key="g.id"
            :class="{
              locked: !data.assignable_ids.includes(g.id),
              suggested: g.id === requestedId,
            }"
          >
            <input
              type="checkbox"
              v-model="selected"
              :data-group="g.key"
              :value="g.id"
              :disabled="!data.assignable_ids.includes(g.id) || busy"
            />
            <span
              ><strong
                ><Badge :badge="badgeToken(g.badge_style)" /> {{ groupName(g) }}</strong
              ><small>{{ names(g.permissions) }}</small></span
            >
          </label>
          <div class="actions">
            <button class="btn primary" :disabled="!changes.length || busy">
              {{ t('identity.reviewChanges') }}
            </button>
            <button class="btn border" type="button" @click="cancel">
              {{ t('common.cancel') }}
            </button>
          </div>
        </form>
        <template v-else>
          <h3>{{ t('identity.effectivePermissions') }}</h3>
          <div class="grants effective">
            <span v-for="key of data.permissions" :title="key" :key="key">{{
              labels[key] || key
            }}</span>
          </div>
          <p class="muted" v-if="policyNote(data.permissions)">
            {{ t('identity.accountSiteOrGroupAdministrationExcludesManual') }}
          </p>
        </template>
      </div>
    </template>
    <Dialog
      v-if="confirm && data"
      :title="t('identity.confirmChanges')"
      @close="confirm = false"
    >
      <Author :author="data.user" :stamp="stamp(data.user)" />
      <div v-for="g of changes" :key="g.id" class="submission-row membership-change">
        <div>
          <strong>{{ groupName(g) }}</strong>
          <p class="muted">{{ names(g.permissions) }}</p>
        </div>
        <strong>{{
          selected.includes(g.id) ? t('identity.grant') : t('common.remove')
        }}</strong>
      </div>
      <p class="access-warning">
        {{ t('identity.changesTakeEffectImmediatelyRemovingPublishingPrivileges') }}
      </p>
      <button :disabled="busy" class="btn primary confirm-access" @click="save">
        {{ t('identity.confirmChange') }}
      </button>
    </Dialog>
  </section>
</template>
<style scoped>
.access-head,
.requested {
  gap: 12px;
  flex-wrap: wrap;
}
.requested {
  display: inline-flex;
  align-items: center;
  margin-top: 8px;
  font-size: 14px;
  padding: 5px 8px 5px 14px;
  background: var(--accent);
  color: var(--action);
  border-radius: 12px;
  overflow-wrap: anywhere;
}
.self-access {
  margin-top: 12px;
}
.self-access summary {
  color: var(--muted);
  cursor: pointer;
  font-size: 14px;
}
.self-grants {
  display: grid;
  grid-template-columns: 130px minmax(0, 1fr);
  gap: 8px;
  margin-top: 18px;
  font-size: 14px;
  align-items: baseline;
}
.self-grants .grants {
  margin: 0;
}
.membership-note,
.membership-change p {
  margin-top: 6px;
  font-size: 13px;
  overflow-wrap: anywhere;
}
.membership-change > strong {
  flex: none;
}
.access-info .byline {
  max-width: 100%;
  flex-wrap: wrap;
}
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
.grants > span {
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
  scroll-margin-top: 80px;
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
.selection .suggested {
  background: var(--accent);
  border-radius: 10px;
  border: 0;
  padding-inline: 12px;
  margin-bottom: 10px;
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
.selection .actions {
  position: sticky;
  bottom: 0;
  padding: 14px 0;
  background: var(--surface, #fff);
}
.access-warning {
  margin: 18px 0;
}
@media (max-width: 600px) {
  .self-grants {
    grid-template-columns: 1fr;
  }
  .access-panel .access-info {
    padding: 14px;
  }
  .access-search {
    gap: 8px;
  }
  .access-search .btn {
    padding: 0 14px;
  }
}
</style>
