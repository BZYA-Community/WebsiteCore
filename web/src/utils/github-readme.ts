export const githubReadmeEditorId = 'github-public-readme';

export const githubReadmeHtml = {
  whiteList: {
    a: ['href', 'title'],
    img: ['src', 'alt', 'title', 'width', 'height', 'align'],
    picture: [],
    h1: ['align'], h2: ['align'], h3: ['align'], h4: ['align'], h5: ['align'], h6: ['align'],
    p: ['align'], div: ['align'], span: [], br: [], hr: [],
    strong: [], b: [], em: [], i: [], s: [], del: [], sub: [], sup: [],
    ol: ['start'], ul: [], li: [], dl: [], dd: [], dt: [],
    blockquote: [], pre: [], code: [], kbd: [],
    details: ['open'], summary: [],
    table: [], thead: [], tbody: [], tr: [], th: ['align'], td: ['align'],
  },
  stripIgnoreTag: true,
  stripIgnoreTagBody: ['script', 'style', 'iframe', 'object', 'svg', 'math', 'template'],
};

const imageHosts = new Set([
  'raw.githubusercontent.com',
  'user-images.githubusercontent.com',
  'avatars.githubusercontent.com',
  'camo.githubusercontent.com',
  'github.githubassets.com',
  'img.shields.io',
  'badgen.net',
  'github-readme-stats.vercel.app',
  'streak-stats.demolab.com',
  'github-profile-trophy.vercel.app',
]);

export function safeGitHubReadmeBase(raw?: string) {
  if (!raw) return undefined;
  try {
    const url = new URL(raw);
    if (url.origin === 'https://github.com' && !url.username && !url.password && !url.search && !url.hash
        && /^\/[^/]+\/[^/]+\/blob\/[^/]+\/.*$/.test(url.pathname) && url.pathname.endsWith('/')) {
      return url;
    }
  } catch { /* Relative content requires a validated absolute base. */ }
  return undefined;
}

function httpsURL(raw: string, base?: URL) {
  try {
    const url = new URL(raw, base);
    if (url.protocol === 'https:' && !url.username && !url.password) return url;
  } catch { /* Invalid or unsupported link. */ }
  return undefined;
}

function readmeImageURL(source: string, base?: URL) {
  const url = httpsURL(source, base);
  if (!url || url.port) return '';
  if (imageHosts.has(url.hostname)) return url.href;
  // Allow public contribution image URLs, not arbitrary paths on this host.
  if (url.hostname === 'ghchart.rshah.org' && !url.search && !url.hash
      && /^\/(?:[a-f0-9]{6}\/)?[a-z0-9]+(?:-[a-z0-9]+)*$/i.test(url.pathname)) return url.href;
  if (url.hostname !== 'github.com') return '';
  if (url.pathname.startsWith('/user-attachments/assets/')) return url.href;
  const rawPath = /^\/([^/]+\/[^/]+)\/(?:blob|raw)\/(.+)$/.exec(url.pathname);
  return rawPath ? `https://raw.githubusercontent.com/${rawPath[1]}/${rawPath[2]}` : '';
}

/** Normalize the sanitized Markdown output without activating its images. */
export function prepareGitHubReadmeHtml(html: string, rawBase?: string) {
  const template = document.createElement('template');
  template.innerHTML = html;
  const base = safeGitHubReadmeBase(rawBase);
  template.content.querySelectorAll<HTMLAnchorElement>('a[href]').forEach((link) => {
    const target = link.getAttribute('href') || '';
    if (target.startsWith('#')) return;
    const url = target ? httpsURL(target, base) : undefined;
    if (url) {
      link.href = url.href;
      link.target = '_blank';
      link.rel = 'noopener noreferrer';
    } else {
      link.removeAttribute('href');
    }
  });
  template.content.querySelectorAll('img').forEach((image) => {
    const original = image.getAttribute('src') || '';
    const src = original ? readmeImageURL(original, base) : '';
    if (src) {
      image.src = src;
      image.removeAttribute('srcset');
      image.loading = 'lazy';
      image.referrerPolicy = 'no-referrer';
    } else {
      image.replaceWith(document.createTextNode(image.alt));
    }
  });
  template.content.querySelectorAll('[align]').forEach((element) => {
    if (!/^(left|center|right)$/i.test(element.getAttribute('align') || '')) element.removeAttribute('align');
  });
  return template.innerHTML;
}
