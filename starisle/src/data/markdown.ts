import { Fragment, h, type VNode } from 'vue';
import MarkdownIt from 'markdown-it';
import katex from 'katex';
import 'katex-css';
import { type StoryAsset } from '../store';
import { t } from '../locales';

export type RenderedFile = StoryAsset & { url: string };
const assetPattern = /^#asset-([1-9]\d{0,4})$/;

// Treat raw HTML as text and never fetch user-supplied image URLs.
const md = new MarkdownIt({
  html: false,
  linkify: false,
  typographer: false,
  breaks: true,
});
md.validateLink = (href) => {
  if (assetPattern.test(href)) return true;
  try {
    const url = new URL(href);
    return url.protocol === 'https:' && !url.username && !url.password;
  } catch {
    return false;
  }
};
type Token = ReturnType<typeof md.parse>[number];
type Child = VNode | string;

function attachment(
  token: Token,
  media?: Record<number, RenderedFile>,
  images?: Record<number, string>,
): Child {
  // Only numbered references can resolve to a checked, same-origin program
  // image or an object URL created for this story's local attachments.
  const slot = Number(assetPattern.exec(token.attrGet('src') || '')?.[1]);
  if (!slot) return token.content;
  function inlineImage(src: string, alt: string) {
    return h('img', { class: 'attached-image', loading: 'lazy', src, alt });
  }
  const image = images?.[slot];
  if (image) return inlineImage(image, token.content);
  const file = media?.[slot];
  if (!file?.url.startsWith('blob:'))
    return token.content || t('writer.attachment');
  const label = token.content || file.name;
  if (file.kind === 'image') return inlineImage(file.url, label);
  if (file.kind === 'video')
    return h('video', {
      class: 'attached-video',
      controls: true,
      playsinline: true,
      preload: 'metadata',
      'aria-label': label,
      src: file.url,
    });
  return h(
    'a',
    {
      class: 'attached-file',
      href: file.url,
      download: file.name,
    },
    t('writer.downloadFile') + ' · ' + label,
  );
}

function container(token: Token, children: Child[]): Child {
  switch (token.tag) {
    case 'a': {
      const href = token.attrGet('href') || '';
      if (assetPattern.test(href) || !md.validateLink(href))
        return h('a', children);
      return h(
        'a',
        {
          href,
          title: token.attrGet('title'),
          target: '_blank',
          rel: 'noopener noreferrer nofollow',
        },
        children,
      );
    }
    case 'ol':
      return h('ol', { start: token.attrGet('start') }, children);
    case 'th':
    case 'td': {
      const align = /^text-align:(left|center|right)$/.exec(
        token.attrGet('style') || '',
      );
      return h(
        token.tag,
        align ? { style: { textAlign: align[1] } } : null,
        children,
      );
    }
    default:
      if (/^h[1-6]$/.test(token.tag))
        return h('h' + Math.min(6, Number(token.tag[1]) + 1), children);
      if (
        /^(p|blockquote|ul|li|strong|em|s|table|thead|tbody|tr)$/.test(
          token.tag,
        )
      )
        return h(token.tag, children);
      return h(Fragment, children);
  }
}

md.inline.ruler.before('escape', 'formula', (state, silent) => {
  const start = state.pos;
  if (state.src[start] !== '$') return false;
  const marker = state.src.startsWith('$$', start) ? '$$' : '$';
  const body = start + marker.length;
  if (marker === '$' && /\s/.test(state.src[body] || '')) return false;
  let end = state.src.indexOf(marker, body);
  while (end > 0 && state.src[end - 1] === '\\')
    end = state.src.indexOf(marker, end + 1);
  if (end <= body || end - body > 1200) return false;
  const expression = state.src.slice(body, end);
  if (marker === '$' && (expression.includes('\n') || /\s$/.test(expression)))
    return false;
  if (!silent) {
    const token = state.push('formula', 'math', 0);
    token.content = expression;
    token.markup = marker;
  }
  state.pos = end + marker.length;
  return true;
});

function formula(token: Token) {
  const paint = (vnode: VNode) => {
    const el = vnode.el;
    if (!(el instanceof HTMLElement)) return;
    try {
      katex.render(token.content, el, {
        displayMode: token.markup === '$$',
        throwOnError: false,
        trust: false,
        strict: 'ignore',
        maxSize: 8,
        maxExpand: 250,
      });
    } catch {
      el.textContent = token.content;
    }
  };
  return h('span', { onVnodeMounted: paint, onVnodeUpdated: paint });
}

export function renderMarkdown(
  text: string,
  media?: Record<number, RenderedFile>,
  programImages?: Record<number, string>,
) {
  // Markdown-it supplies the structure. Only create known Vue nodes and keep
  // unrecognized content as text, including HTML pasted into the editor.
  function render(tokens: Token[]): Child[] {
    const stack: { token: Token; parent: Child[] }[] = [];
    let out: Child[] = [];
    for (const token of tokens) {
      if (token.hidden) continue;
      if (token.nesting === 1) {
        stack.push({ token, parent: out });
        out = [];
      } else if (token.nesting === -1) {
        const frame = stack.pop();
        if (!frame) continue;
        frame.parent.push(container(frame.token, out));
        out = frame.parent;
      } else if (token.type === 'inline') {
        for (const child of render(token.children || [])) out.push(child);
      } else if (token.type === 'image') {
        out.push(attachment(token, media, programImages));
      } else if (token.type === 'formula') {
        out.push(formula(token));
      } else if (token.type === 'code_inline') {
        out.push(h('code', token.content));
      } else if (token.type === 'code_block' || token.type === 'fence') {
        const language = md.utils
          .unescapeAll(token.info)
          .trim()
          .split(/\s+/)[0];
        const attrs = language ? { class: 'language-' + language } : null;
        out.push(h('pre', [h('code', attrs, token.content)]));
      } else if (token.type === 'softbreak' || token.type === 'hardbreak') {
        out.push(h('br'));
      } else if (token.type === 'hr') {
        out.push(h('hr'));
      } else {
        out.push(token.content);
      }
    }
    return out;
  }
  return render(md.parse(text || '', {}));
}

export function storySlots(text: string) {
  const slots = new Set<number>();
  for (const block of md.parse(text, {}))
    for (const token of block.children || []) {
      if (token.type !== 'image') continue;
      const file = assetPattern.exec(token.attrGet('src') || '');
      if (file) slots.add(Number(file[1]));
    }
  return slots;
}

export type GalleryPhoto = { slot: number; alt: string };

// Group standalone, consecutive attachment lines only. Keep code, lists, links and mixed text intact.
export function programBlocks(source: string, images: { slot: number }[]) {
  const available = new Set(images.map((i) => i.slot));
  const blocks: { text: string; photos: GalleryPhoto[] }[] = [];
  const lines = source.split(/\r\n?|\n/);
  let cursor = 0;
  function flush(end: number) {
    const text = lines.slice(cursor, end).join('\n');
    if (text.trim()) blocks.push({ text, photos: [] });
  }
  const tokens = md.parse(source, {});
  tokens.forEach((token, i) => {
    if (
      token.type !== 'inline' ||
      token.level !== 1 ||
      tokens[i - 1]?.type !== 'paragraph_open' ||
      !token.map ||
      !token.children
    )
      return;
    const photos: GalleryPhoto[] = [];
    for (const [j, child] of token.children.entries()) {
      if (j % 2 === 1) {
        if (child.type !== 'softbreak' && child.type !== 'hardbreak') return;
        continue;
      }
      if (child.type !== 'image') return;
      const slot = Number(assetPattern.exec(child.attrGet('src') || '')?.[1]);
      if (!available.has(slot)) return;
      photos.push({ slot, alt: child.content });
    }
    if (photos.length < 2) return;
    flush(token.map[0]);
    blocks.push({ text: '', photos });
    cursor = token.map[1];
  });
  flush(lines.length);
  return blocks;
}
