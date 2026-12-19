<script setup lang="ts">
import { ref, watch } from 'vue'
import { t, type AuthorRole } from '../state'
import { authorRoles, creditName, findPeople } from '../data/collaboration'
import type { Person } from '../data/catalog'
import { connected } from '../service/env'
import { problem } from '../service/client'
import Badge from './Badge.vue'
const props = defineProps<{ taken: number[]; roles: string[]; busy?: boolean }>()
const emit = defineEmits<{ choose: [person: Person, role: AuthorRole] }>()
// Keep the suggested rank convenient without reserving ranks for one person.
const role = ref<AuthorRole>(props.roles.includes('first') ? 'second' : 'first'),
  query = ref(''),
  people = ref<Person[]>([]),
  issue = ref(''),
  loading = ref(false),
  visible = ref(false)
let generation = 0
async function search() {
  const key = ++generation
  people.value = []
  issue.value = ''
  if (!query.value.trim()) return
  loading.value = true
  try {
    const list = await findPeople('authors', query.value)
    if (key !== generation) return
    people.value = list.filter((p) => !props.taken.includes(p.id))
    if (!people.value.length) issue.value = t('没有可添加的成员。', 'No eligible members found.')
  } catch (e) {
    if (key === generation) issue.value = problem(e)
  } finally {
    if (key === generation) loading.value = false
  }
}
watch([role, visible], () => {
  ++generation
  issue.value = ''
  query.value = ''
  people.value = []
  loading.value = false
})
function choose(p: Person) {
  emit('choose', p, role.value)
  visible.value = false
}
</script>
<template>
  <div class="collab-search">
    <button
      type="button"
      v-if="!visible"
      class="text-link add-member"
      :disabled="busy || taken.length >= 12"
      @click="visible = true"
    >
      <Icon name="plus" />{{ t('添加成员', 'Add a member') }}
    </button>
    <template v-else>
      <div class="spread">
        <select class="select-credit" aria-label="Role" v-model="role">
          <option v-for="r of authorRoles" :key="r" :value="r">{{ creditName(r) }}</option>
        </select>
        <button type="button" class="icon-btn" :aria-label="t('取消', 'Cancel')" @click="visible = false">
          <Icon name="x" />
        </button>
      </div>
      <div class="lookup">
        <input
          v-model="query"
          type="search"
          maxlength="64"
          :placeholder="
              connected
                ? t('输入完整用户名', 'Exact username')
                : t('输入昵称', 'Name')
          "
          @keydown.enter.prevent="search"
          :aria-label="t('搜索成员', 'Find member')"
        />
        <button
          type="button"
          class="icon-btn"
          :aria-label="t('查找', 'Search')"
          @click="search"
          :disabled="loading"
        >
          <Icon name="magnifying-glass" />
        </button>
      </div>
      <small v-if="loading">{{ t('查找中…', 'Searching…') }}</small>
      <small role="status" v-if="issue">{{ issue }}</small>
      <div class="found">
        <div class="spread" v-for="p of people" :key="p.id">
          <PersonLink :id="p.id"
            ><Art set="people" :index="p.avatar" :label="p.name" /><span class="truncate">{{ p.name }}</span
            ><Badge :badge="p.badge"
          /></PersonLink>
          <button type="button" class="text-link invite-person" :disabled="busy" @click="choose(p)">
            {{ t('添加', 'Add') }}
          </button>
        </div>
      </div>
    </template>
  </div>
</template>
<style scoped>
.collab-search {
  display: grid;
  gap: 9px;
  min-width: 0;
}
.lookup {
  display: flex;
  align-items: center;
  border: 1px solid var(--edge);
  border-radius: 9px;
  background: white;
}
.lookup input {
  border: 0;
  min-width: 0;
  flex: 1;
  background: none;
  padding: 9px 0 9px 10px;
  color: inherit;
  font: inherit;
  font-size: 13px;
}
.select-credit {
  font: inherit;
  font-size: 13px;
  color: inherit;
  background: white;
  border: 1px solid var(--edge);
  border-radius: 7px;
  padding: 6px;
}
.found {
  max-height: 220px;
  overflow: auto;
  display: grid;
  gap: 6px;
}
.found .person-link {
  max-width: calc(100% - 48px);
}
.found :deep(.people) {
  width: 27px;
  height: 27px;
  flex: none;
}
.add-member {
  justify-self: start;
}
</style>
