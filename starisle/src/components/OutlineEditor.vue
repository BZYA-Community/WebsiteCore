<script setup lang="ts">
import Materials from '../service/Materials.vue';
import { supportsOps } from '../service/operations';
import { computed } from 'vue';
import { connected } from '../service/env';
import { can } from '../service/client';
import { type Pair, localize } from '../store';
import { t } from '../locales';
import { type Unit, kinds } from '../data/courses';
import { type Edition } from '../data/config';
import { abandon } from '../data/attachments';
import { createUnit, blank } from '../data/editor';
import PairField from './PairField.vue';
import UploadField from './UploadField.vue';
const d = defineModel<Edition>({ required: true });
const index = defineModel<number>('index', { required: true });
defineProps<{ locale: 0 | 1 }>();
const emit = defineEmits<{ pending: [value: boolean] }>();
const list = computed(() => d.value.outline);
const current = computed(() => list.value[index.value] || list.value[0]);
const course = computed(() => d.value.course);
const label = (unit: Unit) =>
  localize(unit.title) || t('courseEditor.untitledLesson');
const available = ['read', 'video', 'file', 'lab'] as const;
function add() {
  list.value.push(createUnit());
  index.value = list.value.length - 1;
}
function move(offset: number) {
  const next = index.value + offset;
  if (index.value === 0 || next < 1 || next >= list.value.length) return;
  const [unit] = list.value.splice(index.value, 1);
  list.value.splice(next, 0, unit);
  index.value = next;
}
function remove() {
  if (index.value === 0) return;
  abandon(current.value.asset?.id);
  list.value.splice(index.value, 1);
  index.value = Math.min(index.value, list.value.length - 1);
}
function changeKind(event: Event) {
  const u = current.value;
  const kind = (event.target as HTMLSelectElement).value as Unit['kind'];
  if (kind === u.kind || index.value === 0) return;
  abandon(u.asset?.id);
  const swap = createUnit(kind, u.id);
  swap.title = u.title;
  swap.materials = u.materials;
  swap.minutes = u.minutes;
  swap.body =
    u.body || u.lesson?.text || (u.lab ? [u.lab.text, u.lab.text] : blank());
  list.value[index.value] = swap;
}
const task = computed<Pair | undefined>({
  get: () => current.value.lesson?.task || current.value.task,
  set: (value) => {
    const u = current.value;
    if (u.lesson) u.lesson.task = value;
    else u.task = value;
  },
});
function toggleTask() {
  task.value = task.value ? undefined : blank();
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
        <Icon name="plus" />{{ t('courseEditor.addLesson') }}
      </button>
    </div>
    <div :key="current.id" class="edit-unit">
      <header class="spread">
        <h3>{{ t('courseEditor.itemIndex', { index: index + 1 }) }}</h3>
        <div class="row" v-if="index">
          <button :aria-label="t('common.moveUp')" class="icon-btn" :disabled="index < 2" @click="move(-1)">
            <Icon name="arrow-up" />
          </button>
          <button
            :aria-label="t('common.moveDown')"
            class="icon-btn"
            :disabled="index >= list.length - 1"
            @click="move(1)"
          >
            <Icon name="arrow-down" />
          </button>
          <button
            v-if="!connected || !Number.isInteger(Number(current.id))"
            :aria-label="t('courseEditor.removeLesson')"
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
            :aria-label="t('courseEditor.detach') + file.name"
            @click="current.materials?.splice(j, 1)"
          >
            <Icon name="x" />
          </button>
        </div>
        <router-link
          v-if="Number(current.id) > 0"
          class="text-link"
          :to="'/learn/' + course.id + '/' + current.id"
          >{{ t('courseEditor.classroomAndCheckpoint') }}<Icon name="arrow-up-right"
        /></router-link>
      </div>
      <PairField
        v-if="index || !connected"
        :max="connected ? 128 : 120"
        v-model="current.title"
        :locale="locale"
        :label="t('courseEditor.lessonTitle')"
      />
      <div v-if="!connected || index" class="form-pair">
        <label class="field"
          >{{ t('courseEditor.type')
          }}<select class="unit-type" :disabled="index === 0" :value="current.kind" @change="changeKind">
            <option v-for="k of available" :key="k" :value="k">{{ localize(kinds[k].label) }}</option>
          </select></label
        >
        <label class="field"
          >{{ t('courseEditor.estimatedMinutes')
          }}<input
            type="number"
            min="1"
            max="1440"
            v-model.number="current.minutes"
            :placeholder="localize(current.duration)"
        /></label>
      </div>
      <PairField
        v-if="!index"
        v-model="course.lead"
        :label="t('courseEditor.introduction')"
        :rows="6"
        :max="connected ? 2000 : 2400"
        :locale="locale"
      />
      <template v-else-if="current.kind === 'file' || current.kind === 'video'">
        <div v-if="!connected && !current.custom && !current.asset" class="edit-info">
          {{
            current.kind === 'video'
              ? t('courseEditor.usingOriginalVideoUploadReplacementBelow')
              : t('courseEditor.usingCourseOutlineAndWorksheetUploadReplace')
          }}
        </div>
        <p class="edit-info" v-if="connected && !can('course.upload')">
          {{ t('courseEditor.courseUploadAccessRequiredAddFiles') }}
        </p>
        <UploadField
          v-else
          :kind="current.kind"
          :course="connected"
          :label="current.kind === 'video' ? t('courseEditor.uploadVideo') : t('courseEditor.uploadResource')"
          v-model="current.asset"
          @pending="emit('pending', $event)"
        />
        <Materials v-if="supportsOps && can('course.upload')" :unit="current" :key="current.id" />
        <PairField
          v-model="current.body"
          :label="
            current.kind === 'video'
              ? t('courseEditor.transcriptOrNotes')
              : t('courseEditor.resourceDescription')
          "
          :locale="locale"
          markdown
          :rows="5"
          :max="connected ? 2000 : 12000"
        />
      </template>
      <template v-else-if="current.lab">
        <label class="field"
          >{{ t('courseEditor.instructions')
          }}<textarea v-model="current.lab.text" rows="7" maxlength="6000" />
        </label>
      </template>
      <template v-else-if="!current.custom && current.id === 'review'">
        <PairField
          v-model="course.task"
          :label="t('courseEditor.reflectionPrompt')"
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
          :label="t('courseEditor.content')"
          :locale="locale"
          :rows="6"
          :max="connected ? 2000 : 12000"
          markdown
        />
        <PairField
          v-else
          v-model="current.body"
          :label="current.kind === 'lab' ? t('courseEditor.labInstructions') : t('courseEditor.content')"
          :locale="locale"
          :rows="6"
          :max="connected ? 2000 : 12000"
          markdown
        />
        <template v-if="current.lesson?.demo">
          <details>
            <summary>{{ t('courseEditor.interactiveExampleAndSteps') }}</summary>
            <PairField v-model="course.question" :label="t('common.question')" :locale="locale" />
            <PairField
              v-model="course.example"
              :label="t('courseEditor.example')"
              :locale="locale"
              :rows="3"
              :max="1000"
            />
            <PairField
              v-for="(_, i) of course.steps"
              :key="i"
              v-model="course.steps[i]"
              :label="t('courseEditor.step') + (i + 1)"
              :locale="locale"
              :rows="2"
              :max="1000"
            />
          </details>
        </template>
        <template v-if="current.kind === 'read' && !connected">
          <label class="edit-switch"
            ><input type="checkbox" :checked="!!task" @change="toggleTask" />{{
              t('courseEditor.requireAResponse')
            }}</label
          >
          <PairField
            v-if="task"
            v-model="task"
            :label="t('courseEditor.task')"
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
