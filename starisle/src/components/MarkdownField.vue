<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';
import { t } from '../locales';
import RichText from './RichText.vue';
const props = withDefaults(
  defineProps<{
    label: string;
    rows?: number;
    max?: number;
    placeholder?: string;
    required?: boolean;
    images?: { slot: number; url: string }[];
  }>(),
  { rows: 9, max: 12000, placeholder: '', images: undefined },
);
const text = defineModel<string | undefined>();
const preview = ref(false);
const field = ref<HTMLTextAreaElement>();
const tools = computed(() => [
  {
    icon: 'text-h-two',
    label: t('writer.subheading'),
    before: '## ',
    after: '',
    line: true,
  },
  { icon: 'text-b', label: t('writer.bold'), before: '**', after: '**' },
  { icon: 'text-italic', label: t('writer.italic'), before: '*', after: '*' },
  {
    icon: 'list-bullets',
    label: t('writer.list'),
    before: '- ',
    after: '',
    line: true,
  },
  {
    icon: 'quotes',
    label: t('writer.quote'),
    before: '> ',
    after: '',
    line: true,
  },
  {
    icon: 'code',
    label: t('writer.codeBlock'),
    before: '\x60\x60\x60\n',
    after: '\n\x60\x60\x60',
    line: true,
  },
  {
    icon: 'math-operations',
    label: t('writer.math'),
    before: '$',
    after: '$',
  },
  { icon: 'link', label: t('writer.link'), before: '[', after: '](https://)' },
]);
async function insert(i: number) {
  const input = field.value;
  if (!input) return;
  const tool = tools.value[i],
    a = input.selectionStart,
    b = input.selectionEnd;
  const value = text.value || '';
  const prefix =
    (tool.line && a && value[a - 1] !== '\n' ? '\n' : '') + tool.before;
  const selection = value.slice(a, b) || tool.label;
  const next =
    value.slice(0, a) + prefix + selection + tool.after + value.slice(b);
  if (next.length > props.max) return;
  text.value = next;
  await nextTick();
  input.focus();
  input.setSelectionRange(
    a + prefix.length,
    a + prefix.length + selection.length,
  );
}
async function insertBlock(block: string) {
  const source = text.value || '';
  const cursor = field.value?.selectionEnd ?? source.length;
  const next =
    source.slice(0, cursor) + '\n\n' + block + '\n\n' + source.slice(cursor);
  if (next.length > props.max) return false;
  preview.value = false;
  text.value = next;
  await nextTick();
  field.value?.focus();
  field.value?.setSelectionRange(
    cursor + block.length + 4,
    cursor + block.length + 4,
  );
  return true;
}
defineExpose({ insertBlock });
</script>
<template>
  <section class="markdown-field">
    <header class="spread">
      <strong>{{ label }}</strong>
      <button type="button" class="md-toggle" :aria-pressed="preview" @click="preview = !preview">
        <Icon :name="preview ? 'pencil-simple' : 'eye'" />{{
          preview ? t('common.edit') : t('common.preview')
        }}
      </button>
    </header>
    <div class="md-box">
      <div
        v-if="!preview"
        class="md-tools"
        role="group"
        :aria-label="t('writer.markdownFormatting')"
      >
        <button
          type="button"
          v-for="(tool, i) of tools"
          :key="tool.icon"
          :title="tool.label"
          :aria-label="tool.label"
          @mousedown.prevent
          @click="insert(i)"
        >
          <Icon :name="tool.icon" />
        </button>
<slot name="tools" />
      </div>
      <textarea
        v-if="!preview"
        ref="field"
        :aria-label="label"
        v-model="text"
        :maxlength="max"
        :rows="rows"
        :placeholder="
          placeholder || t('writer.markdownCodeBlocksAndMathSupported')
        "
        :required="required"
        @keydown.ctrl.b.prevent="insert(1)"
        @keydown.meta.b.prevent="insert(1)"
      ></textarea>
      <div v-else class="md-render">
        <RichText v-if="text" :body="text" :images="images"/>
        <p v-else class="muted">{{ t('writer.nothingToPreview') }}</p>
      </div>
    </div>
    <div class="md-caption spread">
      <span>Markdown · KaTeX</span><span>{{ (text || '').length }} / {{ max }}</span>
    </div>
  </section>
</template>
<style>
.markdown-field {
  margin: 20px 0;
  min-width: 0;
}
.markdown-field > header {
  font-size: 14px;
  min-height: 34px;
  margin-bottom: 7px;
}
.markdown-field .md-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  padding: 6px 9px;
  gap: 3px;
  border-bottom: 1px solid var(--edge);
  background: #f8fafc;
}
.md-tools button,
.md-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  gap: 5px;
  min-height: 30px;
  min-width: 30px;
  border-radius: 6px;
  color: var(--link);
}
.md-tools button:hover,
.md-toggle:hover {
  background: var(--accent);
}
.md-box {
  border: 1px solid #cdd6e0;
  border-radius: 10px;
  overflow: hidden;
  background: white;
}
.md-box:focus-within {
  border-color: #607c9e;
}
.markdown-field .md-box textarea {
  display: block;
  outline: 0;
  box-shadow: none;
  border: 0;
  resize: vertical;
  background: white;
  width: 100%;
  padding: 12px 15px;
  font-size: 15px;
  line-height: 1.65;
}
.md-caption {
  font-size: 12px;
  color: var(--muted);
  margin-top: 6px;
}
.md-render {
  min-height: 168px;
  overflow-wrap: anywhere;
  padding: 12px 16px;
}
.md-render .rich-copy {
  font-size: 15px;
}
.md-render .rich-copy > :first-child {
  margin-top: 0;
}
dialog:has(.markdown-field) {
  max-width: min(95vw, 790px);
}
@media (max-width: 460px) {
  .md-tools button {
    min-width: 27px;
    min-height: 30px;
  }
  .markdown-field .md-tools {
    gap: 2px;
    padding: 6px;
  }
}
</style>
