import { defineConfig, type Plugin } from 'vite';
import { readdir, readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';
import { brotliCompress, constants, gzip } from 'node:zlib';
import vue from '@vitejs/plugin-vue';
import Components from 'unplugin-vue-components/vite';
import VueI18nPlugin from '@intlify/unplugin-vue-i18n/vite';

import Icons from 'unplugin-icons/vite';
import IconsResolver from 'unplugin-icons/resolver';
/** A value as a literal inside an inline script, where `</script>` or `<!--` would end or change it. */
const literal = (value: unknown) => JSON.stringify(value).replace(/[<>/\u2028\u2029]/g, (char) => `\\u${char.charCodeAt(0).toString(16).padStart(4, '0')}`);

/**
 * The page's language and, on the home page, its code are only discovered once
 * the entry has run. Name them in the HTML so they download alongside it.
 */
function earlyChunks(): Plugin {
  return {
    name: 'early-chunks',
    transformIndexHtml: {
      order: 'post',
      handler(html, { bundle }) {
        if (!bundle) return html;
        const chunks = Object.values(bundle).filter((item) => item.type === 'chunk');
        const byName = (name: string) => `/${chunks.find((chunk) => chunk.name === name)?.fileName ?? ''}`;
        const home = chunks.find((chunk) => chunk.facadeModuleId?.endsWith('/views/Home.vue'));
        const known = new Set([...html.matchAll(/(?:href|src)="\/([^"]+)"/g)].map((match) => match[1]));
        const homeFiles = home ? [home.fileName, ...home.imports].filter((file) => !known.has(file)).map((file) => `/${file}`) : [];
        const script = `(function(){try{var s=localStorage.getItem('PAOPAO_LOCALE'),z=s?s==='zh-CN':/^zh/i.test(navigator.language||'');var f=[z?${literal(byName('text-zh'))}:${literal(byName('text-en'))}];if(/^#?\\/?(\\?|$)/.test(location.hash))f=f.concat(${literal(homeFiles)});f.forEach(function(h){var l=document.createElement('link');l.rel='modulepreload';l.crossOrigin='';l.href=h;document.head.appendChild(l)})}catch(e){}})()`;
        return { html, tags: [{ tag: 'script', children: script, injectTo: 'head-prepend' }] };
      },
    },
  };
}

/** Writes .br and .gz twins for text assets; the Go server picks one per request (internal/servants/statick). */
function precompress(): Plugin {
  let outDir = '';
  return {
    name: 'precompress',
    apply: 'build',
    configResolved(config) { outDir = config.build.outDir; },
    async closeBundle() {
      const brotli = promisify(brotliCompress);
      const zip = promisify(gzip);
      const entries = await readdir(outDir, { recursive: true, withFileTypes: true });
      await Promise.all(entries.filter((entry) => entry.isFile() && /\.(js|css|html|svg|json)$/.test(entry.name)).map(async (entry) => {
        const file = join(entry.parentPath, entry.name);
        const body = await readFile(file);
        if (body.length < 1024) return;
        await Promise.all([
          brotli(body, { params: { [constants.BROTLI_PARAM_QUALITY]: 11, [constants.BROTLI_PARAM_SIZE_HINT]: body.length } }).then((packed) => writeFile(`${file}.br`, packed)),
          zip(body, { level: 9 }).then((packed) => writeFile(`${file}.gz`, packed)),
        ]);
      }));
    },
  };
}

// https://vitejs.dev/config/
export default defineConfig({
  server: {
    host: '0.0.0.0',
    proxy: Object.fromEntries(['/v1', '/oss', '/captcha'].map((path) => [path, {
      target: process.env.VITE_DEV_API || 'http://127.0.0.1:8008',
      changeOrigin: false,
      ws: true,
    }])),
  },
  plugins: [
    vue(),
    earlyChunks(),
    precompress(),
    Components({
      // src/ui is the design system: <SButton>, <SSheet>, … need no import.
      dirs: ['src/components', 'src/ui'],
      // <i-ph-heart-fill /> inlines one SVG from Phosphor at build time.
      resolvers: [IconsResolver({ enabledCollections: ['ph', 'simple-icons'] })],
    }),
    Icons({ compiler: 'vue3', scale: 1, defaultClass: 'i' }),
    VueI18nPlugin({
      include: [fileURLToPath(new URL('./src/locales/**/*.json', import.meta.url))],
      // 允许文案中出现 @ | 等字符
      strictMessage: false,
      escapeParameterHtml: false,
    }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    chunkSizeWarningLimit: 700,
    rolldownOptions: {
      output: {
        // A handful of chunks that change for different reasons, instead of one per
        // package: the first page should need few requests, and nothing it does not use.
        codeSplitting: {
          // Otherwise a group swallows the small shared files its members import, and the entry needs all of it.
          includeDependenciesRecursively: false,
          groups: [
            { name: 'vue', test: /node_modules[\\/](vue|@vue|vue-router|pinia|vue-i18n|@intlify|axios)[\\/]/, priority: 40 },
            { name: 'text-zh', test: /src[\\/]locales[\\/]zh-CN[\\/]/, priority: 40 },
            { name: 'text-en', test: /src[\\/]locales[\\/]en[\\/]/, priority: 40 },
            { name: 'overlay', test: /node_modules[\\/](reka-ui|@floating-ui|aria-hidden|@vueuse|@internationalized|defu)[\\/]|src[\\/]ui[\\/](SSheet|SSelect|SPopover|SConfirm|SMenuPanel|STooltip|SDialogHost|SDisclosure|SPagination)\.vue/, priority: 30 },
            { name: 'editor', test: /node_modules[\\/](@codemirror|@lezer|codemirror|crelt|style-mod|w3c-keyname)[\\/](?!lang-)/, priority: 30 },
            // md-editor-v3 itself is left to split: reading needs its preview, not its editor.
            { name: 'markdown', test: /node_modules[\\/](markdown-it[^\\/]*|linkify-it|highlight\.js|katex|@vavt|@lucide|xss|mdurl|uc\.micro|entities|punycode\.js|medium-zoom)[\\/]/, priority: 20 },
            // What most pages share: the design system, icons, stores and helpers.
            { name: 'core', test: /(src[\\/](ui|store|api|utils(?![\\/]markdown)|composables|router)[\\/]|~icons[\\/]|plugin-vue:export-helper)/, minShareCount: 4, priority: 10 },
          ],
        },
      },
    },
  },
});
