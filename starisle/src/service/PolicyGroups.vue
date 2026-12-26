<script setup lang="ts">
import { ref, computed } from 'vue';
import GroupBadgeEditor from './GroupBadgeEditor.vue';
import BadgeFields from './BadgeFields.vue';
import Badge from '../components/Badge.vue';
import { badgeChange, badgeDraft, badgeValue } from './group-badge';
import { badgeToken, type BadgeStyle } from '../data/catalog';
import { api, can, readIdentity, problem, identity } from './client';
import {
  labels,
  groupName,
  permissionSections,
  permissionHints,
} from './operations';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
type Group = {
  id: number;
  key: string;
  name: string;
  description: string;
  permissions: string[];
  builtin: boolean;
  badge_style?: BadgeStyle;
  operator_badge?: BadgeStyle;
};
const all = ref<Group[]>([]),
  grants = ref<string[]>([]),
  selected = ref<Group>(),
  deleting = ref(false),
  sending = ref(false),
  confirm = ref(false),
  error = ref('');
const badge = ref(badgeDraft());
const lastCreated = ref(0);
const initial = computed(() =>
  all.value.find((g) => g.id === selected.value?.id),
);
const canStyle = computed(() => !!identity.value.can_manage_badges);
const owner = computed(() => !!identity.value.identity_owner);
const includesMe = computed(() => {
  const roles = identity.value.user?.roles;
  const g = selected.value;
  return (
    !!g?.id &&
    owner.value &&
    (inherited(g) || (Array.isArray(roles) && roles.includes(g.key)))
  );
});
const reviewConflict = computed(() => {
  const selectedKeys = selected.value?.permissions;
  return (
    !!selectedKeys?.includes('content.review') &&
    ['user.manage', 'site.manage', 'identity.manage'].some((key) =>
      selectedKeys.includes(key),
    )
  );
});
const groupHint = (g: Group) => {
  const hints: Record<string, string> = {
    guest: t('identity.appliesToGuestsAndUnverifiedAccounts'),
    member: t('identity.grantedAfterContactVerification'),
    admin: t(
      'identity.communityAdministrationSubmissionsAreStillSubjectReview',
    ),
    reviewer: t('identity.reviewAssignedTasksWithoutAccessAccountOr'),
  };
  const defaults: Record<string, string> = {
    guest: 'Automatic identity for anonymous and unverified visitors.',
    member: 'Automatic identity after contact verification.',
    admin: 'Community administration; publication still requires review.',
    reviewer: 'Review assigned content; no user or identity administration.',
  };
  return g.builtin && (!g.description || g.description === defaults[g.key])
    ? hints[g.key] || g.description
    : g.description;
};
const inherited = (g: Group) => ['guest', 'member'].includes(g.key);
const available = (key: string) =>
  (can(key) ||
    (owner.value &&
      (!includesMe.value || !!initial.value?.permissions.includes(key)))) &&
  !(
    selected.value &&
    inherited(selected.value) &&
    [
      'teacher.contact',
      'creator.verified',
      'rewards.manage',
      'taxonomy.manage',
    ].includes(key)
  );
const adminGroup = computed(() =>
  all.value.find((g) => g.key === 'admin' && g.builtin),
);
const editable = (g: Group) =>
  owner.value || g.permissions.every((p) => can(p));
const shown = computed(() => permissionSections(grants.value));
async function load() {
  try {
    const [p, g] = await Promise.all([
      api<{ permissions: { key: string }[] }>('admin/identity/permissions'),
      api<{ groups: Group[] }>('admin/identity/groups'),
    ]);
    all.value = g.groups;
    grants.value = p.permissions.map((i) => i.key);
  } catch (e) {
    error.value = problem(e);
  }
}
function edit(g?: Group) {
  error.value = '';
  confirm.value = false;
  deleting.value = false;
  badge.value = badgeDraft(g?.badge_style);
  selected.value = g
    ? {
        ...g,
        name: groupName(g),
        description: groupHint(g),
        permissions: [...g.permissions],
      }
    : {
        id: 0,
        key: '',
        name: '',
        description: '',
        permissions: [],
        builtin: false,
      };
}
function close() {
  if (!sending.value) {
    selected.value = undefined;
    error.value = '';
  }
}
async function save() {
  const g = selected.value;
  if (!g || sending.value) return;
  if (!confirm.value) {
    if (!g.id && !g.key)
      g.key = 'group_' + crypto.randomUUID().replaceAll('-', '');
    confirm.value = true;
    return;
  }
  sending.value = true;
  try {
    if (deleting.value)
      await api(
        'admin/identity/groups?id=' + g.id,
        undefined,
        undefined,
        undefined,
        'DELETE',
      );
    else {
      const original = initial.value;
      const result = await api<{ groups: Group[] }>('admin/identity/groups', {
        id: g.id,
        key: g.key,
        name:
          original && g.name === groupName(original) ? original.name : g.name,
        description:
          original && g.description === groupHint(original)
            ? original.description
            : g.description,
        permissions: g.permissions,
        badge_change: canStyle.value
          ? badgeChange(badge.value, g.name, original?.badge_style)
          : undefined,
      });
      if (!g.id) lastCreated.value = result.groups[0].id;
    }
    if (g.id) {
      lastCreated.value = 0;
      notify(
        deleting.value ? t('identity.groupRemoved') : t('identity.groupSaved'),
      );
    }
    selected.value = undefined;
    error.value = '';
    await readIdentity();
    if (can('identity.manage')) await load();
  } catch (e) {
    error.value = problem(e);
    confirm.value = false;
    deleting.value = false;
  } finally {
    sending.value = false;
  }
}
void load();
function requestDelete() {
  deleting.value = true;
  confirm.value = true;
}
</script>
<template>
  <section class="policy-groups">
    <div class="spread manager-heading">
      <div>
        <h2>{{ t('identity.groups') }}</h2>
        <p>
          {{
            owner
              ? t('identity.ownerHelp')
              : t('identity.membersCanBelongSeveralGroupsDelegateOnly')
          }}
        </p>
      </div>
      <button type="button" class="btn primary add-group" @click="edit()">
        <Icon name="plus" />{{ t('identity.newGroup') }}
      </button>
    </div>
    <p role="alert" v-if="error && !selected">{{ error }}</p>
    <div
      v-if="lastCreated && all.some((g) => g.id === lastCreated)"
      class="group-created"
      role="status"
    >
      <div>
        <strong>{{ all.find((g) => g.id === lastCreated)?.name }}</strong>
        <p>{{ t('identity.assignGroupAfterSave') }}</p>
      </div>
      <router-link
        class="text-link"
        :to="{ path: '/manage', query: { tab: 'access', group: lastCreated } }"
      >
        {{ t('identity.assignMember') }} <Icon name="arrow-right" />
      </router-link>
    </div>
    <article class="admin-row" data-key="operator" v-if="adminGroup && canStyle">
      <div>
        <strong>{{ t('identity.operator') }}</strong>
        <p>
          {{ t('identity.independentDisplaySettingOperatorAccounts') }}
        </p>
      </div>
      <GroupBadgeEditor
        operator
        :id="adminGroup.id"
        :current="adminGroup.operator_badge"
        :name="t('identity.operatorShort')"
        @saved="load"
      />
    </article>
    <article class="admin-row" v-for="g in all" :key="g.id" :data-key="g.key">
      <div>
        <strong>{{ groupName(g) }}</strong>
        <p>
          {{
            groupHint(g) ||
            g.permissions.map((p) => labels[p] || p).join(t('identity.separator')) ||
            t('identity.noPermissions')
          }}
        </p>
      </div>
      <div class="group-buttons">
        <GroupBadgeEditor
          v-if="canStyle"
          :id="g.id"
          :current="g.badge_style"
          :name="groupName(g)"
          @saved="load"
        />
        <router-link
          v-if="!inherited(g) && editable(g)"
          class="btn border add-member"
          :to="{ path: '/manage', query: { tab: 'access', group: g.id } }"
        >
          <Icon name="plus" /> {{ t('identity.assignMember') }}
        </router-link>
        <button class="btn border" @click="edit(g)">
          {{ editable(g) ? t('common.edit') : t('identity.viewDetails') }}
        </button>
      </div>
    </article>
    <Dialog
      v-if="selected"
      @close="close"
      :title="
        confirm
          ? t('identity.confirmPermissionChanges')
          : selected.id
            ? selected.name
            : t('identity.newGroup')
      "
    >
      <form class="ops-form group-form" @submit.prevent="save">
        <template v-if="confirm">
          <strong
            >{{ deleting ? t('common.remove') : t('common.save') }} ·
            {{ selected.name }}</strong
          >
          <p class="muted">
            {{
              deleting
                ? t('identity.onlyUnassignedCustomGroupsMayBeRemoved')
                : t('identity.changesApplyToAllGroupMembers')
            }}
          </p>
          <div v-if="!deleting && canStyle" class="group-confirm-badge">
            <Badge
              v-if="badge.mode === 'custom'"
              :badge="badgeToken(badgeValue(badge, selected.name))"
              expanded
            />
            <span v-else>{{
              badge.mode === 'hidden'
                ? t('identity.hideBadge')
                : t('identity.defaultForRole')
            }}</span>
          </div>
          <p v-if="!deleting">
            {{
              selected.permissions
                .map((k) => labels[k] || k)
                .join(t('identity.separator')) || t('identity.noPermissions')
            }}
          </p>
        </template>
        <template v-else>
          <div class="split">
            <label class="field"
              >{{ t('common.name')
              }}<input
                name="groupName"
                required
                maxlength="100"
                v-model.trim="selected.name"
                :disabled="!editable(selected)"
            /></label>
            <label class="field" v-if="!selected.id"
              >{{ t('identity.keyOptional')
              }}<input
                name="key"
                pattern="[a-z][a-z0-9_]{0,63}"
                :placeholder="t('identity.keyAutomatic')"
                v-model="selected.key"
                :disabled="!!selected.id"
            /></label>
          </div>
          <label class="field"
            >{{ t('common.description')
            }}<input
              name="description"
              maxlength="500"
              v-model.trim="selected.description"
              :disabled="!editable(selected)"
          /></label>
          <p v-if="inherited(selected)" class="muted">
            {{ t('identity.affectsAllAccountsAutomaticGroup') }}
          </p>
          <p v-if="includesMe && !inherited(selected)" class="muted">
            {{ t('identity.affectsMe') }}
          </p>
          <BadgeFields v-if="canStyle" v-model="badge" :name="selected.name" />
          <div class="grant-list">
            <h3>
              {{ t('identity.verifyGrants') }} · {{ selected.permissions.length }}
            </h3>
            <fieldset v-for="section of shown" :key="section.title">
              <legend>{{ section.title }}</legend>
              <div class="grant-options">
                <label v-for="key of section.keys" :key="key" class="flag">
                  <input
                    type="checkbox"
                    :value="key"
                    v-model="selected.permissions"
                    :disabled="!available(key) || !editable(selected)"
                  />
                  <span
                    >{{ labels[key] || key
                    }}<small v-if="permissionHints[key]">{{
                      permissionHints[key]
                    }}</small></span
                  >
                </label>
              </div>
            </fieldset>
          </div>
        </template>
        <p v-if="reviewConflict && !deleting" class="access-caution">
          {{ t('identity.reviewConflict') }}
        </p>
        <p role="alert" v-if="error">{{ error }}</p>
        <div class="actions">
          <button
            type="button"
            v-if="!confirm && selected.id && !selected.builtin && editable(selected)"
            class="text-link remove-group"
            @click="requestDelete"
          >
            {{ t('identity.removeGroup') }}
          </button>
          <button
            type="button"
            class="btn border"
            @click="confirm ? (confirm = deleting = false) : close()"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            class="btn primary"
            v-if="editable(selected)"
            :disabled="sending || (!deleting && !selected.name.trim())"
          >
            {{ confirm ? t('common.confirm') : t('common.save') }}
          </button>
        </div>
      </form>
    </Dialog>
  </section>
</template>
<style>
dialog:has(.group-form) {
  max-width: min(94vw, 670px);
}
.group-form .actions {
  position: sticky;
  bottom: -1px;
  padding: 14px 0;
  border-top: 1px solid var(--edge);
  background: var(--surface, #fff);
}
.group-form .field {
  margin: 0;
}
.group-form .badge-fields {
  padding: 15px;
  border: 1px solid var(--edge);
  border-radius: 14px;
}
.group-form .muted,
.access-caution {
  font-size: 13px;
  line-height: 1.65;
}
.group-created,
.group-confirm-badge {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  padding: 12px 16px;
  background: var(--accent);
  border-radius: 12px;
  color: var(--action);
  font-size: 14px;
  overflow-wrap: anywhere;
}
.access-caution {
  color: #99510b;
}
.grant-list h3 {
  font-size: 16px;
}
.grant-list fieldset {
  margin: 18px 0 0;
  padding: 12px 0 0;
  border: 0;
  border-top: 1px solid var(--edge);
  min-width: 0;
}
.grant-list legend {
  font-size: 13px;
  color: var(--action);
  font-weight: 600;
  padding: 0 12px 0 0;
}
.grant-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 15px;
}
.group-form .grant-list .flag {
  display: flex;
  gap: 9px;
  font-size: 14px;
  align-items: flex-start;
  cursor: pointer;
}
.grant-list .flag input {
  flex-shrink: 0;
  margin-top: 2px;
}
.grant-list .flag small {
  display: block;
  margin-top: 4px;
  color: var(--muted);
  line-height: 1.55;
  font-size: 12px;
}
.grant-list .flag:has(input:disabled) {
  color: var(--muted);
  cursor: default;
}
.group-buttons {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
  flex-shrink: 0;
  max-width: 100%;
}
@media (max-width: 650px) {
  .policy-groups .admin-row {
    flex-wrap: wrap;
  }
  .policy-groups .admin-row > div:first-child {
    flex: 1 0 100%;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .policy-groups .group-buttons {
    width: 100%;
    justify-content: flex-start;
    gap: 6px;
  }
  .policy-groups .group-buttons .btn {
    padding-inline: 12px;
  }
}
.remove-group {
  margin-right: auto;
  color: #953e33;
}
@media (max-width: 460px) {
  .grant-options {
    grid-template-columns: 1fr;
  }
}
</style>
