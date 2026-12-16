# Starisle Web Frontend

The Vue 3 single-page application served by the Starisle backend. In production it is compiled into `dist/` and embedded into the Go binary by default (see `embed.go`; the `slim embed` tag combination omits it). The `Frontend:EmbedWeb` feature controls serving the SPA.

## Stack

Vue 3 (script setup, TypeScript) · Vite · Pinia · vue-router (hash history) · Reka UI (accessible overlay primitives) · Phosphor icons inlined at build time (unplugin-icons) · md-editor-v3 (Markdown long-form posts) · Artplayer (video playback).

## Design system

The interface is light only and follows Apple's Human Interface Guidelines. The visual idea is the waterline from the logo: flat planes of light green (`--accent`) and white, ink type, and one line that moves. Pictures and planes have square corners; only buttons are capsules and people are circles. There are no cards, shadows or glass. Keep one oversized element per screen and let photographs and text lead.

- `src/design/` holds tokens (`tokens.css`), base styles, shared surfaces, motion and Markdown typography. Use the tokens instead of literal colours, radii or easings.
- `src/ui/` holds the components (`SButton`, `SSheet`, `SList`, `SPage`, …). They are auto-imported, and each file documents its props. Inputs use `v-model:value`, overlays `v-model:show`.
- Icons are SVG: `<i-ph-heart />`, with `-fill` for the selected state. Give icon-only buttons an `aria-label`.
- Messages go through `window.$message`; confirmations use `useDialog()` from `@/ui`.
- `src/composables/useNavigation.ts` is the single list behind the sidebar, the phone tab bar and the ⌘K palette.
- Route changes run in a View Transition (`src/router/transition.ts`). All motion respects `prefers-reduced-motion`.

## Commands

```sh
corepack enable
yarn install --frozen-lockfile
npm run dev        # Vite dev server; proxies /v1 and /oss to VITE_DEV_API (default http://127.0.0.1:8008)
npm run build      # production bundle -> dist/ (embedded by `make build-web` from the repo root)
npm run preview    # preview a production build
npm run lint       # ESLint (quality rules)
npm run typecheck  # vue-tsc
npm run lint:fix
npm run format     # Biome (formatting only)
npm run check      # Biome check --write
npm run i18n:check # locale pack validation (missing / unused / zh-CN-en parity)
npm run test:projects # Projects flag, rendering, and publishing regressions
npm run test:external-link # outbound warning and trusted-domain regressions
```

Formatting of supported JavaScript, TypeScript, JSON and CSS files is owned by **Biome** (`biome.json`); format Vue templates consistently with nearby components. Code-quality linting uses **ESLint** (`eslint.config.js`, flat config: `vue flat/strongly-recommended` + `typescript-eslint recommended`). CI uses the Yarn lockfile on Node 22 and runs lint, locale checks, the permission/media/course/sidebar/admin/project/external-link regression tests and the Vite build.

## Configuration

Environment files: `.env` (defaults, committed) and `.env.local` (personal overrides, git-ignored).

- `VITE_HOST` — API base URL (`src/utils/request.ts`). Empty means same-origin, which is correct for the embedded production build. For standalone `npm run dev` against a local backend, set `VITE_HOST="http://127.0.0.1:8008"` in `.env.local`.
- `VITE_USE_WEB_PROFILE=true` — fetch feature flags from the backend `WebProfile` at runtime, making the admin UI (`/#/admin/settings`) authoritative over the `VITE_ALLOW_*` / `VITE_DEFAULT_*` build-time values.
- `VITE_ENABLE_POST_EASTER_EGGS=false` — build-time switch for exact-match video redirects in both post editors. Only the literal `true` includes the easter egg mappings and redirects in the frontend bundle; false or unset removes them. Changing it requires rebuilding the frontend and, when served from an embedded Go binary, rebuilding that binary. This switch is independent of `WebProfile`.
- `projects.enabled` is served through the site profile as `projects_enabled`. When false, the project list/detail routes and navigation entry are unavailable. Projects use independent storage and project-only tags; publishing also creates a lightweight linked post for the public timeline.
- `WebProfile.TrustedExternalDomains` supplies HTTPS hostnames that skip the outbound warning. The operator can update the same list live from the admin settings page.

## Layout

```text
src/
├── api/          # backend API wrappers
├── components/   # shared components (compose boxes, chat, course widgets, ...)
├── composables/  # composition helpers
├── locales/      # i18n: index.ts (setup) + <locale>/<namespace>.json packs
├── router/       # hash-mode routes: /, /post, /compose-md, /courses, /topic,
│                 #   /profile, /u, /messages, /collection, /following, /setting,
│                 #   /admin/{settings,users,audit}, /404
├── store/        # Pinia stores
├── utils/        # request.ts (axios instance), helpers
└── views/        # route-level pages
```

## Internationalization (i18n)

Built on **vue-i18n v11** (composition mode) with `@intlify/unplugin-vue-i18n` precompiling the JSON packs at build time.

- **Locales**: `zh-CN` (source language) and `en`. Language picker: the globe button in the bottom-left user area of the sidebar (available both logged-in and as a guest). The choice persists in `localStorage` (`PAOPAO_LOCALE`); first visits follow the browser language.
- **Pack layout**: `src/locales/<locale>/<namespace>.json` — the file name is the namespace, so a key reads `post.action.delete`. Namespaces: `common`, `nav`, `sidebar`, `auth`, `post`, `comment`, `compose`, `message`, `user`, `setting`, `course`, `admin{Audit,Users,Settings}`, `errors`.
- **Translation platforms**: the packs are plain nested JSON, ready to import into Crowdin / Weblate / Tolgee so the community can maintain additional languages. Add a new locale by creating `src/locales/<lang>/` with the same file/key structure and registering it in `SUPPORTED_LOCALES` + `localeOptions` (`src/locales/index.ts`).
- **Backend errors**: the Go backend still returns Chinese messages. The frontend maps error codes to `errors.codes.E<code>` keys (`src/locales/errorCodes.ts`, applied in `src/utils/request.ts`); unmapped codes fall back to the server message.
- **Conventions**: use `const { t } = useI18n()` in components and `i18n.global.t()` in plain `.ts` modules (call it at run time, never freeze the result in a module-level constant). Static label arrays/maps in `setup` must be `computed` so they react to language switches. Named interpolation only (`{count}`); literal `@`/`|`/`{`/`}` in copy must be escaped (`{'@'}`, `{'|'}`, ...).
- **Validation**: `npm run i18n:check` fails on missing keys or zh-CN/en structure drift and warns on unused keys.

## Rules for contributors

- `dist/` is a build artifact — never commit its contents (the `.gitkeep` placeholder must stay).
- Never hardcode UI copy in components — add keys to `src/locales/zh-CN/<namespace>.json` **and** `src/locales/en/<namespace>.json`, then render with `t()`. Copy must stay appropriate for a community of minors. Run `npm run i18n:check` before committing.
- Any layout change must pass the frontend BVT (no overlapping/overflowing content at the standard viewports) — see [`docs/development.md`](../docs/development.md) and the Playwright scripts under `../scripts/`.
