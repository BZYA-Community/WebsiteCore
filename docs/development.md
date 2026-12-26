# Development Guide

How to set up a working environment, how the codebase is organized, and how to make changes safely. Before submitting a PR, run the [BVT checks](#build-verification-before-a-pr) and use the matching [PR template](../.github/PULL_REQUEST_TEMPLATE/). Report security vulnerabilities privately as described in [SECURITY.md](../SECURITY.md).

## Toolchain

| Tool | Version | Used for |
| --- | --- | --- |
| Go | see `go.mod` (1.26.6+) | backend; includes required security fixes |
| Node.js | 22.x (CI parity); 20.19+ works | frontend |
| Yarn | 1.22.22 (`web/package.json`) | locked frontend dependencies; local and CI |
| Docker + Compose | recent | PostgreSQL / Redis / Meilisearch dev stack |
| GNU make | — | task runner |
| gofumpt, go-enum | latest | formatting and codegen (`make install-tools`) |
| golangci-lint | v2.14.0 (CI parity) | Go linting |
| Python 3 + Playwright | recent | frontend verification scripts under `scripts/` |

First-time setup:

```sh
make install-tools          # gofumpt + go-enum
make deps-up                # dependency stack (Docker)
cp config.yaml.sample config.yaml
# set JWT.Secret (openssl rand -hex 24)
make migrate                # create schema
make build-web              # build frontend into web/dist/
make run TAGS='embed'       # http://127.0.0.1:8008
```

Details and troubleshooting: [deploy/local.md](deploy/local.md).

## Repository layout

```text
├── cmd/         # CLI entrypoints: serve, migrate, version
├── internal/
│   ├── conf/        # config loading (embedded defaults + external yaml)
│   ├── core/        # service interfaces + domain types (the contract layer)
│   ├── dao/         # data access: db, redis, search, storage, security(SMS)
│   ├── servants/    # HTTP handlers, centralized route table, and authz middleware
│   ├── service/     # feature-driven assembly of sub-services
│   ├── sitesetting/ # admin-UI-managed settings (registry, encryption, bootstrap)
│   └── infra/       # infrastructure (migration runner, etc.)
├── pkg/         # shared utilities (app, json, xerror, version, ...)
├── scripts/     # migrations, E2E/verification scripts, systemd/launchd units
└── web/         # Vue 3 SPA (see web/README.md)
```

The layering rule: `servants` register handlers through the centralized route table in `internal/servants/web/routes.go`, call `core` service interfaces, which are implemented over `dao`. Protected groups are built with `protectedGroup`, which installs `chain.Authorize` and requires an entry in `internal/servants/chain/permissions.go`; the route coverage test keeps every registered route and the policy map in sync.

## Backend tasks

```sh
make run TAGS='embed'   # run API + embedded frontend
make run                # run with configured features (includes embedded SPA by default)
make build              # binary to release/paopao
make test               # go test ./...
make fmt                # gofumpt
make vet                # go vet (internal + pkg)
make migrate            # apply DB migrations (adds the migration tag for you)
make deps-up|down|logs|status|reset   # dependency stack
```

The compiled SPA is embedded by default; serving it is controlled by the `Frontend:EmbedWeb` feature. The `slim embed` tag combination omits the embedded frontend. Other build tags: `migration` (include the migration engine), `docs` (OpenAPI docs service on :8011). Combine as needed: `make run TAGS='embed migration'`.

### Adding or changing an API

1. Add the route and handler to the centralized table built by `newWebRouteGroups` in `internal/servants/web/routes.go` (handler in `internal/servants/web/`). Use `protectedGroup` for routes that need authorization, `publicGroup` for public routes, and a route-group builder in the responsible file for direct `gin.HandlerFunc` endpoints.
2. Every group built with `protectedGroup` must have a policy in `internal/servants/chain/permissions.go`; `TestEveryProtectedRouteHasPolicy` fails when a registered route or policy is missing.
3. If persistence changes are needed, add an up/down migration pair to `scripts/migration/postgres/` (see [deploy/database.md](deploy/database.md)). PostgreSQL is the supported database.
4. If you touched configuration, update `internal/conf/config.yaml` (embedded) **and** `config.yaml.sample` in the same PR.

### Enum codegen

```sh
make gen-enum    # go generate ./internal/model/enum/...
```

## Frontend tasks

```sh
cd web
corepack enable
yarn install --frozen-lockfile
npm run dev        # Vite dev server
npm run lint       # ESLint
npm run lint:fix
npm run format     # Biome (formatting only)
npm run build      # production bundle to web/dist/
```

Division of labor: **Biome** owns formatting (indent, quotes, import order); **ESLint** owns code quality (vue flat/strongly-recommended + typescript-eslint recommended). Both must pass; CI runs ESLint and the Vite build.

The API base URL comes from `VITE_HOST` (`web/src/utils/request.ts`). It is empty by default, meaning same-origin requests — correct for the embedded production build. For standalone `npm run dev`, create `web/.env.local`:

```text
VITE_HOST="http://127.0.0.1:8008"
```

and run the backend (`make run`) alongside the Vite dev server.

Frontend feature flags (`VITE_ALLOW_*`, `VITE_DEFAULT_*` in `web/.env`) mirror the backend `WebProfile` settings; when `VITE_USE_WEB_PROFILE=true` the values are fetched from the backend at runtime, so the admin UI is authoritative.

### Community links

Set these environment variables before building the frontend, or put them in `web/.env.production.local` for a production build. Rebuild the frontend to publish changes.

| Variable | Link label | Default destination |
| --- | --- | --- |
| `VITE_ISSUES_URL` | Report a bug | [WebsiteCore Issues](https://github.com/BZYA-Community/WebsiteCore/issues) |
| `VITE_STATUS_URL` | Service status | [Starisle service status](https://status.aiyf.org.cn/) |
| `VITE_IRC_URL` | IRC channel | [「#starisle」 on Libera.Chat](https://web.libera.chat/#starisle) |

The links appear as text in the desktop right rail, with a navigation drawer fallback on mobile. Use absolute HTTP or HTTPS URLs without embedded credentials. An unset, blank, or invalid value uses the default destination. Quote URLs with a fragment in dotenv files, for example `VITE_IRC_URL="https://web.libera.chat/#starisle"`. For an embedded deployment, rebuild the binary after rebuilding the frontend.

## Testing

### Build verification before a PR

Keep the change focused, add a regression check for a bug fix, and describe the behavior and validation in the PR. Do not commit credentials, personal data, build output or changes to generated files made by hand. Preserve existing copyright and license notices; contributions use the repository's [MIT license](../LICENSE).

For backend changes, run:

```sh
go build ./...
go vet ./...
golangci-lint run ./...
go test ./...
```

For frontend changes, run these from `web/` after installing the locked dependencies:

```sh
yarn lint
yarn i18n:check
yarn test:permissions
yarn test:media
yarn test:captcha
yarn test:courses
yarn test:sidebar
yarn test:admin
yarn test:projects
yarn build
```

Check changed screens at the standard viewports below, including keyboard access, loading, empty and failure states. Attach relevant output or screenshots to the PR. For schema or configuration changes, also follow the migration and configuration steps above.

### Local contact verification (development only)

`account_verify.dev_skip_code: true` in `config.yaml` accepts any 6-digit verification code and skips mail/SMS delivery entirely, so manual smoke tests can use throwaway email addresses or phone numbers. It requires `App.RunMode: debug` — startup refuses the combination anywhere else — and logs a warning while active. Never enable it for a real deployment.

### Unit tests

```sh
make test        # or: go test ./...
```

### End-to-end and verification scripts (`scripts/`)

These hit a running local instance (default `http://127.0.0.1:8008`) and/or drive a headless browser with Playwright. Install prerequisites with `pip install playwright requests && playwright install chromium` (check each script header for exact needs and seeded accounts).

| Script | What it verifies |
| --- | --- |
| `test_audit_flow.py` | Comment / reply / nickname moderation flow end to end (API level) |
| `test_course_flow.py` | Course module flows (two-phase; needs `daoyou1`/`daoyou2`/`testaudit` accounts) |
| `test_whisper_matrix.py` | Private-message permission matrix (phone binding required, peer-to-peer rules, first-message limits) |
| `verify_sidebar_830.py` | No sidebar/content overlap at the 830px viewport breakpoint; derives the expected menu count from `projects.enabled` |
| `measure_width.py` | Column layout at 7 viewports: 1920 / 1600 / 1366 / 1200 / 1000 / 821 / 375 |
| `screenshot.py`, `screenshots_audit.py` | Page screenshots for manual visual comparison |

Run the ones relevant to your change and paste the summary lines into the PR (the PR template has a section for this), alongside the [BVT checks](#build-verification-before-a-pr).

## Debugging and profiling

- `App.RunMode: debug` + `Logger.Level: debug` for verbose local output.
- `Pprof` feature → `http://127.0.0.1:6060/debug/pprof` (never expose publicly).
- `Metrics` feature → Prometheus endpoint on `:6080`.
- `Sentry` / `Pyroscope` features for error tracking and continuous profiling.
- `make run TAGS='docs'` → OpenAPI reference at `http://127.0.0.1:8011/docs/openapi`.
- Server logs: `LoggerFile` writes to `custom/data/.../logs`; dependency logs via `make deps-logs`.

## Commit conventions

Conventional prefixes, required (the weekly report classifies by them): `feat:` / `fix:` / `docs:` / `refactor:` / `chore:`. One PR does one thing and links its issue. Never commit secrets, tokens, or personal data — automated review rejects these outright.

### Message WebSocket

The sidebar and private-message page share `/v1/user/messages/stream`. The
browser authenticates in the first frame, not in the URL. Forward this path
through the same HTTPS origin as the UI, preserving its original Host and the
WebSocket upgrade headers. For split web/API deployments, set `WebServer.message_stream_origins` in
`config.yaml` to a list of exact UI origins, e.g.
`["https://forum.example.com", "https://forum.example.com:8443"]`.
Same-origin deployments can leave the list empty.
Use HTTPS outside loopback development.

Apply the PostgreSQL migrations before starting the upgrade. The message
stream uses one PostgreSQL LISTEN session per backend process, so that session
must connect directly or use a session-mode pooler. Reverse proxies need an
idle timeout longer than the server's 20-second pings. For example, in an
existing NGINX reverse-proxy configuration:

```nginx
location = /v1/user/messages/stream {
    proxy_pass http://127.0.0.1:8008;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 60s;
}
```

The old REST endpoints remain available to earlier clients. The new browser
client uses REST for mutations and loads conversation history on demand or on
push, not on a timer.
