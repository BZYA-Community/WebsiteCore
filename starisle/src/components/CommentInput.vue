<script setup lang="ts">
import { connected } from '../service/env';
import { me } from '../service/client';
import { ref, onMounted } from 'vue';
import { avatar, name } from '../store';
import { t } from '../locales';
import { type Reply } from '../data/discussion';
const props = defineProps<{
  target?: Reply;
  submit: (body: string) => Promise<boolean>;
}>();
const emit = defineEmits<{ cancel: [] }>();
const busy = ref(false);
const max = connected ? 1200 : 1500;
const text = ref('');
const active = ref(false);
const input = ref<HTMLTextAreaElement>();
function cancel() {
  active.value = false;
  text.value = '';
  input.value?.blur();
  emit('cancel');
}
async function send() {
  const value = text.value.trim();
  if (!value || busy.value) return;
  busy.value = true;
  try {
    if (!(await props.submit(value))) return;
  } finally {
    busy.value = false;
  }
  text.value = '';
  active.value = false;
  input.value?.blur();
}
function focus() {
  input.value?.focus({ preventScroll: true });
  input.value?.scrollIntoView({ block: 'nearest' });
}
defineExpose({ focus });
onMounted(() => {
  if (props.target) focus();
});
</script>
<template>
  <form
    class="comment-input"
    :class="{ writing: active || text || target }"
    @submit.prevent="send"
    @keydown.esc.stop.prevent="cancel"
  >
    <PersonLink :name="name"
      ><Art set="people" :index="connected ? me.avatar : avatar" :label="name"
    /></PersonLink>
    <div>
      <textarea
        ref="input"
        v-model="text"
        rows="1"
        :maxlength="max"
        :readonly="busy"
        required
        :aria-label="target ? t('comment.reply') : t('comment.addAComment')"
        :placeholder="
          target ? t('comment.replyTo') + target.person.name : t('comment.commentPlaceholder')
        "
        @focus="active = true"
        @keydown.ctrl.enter.prevent="send"
        @keydown.meta.enter.prevent="send"
      ></textarea>
      <div v-if="active || text || target" class="writing-actions">
        <small v-if="text.length >= max - 100">{{ text.length }} / {{ max }}</small>
        <button class="action" type="button" :disabled="busy" @click="cancel">
          {{ t('common.cancel') }}
        </button>
        <button class="btn primary" :disabled="busy || !text.trim()">
          {{ target ? t('common.reply') : t('common.comment') }}
        </button>
      </div>
    </div>
  </form>
</template>
<style scoped>
.comment-input {
  --face: 38px;
  display: flex;
  align-items: flex-start;
  gap: 13px;
  margin: 18px 0 27px;
}
.comment-input > div {
  flex: 1;
  min-width: 0;
}
.comment-input textarea {
  border: none;
  border-bottom: 1px solid #d5d9df;
  border-radius: 0;
  padding: 5px 0;
  width: 100%;
  min-height: 34px;
  font-size: 14px;
  line-height: 1.6;
  field-sizing: content;
  max-height: 202px;
  resize: none;
  display: block;
  background: transparent;
  transition: border-color 0.22s;
  scroll-margin: 100px;
}
.comment-input textarea:focus-visible {
  border-color: #273341;
  box-shadow: 0 1px 0 #273341;
  outline: none;
}
.writing-actions {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 8px;
  margin-top: 11px;
}
.writing-actions small {
  margin-right: auto;
  color: var(--muted);
}
.writing-actions button {
  font-size: 13px;
  min-height: 34px;
  padding: 0 16px;
  border-radius: 24px;
}
.writing-actions .action:hover {
  background: var(--wash);
}
.reply .comment-input,
.discussion .comment-input {
  --face: 29px;
  gap: 10px;
  margin: 12px 0 18px;
}
@media (max-width: 540px) {
  .comment-input {
    --face: 32px;
    gap: 10px;
  }
}
</style>
