import assert from 'node:assert/strict';
import { mdLite } from '../src/utils/md-lite.ts';

assert.equal(mdLite('# Title\n\nOne **bold** and `a<b`.'), '<h1>Title</h1><p>One <strong>bold</strong> and <code>a&lt;b</code>.</p>');
assert.equal(mdLite('- [x] done\n> quoted'), '<p>done</p><blockquote>quoted</blockquote>');
assert.equal(mdLite('[#topic](#) and [site](https://example.com/a?b=1&c=2)'),
  '<p><a href="#">#topic</a> and <a href="https://example.com/a?b=1&amp;c=2" target="_blank" rel="noopener noreferrer">site</a></p>');
assert.equal(mdLite('![alt text](https://example.com/x.png)'), '<p>alt text</p>');
assert.equal(mdLite('```js\n<script>'), '<pre><code>&lt;script&gt;</code></pre>', 'an unfinished fence is still code');

// Whatever goes in, only the renderer's own tags and attributes may come out.
const allowed = /<\/?(?:h[1-6]|p|strong|em|del|code|pre|blockquote|br)>|<a href="(?:#|https?:\/\/[^"<>\s]*)"(?: target="_blank" rel="noopener noreferrer")?>|<\/a>/g;
for (const attack of [
  '<img src=x onerror=alert(1)>', '[x](javascript:alert(1))', '[x](https://a.b/"onmouseover="alert(1))', '`<svg onload=alert(1)>`',
  '[<img src=x onerror=alert(1)>](https://a.b)', '**<b onclick=x>**', '\u00000\u0000 [a](https://a.b) \u00009\u0000', '# <iframe src=x>', '[`"><script>`](#)',
]) {
  const rest = mdLite(attack).replace(allowed, '');
  assert.doesNotMatch(rest, /[<>]/, `${attack} -> ${mdLite(attack)}`);
}
console.log('Excerpt Markdown checks passed: structure, links and escaping.');
