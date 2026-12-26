# Feature flags and runtime settings

Use [config.yaml.sample](../config.yaml.sample) for a new installation. The sample provides the following runtime selection. The [embedded defaults](../internal/conf/config.yaml) leave the list empty.

```yaml
Features:
  Default: ["Web", "Frontend:EmbedWeb", "Meili", "LocalOSS", "Postgres", "BigCacheIndex", "LoggerFile"]
```

Build tags choose which assets or capabilities are compiled. Runtime features choose the listeners and adapters. Separate configuration sections control product behavior. See [installation](INSTALL.md#build-tags-and-features) and [configuration](deploy/configuration.md).

## HTTP services

The [service registry](../internal/service/service.go) creates the requested listeners. Ports below are the defaults. Restrict diagnostic listeners to internal interfaces.

| Feature | Port | Behavior |
| --- | --- | --- |
| `Web` | 8008 | Gin API, including account, community and administration routes |
| `Frontend:EmbedWeb` | Web port | Serve the selected Vue client alongside `Web`. The default build uses `web/dist`, the `starisle` tag selects `starisle/service-dist`, and `slim embed` disables static routes. |
| `Frontend:Web` | 8006 | Serve static assets on a separate listener. Configure the UI's API address and message stream origin when splitting origins. |
| `Docs` and `Docs:OpenAPI` | 8011 | [OpenAPI viewer](INSTALL.md#enable-api-documentation-locally), requires the `docs` tag |
| `Pprof` | 6060 | Go profiling at `/debug/pprof/` with the `pprof` build tag |
| `Metrics` | 6080 | Prometheus at `/metrics` |

## Infrastructure

| Feature or service | Behavior |
| --- | --- |
| PostgreSQL | Only supported database. Keep `Postgres` in the sample suite and configure the connection. |
| Redis | Required by `serve` for caches, counters and short-lived challenges. Configure `Redis.InitAddress`. |
| `Migration` | Requests migration during startup. The binary requires the `migration` tag. For deployment, use the [explicit migration command](deploy/database.md#running-migrations) and check the result. |
| `Meili` | Enables Meilisearch. Set `Meili.ApiKey`. Omit the feature for PostgreSQL keyword search. See [index upgrades](deploy/configuration.md#search-meili-tweetsearch). |
| `BigCacheIndex`, `SimpleCacheIndex`, `RedisCacheIndex` | Legacy index adapters. The sample lists `BigCacheIndex`, but the [current timeline](../internal/servants/web/loose.go) reads the Redis-backed application cache. |
| `LocalOSS`, `AliOSS` | Choose one. Keep `LocalOSS` explicit to register local object routes. See [storage](deploy/object-storage.md) for private buckets, staging and course uploads. |
| `OSS:TempDir`, `OSS:Retention` | General upload staging options. Retention is AliOSS-only. |
| `LoggerFile`, `LoggerOtlp` | Local logs under `custom/` or OpenTelemetry export |
| `Sentry`, `Pyroscope` | Error tracking and continuous profiling. Pyroscope requires the `pyroscope` build tag. |
| `Web:DisallowUserRegister` | Blocks new registrations on the server. Also set `WebProfile.AllowUserRegister: false` to align the UI. |

## Product configuration

| YAML section | Behavior |
| --- | --- |
| `courses.enabled`, `projects.enabled` | Default to true. Restart after changes. The [site profile](openapi/openapi.json) advertises both capabilities. |
| `Operator` | Configures the independent operator and optional [exclusive group owner](starisle.md#group-administration). |
| `Audit`, `ai_moderation` | Control [ordinary review, AI queues and handoff](deploy/ai-moderation.md). The root sample queues publications and discussions without starting a worker. |
| `account_verify`, `SmsAliyun`, `write_captcha` | [Email or phone verification](deploy/configuration.md#contact-verification-account_verify), SMS and browser challenges. No `Sms` feature flag is needed. |
| `account_security`, `github_oauth`, `codeberg_oauth`, `irc_login` | [Optional login methods](deploy/configuration.md#账号登录与验证). Client support varies. |
| `uploads` | [File size limits](deploy/configuration.md#upload-limits-uploads) and course upload credential lifetime |
| `ops_sql` | Dedicated login for the operator's [SQL workbench](deploy/ops-tools.md). Empty by default. |

The legacy `UseAuditHook` flag enables a [debug event](../internal/servants/chain/events.go) on post creation. Configure the actual review policy with `Audit` and `ai_moderation`.

## Older configurations

- Migrate away from SQLite, MySQL and Zinc. Use PostgreSQL with optional Meilisearch.
- The standalone Admin, SpaceX, Bot, NativeOBS and Mobile services have been removed. Administration uses `/v1/admin` on Web. Use the [current upload flow](deploy/object-storage.md#how-uploads-flow).
- MinIO, S3, COS, HuaweiOBS, LoggerZinc, LoggerMeili and LoggerOpenObserve are absent from the current adapter choices.
- The old Friendship and payment systems were removed. Messaging uses permissions and trusted contacts. The Starisle [points wallet](starisle.md#access-and-content) tracks community activity and rewards.
