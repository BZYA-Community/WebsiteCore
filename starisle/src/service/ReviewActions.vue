<script setup lang="ts">
import { ref } from 'vue'
import { notify, t } from '../state'
import { problem } from './client'
import { type Row, decideReview, mayReview, viewReason } from './reviewing'
import Dialog from '../components/Dialog.vue'
const props = defineProps<{ row: Row; missing?: boolean; detail?: boolean }>()
const emit = defineEmits<{ done: []; editing: [boolean] }>()
const approve = ref<boolean>()
const reason = ref(''),
  busy = ref(false),
  error = ref('')
function open(yes: boolean) {
  if (!mayReview(props.row) || (yes && props.missing)) return
  error.value = ''
  approve.value = yes
  emit('editing', true)
}
function close() {
  if (busy.value) return
  approve.value = undefined
  emit('editing', false)
}
async function commit() {
  const row = props.row,
    yes = approve.value
  if (yes === undefined || busy.value || !mayReview(row) || (yes ? props.missing : !reason.value.trim()))
    return
  error.value = ''
  busy.value = true
  try {
    await decideReview(row, yes, reason.value)
    approve.value = undefined
    notify(yes ? t('审核已通过', 'Approved') : t('已拒绝，修改建议已提交', 'Rejected with feedback'))
    emit('done')
  } catch (e) {
    error.value = problem(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <p v-if="!mayReview(row)" class="locked-note"><Icon name="lock-simple" />{{ viewReason(row) }}</p>
  <template v-else>
    <div class="actions review-actions" :class="{ wide: detail }">
      <button type="button" class="btn primary approve" :disabled="missing || busy" @click="open(true)">
        <Icon name="check" />{{ t('通过', 'Approve') }}
      </button>
      <button type="button" class="btn border reject" :disabled="busy" @click="open(false)">
        <Icon name="arrow-u-up-left" />{{ t('拒绝并反馈', 'Reject & explain') }}
      </button>
    </div>
    <Dialog
      v-if="approve !== undefined"
      :title="approve ? t('确认通过', 'Approve submission') : t('拒绝并给出修改建议', 'Reject with feedback')"
      @close="close"
    >
      <form class="core-form review-confirm" @submit.prevent="commit">
        <strong v-if="row.title">{{ row.title }}</strong>
        <p v-else-if="row.text" class="snippet">{{ row.text.slice(0, 240) }}</p>
        <p class="muted" v-if="approve">
          {{ t('确认已核对本次提交的全部内容。', 'Confirm that you have reviewed the entire submission.') }}
        </p>
        <label class="field">
          <span class="spread"
            >{{
              approve
                ? t('审核意见（选填）', 'Feedback (optional)')
                : t('拒绝原因与修改建议（必填）', 'Reason and suggested changes (required)')
            }}<small class="muted">{{ reason.length }} / 240</small></span
          >
          <textarea
            rows="4"
            v-model="reason"
            :required="!approve"
            :disabled="busy"
            maxlength="240"
            :placeholder="
              approve
                ? t('可以为作者留一句话', 'Optional note for the author')
                : t(
                    '请指出具体问题，以及作者可以怎样修改。',
                    'Describe the issue and how the author can fix it.',
                  )
            "
          />
        </label>
        <small class="muted">{{
          t('请勿在意见中填写私人联系方式或内部信息。', 'Do not include private contacts or internal notes.')
        }}</small>
        <p v-if="error" role="alert">{{ error }}</p>
        <div class="actions">
          <button class="btn border" type="button" :disabled="busy" @click="close">
            {{ t('取消', 'Cancel') }}
          </button>
          <button
            class="btn primary"
            :class="{ negative: !approve }"
            :disabled="busy || !mayReview(row) || (approve ? missing : !reason.trim())"
          >
            {{ approve ? t('确认通过', 'Approve') : t('确认拒绝并发送建议', 'Reject with feedback') }}
          </button>
        </div>
      </form>
    </Dialog>
  </template>
</template>
<style scoped>
.review-actions {
  gap: 9px;
  flex-wrap: wrap;
}
.review-actions.wide {
  flex-direction: column;
  align-items: stretch;
}
.review-actions .btn {
  white-space: nowrap;
  min-height: 41px;
  gap: 6px;
}
.locked-note {
  font-size: 13px;
  line-height: 1.65;
  color: var(--muted);
}
.locked-note .icon {
  vertical-align: -2px;
  margin-right: 6px;
}
.btn.reject {
  color: #984537;
}
.btn.reject:hover {
  background: #fcf3f0;
  border-color: #e5c7bf;
}
.review-confirm {
  overflow-wrap: anywhere;
  gap: 14px;
}
.review-confirm .spread {
  gap: 8px;
}
.review-confirm .btn.negative {
  background: #913d30;
  color: white;
}
.review-confirm .actions {
  justify-content: flex-end;
  flex-wrap: wrap;
}
.review-confirm [role='alert'] {
  color: #973c31;
}
.review-confirm textarea {
  font-weight: 400;
  line-height: 1.6;
  min-height: 124px;
}
.review-confirm small,
.review-confirm p {
  line-height: 1.65;
  font-size: 13px;
}
@media (max-width: 860px) {
  .review-actions.wide {
    flex-direction: row;
    flex: 1;
  }
  .review-actions.wide .btn {
    flex: 1;
    padding-inline: 12px;
  }
}
</style>
