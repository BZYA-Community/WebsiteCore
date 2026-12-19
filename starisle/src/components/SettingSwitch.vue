<script setup lang="ts">
defineProps<{ label: string; help?: string; disabled?: boolean }>();
const model = defineModel<boolean>();
</script>
<template>
  <div class="setting-row spread">
    <div>
      <strong>{{ label }}</strong>
      <p v-if="help" class="muted">{{ help }}</p>
    </div>
    <button
      type="button"
      role="switch"
      :disabled="disabled"
      class="switch"
      :aria-label="label"
      :aria-checked="!!model"
      @click="model = !model"
    >
      <i />
    </button>
  </div>
</template>
<style scoped>
.switch {
  background: #74818e;
  border-radius: 100px;
  padding: 4px;
  width: 48px;
  transition: background 0.2s;
  flex: none;
}
.switch i {
  display: block;
  width: 20px;
  height: 20px;
  background: white;
  border-radius: 50%;
  transition: translate 0.36s var(--spring);
}
.switch[aria-checked='true'] {
  background: #345878;
}
.switch[aria-checked='true'] i {
  translate: 20px;
}
</style>
