<script setup lang="ts">
import { computed, ref } from 'vue';
import { api, problem } from './client';
import {
  type LabelRow,
  type Scope,
  scopes,
  registry,
  loadLabels,
} from './operations';
import { notify } from '../store';
import { t } from '../locales';
import Dialog from '../components/Dialog.vue';
const props = defineProps<{ course?: boolean }>();
const scope = ref<Scope>('subject');
type Group = { id: number; name: string; sort: number; parent_id?: number };
const list = ref<Group[]>([]),
  error = ref(''),
  saving = ref(false);
const blank = (): LabelRow => ({
  name: '',
  english: '',
  id: 0,
  scope: scope.value,
  active: true,
  revision: 0,
  code: '',
  sort: 0,
});
const rows = computed(() =>
  props.course
    ? list.value.map((g) => ({ ...blank(), ...g, code: String(g.id) }))
    : (registry.value || []).filter((x) => x.scope === scope.value),
);
const draft = ref<LabelRow>();
const title = computed(() =>
  props.course ? t('identity.courseCategories') : scopes.value[scope.value],
);
const custom = computed(
  () =>
    !props.course && !['subject', 'article', 'program'].includes(scope.value),
);
async function load() {
  if (!props.course) {
    await loadLabels();
    return;
  }
  list.value = (await api<{ groups: Group[] }>('course/groups')).groups || [];
}
function edit(row?: LabelRow) {
  draft.value = row
    ? { ...row }
    : { ...blank(), sort: Math.min(9999, (rows.value.at(-1)?.sort || 0) + 10) };
  error.value = '';
}
async function save() {
  const row = draft.value;
  if (!row || saving.value) return;
  saving.value = true;
  try {
    if (props.course) {
      const parent_id = list.value.find((g) => g.id === row.id)?.parent_id || 0;
      await api('admin/course/group' + (row.id ? '/update' : ''), {
        id: row.id,
        name: row.name,
        sort: row.sort,
        parent_id,
      });
    } else await api('admin/community/label', row);
    draft.value = undefined;
    notify(t('identity.saved'));
    await load();
  } catch (e) {
    error.value = problem(e);
  } finally {
    saving.value = false;
  }
}
if (props.course) void load().catch((e) => (error.value = problem(e)));
</script>
<template>
  <section class="label-manager">
    <div v-if="!course" class="pills">
      <button
        class="pill"
        :class="{ active: scope === k }"
        v-for="(name, k) in scopes"
        :key="k"
        :data-scope="k"
        @click="scope = k"
      >
        {{ name }}
      </button>
    </div>
    <div class="spread manager-heading">
      <div>
        <h2>{{ title }}</h2>
        <p v-if="!course">
          {{
            custom
              ? t('identity.theseAreSuggestionsMembersCanStillAdd')
              : t('identity.disabledCategoriesRemainVisibleOnExistingContent')
          }}
        </p>
      </div>
      <button class="btn primary new-label" @click="edit()">
        <Icon name="plus" />{{ t('common.add') }}
      </button>
    </div>
    <p v-if="error && !draft" role="alert">{{ error }}</p>
    <article v-for="l in rows" class="admin-row" :key="l.id">
      <div>
        <strong>{{ l.name }}</strong> <small>{{ l.english }}</small>
      </div>
      <small v-if="!l.active">{{ t('identity.disabled') }}</small
      ><small>{{ t('identity.position') }} {{ l.sort }}</small>
      <button class="btn border" @click="edit(l)">{{ t('common.edit') }}</button>
    </article>
    <div v-if="!rows.length && !error" class="empty">{{ t('identity.noEntriesYet') }}</div>
    <Dialog v-if="draft" :title="title" @close="draft = undefined">
      <form class="ops-form label-form" @submit.prevent="save">
        <label class="field"
          >{{ t('common.name')
          }}<input name="name" required :maxlength="custom ? 28 : 40" v-model.trim="draft.name"
        /></label>
        <label v-if="!course" class="field"
          >{{ t('identity.englishLabelOptional')
          }}<input name="english" maxlength="80" v-model.trim="draft.english"
        /></label>
        <label class="field"
          >{{ t('identity.positionLowestFirst')
          }}<input name="sort" required type="number" min="0" max="9999" v-model.number="draft.sort"
        /></label>
        <label v-if="!course" class="flag"
          ><input type="checkbox" v-model="draft.active" name="active" />{{
            t('identity.availableForNewContent')
          }}</label
        >
        <p role="alert" v-if="error">{{ error }}</p>
        <div class="actions">
          <button class="btn primary" :disabled="saving">{{ t('common.save') }}</button>
        </div>
      </form>
    </Dialog>
  </section>
</template>
<style>
.label-manager .pills {
  margin: 0 0 22px;
  flex-wrap: wrap;
}
.label-manager .admin-row strong {
  margin-right: 6px;
}
</style>
