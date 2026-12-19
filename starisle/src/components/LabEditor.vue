<script setup lang="ts">
import { ref } from 'vue';
import { state, notify } from '../store';
import { t } from '../locales';
import Dialog from './Dialog.vue';
const props = defineProps<{ courseId: number }>();
const emit = defineEmits<{ close: []; added: [id: string] }>();
const title = ref('');
const minutes = ref(15);
const text = ref('');
function save() {
  if (state.role !== 'admin' || !title.value.trim() || !text.value.trim())
    return;
  const id = crypto.randomUUID();
  const lab = {
    id,
    title: title.value.trim(),
    minutes: minutes.value,
    text: text.value.trim(),
  };
  const edition = state.editions[props.courseId];
  if (edition)
    edition.outline.push({
      id,
      lab,
      kind: 'lab',
      title: [lab.title, lab.title],
      duration: [lab.minutes + ' 分钟', lab.minutes + ' min'],
    });
  else (state.labs[props.courseId] ||= []).push(lab);
  const draft = state.drafts[props.courseId];
  if (draft)
    draft.outline.push({
      id,
      lab,
      kind: 'lab',
      title: [lab.title, lab.title],
      duration: [lab.minutes + ' 分钟', lab.minutes + ' min'],
    });
  notify(t('courseEditor.labAddedToTheLocalCourse'));
  emit('added', id);
}
</script>
<template>
  <Dialog :title="t('common.addALab')" @close="emit('close')">
    <form @submit.prevent="save">
      <label class="field"
        >{{ t('courseEditor.labTitle')
        }}<input
          v-model="title"
          required
          maxlength="80"
          autofocus
          :placeholder="t('courseEditor.forExampleTuneAClassifier')"
      /></label>
      <label class="field"
        >{{ t('courseEditor.timeInMinutes')
        }}<input v-model.number="minutes" type="number" min="1" max="600" required
      /></label>
      <label class="field"
        >{{ t('courseEditor.taskAndInstructions')
        }}<textarea
          v-model="text"
          rows="6"
          required
          maxlength="4000"
          :placeholder="
            t('courseEditor.listMaterialsInstructionsAndExpectedOutcome')
          "
        />
      </label>
      <p class="muted">
        {{
          t('courseEditor.availableBothDemoRolesOnDeviceOnly')
        }}
      </p>
      <div class="actions" style="justify-content: flex-end; margin-top: 22px">
        <button type="button" class="btn soft" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button class="btn primary" :disabled="!title.trim() || !text.trim()">
          {{ t('courseEditor.addToCourse') }}
        </button>
      </div>
    </form>
  </Dialog>
</template>
