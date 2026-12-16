/**
 * A few lines of Markdown as safe HTML, for excerpts in the feed. The full
 * renderer (with math, highlighting and its editor) loads only where a whole
 * document is read. Everything is escaped first; only the tags below are added.
 */
const escape = (text: string) => text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

function inline(source: string): string {
  const held: string[] = [];
  const hold = (html: string) => `\u0000${held.push(html) - 1}\u0000`;
  let text = source.replace(/\u0000/g, '')
    .replace(/`([^`]+)`/g, (_, code: string) => hold(`<code>${escape(code)}</code>`))
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]+)\]\((#|https?:\/\/[^\s)]+)\)/g, (_, label: string, href: string) => hold(`<a href="${escape(href)}"${href === '#' ? '' : ' target="_blank" rel="noopener noreferrer"'}>${escape(label)}</a>`));
  text = escape(text)
    .replace(/(\*\*|__)(?=\S)(.+?)(?<=\S)\1/g, '<strong>$2</strong>')
    .replace(/(^|[^*\w])\*(?=\S)([^*]+?)(?<=\S)\*(?!\w)/g, '$1<em>$2</em>')
    .replace(/~~(?=\S)(.+?)(?<=\S)~~/g, '<del>$1</del>');
  // Links may hold code, so restore twice.
  for (let pass = 0; pass < 2; pass++) text = text.replace(/\u0000(\d+)\u0000/g, (_, index: string) => held[Number(index)] ?? '');
  return text;
}

export function mdLite(markdown: string): string {
  const out: string[] = [];
  let paragraph: string[] = [];
  let code: string[] | undefined;
  const flush = () => { if (paragraph.length) out.push(`<p>${paragraph.map(inline).join('<br>')}</p>`); paragraph = []; };
  for (const line of markdown.replace(/\r\n?/g, '\n').split('\n')) {
    if (/^\s*(```|~~~)/.test(line)) {
      if (code) { out.push(`<pre><code>${escape(code.join('\n'))}</code></pre>`); code = undefined; } else { flush(); code = []; }
      continue;
    }
    if (code) { code.push(line); continue; }
    const heading = /^\s{0,3}(#{1,6})\s+(.+?)\s*#*\s*$/.exec(line);
    const item = /^\s*(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?(.+)$/.exec(line);
    const quote = /^\s{0,3}>\s?(.*)$/.exec(line);
    if (heading) { flush(); out.push(`<h${heading[1].length}>${inline(heading[2])}</h${heading[1].length}>`); }
    else if (/^\s{0,3}([-*_])(\s*\1){2,}\s*$/.test(line) || /^\s*\|?[\s:|-]+\|[\s:|-]*$/.test(line)) flush();
    else if (item) { flush(); out.push(`<p>${inline(item[1])}</p>`); }
    else if (quote) { flush(); if (quote[1].trim()) out.push(`<blockquote>${inline(quote[1])}</blockquote>`); }
    else if (line.trim()) paragraph.push(line.trim());
    else flush();
  }
  flush();
  if (code?.length) out.push(`<pre><code>${escape(code.join('\n'))}</code></pre>`);
  return out.join('');
}
