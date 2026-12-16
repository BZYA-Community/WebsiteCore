import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';
import { textInputError } from '../src/utils/text-input.ts';

for (const file of [
  'components/compose.vue', 'views/ComposeMd.vue', 'components/compose-comment.vue',
  'components/compose-reply.vue', 'components/course/course-compose-comment.vue', 'components/course/course-compose-reply.vue',
]) {
  const source = fs.readFileSync(new URL(`../src/${file}`, import.meta.url), 'utf8');
  const submit = file.endsWith('-reply.vue') ? 'submitReply' : 'submitPost';
  const handler = source.match(new RegExp(`const ${submit} = \\(\\) => \\{[\\s\\S]*?\\r?\\n\\};`))[0];
  const warnings = [];
  const input = { value: '' };
  const run = vm.runInNewContext(`${handler}\n${submit};`, {
    content: input, replyContent: input, processingVideo: { value: false },
    fileQueue: { value: [] }, submitting: { value: false }, props: { lock: 0 },
    textInputError, t: (key) => key, window: { $message: { warning: (key) => warnings.push(key) } },
  });
  for (const value of ['\u3000\u200B\uFE0F\u2800', 'Visible\u202E', 'Visible\0']) {
    input.value = value;
    run();
    assert.equal(input.value, value, `${file}: rejected input remains available for editing`);
  }
  assert.deepEqual(warnings, ['errors.codes.E30016', 'errors.codes.E30029', 'errors.codes.E30029'], file);
}

for (const file of ['components/compose.vue', 'views/ComposeMd.vue']) {
  const source = fs.readFileSync(new URL(`../src/${file}`, import.meta.url), 'utf8')
    .match(/const changeContent = \(v: string\) => \{[\s\S]*?\r?\n\};/)[0];
  const code = ts.transpileModule(source + '\nchangeContent;',
    { compilerOptions: { target: ts.ScriptTarget.ES2022 } }).outputText;
  const content = { value: '' };
  const limit = 32;
  let draftsSaved = 0;
  const changeContent = vm.runInNewContext(code, {
    content, maxInputLength: { value: limit }, MD_MAX_LENGTH: limit,
    saveDraft: () => { draftsSaved++; },
  });
  const values = ['', '普通帖子', 'Never Gonna Give You Up', '毕业旅行', '(・ᴗ・)', 'x'.repeat(limit + 1)];
  for (const value of values) {
    changeContent(value);
    assert.equal(content.value, value.substring(0, limit), file);
  }
  if (file === 'views/ComposeMd.vue') assert.equal(draftsSaved, values.length);
}

console.log('Composer input checks passed: plain text, input length, Markdown drafts and shared content validation.');
