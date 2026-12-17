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
    '&': { color: 'var(--label)', backgroundColor: 'transparent', fontSize: '16px' },
    '&.cm-focused': { outline: 'none' },
    '.cm-scroller': { minHeight: '10em', maxHeight: 'min(40vh, 24em)', fontFamily: 'var(--font-mono)', lineHeight: '1.65' },
    '.cm-content': { padding: '12px 0', caretColor: 'var(--label)' },
    '.cm-line': { padding: '0 16px' },
    '.cm-gutters': { backgroundColor: 'var(--sql-gutter)', color: 'var(--sql-comment)', border: '0' },
    '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'var(--sql-active-line)' },
    '.cm-cursor': { borderLeft: '2px solid var(--label)' },
    '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground': { backgroundColor: 'var(--accent)' },
    '&.cm-focused .cm-matchingBracket': { backgroundColor: 'var(--accent)' },
    '.cm-tooltip': { border: '0', borderRadius: '0', backgroundColor: 'var(--surface)', boxShadow: 'var(--shadow-3)', overflow: 'hidden' },
    '.cm-tooltip-autocomplete > ul > li': { padding: '5px 10px !important', fontFamily: 'var(--font-mono)' },
    '.cm-tooltip-autocomplete > ul > li[aria-selected]': { color: 'var(--on-accent)', backgroundColor: 'var(--accent)' },
    '.cm-panels': { color: 'var(--label)', backgroundColor: 'var(--surface-2)' },
}, { dark: false });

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

<style>
/* Ruled above and below; focus runs an ink line along the bottom. */
.sql-editor { --sql-keyword: var(--mint-700); --sql-string: var(--blue); --sql-literal: var(--orange); --sql-comment: var(--label-3); --sql-gutter: var(--surface); --sql-active-line: color-mix(in srgb, var(--accent) 24%, transparent); padding-bottom: 3px; overflow: hidden; border-top: 1px solid var(--label); border-bottom: 1px solid var(--line-strong); background: linear-gradient(var(--label), var(--label)) 0 100% / 0% 3px no-repeat; transition: background-size 560ms var(--tide); }
.sql-editor:focus-within { background-size: 100% 3px; }
</style>
