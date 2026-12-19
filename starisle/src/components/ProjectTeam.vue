<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { t, notify, type AuthorRole, state } from '../state'
import {
  self,
  team,
  changeTeam,
  refreshTeam,
  creditName,
  authorRoles,
  type Credit,
  type Act,
} from '../data/collaboration'
import { connected } from '../service/env'
import { can, problem } from '../service/client'
import Badge from './Badge.vue'
import CollaboratorSearch from './CollaboratorSearch.vue'
const props = defineProps<{ projectId: number | string; ownerId: number; credits: Credit[] }>()
const emit = defineEmits<{ reload: [] }>()
const busy = ref(false),
  editing = ref(false),
  confirm = ref(0)
const mine = computed(
  () =>
    self.value.id === props.ownerId &&
    !!state.role &&
    (!connected || can('post.create', 'community.interact')),
)
const rows = computed(() =>
  props.credits.filter(item=>authorRoles.includes(item.role))
    .sort((a, b) => authorRoles.indexOf(a.role) - authorRoles.indexOf(b.role)),
)
const own = computed(() => rows.value.find((i) => i.person.id === self.value.id))
const invites = computed(() => team.value.invitations.filter((row) => row.project_id === props.projectId))
const taken = computed(() => [
  ...rows.value.map((i) => i.person.id),
  ...invites.value.map((i) => i.person.id),
])
const reserved = computed(() => [...rows.value.map((i) => i.role), ...invites.value.map((i) => i.role)])
async function act(action: Act, user_id = 0, role?: AuthorRole, invite_id = 0) {
  if (busy.value) return
  busy.value = true
  confirm.value = 0
  try {
    await changeTeam(props.projectId, action, invite_id, user_id, role)
    emit('reload')
    notify(action === 'invite' ? t('已发送署名邀请', 'Invitation sent') : t('署名已更新', 'Credits updated'))
  } catch (e) {
    notify(problem(e))
  } finally {
    busy.value = false
  }
}
function toggleEdit() {
  editing.value = !editing.value
  confirm.value = 0
}
onMounted(() => {
  if (state.role) refreshTeam().catch((e) => notify(problem(e)))
})
</script>
<template>
  <section class="work-credits">
    <div class="spread">
      <h3>{{ t('团队署名', 'Contributors') }}</h3>
      <button v-if="mine || own" class="text-link edit-credits" @click="toggleEdit">
        {{ editing ? t('完成', 'Done') : mine ? t('管理', 'Manage') : t('编辑', 'Edit') }}
      </button>
    </div>
    <div class="credit-lines">
      <div v-for="m of rows" :key="m.person.id" class="credit-line">
        <PersonLink :id="m.person.id" :name="m.person.name"
          ><Art set="people" :index="m.person.avatar" :label="m.person.name" /><strong class="truncate">{{
            m.person.name
          }}</strong
          ><Badge :badge="m.person.badge"
        /></PersonLink>
        <small>{{ creditName(m.role) }}</small>
        <template v-if="editing && m.person.id !== ownerId && (mine || m.person.id === self.id)">
          <button
            class="text-link"
            v-if="confirm !== m.person.id"
            :disabled="busy"
            @click="confirm = m.person.id"
          >
            {{ mine ? t('移除', 'Remove') : t('退出', 'Leave') }}
          </button>
          <button
            class="text-link confirm-remove"
            v-else
            :disabled="busy"
            @click="act(mine ? 'remove' : 'leave', m.person.id)"
          >
            {{ t('确认', 'Confirm') }}
          </button>
        </template>
      </div>
    </div>
    <template v-if="editing && mine">
      <label v-if="own" class="spread owner-role"
        >{{ t('我的署名', 'My credit')
        }}<select
          :value="own.role"
          :disabled="busy"
          @change="act('role', 0, ($event.target as HTMLSelectElement).value as AuthorRole)"
        >
          <option
            v-for="role of authorRoles"
            :key="role"
            :value="role"
          >
            {{ creditName(role) }}
          </option>
        </select></label
      >
      <div v-for="v of invites" :key="v.id" class="credit-line waiting">
        <PersonLink :id="v.person.id">{{ v.person.name }}</PersonLink
        ><small>{{ creditName(v.role) }} · {{ t('待确认', 'Pending') }}</small
        ><button class="text-link" @click="act('withdraw', 0, undefined, v.id)" :disabled="busy">
          {{ t('撤销', 'Withdraw') }}
        </button>
      </div>
      <CollaboratorSearch
        :roles="reserved"
        :taken="taken"
        :busy="busy"
        @choose="(p, role) => act('invite', p.id, role)"
      />
    </template>
    <router-link to="/messages?tab=invites" v-if="invites.some((i) => i.incoming)" class="text-link"
      >{{ t('查看署名邀请', 'View invitation') }}<Icon name="arrow-right"
    /></router-link>
  </section>
</template>
<style scoped>
.work-credits {
  padding: 17px 0;
  border-top: 1px solid var(--edge);
  border-bottom: 1px solid var(--edge);
  display: grid;
  gap: 14px;
  margin: 16px 0;
  font-size: 14px;
}
.work-credits h3 {
  font-size: 14px;
  font-weight: 600;
}
.work-credits .text-link {
  font-size: 13px;
}
.credit-lines {
  display: flex;
  flex-wrap: wrap;
  gap: 14px 25px;
}
.credit-line {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
  max-width: 100%;
  flex-wrap: wrap;
}
.credit-line small {
  font-size: 12px;
  color: var(--muted);
}
.credit-line .person-link {
  max-width: 190px;
}
.credit-line :deep(.people) {
  width: 28px;
  height: 28px;
  flex: none;
}
.owner-role {
  font-size: 13px;
}
.owner-role select {
  border: 1px solid var(--edge);
  background: white;
  color: inherit;
  border-radius: 7px;
  padding: 6px;
  font: inherit;
}
.confirm-remove {
  color: #9c472d;
}
</style>
