<script setup lang="ts">
import { computed, ref } from 'vue'
import { state, t, account, notify, registered } from '../state'
import { type Program, status } from '../data/programs'
import { localPerson } from '../data/people'
import { confirmParticipation } from '../data/points'
import Dialog from './Dialog.vue'
const props = defineProps<{ program: Program; now: number }>()
const target = ref<'student' | 'member'>('student')
const candidate = computed(() => localPerson(target.value))
const amount = computed(() => state.eventPoints[props.program.id] || 0)
const value = ref(amount.value)
const received = computed(() => account.value.credits['event/' + props.program.id])
const issued = computed(() => state[target.value].credits['event/' + props.program.id])
const pending = computed(() => status(props.program, props.now) === 'next')
const confirm = ref(false)
function save() {
  if (state.role !== 'admin' || !Number.isInteger(value.value) || value.value < 0 || value.value > 150) return
  state.eventPoints[props.program.id] = value.value
  notify(t('活动积分设置已保存', 'Program points saved'))
}
function grant() {
  confirm.value = false
  if (confirmParticipation(props.program.id, target.value))
    notify(
      amount.value
        ? t('已确认参与，积分已到账', 'Participation confirmed and credited')
        : t('已确认参与', 'Participation confirmed'),
    )
  else notify(t('暂时无法确认，请检查活动状态。', 'Check the program status and try again.'))
}
</script>
<template>
  <div v-if="received?.amount || (!received && amount) || state.role === 'admin'" class="award-panel">
    <strong
      ><Icon name="coins" />{{
        state.role === 'admin' ? t('参与确认与积分', 'Attendance & points') : t('活动积分', 'Program points')
      }}</strong
    >
    <template v-if="state.role === 'admin'">
      <form @submit.prevent="save">
        <label class="field"
          >{{ t('每人积分，0 表示仅记录参与', 'Points per person, 0 for attendance only') }}
          <input type="number" min="0" max="150" step="1" required v-model.number="value" />
        </label>
        <button class="btn soft" :disabled="value === amount">{{ t('保存分值', 'Save points') }}</button>
      </form>
      <div class="admin-award">
        <label v-if="registered" class="field"
          >{{ t('参与学生', 'Participant')
          }}<select v-model="target">
            <option value="student">{{ localPerson('student').name }}</option>
            <option value="member">{{ localPerson('member').name }}</option>
          </select></label
        >
        <p>
          <PersonLink :id="candidate.id">{{ candidate.name }}</PersonLink> ·
          {{
            state[target].joined.includes(program.id)
              ? t('已加入日程', 'On schedule')
              : t('本机学生账号', 'Local student profile')
          }}
        </p>
        <p v-if="issued">
          {{
            issued.amount
              ? t('已发放 +', 'Awarded +') + issued.amount
              : t('已确认参与', 'Participation confirmed')
          }}
          · {{ issued.day }}
        </p>
        <p v-else-if="pending">
          {{ t('活动开始后可确认参与。', 'Confirm participation once the program starts.') }}
        </p>
        <button v-else class="text-link" @click="confirm = true" :disabled="value !== amount">
          {{
            amount
              ? t('确认参与并发放 +', 'Confirm and award +') + amount
              : t('确认参与', 'Confirm participation')
          }}
        </button>
      </div>
      <Dialog v-if="confirm" :title="t('确认活动参与', 'Confirm participation')" @close="confirm = false">
        <p>
          {{
            amount
              ? t(
                  '将向 ' + candidate.name + ' 发放 ' + amount + ' 分。每场活动仅发放一次。',
                  'Award ' + candidate.name + ' ' + amount + ' points. This program pays out once.',
                )
              : t(
                  '将记录 ' + candidate.name + ' 已参加这场活动，本次不发放积分。',
                  'Record attendance for ' + candidate.name + ' without awarding points.',
                )
          }}
        </p>
        <div class="row">
          <button class="btn soft" @click="confirm = false">{{ t('取消', 'Cancel') }}</button
          ><button class="btn primary" @click="grant">
            {{ amount ? t('确认发放', 'Award points') : t('确认参与', 'Confirm participation') }}
          </button>
        </div>
      </Dialog>
    </template>
    <router-link v-else-if="received" class="text-link" to="/points?tab=ledger"
      >{{ t('已获得 +', 'Awarded +') }}{{ received.amount }}<Icon name="arrow-right"
    /></router-link>
    <p v-else>
      {{
        t(
          '参与活动并经管理员确认后可获得 ' + amount + ' 分。加入日程不计分。',
          'Earn ' + amount + ' points for confirmed participation. Adding to your schedule earns no points.',
        )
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
