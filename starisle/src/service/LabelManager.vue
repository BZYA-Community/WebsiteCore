<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, problem } from './client'
import { type LabelRow, type Scope, scopes, registry, loadLabels } from './operations'
import { notify, t } from '../state'
import Dialog from '../components/Dialog.vue'
const props = defineProps<{ course?: boolean }>()
const scope = ref<Scope>('subject')
type Group = { id: number; name: string; sort: number; parent_id?: number }
const list = ref<Group[]>([]),
  error = ref(''),
  saving = ref(false)
const blank = (): LabelRow => ({
  name: '',
  english: '',
  id: 0,
  scope: scope.value,
  active: true,
  revision: 0,
  code: '',
  sort: 0,
})
const rows = computed(() =>
  props.course
    ? list.value.map((g) => ({ ...blank(), ...g, code: String(g.id) }))
    : (registry.value || []).filter((x) => x.scope === scope.value),
)
const draft = ref<LabelRow>()
const title = computed(() => (props.course ? t('课程分类', 'Course categories') : t(scopes[scope.value])))
const custom = computed(() => !props.course && !['subject', 'article', 'program'].includes(scope.value))
async function load() {
  if (!props.course) {
    await loadLabels()
    return
  }
  list.value = (await api<{ groups: Group[] }>('course/groups')).groups || []
}
function edit(row?: LabelRow) {
  draft.value = row ? { ...row } : { ...blank(), sort: Math.min(9999, (rows.value.at(-1)?.sort || 0) + 10) }
  error.value = ''
}
async function save() {
  const row = draft.value
  if (!row || saving.value) return
  saving.value = true
  try {
    if (props.course) {
      const parent_id = list.value.find((g) => g.id === row.id)?.parent_id || 0
      await api('admin/course/group' + (row.id ? '/update' : ''), {
        id: row.id,
        name: row.name,
        sort: row.sort,
        parent_id,
      })
    } else await api('admin/community/label', row)
    draft.value = undefined
    notify(t('已保存', 'Saved'))
    await load()
  } catch (e) {
    error.value = problem(e)
  } finally {
    saving.value = false
  }
}
if (props.course) void load().catch((e) => (error.value = problem(e)))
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
        {{ t(name) }}
      </button>
    </div>
    <div class="spread manager-heading">
      <div>
        <h2>{{ title }}</h2>
        <p v-if="!course">
          {{
            custom
              ? t(
                  '这里管理建议选项，成员仍能输入自定义标签。',
                  'These are suggestions. Members can still add their own tags.',
                )
              : t(
                  '停用后不能再选用，既有内容保留原分类。',
                  'Disabled categories remain visible on existing content.',
                )
          }}
        </p>
      </div>
      <button class="btn primary new-label" @click="edit()">
        <Icon name="plus" />{{ t('添加', 'Add') }}
      </button>
    </div>
    <p v-if="error && !draft" role="alert">{{ error }}</p>
    <article v-for="l in rows" class="admin-row" :key="l.id">
      <div>
        <strong>{{ l.name }}</strong> <small>{{ l.english }}</small>
      </div>
      <small v-if="!l.active">{{ t('已停用', 'Disabled') }}</small
      ><small>{{ t('排序', 'Position') }} {{ l.sort }}</small>
      <button class="btn border" @click="edit(l)">{{ t('编辑', 'Edit') }}</button>
    </article>
    <div v-if="!rows.length && !error" class="empty">{{ t('还没有添加选项', 'No entries yet') }}</div>
    <Dialog v-if="draft" :title="title" @close="draft = undefined">
      <form class="ops-form label-form" @submit.prevent="save">
        <label class="field"
          >{{ t('名称', 'Name')
          }}<input name="name" required :maxlength="custom ? 28 : 40" v-model.trim="draft.name"
        /></label>
        <label v-if="!course" class="field"
          >{{ t('英文名称（可选）', 'English label (optional)')
          }}<input name="english" maxlength="80" v-model.trim="draft.english"
        /></label>
        <label class="field"
          >{{ t('排序（小的靠前）', 'Position (lowest first)')
          }}<input name="sort" required type="number" min="0" max="9999" v-model.number="draft.sort"
        /></label>
        <label v-if="!course" class="flag"
          ><input type="checkbox" v-model="draft.active" name="active" />{{
            t('允许新内容选用', 'Available for new content')
          }}</label
        >
        <p role="alert" v-if="error">{{ error }}</p>
        <div class="actions">
          <button class="btn primary" :disabled="saving">{{ t('保存', 'Save') }}</button>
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
