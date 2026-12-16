import highlight from 'highlight.js/lib/common';
import katex from 'katex';
import { config, XSSPlugin } from 'md-editor-v3';
// The full sheet (editor + preview): an editor page importing it later would repeat
// the library theme after our own typography and win every tie.
import 'md-editor-v3/lib/style.css';
import 'katex/dist/katex.min.css';
import 'highlight.js/styles/atom-one-light.min.css';
import '@/design/markdown.css';
import '@/assets/css/markdown-math.css';
import { githubReadmeEditorId, githubReadmeHtml } from '@/utils/github-readme';

// markdown-it 渲染结果经 XSS 白名单过滤(script/事件属性等被移除)后才进入预览
config({
  // md-editor-v3 waits for both renderers. Bundling only KaTeX still leaves
  // formulas blank on first render when the Highlight.js CDN is unavailable.
  editorExtensions: {
    katex: { instance: katex },
    highlight: { instance: highlight },
  },
  markdownItConfig(md, { editorId }) {
    if (editorId === githubReadmeEditorId) {
      // GitHub renders a single Markdown newline as a soft break.
      md.set({ html: true, breaks: false });
      md.use(XSSPlugin, { xss: () => githubReadmeHtml });
    } else {
      md.use(XSSPlugin, {});
    }
  },
});

export * from '@/utils/md-text';
