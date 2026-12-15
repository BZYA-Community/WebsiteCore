<template>
    <div ref="editor" class="sql-editor" />
</template>

<script setup lang="ts">
import { PostgreSQL, sql } from '@codemirror/lang-sql';
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language';
import { tags } from '@lezer/highlight';
import { basicSetup, EditorView } from 'codemirror';
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';

const model = defineModel<string>({ required: true });
const props = defineProps<{ label: string }>();
const editor = ref<HTMLElement>();
let view: EditorView | undefined;

const syntax = HighlightStyle.define([
    { tag: [tags.keyword, tags.operatorKeyword], color: 'var(--sql-keyword)', fontWeight: '600' },
    { tag: tags.string, color: 'var(--sql-string)' },
    { tag: [tags.number, tags.bool, tags.null], color: 'var(--sql-literal)' },
    { tag: tags.comment, color: 'var(--sql-comment)', fontStyle: 'italic' },
]);

const theme = EditorView.theme({
    '&': { fontSize: '14px' },
    '.cm-scroller': { minHeight: '10em', maxHeight: 'min(40vh, 24em)' },
    '.cm-gutters': { backgroundColor: 'var(--sql-gutter)', color: 'var(--sql-comment)', borderColor: 'var(--sql-border)' },
    '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'var(--sql-active-line)' },
    '.cm-cursor': { borderLeftColor: 'currentColor' },
    '.cm-content': { caretColor: 'currentColor' },
    '.cm-focused': { outline: 'none' },
});

onMounted(() => {
    if (!editor.value) return;
    view = new EditorView({
        doc: model.value,
        parent: editor.value,
        extensions: [
            basicSetup,
            sql({ dialect: PostgreSQL }),
            theme,
            syntaxHighlighting(syntax),
            EditorView.contentAttributes.of({ 'aria-label': props.label }),
            EditorView.updateListener.of((update) => {
                if (update.docChanged) model.value = update.state.doc.toString();
            }),
        ],
    });
});

watch(model, (value) => {
    if (view && value !== view.state.doc.toString()) {
        view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } });
    }
});

onBeforeUnmount(() => view?.destroy());
</script>

<style scoped>
.sql-editor {
    --sql-border: #d7d7d7;
    --sql-gutter: #f7f7f7;
    --sql-active-line: #80808014;
    --sql-keyword: #732f95;
    --sql-string: #1b6647;
    --sql-literal: #944514;
    --sql-comment: #666;
    border: 1px solid var(--sql-border);
    border-radius: 4px;
    overflow: hidden;
}

.sql-editor:focus-within {
    border-color: #639782;
}

@media (prefers-color-scheme: dark) {
    .sql-editor {
        --sql-border: #484848;
        --sql-gutter: #222;
        --sql-active-line: #ffffff12;
        --sql-keyword: #d8abef;
        --sql-string: #94d7b1;
        --sql-literal: #efb787;
        --sql-comment: #aaa;
    }
}
</style>
