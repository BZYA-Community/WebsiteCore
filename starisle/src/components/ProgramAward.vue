<script setup lang="ts">
import { computed, ref } from 'vue';
import { state, account, notify, registered } from '../store';
import { t } from '../locales';
import { type Program, status } from '../data/programs';
import { localPerson } from '../data/people';
import { confirmParticipation } from '../data/points';
import Dialog from './Dialog.vue';
const props = defineProps<{ program: Program; now: number }>();
const target = ref<'student' | 'member'>('student');
const candidate = computed(() => localPerson(target.value));
const amount = computed(() => state.eventPoints[props.program.id] || 0);
const value = ref(amount.value);
const received = computed(
  () => account.value.credits['event/' + props.program.id],
);
const issued = computed(
  () => state[target.value].credits['event/' + props.program.id],
);
const pending = computed(() => status(props.program, props.now) === 'next');
const confirm = ref(false);
function save() {
  if (
    state.role !== 'admin' ||
    !Number.isInteger(value.value) ||
    value.value < 0 ||
    value.value > 150
  )
    return;
  state.eventPoints[props.program.id] = value.value;
  notify(t('program.programPointsSaved'));
}
function grant() {
  confirm.value = false;
  if (confirmParticipation(props.program.id, target.value))
    notify(
      amount.value
        ? t('program.participationConfirmedAndCredited')
        : t('program.participationConfirmed'),
    );
  else notify(t('program.checkProgramStatusAndTryAgain'));
}
</script>
<template>
  <div v-if="received?.amount || (!received && amount) || state.role === 'admin'" class="award-panel">
    <strong
      ><Icon name="coins" />{{
        state.role === 'admin' ? t('program.attendancePoints') : t('program.programPoints')
      }}</strong
    >
    <template v-if="state.role === 'admin'">
      <form @submit.prevent="save">
        <label class="field"
          >{{ t('program.pointsPerPerson0AttendanceOnly') }}
          <input type="number" min="0" max="150" step="1" required v-model.number="value" />
        </label>
        <button class="btn soft" :disabled="value === amount">{{ t('program.savePoints') }}</button>
      </form>
      <div class="admin-award">
        <label v-if="registered" class="field"
          >{{ t('program.participant')
          }}<select v-model="target">
            <option value="student">{{ localPerson('student').name }}</option>
            <option value="member">{{ localPerson('member').name }}</option>
          </select></label
        >
        <p>
          <PersonLink :id="candidate.id">{{ candidate.name }}</PersonLink> ·
          {{
            state[target].joined.includes(program.id)
              ? t('program.onSchedule')
              : t('program.localStudentProfile')
          }}
        </p>
        <p v-if="issued">
          {{
            issued.amount
              ? t('program.awarded') + issued.amount
              : t('program.participationConfirmed')
          }}
          · {{ issued.day }}
        </p>
        <p v-else-if="pending">
          {{ t('program.confirmParticipationOnceTheProgramStarts') }}
        </p>
        <button v-else class="text-link" @click="confirm = true" :disabled="value !== amount">
          {{
            amount
              ? t('program.confirmAndAward') + amount
              : t('program.confirmParticipation')
          }}
        </button>
      </div>
      <Dialog v-if="confirm" :title="t('program.confirmAttendance')" @close="confirm = false">
        <p>
          {{
            amount
              ? t('program.awardNameAmountPointsProgramPaysOut', { name: candidate.name, amount })
              : t('program.recordAttendanceNameWithoutAwardingPoints', { name: candidate.name })
          }}
        </p>
        <div class="row">
          <button class="btn soft" @click="confirm = false">{{ t('common.cancel') }}</button
          ><button class="btn primary" @click="grant">
            {{ amount ? t('program.awardPoints') : t('program.confirmParticipation') }}
          </button>
        </div>
      </Dialog>
    </template>
    <router-link v-else-if="received" class="text-link" to="/points?tab=ledger"
      >{{ t('program.earned') }}{{ received.amount }}<Icon name="arrow-right"
    /></router-link>
    <p v-else>
      {{
        t('program.earnAmountPointsConfirmedParticipationAddingSchedule', { amount })
      }}
    </p>
  </div>
</template>
<style scoped>
.award-panel {
  border-top: 1px solid var(--edge);
  margin-top: 22px;
  padding-top: 20px;
}
.award-panel strong {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
}
.award-panel strong .icon {
  color: var(--link);
}
.award-panel p,
.award-panel .field {
  margin: 12px 0 0;
  font-size: 14px;
  color: var(--muted);
  line-height: 1.75;
}
.award-panel .btn,
.award-panel .text-link {
  margin-top: 14px;
}
.award-panel .btn {
  min-height: 38px;
}
.admin-award {
  border-top: 1px solid var(--edge);
  padding-top: 8px;
  margin-top: 20px;
}
</style>
