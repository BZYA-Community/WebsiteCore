<script setup lang="ts">
import { onMounted, ref, onBeforeUnmount } from 'vue';
import { t } from '../locales';
defineProps<{ title: string }>();
const emit = defineEmits<{ close: [] }>();
const box = ref<HTMLDialogElement>();
onMounted(() => box.value?.showModal());
onBeforeUnmount(() => box.value?.close());
</script>
<template>
  <dialog ref="box" data-app-dialog :aria-label="title" @cancel.prevent="emit('close')" @click.self="emit('close')">
    <div class="dialog-body">
      <header class="spread">
        <h2>{{ title }}</h2>
        <button class="icon-btn" :aria-label="t('common.close')" @click="emit('close')">
          <Icon name="x" />
        </button>
      </header>
      <slot />
    </div>
  </dialog>
</template>
<style>
dialog {
  border: 0;
  border-radius: 20px;
  color: var(--ink);
  max-width: min(94vw, 540px);
  width: 100%;
  margin: auto;
  max-height: 90dvh;
  overscroll-behavior: contain;
  animation: rise 0.36s var(--ease-out);
}
dialog::backdrop {
  background: #08112666;
  backdrop-filter: blur(5px);
  animation: appear 0.25s;
}
.dialog-body {
  padding: 24px 28px 30px;
}
.dialog-body > header {
  margin-bottom: 16px;
}
.dialog-body > header h2 {
  font-size: 22px;
}
@media (max-width: 600px) {
  .dialog-body {
    padding: 18px;
  }
}
</style>
