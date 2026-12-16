import assert from 'node:assert/strict';
import fs from 'node:fs';
import { compileTemplate, parse } from '@vue/compiler-sfc';
import * as Vue from 'vue';

const source = fs.readFileSync(new URL('../src/components/project-card.vue', import.meta.url), 'utf8');
const { descriptor } = parse(source);
const compiled = compileTemplate({ source: descriptor.template.content, filename: 'project-card.vue', id: 'cover-test' });
assert.deepEqual(compiled.errors, []);
const code = compiled.code.replace(/import \{([^}]+)\} from "vue"/, (_, imports) =>
  'const {' + imports.replace(/ as /g, ': ') + '} = Vue;').replace('export function render', 'function render');
const render = new Function('Vue', code + '; return render;')(Vue);
function walk(node, predicate, results = []) {
  if (!node || typeof node !== 'object') return results;
  if (predicate(node)) results.push(node);
  if (Array.isArray(node.children)) for (const child of node.children) walk(child, predicate, results);
  return results;
}
for (const count of [0, 1, 2, 4, 6]) {
  const images = Array.from({ length: count }, (_, i) => 'https://example.test/' + i + '.png');
  const tree = render({
    project: { id: 7, images, title: 'Cover title', creator: {}, tags: [], intro: '' },
    titleSize: () => ({}), t: (key) => key, prepareMdRender: (value) => value,
  }, []);
  const covers = walk(tree, (node) => node.type === 'project-cover');
  assert.equal(covers.length, 1, 'every card has exactly one cover');
  assert.match(String(covers[0].props.class), /\bproject-gallery\b/);
  // Without a picture, src stays empty and the cover sets the name's first character instead.
  assert.equal(covers[0].props.src, images[0]);
  assert.equal(covers[0].props.alt, 'Cover title');
}
console.log('Project card cover rendering passed for 0, 1, 2, 4 and 6 images.');

const repository = { owner: 'example', name: 'site', url: 'https://github.com/example/site' };
const githubTree = render({
  project: { images: [], title: 'site', creator: {}, tags: [], intro: '', url: repository.url },
  repository,
  titleSize: () => ({}), t: (key) => key,
}, []);
assert.equal(walk(githubTree, (node) => node.type === 'github-repository-card').length, 1);
assert.equal(walk(githubTree, (node) => node.type === 'github-repository-card')[0].props.repository, repository);

// The cover component itself: a picture fills the card, and a missing one becomes decorative type.
const coverSource = fs.readFileSync(new URL('../src/components/project/project-cover.vue', import.meta.url), 'utf8');
assert.match(coverSource, /<SImage v-if="src && !broken"[^>]*:src="src"[^>]*:alt="alt"[^>]*@error="broken = true"/);
assert.match(coverSource, /<span v-else class="project-art" aria-hidden="true"><b>\{\{ initial \}\}/);
assert.match(coverSource, /initial = computed\(\(\) => \[\.\.\.props\.alt/, 'the typographic cover must come from the project name');
