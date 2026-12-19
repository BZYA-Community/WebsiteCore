import MarkdownIt from 'markdown-it';
import katex from 'katex';
import 'katex-css';
import { type StoryAsset } from '../store';
import { t } from '../locales';

export type RenderedFile = StoryAsset & { url: string };
const assetPattern = /^#asset-([1-9]\d{0,4})$/;

// Only locally rendered Markdown goes to v-html. Keep user HTML literal and remote media inert.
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
// Only this particular story's trusted attachment map can resolve a numbered Markdown reference.
// User-supplied remote image URLs never become fetches, including in drafts and notes.
md.renderer.rules.image = (tokens, index, _, env) => {
  const token = tokens[index];
  const escape = md.utils.escapeHtml;
  const title = escape(token.content);
  const slot = assetPattern.exec(token.attrGet('src') || '')?.[1];
  if (!slot) return title;
  const image = env?.programImages?.[slot];
  if (image)
    return (
      '<img class="attached-image" loading="lazy" src="' +
      escape(image) +
      '" alt="' +
      title +
      '">'
    );
  const file: RenderedFile | undefined = env?.media?.[slot];
  if (!file || !file.url.startsWith('blob:'))
    return title || t('writer.attachment');
  const url = escape(file.url);
  const label = title || escape(file.name);
  if (file.kind === 'image')
    return (
      '<img class="attached-image" loading="lazy" src="' +
      url +
      '" alt="' +
      label +
      '">'
    );
  if (file.kind === 'video')
    return (
      '<video class="attached-video" controls playsinline preload="metadata" aria-label="' +
      label +
      '" src="' +
      url +
      '"></video>'
    );
  return (
    '<a class="attached-file" href="' +
    url +
    '" download="' +
    escape(file.name) +
    '">' +
    t('writer.downloadFile') +
    ' · ' +
    label +
    '</a>'
  );
};
md.renderer.rules.link_open = (tokens, index, options, _, renderer) => {
  if (assetPattern.test(tokens[index].attrGet('href') || '')) {
    tokens[index].attrs = [];
    return '<a>';
  }
  tokens[index].attrSet('target', '_blank');
  tokens[index].attrSet('rel', 'noopener noreferrer nofollow');
  return renderer.renderToken(tokens, index, options);
};
md.renderer.rules.heading_open = (tokens, index) =>
  '<h' + Math.min(6, 1 + Number(tokens[index].tag.slice(1))) + '>';
md.renderer.rules.heading_close = (tokens, index) =>
  '</h' + Math.min(6, 1 + Number(tokens[index].tag.slice(1))) + '>\n';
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
md.renderer.rules.formula = (tokens, index) => {
  const token = tokens[index];
  try {
    return katex.renderToString(token.content, {
      displayMode: token.markup === '$$',
      throwOnError: false,
      trust: false,
      strict: 'ignore',
      maxSize: 8,
      maxExpand: 250,
    });
  } catch {
    return md.utils.escapeHtml(token.content);
  }
};
export const renderMarkdown = (
  text: string,
  media?: Record<number, RenderedFile>,
  programImages?: Record<number, string>,
) => md.render(text || '', { media, programImages });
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
