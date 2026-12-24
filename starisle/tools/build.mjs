import { createHash } from 'node:crypto';
import { fileURLToPath } from 'node:url';
import { dirname, resolve, join } from 'node:path';
import {
  readFileSync,
  writeFileSync,
  existsSync,
  mkdirSync,
  readdirSync,
} from 'node:fs';
import { build } from 'vite';
import vue from '@vitejs/plugin-vue';
import VueI18nPlugin from '@intlify/unplugin-vue-i18n/vite';
import './icons.mjs';

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const modules = join(root, 'node_modules');
const sharedSecurity = resolve(root, '../web/src/utils/account-security.ts');
const securityTransport = join(root, 'src/service/security-request.ts');
const read = (path) => readFileSync(join(root, path), 'utf8');
const write = (path, data) => writeFileSync(join(root, path), data);

const folder = 'service-dist';
const output = join(root, folder);
mkdirSync(output, { recursive: true });
const result = await build({
  root,
  configFile: false,
  plugins: [
    vue(),
    VueI18nPlugin({
      include: [join(root, 'src/locales/**/*.json').replaceAll('\\', '/')],
      strictMessage: false,
      escapeParameterHtml: false,
    }),
    {
      name: 'starisle-service-data',
      enforce: 'pre',
      load(id) {
        const path = id.replaceAll('\\', '/');
        if (path.endsWith('/data/library.json'))
          return JSON.stringify({
            courses: [],
            projects: [],
            columns: [],
            events: [],
            posts: [],
          });
        if (path.endsWith('/data/assets.json'))
          return JSON.stringify({ sha256: {}, paths: {}, sizes: {} });
        if (path.endsWith('/data/threads.json')) return '{}';
        if (path.endsWith('/data/lesson-notes.json')) return '[]';
      },
    },
    {
      name: 'starisle-modern-math-fonts',
      enforce: 'pre',
      transform(css, id) {
        // Our ES2022 browser target supports WOFF2. Keep fonts local and inline for file previews.
        if (!id.replaceAll('\\', '/').endsWith('/katex/dist/katex.min.css'))
          return;
        return css.replace(
          /format\("woff2"\),url\(fonts\/KaTeX_[^}]+/g,
          'format("woff2")',
        );
      },
    },
  ],
  publicDir: false,
  resolve: {
    alias: [
      { find: /^@websitecore\/account-security$/, replacement: sharedSecurity },
      {
        find: /^@websitecore\/github-oauth$/,
        replacement: resolve(root, '../web/src/api/github-oauth.ts'),
      },
      {
        find: /^@\/api\/oauth$/,
        replacement: resolve(root, '../web/src/api/oauth.ts'),
      },
      { find: /^@\/utils\/account-security$/, replacement: sharedSecurity },
      { find: /^@\/utils\/request$/, replacement: securityTransport },
      {
        find: /^markdown-it$/,
        replacement: join(modules, 'markdown-it/index.mjs'),
      },
      { find: /^katex$/, replacement: join(modules, 'katex/dist/katex.mjs') },
      {
        find: /^katex-css$/,
        replacement: join(modules, 'katex/dist/katex.min.css'),
      },
      {
        find: /^vue$/,
        replacement: join(modules, 'vue/dist/vue.runtime.esm-bundler.js'),
      },
      {
        find: /^vue-router$/,
        replacement: join(modules, 'vue-router/dist/vue-router.mjs'),
      },
    ],
  },
  define: {
    __STARISLE_SERVICE__: 'true',
    'process.env.NODE_ENV': JSON.stringify('production'),
  },
  build: {
    lib: {
      entry: join(root, 'src/service/main.ts'),
      name: 'Starisle',
      formats: ['iife'],
    },
    target: 'es2022',
    write: false,
    minify: true,
  },
});
const files = (Array.isArray(result) ? result[0] : result).output;
for (const file of files) {
  if (file.type === 'chunk') write(folder + '/app.js', file.code);
  else if (file.fileName.endsWith('.css'))
    write(folder + '/app.css', file.source);
}
const notices = [
  ['WebsiteCore / Starisle brand components', read('src/brand/LICENSE')],
  [
    'Academy marks',
    'Beijing Zhongguancun Academy, https://www.bza.edu.cn/adminapi/public/default/logo.png\nBeijing Youth AI Academy (Haidian), supplied by the project owner.\nThe respective institutions retain their rights to these marks.',
  ],
  ['Phosphor Icons', read('art/Phosphor-LICENSE')],
  ['Inter', read('art/Inter-LICENSE')],
  ['qrcode-generator', read('art/QRCode-LICENSE')],
  ...[
    'vue',
    'vue-router',
    'pinia',
    'vue-i18n',
    'markdown-it',
    'katex',
    'mdurl',
    'linkify-it',
    'uc.micro',
    'punycode.js',
    'entities',
  ].map((n) => {
    const nested = join(modules, 'markdown-it/node_modules', n);
    const dir = existsSync(nested) ? nested : join(modules, n);
    const file = readdirSync(dir).find((x) => /^license/i.test(x));
    return [n, readFileSync(join(dir, file), 'utf8')];
  }),
];
write(
  folder + '/NOTICES.txt',
  notices
    .map(([name, license]) => name + '\n\n' + license.trim() + '\n')
    .join('\n------------------------------\n\n'),
);
// Keep the previous install URLs reachable. Only the artwork URLs change on
// a new design, so already installed clients can still find their manifest.
mkdirSync(join(output, 'icons'), { recursive: true });
const icons = [
  'favicon.ico',
  'apple-touch-icon.png',
  'icon.svg',
  'logo.png',
  'icons/favicon-96x96.png',
  'icons/web-app-manifest-192x192.png',
  'icons/web-app-manifest-512x512.png',
];
const versions = new Map();
for (const icon of icons) {
  const bytes = readFileSync(join(root, 'art', icon));
  versions.set(
    icon,
    createHash('sha256').update(bytes).digest('hex').slice(0, 12),
  );
  write(join(folder, icon), bytes);
}
const versioned = (url) => {
  const version = versions.get(url.replace(/^\.?\//, ''));
  if (!version) throw new Error('Missing Starisle icon ' + url);
  return url + '?v=' + version;
};
const manifest = JSON.parse(read('manifest.json'));
for (const icon of manifest.icons) icon.src = versioned(icon.src);
write(join(folder, 'manifest.json'), JSON.stringify(manifest, null, 2) + '\n');
write(join(folder, 'sw.js'), read('sw.js'));
const html = read('index.html')
  .replaceAll('./dist/app.', './app.')
  .replace(
    /href="(\.\/(?:favicon.ico|apple-touch-icon.png|icon.svg))"/g,
    (_, url) => `href="${versioned(url)}"`,
  );
write(
  folder + '/index.html',
  html.replace('content="local"', 'content="service"'),
);
console.log('Same-origin service build at ' + output);
