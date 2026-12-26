# Installation guide

For a first local run, follow [local setup](deploy/local.md) through the configuration and migration steps. This page explains how to select a UI, build a server and run the API reference.

## Run from source

Use the Go version in [go.mod](../go.mod) (1.26.6 or newer), GNU Make, Node.js 22.x (22.12 or newer), Corepack and Yarn 1.22.22. The [development Compose file](../docker-compose.dev.yml) provides PostgreSQL, Redis and optional Meilisearch. Run commands from the repository root.

On a fresh checkout, run `corepack enable`, `make deps-up` and copy [config.yaml.sample](../config.yaml.sample) to `config.yaml`. Set `JWT.Secret`, choose search and operator settings as described in [local setup](deploy/local.md#2-configure), then run `make migrate`. Choose **one** client below.

### Default web client

```sh
yarn --cwd web install --frozen-lockfile
make build-web
make run TAGS='embed'
```

`make build-web` runs the production build in `web/`. It expects the dependencies to be installed. Go embeds the contents of `web/dist/` at compile time. A clean checkout has only a placeholder there. For hot reload see [Vite development](deploy/local.md#vite-development).

### Starisle client

```sh
yarn --cwd starisle install --frozen-lockfile
yarn --cwd starisle build
make run TAGS='embed starisle'
```

This build uses `starisle/service-dist/` and imports shared source from `web/`. Keep the whole checkout together. The [integration guide](starisle.md) covers type checking, embedded route tests, smoke databases and cutover.

Both clients use `Web` and `Frontend:EmbedWeb` in `Features.Default`. Open <http://127.0.0.1:8008/>. Check <http://127.0.0.1:8008/v1/site/profile> for the server's advertised capabilities. Rebuild the client and restart the Go process after changing embedded assets.

## Deploy the release binary

Build the selected client first as above. Use the matching row for the target platform.

| UI | Native build | Linux amd64 cross-build |
| --- | --- | --- |
| Default | `make build TAGS='embed migration'` | `make linux-amd64 CGO_ENABLED=0 TAGS='embed migration'` |
| Starisle | `make build TAGS='embed migration starisle'` | `make linux-amd64 CGO_ENABLED=0 TAGS='embed migration starisle'` |

The native target writes `release/paopao` (`paopao.exe` on Windows). The Linux target writes `release/linux-amd64/paopao-ce/paopao`. Both UIs use the same executable name. Keep artifacts separate if building both.

1. Install the selected executable, a private [production configuration](deploy/production.md#4-write-the-application-config) and any referenced secret files. Prepare PostgreSQL, Redis, storage and the configured search service. Keep `custom/` writable and back up persistent data.
2. From the service working directory, run `./paopao migrate` with the new binary. Check the exit status and [schema version](deploy/database.md#running-migrations) before starting the service.
3. Start `./paopao serve`. Follow the [native deployment](deploy/production.md) or [Compose example](deploy/docker-compose.md) and the [launch checklist](deploy/public-launch.md).

The server loads embedded [defaults](../internal/conf/config.yaml), then one external configuration file, searching `./config.yaml` before `./custom/config.yaml`. Registered database settings can override YAML at startup. See [configuration](deploy/configuration.md) for apply modes and operator provisioning.

## Build tags and features

| Build choice | Runtime behavior |
| --- | --- |
| Default or `embed` | Includes the default client unless `starisle` is selected. `Frontend:EmbedWeb` serves it through the Web listener. |
| `starisle` | Selects the [Starisle static routes](../internal/servants/statick/) and requires its six built files. |
| `slim embed` together | Disables embedded UI routes. Use for an API-only process. |
| `migration` | Includes the PostgreSQL migration runner. The `migrate` command activates it explicitly. The optional `Migration` feature requests it during `serve`. |
| `pprof`, `pyroscope` | Include the corresponding profiling integration. Enable the matching `Pprof` or `Pyroscope` runtime feature separately. |
| `docs` | Includes the OpenAPI viewer and specification. Enable both runtime flags below. |

## Enable API documentation locally

On an initialized local stack, append `Docs` and `Docs:OpenAPI` to the existing feature list and bind the separate docs server to loopback. For example, with PostgreSQL search use these sections in your existing configuration.

```yaml
Features:
  Default: ["Web", "Frontend:EmbedWeb", "LocalOSS", "Postgres", "BigCacheIndex", "LoggerFile", "Docs", "Docs:OpenAPI"]
DocsServer:
  HttpIp: 127.0.0.1
  HttpPort: 8011
```

Run `make run TAGS='docs'` and open <http://127.0.0.1:8011/docs/openapi/>. For the Starisle client use `make run TAGS='docs starisle'` after building its assets. The [specification](openapi/openapi.json) covers a subset of read endpoints. The [route table](../internal/servants/web/routes.go), direct route builders and [policy map](../internal/servants/chain/permissions.go) define the full Web API.
