import { createRequire } from 'node:module'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { dirname, resolve, join, relative } from 'node:path'
import { readFileSync, writeFileSync, existsSync, mkdirSync, readdirSync } from 'node:fs'
import { execFileSync } from 'node:child_process'

const root = dirname(dirname(fileURLToPath(import.meta.url)))
const local = join(root, 'node_modules')
const sharedSecurity = resolve(root, '../web/src/utils/account-security.ts')
const securityTransport = join(root, 'src/service/security-request.ts')
const modules = local
const require = createRequire(resolve(modules, '../package.json'))
const read = (path) => readFileSync(join(root, path), 'utf8')
const write = (path, data) => writeFileSync(join(root, path), data)

const iconNames = read('tools/icons.txt').trim().split(/\s+/)
const all = JSON.parse(readFileSync(join(modules, '@iconify-json/ph/icons.json'), 'utf8')).icons
const icons = {}
for (const name of iconNames) {
  if (!all[name]) throw Error('Unknown Phosphor icon ' + name)
  icons[name] = all[name].body
}
write('src/icons.json', JSON.stringify(icons, null, 2))

if (process.argv.includes('--check')) {
  const dir = './' + relative(root, modules).split('\\').join('/')
  const paths = {
    '@websitecore/account-security': [sharedSecurity.replaceAll('\\', '/')],
    '@/utils/request': [securityTransport.replaceAll('\\', '/')],
    vue: [dir + '/vue'],
    'vue-router': [dir + '/vue-router'],
    'markdown-it': [dir + '/@types/markdown-it/index.d.ts'],
    katex: [dir + '/katex/types/katex.d.ts'],
  }
  write(
    'tsconfig.check.json',
    JSON.stringify(
      {
        compilerOptions: {
          target: 'ES2022',
          module: 'ESNext',
          moduleResolution: 'bundler',
          strict: true,
          skipLibCheck: true,
          resolveJsonModule: true,
          types: [],
          lib: ['ES2023', 'DOM', 'DOM.Iterable'],
          paths,
        },
        include: ['src/**/*.ts', 'src/**/*.vue'],
      },
      null,
      2,
    ),
  )
  execFileSync(
    process.execPath,
    [join(modules, 'vue-tsc/bin/vue-tsc.js'), '--noEmit', '-p', 'tsconfig.check.json'],
    { cwd: root, stdio: 'inherit' },
  )
  process.exit(0)
}
const { build } = await import(pathToFileURL(require.resolve('vite')))
const { default: vue } = await import(pathToFileURL(require.resolve('@vitejs/plugin-vue')))
const service = true
const folder = 'service-dist'
const output = join(root, folder)
mkdirSync(output, { recursive: true })
const result = await build({
  root,
  configFile: false,
  plugins: [
    vue(),
    {
      name: 'starisle-service-data',
      enforce: 'pre',
      load(id) {
        const path = id.replaceAll('\\', '/')
        if (path.endsWith('/data/library.json'))
          return JSON.stringify({ courses: [], projects: [], columns: [], events: [], posts: [] })
        if (path.endsWith('/data/assets.json')) return JSON.stringify({ sha256: {}, paths: {}, sizes: {} })
        if (path.endsWith('/data/threads.json')) return '{}'
        if (path.endsWith('/data/lesson-notes.json')) return '[]'
      },
    },
    {
      name: 'starisle-modern-math-fonts',
      enforce: 'pre',
      transform(css, id) {
        // Our ES2022 browser target supports WOFF2. Keep fonts local and inline for file previews.
        if (!id.replaceAll('\\', '/').endsWith('/katex/dist/katex.min.css')) return
        return css.replace(/format\("woff2"\),url\(fonts\/KaTeX_[^}]+/g, 'format("woff2")')
      },
    },
  ],
  publicDir: false,
  resolve: {
    alias: [
      { find: /^@websitecore\/account-security$/, replacement: sharedSecurity },
      { find: /^@\/utils\/request$/, replacement: securityTransport },
      { find: /^markdown-it$/, replacement: join(modules, 'markdown-it/index.mjs') },
      { find: /^katex$/, replacement: join(modules, 'katex/dist/katex.mjs') },
      { find: /^katex-css$/, replacement: join(modules, 'katex/dist/katex.min.css') },
      { find: /^vue$/, replacement: join(modules, 'vue/dist/vue.runtime.esm-bundler.js') },
      { find: /^vue-router$/, replacement: join(modules, 'vue-router/dist/vue-router.mjs') },
    ],
  },
  define: {
    __STARISLE_SERVICE__: JSON.stringify(service),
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
})
const files = (Array.isArray(result) ? result[0] : result).output
for (const file of files) {
  if (file.type === 'chunk') write(folder + '/app.js', file.code)
  else if (file.fileName.endsWith('.css')) write(folder + '/app.css', file.source)
}
const notices = [
  ['WebsiteCore / Starisle brand components', read('src/brand/LICENSE')],
  [
    'Academy marks',
    'Beijing Zhongguancun Academy, https://www.bza.edu.cn/adminapi/public/default/logo.png\nBeijing Youth AI Academy (Haidian), supplied by the project owner.\nThe respective institutions retain their rights to these marks.',
  ],
  ['Phosphor Icons', read('art/Phosphor-LICENSE')],
  ['Inter', read('art/Inter-LICENSE')],
  ...[
    'vue',
    'vue-router',
    'markdown-it',
    'katex',
    'mdurl',
    'linkify-it',
    'uc.micro',
    'punycode.js',
    'entities',
  ].map((n) => {
    const nested = join(modules, 'markdown-it/node_modules', n)
    const dir = existsSync(nested) ? nested : join(modules, n)
    const file = readdirSync(dir).find((x) => /^license/i.test(x))
    return [n, readFileSync(join(dir, file), 'utf8')]
  }),
]
write(
  folder + '/NOTICES.txt',
  notices
    .map(([name, license]) => name + '\n\n' + license.trim() + '\n')
    .join('\n------------------------------\n\n'),
)
const html = read('index.html').replaceAll('./dist/app.', './app.')
write(folder + '/index.html', html.replace('content="local"', 'content="service"'))
console.log('Same-origin service build at ' + output)
