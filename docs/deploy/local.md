# Local development environment

Use Go 1.26.6+ ([go.mod](../../go.mod)), Node.js 22.x (22.12+), Corepack, GNU Make and Docker with Compose. CI uses Node 22 and both clients pin Yarn 1.22.22. Run these commands from the repository root.

## 1. Start the dependency stack

```sh
corepack enable
make deps-up
make deps-status
```

[Compose](../../docker-compose.dev.yml) waits for the following services. All published dependency ports bind to `127.0.0.1`. The Go service runs on the host.

| Service | Image | Port | Development settings |
| --- | --- | --- | --- |
| PostgreSQL | `postgres:18.6` | 5432 | user and password `paopao`, database `websitecore` |
| Redis | `redis:7.4.11` | 6379 | no password, append-only persistence |
| Meilisearch | `getmeili/meilisearch:v1.54.0` | 7700 | master key `paopao-meilisearch` |

Use `make deps-logs` to follow logs and `make deps-down` to stop with data intact. **`make deps-reset` deletes all three volumes.** The project and volume names are fixed, so checkouts on the same Docker host can share data.

## 2. Configure

For a new installation only, create the local file and generate a JWT secret.

```sh
cp config.yaml.sample config.yaml
openssl rand -hex 24
```

Edit the existing keys. The service reads `./config.yaml` first, then looks in `./custom/` if the first file is absent.

| Key | Local value |
| --- | --- |
| `JWT.Secret` | Paste the generated secret. An empty value stops both migration and startup. |
| `WebServer.HttpIp` | Set to `127.0.0.1` to restrict debug access to this machine. The sample listens on all interfaces. |
| `Meili.ApiKey` | The sample leaves this blank. Set it to `paopao-meilisearch` for the Compose stack or remove `Meili` from `Features.Default` to use PostgreSQL search. |
| `Operator` | Choose a dedicated username and a 6–16 character password to create an operator, or set `Username: ""` to disable provisioning. See [operator behavior](configuration.md#bootstrap-operator-account-operator) before reusing a database. |
| `AdminSettings.EncryptionKey` | Generate a separate random value before storing secrets through the default client's `/#/admin/settings` page. |

The [minimal local example](examples/config.yaml) uses PostgreSQL search and disables operator provisioning. Supply your own JWT secret if using it instead of the root sample.

### Test registration and review

- The sample selects email verification without provider credentials. For throwaway accounts on an isolated loopback instance only, set `account_verify.dev_skip_code: true` with `App.RunMode: debug`. Contact verification then accepts any six digits without sending mail or SMS. Restart after editing. Keep the bypass off on shared or public instances.
- The root sample holds publications and covered discussions for AI review without starting a worker. For local manual review of **new discussions**, set `ai_moderation.conversations: false`, keep `Audit.Enabled: true` and configure a reviewer. Projects, articles and papers still wait in `publications: queue`. Changing the flag does not release existing AI tasks. See [moderation modes](ai-moderation.md).

## 3. Create the database schema

```sh
make migrate
```

Compose creates an empty database. The Makefile adds the `migration` tag and runs the pending [PostgreSQL migrations](database.md#running-migrations). Run this again after upgrading the schema or changing the review policy.

## 4. Build and run a client

```sh
yarn --cwd web install --frozen-lockfile
make build-web
make run TAGS='embed'
```

Open <http://127.0.0.1:8008/>. For the other client use the [Starisle commands](../INSTALL.md#starisle-client) in place of these three. From a second terminal check the API independently of the HTML bundle.

```sh
curl -fsS http://127.0.0.1:8008/v1/site/version
curl -fsS http://127.0.0.1:8008/v1/site/profile
```

## Vite development

For hot reload in `web/`, set `message_stream_origins: ["http://127.0.0.1:5173"]` under the existing `WebServer` section. Start the API with `make run TAGS='slim embed'`. In a second terminal run the following from the repository root.

```sh
yarn --cwd web install --frozen-lockfile
VITE_HOST=http://127.0.0.1:8008 yarn --cwd web dev --host 127.0.0.1 --port 5173 --strictPort
```

Open <http://127.0.0.1:5173/>. Use the exact browser origin for the [message WebSocket](../development.md#message-websocket). Leave `VITE_HOST` empty for same-origin production builds.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Missing `p_user` or another relation | Verify the database and working directory, run `make migrate` and restart. |
| A dependency port is in use | Check for another local stack. If you change host ports, update the matching YAML connections. |
| API works but the home page returns 404 | Build the selected UI, keep `Frontend:EmbedWeb`, remove `slim` and restart the Go process. |
| Meilisearch rejects requests or old results disappear | Verify the key, health and [index upgrade steps](configuration.md#search-meili-tweetsearch). |
| Posts stay pending | Check review scope, worker availability and assignment before resubmitting. |
