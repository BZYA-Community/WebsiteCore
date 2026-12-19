<script setup lang="ts">
import { computed, ref, onMounted, onBeforeUnmount } from 'vue';
import { prefersReducedMotion } from '../store';
import { t } from '../locales';
import { mobileWorkTools, toolGroups } from '../data/writing';

const props = defineProps<{
  compactWork: boolean;
  disabled: (key: string) => boolean;
}>();
const emit = defineEmits<{ tool: [key: string] }>();
const toolbar = computed(() =>
  props.compactWork ? mobileWorkTools.value : toolGroups.value,
);
const tools = ref<HTMLElement>();
const overflowTools = ref(false);
const atFirst = ref(true),
  atLast = ref(false);
function measureTools() {
  const bar = tools.value;
  if (!bar?.parentElement) return;
  overflowTools.value = bar.scrollWidth > bar.parentElement.clientWidth + 1;
  atFirst.value = bar.scrollLeft <= 1;
  atLast.value = bar.scrollLeft + bar.clientWidth >= bar.scrollWidth - 1;
}
function pageTools(direction: number) {
  const bar = tools.value;
  if (bar)
    bar.scrollBy({
      left: direction * bar.clientWidth * 0.82,
      behavior: prefersReducedMotion() ? 'auto' : 'smooth',
    });
}

let observer: ResizeObserver | undefined;
onMounted(() => {
  observer = new ResizeObserver(measureTools);
  if (tools.value) observer.observe(tools.value);
  if (tools.value?.parentElement) observer.observe(tools.value.parentElement);
  measureTools();
});
onBeforeUnmount(() => observer?.disconnect());
</script>
<template>
  <div class="writer-ribbon">
    <button
      v-if="overflowTools"
      class="pan-tools"
      :disabled="atFirst"
      :aria-label="t('writer.previousTools')"
      @click="pageTools(-1)"
    >
      <Icon name="caret-left" />
    </button>
    <div
      class="all-tools"
      ref="tools"
      @scroll="measureTools"
      role="group"
      :aria-label="t('writer.editorTools')"
    >
      <div class="tool-group" v-for="(group, i) in toolbar" :key="i">
        <button
          type="button"
          v-for="[key, icon, label] in group"
          :key="key"
          :data-key="key"
          :disabled="disabled(key)"
          :title="
            key === 'export'
              ? t('writer.exportMarkdownText')
              : key === 'import'
                ? t('writer.insertMarkdownOrText')
                : label
          "
          @mousedown.prevent
          @click="emit('tool', key)"
        >
          <Icon :name="icon" /><span>{{ label }}</span>
        </button>
      </div>
    </div>
    <button
      v-if="overflowTools"
      class="pan-tools next-tools"
      :disabled="atLast"
      :aria-label="t('writer.moreTools')"
      @click="pageTools(1)"
    >
      <Icon name="caret-right" />
    </button>
    <slot />
  </div>
</template>
<style scoped>
.writer-ribbon {
  display: flex;
  align-items: stretch;
  min-width: 0;
  border-bottom: 1px solid #e3e6ea;
  box-shadow: 0 2px 8px #23395504;
  z-index: 1;
}
.pan-tools {
  width: 32px;
  min-width: 31px;
  display: grid;
  place-items: center;
  flex: none;
  font-size: 14px;
  color: var(--action);
  border-right: 1px solid var(--edge);
  background: linear-gradient(90deg, #fff, #f7f9fc);
}
.next-tools {
  border-left: 1px solid var(--edge);
  border-right: none;
  background: linear-gradient(270deg, #fff, #f7f9fc);
}
.pan-tools:disabled {
  opacity: 0.28;
}
.pan-tools:focus-visible {
  outline-offset: -4px;
}
.all-tools {
  display: flex;
  min-width: 0;
  scrollbar-width: none;
  width: fit-content;
  max-width: 100%;
  margin: auto;
  overflow-x: auto;
  align-items: center;
  padding: 7px 12px;
  overscroll-behavior-x: contain;
}
.tool-group {
  display: flex;
  gap: clamp(0px, 0.36vw, 8px);
  align-items: center;
  flex: none;
}
.tool-group + .tool-group::before {
  content: '';
  height: 27px;
  width: 1px;
  background: var(--edge);
  margin: 0 clamp(5px, 0.78vw, 15px);
}
.tool-group button {
  border-radius: 6px;
  min-width: clamp(39px, 3.65vw, 55px);
  height: 52px;
  padding: 3px 4px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 12px;
  color: #313a46;
  font-weight: 490;
  line-height: 1.3;
}
.tool-group .icon {
  font-size: 22px;
}
.tool-group button:not(:disabled):hover,
.tool-group button:focus-visible {
  background: var(--accent);
  color: var(--action);
}
@media (max-width: 1120px) {
  .tool-group {
    gap: 1px;
  }
  .tool-group + .tool-group::before {
    margin: 0 6px;
  }
  .tool-group button {
    min-width: 40px;
  }
}
@media (max-width: 840px) {
  .tool-group button {
    height: 45px;
    min-width: 42px;
    font-size: 11.5px;
  }
  .tool-group .icon {
    font-size: 20px;
  }
  .all-tools {
    padding: 6px 6px;
  }
}
</style>
