# Deployment Guides

Start with [local setup](local.md) for development. For a server, choose the native or containerized layout below.

## Pick a path

| I want to... | Read |
| --- | --- |
| Run the project locally for development | [local.md](local.md) |
| Understand `config.yaml`, feature flags, and admin-managed settings | [configuration.md](configuration.md) |
| Set up PostgreSQL, run migrations, take backups | [database.md](database.md) |
| Refresh Redis or enable the SQL workbench | [ops-tools.md](ops-tools.md) |
| Choose a manual or automated review policy | [ai-moderation.md](ai-moderation.md) |
| Configure object storage (LocalOSS / AliOSS, CORS, direct uploads) | [object-storage.md](object-storage.md) |
| Configure SMS for verification, login and recovery | [sms.md](sms.md) |
| Deploy to a server (recommended: native binary + Dockerized dependencies) | [production.md](production.md) |
| Deploy everything with Docker Compose | [docker-compose.md](docker-compose.md) |
| Open the site to the public internet safely | [public-launch.md](public-launch.md) |

## Architecture at a glance

A WebsiteCore binary serves one [selected Vue client](../INSTALL.md#run-from-source) and the API. It requires PostgreSQL and Redis. Add Meilisearch for indexed search.

```text
Browser → HTTPS proxy → WebsiteCore (Gin + embedded Vue client)
                            ├── PostgreSQL
                            ├── Redis
                            ├── Meilisearch (optional)
                            └── LocalOSS or AliOSS
```

- **Database** (required): PostgreSQL. See [database.md](database.md).
- **Redis** (required): caches, counters and short-lived challenges. The contact verification records are in PostgreSQL.
- **Meilisearch** (optional but recommended): full-text search. When not enabled, search falls back to PostgreSQL `ILIKE` fuzzy matching.
- **Object storage**: local disk (`LocalOSS`) by default; AliOSS is available via feature flags. See [object-storage.md](object-storage.md).

All three infrastructure services are typically run with Docker; the application itself runs as a native binary under systemd. This is the recommended production layout and is documented in [production.md](production.md). A fully containerized alternative is documented in [docker-compose.md](docker-compose.md).

## Prerequisites for any deployment

1. Build the [selected frontend and matching migration-enabled binary](../INSTALL.md#deploy-the-release-binary).
2. Prepare `config.yaml` in the service working directory. Start from [../../config.yaml.sample](../../config.yaml.sample); a full reference is in [configuration.md](configuration.md).
3. Two secrets you must generate yourself:
   - `JWT.Secret` — `openssl rand -hex 24`. The process exits at startup if empty.
   - `AdminSettings.EncryptionKey` — a long random string used to encrypt secrets stored via the admin UI.
4. Choose a dedicated [operator username](configuration.md#bootstrap-operator-account-operator), configure the verification channel and select a [review policy](ai-moderation.md).
5. Run [migrations](database.md#running-migrations) and verify the version before enabling the service.

Before exposing any deployment to the public internet, work through [public-launch.md](public-launch.md).
