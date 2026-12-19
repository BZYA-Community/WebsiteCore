<script setup lang="ts">
import Materials from '../service/Materials.vue'
import { supportsOps } from '../service/operations'
import { computed } from 'vue'
import { connected } from '../service/env'
import { can } from '../service/client'
import { t, type Pair } from '../state'
import { type Unit, kinds } from '../data/courses'
import { type Edition } from '../data/config'
import { abandon } from '../data/attachments'
import { createUnit, blank } from '../data/editor'
import PairField from './PairField.vue'
import UploadField from './UploadField.vue'
const d = defineModel<Edition>({ required: true })
const index = defineModel<number>('index', { required: true })
defineProps<{ locale: 0 | 1 }>()
const emit = defineEmits<{ pending: [value: boolean] }>()
const list = computed(() => d.value.outline)
const current = computed(() => list.value[index.value] || list.value[0])
const course = computed(() => d.value.course)
const label = (unit: Unit) => t(unit.title) || t('未命名课节', 'Untitled lesson')
const available = ['read', 'video', 'file', 'lab'] as const
function add() {
  list.value.push(createUnit())
  index.value = list.value.length - 1
}
function move(offset: number) {
  const next = index.value + offset
  if (index.value === 0 || next < 1 || next >= list.value.length) return
  const [unit] = list.value.splice(index.value, 1)
  list.value.splice(next, 0, unit)
  index.value = next
}
function remove() {
  if (index.value === 0) return
  abandon(current.value.asset?.id)
  list.value.splice(index.value, 1)
  index.value = Math.min(index.value, list.value.length - 1)
}
function changeKind(event: Event) {
  const u = current.value
  const kind = (event.target as HTMLSelectElement).value as Unit['kind']
  if (kind === u.kind || index.value === 0) return
  abandon(u.asset?.id)
  const swap = createUnit(kind, u.id)
  swap.title = u.title
  swap.materials = u.materials
  swap.minutes = u.minutes
  swap.body = u.body || u.lesson?.text || (u.lab ? [u.lab.text, u.lab.text] : blank())
  list.value[index.value] = swap
}
const task = computed<Pair | undefined>({
  get: () => current.value.lesson?.task || current.value.task,
  set: (value) => {
    const u = current.value
    if (u.lesson) u.lesson.task = value
    else u.task = value
  },
})
function toggleTask() {
  task.value = task.value ? undefined : blank()
}
</script>
<template>
  <div class="outline-edit">
    <div class="edit-toc">
      <div class="edit-toc-items">
        <button v-for="(u, i) in list" :key="u.id" :aria-pressed="i === index" @click="index = i">
          <Icon :name="kinds[u.kind].icon" /><span>{{ label(u) }}</span>
        </button>
      </div>
      <button class="text-link new-unit" @click="add">
        <Icon name="plus" />{{ t('添加课节', 'Add lesson') }}
      </button>
    </div>
    <div :key="current.id" class="edit-unit">
      <header class="spread">
        <h3>{{ t('第 ' + (index + 1) + ' 项', 'Item ' + (index + 1)) }}</h3>
        <div class="row" v-if="index">
          <button :aria-label="t('上移', 'Move up')" class="icon-btn" :disabled="index < 2" @click="move(-1)">
            <Icon name="arrow-up" />
          </button>
          <button
            :aria-label="t('下移', 'Move down')"
            class="icon-btn"
            :disabled="index >= list.length - 1"
            @click="move(1)"
          >
            <Icon name="arrow-down" />
          </button>
          <button
            v-if="!connected || !Number.isInteger(Number(current.id))"
            :aria-label="t('移除课节', 'Remove lesson')"
            class="icon-btn"
            @click="remove"
          >
            <Icon name="trash" />
          </button>
        </div>
      </header>
      <div v-if="connected && index" class="spread edit-info">
        <div v-for="(file, j) in current.materials" class="row current-asset" :key="file.attachment_id">
          <span>{{ file.name }}</span
          ><button
            type="button"
            class="icon-btn"
            v-if="can('course.upload')"
            :aria-label="t('移除关联 ', 'Detach ') + file.name"
            @click="current.materials?.splice(j, 1)"
          >
            <Icon name="x" />
          </button>
        </div>
        <router-link
          v-if="Number(current.id) > 0"
          class="text-link"
          :to="'/learn/' + course.id + '/' + current.id"
          >{{ t('课堂与课节测验', 'Classroom and checkpoint') }}<Icon name="arrow-up-right"
        /></router-link>
      </div>
      <PairField
        v-if="index || !connected"
        :max="connected ? 128 : 120"
        v-model="current.title"
        :locale="locale"
        :label="t('课节标题', 'Lesson title')"
      />
      <div v-if="!connected || index" class="form-pair">
        <label class="field"
          >{{ t('类型', 'Type')
          }}<select class="unit-type" :disabled="index === 0" :value="current.kind" @change="changeKind">
            <option v-for="k of available" :key="k" :value="k">{{ t(kinds[k].label) }}</option>
          </select></label
        >
        <label class="field"
          >{{ t('预计分钟数', 'Estimated minutes')
          }}<input
            type="number"
            min="1"
            max="1440"
            v-model.number="current.minutes"
            :placeholder="t(current.duration)"
        /></label>
      </div>
      <PairField
        v-if="!index"
        v-model="course.lead"
        :label="t('导读与课程简介', 'Introduction')"
        :rows="6"
        :max="connected ? 2000 : 2400"
        :locale="locale"
      />
      <template v-else-if="current.kind === 'file' || current.kind === 'video'">
        <div v-if="!connected && !current.custom && !current.asset" class="edit-info">
          {{
            current.kind === 'video'
              ? t('使用原课程视频，可上传替换。', 'Using the original video. Upload a replacement below.')
              : t(
                  '使用原课程大纲与练习手册，可上传替换。',
                  'Using the course outline and worksheet. Upload to replace them.',
                )
          }}
        </div>
        <p class="edit-info" v-if="connected && !can('course.upload')">
          {{ t('上传文件需要课程上传权限。', 'Course upload access is required to add files.') }}
        </p>
        <UploadField
          v-else
          :kind="current.kind"
          :course="connected"
          :label="current.kind === 'video' ? t('上传视频', 'Upload video') : t('上传资料', 'Upload resource')"
          v-model="current.asset"
          @pending="emit('pending', $event)"
        />
        <Materials v-if="supportsOps && can('course.upload')" :unit="current" :key="current.id" />
        <PairField
          v-model="current.body"
          :label="
            current.kind === 'video'
              ? t('视频文字稿或补充说明', 'Transcript or notes')
              : t('资料说明', 'Resource description')
          "
          :locale="locale"
          markdown
          :rows="5"
          :max="connected ? 2000 : 12000"
        />
      </template>
      <template v-else-if="current.lab">
        <label class="field"
          >{{ t('任务说明', 'Instructions')
          }}<textarea v-model="current.lab.text" rows="7" maxlength="6000" />
        </label>
      </template>
      <template v-else-if="!current.custom && current.id === 'review'">
        <PairField
          v-model="course.task"
          :label="t('思考题', 'Reflection prompt')"
          :locale="locale"
          markdown
          :rows="5"
          :max="4000"
        />
      </template>
      <template v-else>
        <PairField
          v-if="current.lesson"
          v-model="current.lesson.text"
          :label="t('正文', 'Content')"
          :locale="locale"
          :rows="6"
          :max="connected ? 2000 : 12000"
          markdown
        />
        <PairField
          v-else
          v-model="current.body"
          :label="current.kind === 'lab' ? t('实操任务与步骤', 'Lab instructions') : t('正文', 'Content')"
          :locale="locale"
          :rows="6"
          :max="connected ? 2000 : 12000"
          markdown
        />
        <template v-if="current.lesson?.demo">
          <details>
            <summary>{{ t('互动示例与步骤', 'Interactive example and steps') }}</summary>
            <PairField v-model="course.question" :label="t('问题', 'Question')" :locale="locale" />
            <PairField
              v-model="course.example"
              :label="t('示例', 'Example')"
              :locale="locale"
              :rows="3"
              :max="1000"
            />
            <PairField
              v-for="(_, i) of course.steps"
              :key="i"
              v-model="course.steps[i]"
              :label="t('步骤 ', 'Step ') + (i + 1)"
              :locale="locale"
              :rows="2"
              :max="1000"
            />
          </details>
        </template>
        <template v-if="current.kind === 'read' && !connected">
          <label class="edit-switch"
            ><input type="checkbox" :checked="!!task" @change="toggleTask" />{{
              t('需要提交随堂练习', 'Require a response')
            }}</label
          >
          <PairField
            v-if="task"
            v-model="task"
            :label="t('练习要求', 'Task')"
            :locale="locale"
            markdown
            :rows="4"
            :max="6000"
          />
        </template>
      </template>
    </div>
  </div>
</template>
<style scoped>
.outline-edit {
  display: grid;
  grid-template-columns: minmax(190px, 29%) minmax(0, 1fr);
  gap: clamp(22px, 3vw, 48px);
}
.edit-toc {
  border-right: 1px solid var(--edge);
  padding-right: 18px;
}
.edit-toc-items {
  overflow: auto;
  max-height: 59vh;
  scrollbar-width: thin;
}
.edit-toc-items button {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 11px;
  text-align: left;
  border-radius: 9px;
  padding: 11px;
  font-size: 14px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}
.edit-toc-items button:hover {
  background: var(--wash);
}
.edit-toc-items button[aria-pressed='true'] {
  background: var(--accent);
  color: #183e63;
  font-weight: 595;
}
.edit-toc .new-unit {
  margin: 17px 8px;
}
.edit-unit .field {
  margin-top: 15px;
}
.edit-unit summary {
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
  padding-block: 11px;
}
.edit-unit details {
  margin-block: 15px;
}
@media (max-width: 720px) {
  .outline-edit {
    grid-template-columns: minmax(0, 1fr);
    gap: 15px;
  }
  .edit-toc {
    padding: 0;
    border: none;
  }
  .edit-toc-items {
    max-height: 174px;
  }
  .edit-toc .new-unit {
    margin-bottom: 0;
  }
}
</style>
