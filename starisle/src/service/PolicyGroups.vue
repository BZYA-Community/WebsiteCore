<script setup lang="ts">
import { ref, computed } from 'vue'
import GroupBadgeEditor from './GroupBadgeEditor.vue'
import type { BadgeStyle } from '../data/catalog'
import { api, can, readIdentity, problem, identity } from './client'
import { labels, groupName } from './operations'
import { notify, t } from '../state'
import Dialog from '../components/Dialog.vue'
type Group = {
  id: number
  key: string
  name: string
  description: string
  permissions: string[]
  builtin: boolean
  badge_style?: BadgeStyle
  operator_badge?: BadgeStyle
}
const all = ref<Group[]>([]),
  grants = ref<string[]>([]),
  selected = ref<Group>(),
  deleting = ref(false),
  sending = ref(false),
  confirm = ref(false),
  error = ref('')
const groupHint = (g: Group) => {
  const hints: Record<string, string> = {
    guest: t('访客和未完成验证的账号自动继承。', 'Applies to guests and unverified accounts.'),
    member: t('完成联系方式验证后，成员自动继承。', 'Granted after contact verification.'),
    admin: t(
      '管理社区。投稿仍按内容类型执行审核。',
      'Community administration. Submissions are still subject to review.',
    ),
    reviewer: t(
      '处理分配给自己的审核任务，不包含账号或权限管理。',
      'Review assigned tasks without access to account or permission management.',
    ),
  }
  return g.builtin ? hints[g.key] || g.description : g.description
}
const inherited = (g: Group) => ['guest', 'member'].includes(g.key)
const available = (key: string) =>
  can(key) &&
  !(
    selected.value &&
    inherited(selected.value) &&
    ['teacher.contact', 'creator.verified', 'rewards.manage', 'taxonomy.manage'].includes(key)
  )
const isOperator = computed(() => !!identity.value.user?.is_operator)
const adminGroup = computed(() => all.value.find((g) => g.key === 'admin' && g.builtin))
const editable = (g: Group) => g.permissions.every((p) => can(p))
const shown = computed(() => grants.value.map((key) => ({ key, label: labels.value[key] || key })))
async function load() {
  try {
    const [p, g] = await Promise.all([
      api<{ permissions: { key: string }[] }>('admin/identity/permissions'),
      api<{ groups: Group[] }>('admin/identity/groups'),
    ])
    all.value = g.groups
    grants.value = p.permissions.map((i) => i.key)
  } catch (e) {
    error.value = problem(e)
  }
}
function edit(g?: Group) {
  error.value = ''
  confirm.value = false
  deleting.value = false
  selected.value = g
    ? { ...g, name: groupName(g), permissions: [...g.permissions] }
    : { id: 0, key: '', name: '', description: '', permissions: [], builtin: false }
}
function close() {
  if (!sending.value) {
    selected.value = undefined
    error.value = ''
  }
}
async function save() {
  const g = selected.value
  if (!g || sending.value) return
  if (!confirm.value) {
    confirm.value = true
    return
  }
  sending.value = true
  try {
    if (deleting.value)
      await api('admin/identity/groups?id=' + g.id, undefined, undefined, undefined, 'DELETE')
    else {
      const original = all.value.find((x) => x.id === g.id)
      await api(
        'admin/identity/groups',
        original && g.name === groupName(original) ? { ...g, name: original.name } : g,
      )
    }
    notify(deleting.value ? t('权限组已移除', 'Group removed') : t('权限组已保存', 'Group saved'))
    selected.value = undefined
    error.value = ''
    await readIdentity()
    if (can('identity.manage')) await load()
  } catch (e) {
    error.value = problem(e)
    confirm.value = false
    deleting.value = false
  } finally {
    sending.value = false
  }
}
void load()
function requestDelete() {
  deleting.value = true
  confirm.value = true
}
</script>
<template>
  <section class="policy-groups">
    <div class="spread manager-heading">
      <div>
        <h2>{{ t('权限组', 'Groups') }}</h2>
        <p>
          {{
            t(
              '成员可以同时加入多个组。只能授予自己已有的权限，运维身份不能通过分组授予。',
              'Members can belong to several groups. Delegate only your own grants. Groups cannot confer operator status.',
            )
          }}
        </p>
      </div>
      <button type="button" class="btn primary add-group" @click="edit()">
        <Icon name="plus" />{{ t('新建权限组', 'New group') }}
      </button>
    </div>
    <p role="alert" v-if="error && !selected">{{ error }}</p>
    <article class="admin-row" data-key="operator" v-if="adminGroup && isOperator">
      <div>
        <strong>{{ t('运维账号', 'Operator') }}</strong>
        <p>
          {{
            t('专属标记，仅影响运维账号的公开显示。', 'An independent display setting for operator accounts.')
          }}
        </p>
      </div>
      <GroupBadgeEditor
        operator
        :id="adminGroup.id"
        :current="adminGroup.operator_badge"
        :name="t('运维', 'Operator')"
        @saved="load"
      />
    </article>
    <article class="admin-row" v-for="g in all" :key="g.id" :data-key="g.key">
      <div>
        <strong>{{ groupName(g) }}</strong>
        <p>
          {{
            groupHint(g) ||
            g.permissions.map((p) => labels[p] || p).join(t('、', ', ')) ||
            t('暂无权限', 'No permissions')
          }}
        </p>
      </div>
      <div class="group-buttons">
        <GroupBadgeEditor
          v-if="isOperator"
          :id="g.id"
          :current="g.badge_style"
          :name="groupName(g)"
          @saved="load"
        />
        <button class="btn border" @click="edit(g)">
          {{ editable(g) ? t('编辑', 'Edit') : t('查看', 'Inspect') }}
        </button>
      </div>
    </article>
    <Dialog
      v-if="selected"
      @close="close"
      :title="
        confirm
          ? t('确认权限变更', 'Confirm changes')
          : selected.id
            ? selected.name
            : t('新建权限组', 'New group')
      "
    >
      <form class="ops-form group-form" @submit.prevent="save">
        <template v-if="confirm">
          <strong>{{ deleting ? t('移除', 'Remove') : t('保存', 'Save') }} · {{ selected.name }}</strong>
          <p class="muted">
            {{
              deleting
                ? t('仅未分配的自定义组可以移除。', 'Only unassigned custom groups may be removed.')
                : t('变更应用到该组所有成员。', 'Changes apply to all group members.')
            }}
          </p>
          <p v-if="!deleting">
            {{
              selected.permissions.map((k) => labels[k] || k).join(t('、', ', ')) ||
              t('暂无权限', 'No permissions')
            }}
          </p>
        </template>
        <template v-else>
          <div class="split">
            <label class="field"
              >{{ t('名称', 'Name')
              }}<input
                name="groupName"
                required
                maxlength="100"
                v-model.trim="selected.name"
                :disabled="!editable(selected)"
            /></label>
            <label class="field" v-if="!selected.id"
              >{{ t('标识', 'Key')
              }}<input
                name="key"
                required
                pattern="[a-z][a-z0-9_]{0,63}"
                placeholder="course_team"
                v-model="selected.key"
                :disabled="!!selected.id"
            /></label>
          </div>
          <label class="field"
            >{{ t('说明', 'Description')
            }}<input
              name="description"
              maxlength="500"
              v-model.trim="selected.description"
              :disabled="!editable(selected)"
          /></label>
          <p v-if="inherited(selected)" class="muted">
            {{
              t(
                '这是自动加入的基础组，修改会影响所有对应用户。',
                'This affects all accounts in this automatic group.',
              )
            }}
          </p>
          <div class="grant-list">
            <label v-for="g in shown" :key="g.key" class="flag" :title="g.key">
              <input
                type="checkbox"
                :value="g.key"
                v-model="selected.permissions"
                :disabled="!available(g.key) || !editable(selected)"
              />{{ g.label }}
            </label>
          </div>
        </template>
        <p role="alert" v-if="error">{{ error }}</p>
        <div class="actions">
          <button
            type="button"
            v-if="!confirm && selected.id && !selected.builtin && editable(selected)"
            class="text-link remove-group"
            @click="requestDelete"
          >
            {{ t('移除权限组', 'Remove group') }}
          </button>
          <button type="button" class="btn border" @click="confirm ? (confirm = deleting = false) : close()">
            {{ t('取消', 'Cancel') }}
          </button>
          <button class="btn primary" v-if="editable(selected)" :disabled="sending">
            {{ confirm ? t('确认', 'Confirm') : t('保存', 'Save') }}
          </button>
        </div>
      </form>
    </Dialog>
  </section>
</template>
<style>
.grant-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  border-block: 1px solid var(--edge);
  padding-block: 15px;
}
.grant-list .flag {
  font-size: 13px;
}
.grant-list .flag:has(input:disabled) {
  color: var(--muted);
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
  .policy-groups .group-buttons {
    justify-content: flex-start;
  }
}
.remove-group {
  margin-right: auto;
  color: #953e33;
}
@media (max-width: 460px) {
  .grant-list {
    grid-template-columns: 1fr;
  }
}
</style>
