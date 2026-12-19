<script setup lang="ts">
import { ref } from 'vue'
import { t, state, notify } from '../state'
import Dialog from './Dialog.vue'
const props = defineProps<{ courseId: number }>()
const emit = defineEmits<{ close: []; added: [id: string] }>()
const title = ref('')
const minutes = ref(15)
const text = ref('')
function save() {
  if (state.role !== 'admin' || !title.value.trim() || !text.value.trim()) return
  const id = crypto.randomUUID()
  const lab = { id, title: title.value.trim(), minutes: minutes.value, text: text.value.trim() }
  const edition = state.editions[props.courseId]
  if (edition)
    edition.outline.push({
      id,
      lab,
      kind: 'lab',
      title: [lab.title, lab.title],
      duration: [lab.minutes + ' 分钟', lab.minutes + ' min'],
    })
  else (state.labs[props.courseId] ||= []).push(lab)
  const draft = state.drafts[props.courseId]
  if (draft)
    draft.outline.push({
      id,
      lab,
      kind: 'lab',
      title: [lab.title, lab.title],
      duration: [lab.minutes + ' 分钟', lab.minutes + ' min'],
    })
  notify(t('实操已添加到本机课程目录', 'Lab added to the local course'))
  emit('added', id)
}
</script>
<template>
  <Dialog :title="t('添加实操', 'Add a lab')" @close="emit('close')">
    <form @submit.prevent="save">
      <label class="field"
        >{{ t('实操名称', 'Lab title')
        }}<input
          v-model="title"
          required
          maxlength="80"
          autofocus
          :placeholder="t('例如，调整分类器的阈值', 'For example, tune a classifier')"
      /></label>
      <label class="field"
        >{{ t('预计用时（分钟）', 'Time in minutes')
        }}<input v-model.number="minutes" type="number" min="1" max="600" required
      /></label>
      <label class="field"
        >{{ t('任务与步骤', 'Task and instructions')
        }}<textarea
          v-model="text"
          rows="6"
          required
          maxlength="4000"
          :placeholder="
            t('写出准备材料、操作步骤和预期结果。', 'List materials, instructions and the expected outcome.')
          "
        />
      </label>
      <p class="muted">
        {{
          t('仅在本机预览。切换到学生身份后也能看到。', 'Available to both demo roles on this device only.')
        }}
      </p>
      <div class="actions" style="justify-content: flex-end; margin-top: 22px">
        <button type="button" class="btn soft" @click="emit('close')">{{ t('取消', 'Cancel') }}</button>
        <button class="btn primary" :disabled="!title.trim() || !text.trim()">
          {{ t('添加到课程', 'Add to course') }}
        </button>
      </div>
    </form>
  </Dialog>
</template>
