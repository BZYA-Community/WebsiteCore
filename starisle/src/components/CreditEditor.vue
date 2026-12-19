<script setup lang="ts">
import { computed } from 'vue';
import { type WorkDraft, type AuthorRole } from '../store';
import { t } from '../locales';
import { self, authorRoles, creditName } from '../data/collaboration';
import { connected } from '../service/env';
import { can } from '../service/client';
import type { Person } from '../data/catalog';
import CollaboratorSearch from './CollaboratorSearch.vue';
const props = defineProps<{ draft: WorkDraft }>();
const emit = defineEmits<{ patch: [fields: Partial<WorkDraft>] }>();
const creatorRole = computed({
  get: () => props.draft.creatorRole,
  set: (value) => emit('patch', { creatorRole: value }),
});
const selected = computed(() => props.draft.invites || []);
const taken = computed(() => [
  self.value.id,
  ...selected.value.map((x) => x.user_id),
]);
function add(person: Person, role: AuthorRole) {
  if (!taken.value.includes(person.id))
    emit('patch', {
      invites: [
        ...selected.value,
        { user_id: person.id, role, name: person.name },
      ],
    });
}
function setRole(index: number, event: Event) {
  const role = (event.target as HTMLSelectElement).value as AuthorRole;
  emit('patch', {
    invites: selected.value.map((invite, i) =>
      i === index ? { ...invite, role } : invite,
    ),
  });
}
</script>
<template>
  <section v-if="!connected || can('community.interact')" class="credit-editor">
    <label class="spread"
      >{{ t('common.myCredit') }}
      <select v-model="creatorRole" class="creator-role">
        <option v-for="r in authorRoles" :key="r" :value="r">
          {{ creditName(r) }}
        </option>
      </select></label
    >
    <div v-for="(i, index) in selected" :key="i.user_id" class="credit-row">
      <span class="truncate">{{ i.name }}</span
      ><select class="creator-role" :value="i.role" @change="setRole(index, $event)" :aria-label="i.name + ' · ' + t('writer.credit')">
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
        @click="emit('patch', {invites:selected.filter((_, n) => n!==index)})"
        :aria-label="t('common.remove') + ' ' + i.name"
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
        ? t('writer.firstAndSecondAuthorshipCanBeShared')
        : t('writer.creditsAppearAfterAcceptanceOnDevice')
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
