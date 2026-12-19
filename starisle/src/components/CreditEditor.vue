<script setup lang="ts">
import { computed } from 'vue'
import { t, type WorkDraft, type AuthorRole } from '../state'
import { self, authorRoles, creditName } from '../data/collaboration'
import { connected } from '../service/env'
import { can } from '../service/client'
import type { Person } from '../data/catalog'
import CollaboratorSearch from './CollaboratorSearch.vue'
const props = defineProps<{ draft: WorkDraft }>()
const selected = computed(() => props.draft.invites || [])
const taken = computed(() => [self.value.id, ...selected.value.map((x) => x.user_id)])
function add(person: Person, role: AuthorRole) {
  if (!taken.value.includes(person.id))
    props.draft.invites = [...selected.value, { user_id: person.id, role, name: person.name }]
}
</script>
<template>
  <section v-if="!connected || can('community.interact')" class="credit-editor">
    <label class="spread"
      >{{ t('我的署名', 'My credit') }}
      <select v-model="draft.creatorRole" class="creator-role">
        <option v-for="r in authorRoles" :key="r" :value="r">
          {{ creditName(r) }}
        </option>
      </select></label
    >
    <div v-for="(i, index) in selected" :key="i.user_id" class="credit-row">
      <span class="truncate">{{ i.name }}</span
      ><select class="creator-role" v-model="i.role" :aria-label="i.name + ' · ' + t('署名', 'Credit')">
        <option
          v-for="r in authorRoles"
          :key="r"
          :value="r"
        >
          {{ creditName(r) }}
        </option>
      </select>
      <button
        type="button"
        class="icon-btn"
        @click="draft.invites?.splice(index, 1)"
        :aria-label="t('移除', 'Remove') + ' ' + i.name"
      >
        <Icon name="x" />
      </button>
    </div>
    <CollaboratorSearch
      :taken="taken"
      :roles="[draft.creatorRole || 'first', ...selected.map((x) => x.role)]"
      @choose="add"
    />
    <small>{{
      connected
        ? t(
            '可设置多位第一作者或第二作者。审核通过后发送邀请，接受后公开署名。',
            'First and second authorship can be shared. Invitations follow approval and require acceptance.',
          )
        : t('接受邀请后显示署名，仅保存在本机。', 'Credits appear after acceptance on this device.')
    }}</small>
  </section>
</template>
<style scoped>
.credit-editor {
  display: grid;
  gap: 10px;
  min-width: 0;
  font-size: 14px;
  line-height: 1.55;
}
.credit-editor label {
  font-weight: 600;
}
.creator-role {
  color: inherit;
  font: inherit;
  font-weight: 400;
  background: white;
  border: 1px solid var(--edge);
  font-size: 13px;
  border-radius: 7px;
  padding: 6px;
  max-width: 59%;
}
.credit-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  gap: 7px;
  align-items: center;
}
.credit-editor small {
  color: var(--muted);
  font-size: 12px;
}
</style>
