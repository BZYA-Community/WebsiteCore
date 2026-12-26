# Starisle Web Frontend

This is the default Vue 3 client. For the alternative UI see [starisle/](../starisle/README.md). The server embeds the contents of `web/dist/` at compile time and serves them with `Web` and `Frontend:EmbedWeb`. A clean checkout contains only the tracked placeholder. Build the client before building the server. See [installation](../docs/INSTALL.md) for tags and output paths.

## Stack

Vue 3 (script setup, TypeScript) · Vite · Naive UI (auto-imported via unplugin) · Pinia · vue-router (hash history) · vue-advanced-chat (private messaging, registered as a custom element) · md-editor-v3 (Markdown long-form posts) · Artplayer (video playback).

## Commands

Use Node 22.x (22.12+) and run these commands from `web/`.

```sh
corepack enable
yarn install --frozen-lockfile
yarn lint
yarn i18n:check
yarn build          # production bundle in dist/
yarn preview        # preview the built UI
```

For hot reload run [Vite alongside the API](../docs/deploy/local.md#vite-development). Use `yarn lint:fix`, `yarn format` or `yarn check` for local edits. These commands rewrite files. See [package scripts](package.json) for individual regression tests and [web client checks](../docs/development.md#web-client-checks) for the complete CI sequence.

Formatting of supported JavaScript, TypeScript, JSON and CSS files is owned by **Biome** (`biome.json`); format Vue templates consistently with nearby components. Code-quality linting uses **ESLint** (`eslint.config.js`, flat config: `vue flat/strongly-recommended` + `typescript-eslint recommended`). The [frontend CI job](../docs/ci-cd.md#frontend-check) also runs five Playwright tests against fixture APIs.

## Configuration

Environment files: `.env` (defaults, committed) and `.env.local` (personal overrides, git-ignored).

- `VITE_HOST` — API base URL (`src/utils/request.ts`). Empty means same-origin, which is correct for the embedded production build. For standalone `yarn dev` set `VITE_HOST=http://127.0.0.1:8008` in the shell or `.env.development.local`. Allow the exact Vite origin under `WebServer.message_stream_origins` and restart the backend for WebSocket updates.
- `VITE_USE_WEB_PROFILE=true` — fetch feature flags from the backend `WebProfile` at runtime, making the admin UI (`/#/admin/settings`) authoritative over the `VITE_ALLOW_*` / `VITE_DEFAULT_*` build-time values.
- `projects.enabled` is served through the site profile as `projects_enabled`. When false, the project list/detail routes and navigation entry are unavailable. Projects use independent storage and project-only tags; the linked post appears on the public timeline after approval. See [review modes](../docs/deploy/ai-moderation.md).
- `WebProfile.TrustedExternalDomains` supplies HTTPS hostnames that skip the outbound warning. The operator can update the same list live from the admin settings page.

## Layout

```text
src/
├── api/          # backend API wrappers
├── components/   # shared components (compose boxes, chat, course widgets, ...)
├── composables/  # composition helpers
├── locales/      # i18n: index.ts (setup) + <locale>/<namespace>.json packs
├── router/       # hash-mode routes, including projects, columns, courses, chat and admin
├── store/        # Pinia stores
├── utils/        # request.ts (axios instance), helpers
└── views/        # route-level pages
```

## Internationalization (i18n)

Built on **vue-i18n v11** (composition mode) with `@intlify/unplugin-vue-i18n` precompiling the JSON packs at build time.

- **Locales**: `zh-CN` (source language) and `en`. Language picker: the globe button in the bottom-left user area of the sidebar (available both logged-in and as a guest). The choice persists in `localStorage` (`PAOPAO_LOCALE`); first visits follow the browser language.
- **Pack layout**: `src/locales/<locale>/<namespace>.json` — the file name is the namespace, so a key reads `post.action.delete`. See [the source namespaces](src/locales/zh-CN/).
- **Translation platforms**: the packs are plain nested JSON, ready to import into Crowdin / Weblate / Tolgee so the community can maintain additional languages. Add a new locale by creating `src/locales/<lang>/` with the same file/key structure and registering it in `SUPPORTED_LOCALES` + `localeOptions` (`src/locales/index.ts`).
- **Backend errors**: the Go backend still returns Chinese messages. The frontend maps error codes to `errors.codes.E<code>` keys (`src/locales/errorCodes.ts`, applied in `src/utils/request.ts`); unmapped codes fall back to the server message.
- **Conventions**: use `const { t } = useI18n()` in components and `i18n.global.t()` in plain `.ts` modules (call it at run time, never freeze the result in a module-level constant). Static label arrays/maps in `setup` must be `computed` so they react to language switches. Named interpolation only (`{count}`); literal `@`/`|`/`{`/`}` in copy must be escaped (`{'@'}`, `{'|'}`, ...).
- **Validation**: `yarn i18n:check` fails on missing keys or zh-CN/en structure drift and warns on unused keys.

## Rules for contributors

- `dist/` is a build artifact — never commit its contents (the `.gitkeep` placeholder must stay).
- Never hardcode UI copy in components — add keys to `src/locales/zh-CN/<namespace>.json` **and** `src/locales/en/<namespace>.json`, then render with `t()`. Copy must stay appropriate for a community of minors. Run `yarn i18n:check` before committing.
- Any layout change must pass the frontend BVT (no overlapping/overflowing content at the standard viewports) — see [`docs/development.md`](../docs/development.md) and the Playwright scripts under `../scripts/`.
