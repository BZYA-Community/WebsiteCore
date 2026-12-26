# Development Guide

How to set up a working environment, how the codebase is organized, and how to make changes safely. Before submitting a PR, run the [BVT checks](#build-verification-before-a-pr) and use the matching [PR template](../.github/PULL_REQUEST_TEMPLATE/). Report security vulnerabilities privately as described in [SECURITY.md](../SECURITY.md).

## Toolchain and first run

Follow [local setup](deploy/local.md) to install the selected client, configure the dependency stack, migrate PostgreSQL and run the server. Use Go 1.26.6+ from [go.mod](../go.mod), Node.js 22.x (22.12+), Corepack, Yarn 1.22.22 and GNU Make. The local Compose file starts PostgreSQL, Redis and Meilisearch. The [installation guide](INSTALL.md) lists build tags and binary paths.

- `make install-tools` installs gofumpt and go-enum. Put the Go binary directory on your PATH.
- CI runs golangci-lint v2.14.0. Install it with `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0`.
- For browser checks, install Python 3, Playwright and Chromium as described [below](#end-to-end-and-verification-scripts).

## Repository layout

| Location | Responsibility |
| --- | --- |
| [cmd](../cmd/) | `serve`, `migrate` and `version` commands |
| [internal/conf](../internal/conf/) and [sitesetting](../internal/sitesetting/) | YAML bootstrap, feature selection and database-backed settings |
| [internal/service](../internal/service/), [servants](../internal/servants/) and [transport/httpx](../internal/transport/httpx/) | Service assembly, Gin routes, handlers, middleware and request/response handling |
| [internal/authz](../internal/authz/) and [moderation](../internal/moderation/) | Permission keys and automated moderation |
| [internal/application](../internal/application/), [core](../internal/core/) and [dao](../internal/dao/) | Application logic, service contracts, GORM, storage, search and caches |
| [internal/infra](../internal/infra/) and [pkg](../pkg/) | Migration runner, events and shared utilities |
| [scripts](../scripts/) | PostgreSQL migrations, verification scripts and service unit templates |
| [web](../web/README.md) and [starisle](../starisle/README.md) | Default and opt-in Vue 3 clients |

See [backend structure](development/backend-structure.md) for module boundaries, search indexing and isolated tests.

## Backend tasks

```sh
make run                         # use configured features and existing web/dist
make run TAGS='slim embed'       # API without embedded UI routes
make build TAGS='embed migration' # release/paopao after building web/
make test                        # go test ./...
make fmt                         # gofumpt, rewrites files
make vet                         # go vet on internal and pkg
make migrate                     # apply PostgreSQL migrations
```

### Adding or changing an API

1. Add the route and handler to the centralized table built by `newWebRouteGroups` in `internal/servants/web/routes.go` (handler in `internal/servants/web/`). Use `protectedGroup` for policy checks, `publicGroup` for public routes and `middlewareGroup` for middleware without `chain.Authorize`. Direct Gin handlers such as the message stream have their own route builders in the same table.
2. Each method and path in a protected group needs a policy in [permissions.go](../internal/servants/chain/permissions.go). `TestEveryProtectedRouteHasPolicy` checks both directions and detects duplicate routes.
3. If persistence changes are needed, add an up/down migration pair to `scripts/migration/postgres/` (see [deploy/database.md](deploy/database.md)). PostgreSQL is the supported database.
4. Run `go test ./internal/servants/web -run 'TestRoute|TestEveryProtectedRouteHasPolicy'` and update the [OpenAPI subset](openapi/openapi.json) if its endpoints changed.
5. If you touched configuration, update `internal/conf/config.yaml` (embedded) **and** `config.yaml.sample` in the same PR.

### Enum codegen

```sh
make gen-enum    # go generate ./internal/model/enum/...
```

## Frontend tasks

Run `corepack enable` once. Each client installs its own dependencies. Use the [local Vite instructions](deploy/local.md#vite-development) for the default client's development server, API URL and WebSocket origin. From the root, use the following for the default client.

```sh
yarn --cwd web install --frozen-lockfile
yarn --cwd web lint
yarn --cwd web format   # Biome, rewrites files
make build-web          # Vite production bundle in web/dist
```

The [web README](../web/README.md) covers runtime profile flags and translation keys. For the opt-in client follow the [Starisle build and checks](starisle.md#build-from-a-clean-checkout). Its `build` script writes `starisle/service-dist/` and requires adjacent shared sources. It has no Vite `dev` script. Rebuild the matching Go binary after changing embedded files.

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

For database and Redis tests use disposable instances. See the [CI workflow](../.github/workflows/ci.yml) for environment variables and roles, and the [Starisle harness](starisle.md#local-verification) for isolated API and browser checks. Inspect skipped tests with `go test -v ./...`.

### Web client checks

From `web/`, after installing locked dependencies, run the same checks as the [frontend CI job](ci-cd.md#frontend-check).

```sh
yarn lint
yarn i18n:check
yarn test:permissions
yarn test:media
yarn test:compose
yarn test:captcha
yarn test:auth
yarn test:courses
yarn test:sidebar
yarn test:chat
yarn test:admin
yarn test:columns
yarn test:projects
yarn test:external-link
yarn build
```

After the build, use Python and Playwright to run the fixture browser tests in [web/scripts](../web/scripts/). Check changed screens at the standard viewports below, including keyboard access, loading, empty and failure states. Attach relevant output or screenshots to the PR. For schema or configuration changes, also follow the migration and configuration steps above.

### Starisle client checks

Run the [Starisle validation sequence](starisle.md#build-from-a-clean-checkout), including `format:check`, `lint`, `i18n:check`, `typecheck`, `build` and tagged Go route tests. Check both clients when shared sources change.

### Local contact verification (development only)

`account_verify.dev_skip_code: true` in `config.yaml` accepts any 6-digit verification code and skips mail/SMS delivery entirely, so manual smoke tests can use throwaway email addresses or phone numbers. It requires `App.RunMode: debug` — startup refuses the combination anywhere else — and logs a warning while active. Never enable it for a real deployment.

### Unit tests

```sh
make test        # or: go test ./...
```

### End-to-end and verification scripts

Use disposable accounts, databases and storage. Check each script header before running it. Browser tests need Playwright and Chromium. Install them in a Python environment with `python3 -m pip install playwright requests` and `python3 -m playwright install chromium`.

| Script under [scripts/](../scripts/) | Setup and coverage |
| --- | --- |
| [Starisle suites](starisle.md#local-verification) | Isolated API coverage and optional multi-session browser checks for permissions, messages, reviews and courses |
| `test_review_assignments.py` | Loopback API on port 18008 by default. Provide `--context` and `--database-context` for synthetic assignment, revision and timeout tests. |
| `test_columns.py` | Loopback port 18089, development verification and `COLUMNS_TEST_PASSWORD`. See [column returns](column-returns.md#verification). |
| `test_course_uploads.py` | LocalOSS on port 18008, `TEST_OPERATOR_USERNAME` and `TEST_OPERATOR_PASSWORD`. The optional `--large` test uploads and retains a 2 GiB resource. |
| `verify_chat_notifications.py` | Fixture-based chat and unread checks against the default UI on port 5173 |
| `verify_sidebar_830.py` | Check the 830px breakpoint with the enabled modules and account permissions. |
| `measure_width.py`, `screenshot.py`, `screenshots_audit.py` | Layout and screenshot checks. Standard widths are 1920, 1600, 1366, 1200, 1000, 821 and 375 pixels. |

The older `test_audit_flow.py` assumes seeded accounts and a specific post, `test_course_flow.py` calls a removed video upload route and `test_whisper_matrix.py` assumes the earlier phone-bound messaging policy. Use the current tests above to verify a fresh installation. Include relevant test results and any skipped checks in the PR.

## Debugging and profiling

- `App.RunMode: debug` + `Logger.Level: debug` for verbose local output.
- Build with `pprof`, enable `Pprof` and bind `PprofServer.HttpIp` to loopback for `http://127.0.0.1:6060/debug/pprof/`.
- The `Metrics` listener serves Prometheus at `/metrics` on port 6080 by default.
- Use `Sentry` for error tracking. Continuous profiling requires the `pyroscope` tag, the `Pyroscope` runtime feature and any required `PYROSCOPE_AUTH_TOKEN`.
- [OpenAPI viewer](INSTALL.md#enable-api-documentation-locally) requires both `Docs` and `Docs:OpenAPI` plus the `docs` build tag.
- `LoggerFile` defaults to `custom/data/paopao-ce/logs/app.log`. Use `make deps-logs` for dependency logs.

## Message WebSocket

In the default web client, the sidebar and private-message page share `/v1/user/messages/stream`. The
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

The default client sends mutations over REST and refreshes history on demand or on receipt of a notification. The [Starisle client](starisle.md#review-and-notification-counts) polls `GET /v1/community/updates` for counts.

## Commit conventions

Use Conventional Commits, for example `docs(deploy): explain migration checks`. Keep each PR focused and link the relevant issue. For documentation changes, check relative links, examples, commands, versions and configuration keys against the source using the [documentation template](../.github/PULL_REQUEST_TEMPLATE/documentation.md).
