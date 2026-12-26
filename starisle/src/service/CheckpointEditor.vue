<script setup lang="ts">
import { ref } from 'vue';
import Dialog from '../components/Dialog.vue';
import { t } from '../locales';
import type { Checkpoint, CheckpointDraft } from './courseLesson';

const props = defineProps<{
  checkpoint?: Checkpoint;
  final: boolean;
  busy: boolean;
}>();
const emit = defineEmits<{ save: [draft: CheckpointDraft]; close: [] }>();
const item = props.checkpoint;
const draft = ref<CheckpointDraft>({
  question: item?.question || '',
  choices: [...(item?.choices || ['', ''])],
  solution: 0,
  points: item?.points ?? 30,
  bonus: item?.bonus ?? 60,
  certificate: item?.certificate || '',
  revision: item?.revision || 0,
});
function trimChoice() {
  draft.value.choices.pop();
  draft.value.solution = 0;
}
</script>
<template>
  <Dialog
    :title="final ? t('common.finalQuiz') : t('courseWatch.lessonQuiz')"
    @close="emit('close')"
  >
    <form @submit.prevent="emit('save', draft)" class="core-form quiz-form">
      <label class="field"
        >{{ t('common.question')
        }}<textarea name="question" maxlength="600" required v-model="draft.question" />
      </label>
      <label class="field" v-for="(_, i) in draft.choices" :key="i"
        >{{ t('courseWatch.option') }}{{ i + 1
        }}<input required name="choice" maxlength="240" v-model="draft.choices[i]"
      /></label>
      <div class="spread">
        <button
          v-if="draft.choices.length < 6"
          type="button"
          class="text-link"
          @click="draft.choices.push('')"
        >
          + {{ t('common.addOption') }}
        </button>
        <button v-if="draft.choices.length > 2" type="button" class="text-link" @click="trimChoice">
          {{ t('courseWatch.removeLast') }}
        </button>
      </div>
      <label class="field"
        >{{ t('courseWatch.correctOption')
        }}<select name="solution" required v-model="draft.solution">
          <option disabled :value="0">{{ t('common.choose') }}</option>
          <option v-for="(_, i) in draft.choices" :key="i" :value="i + 1">{{ i + 1 }}</option>
        </select></label
      >
      <template v-if="final">
        <div class="spread">
          <label class="field"
            >{{ t('courseWatch.quizPoints')
            }}<input type="number" min="0" max="60" required v-model.number="draft.points"
          /></label>
          <label class="field"
            >{{ t('courseWatch.coursePoints')
            }}<input type="number" min="0" max="100" required v-model.number="draft.bonus"
          /></label>
        </div>
        <label class="field"
          >{{ t('courseWatch.certificateNameOptional')
          }}<input name="certificate" maxlength="120" v-model="draft.certificate"
        /></label>
      </template>
      <small v-if="checkpoint" class="muted">{{
        t('courseWatch.editingRequiresRetakeWithoutDuplicateRewards')
      }}</small>
      <button class="btn primary" :disabled="busy || !draft.solution">
        {{ t('courseWatch.saveQuiz') }}
      </button>
    </form>
  </Dialog>
</template>
