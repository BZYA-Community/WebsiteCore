# Configuration Reference

[Secrets](#required-secrets) · [Runtime features](#the-features-section) · [Servers](#servers) · [Search](#search-meili-tweetsearch) · [Uploads](#upload-limits-uploads) · [Contact verification](#contact-verification-account_verify) · [Moderation](#content-moderation-audit-and-ai_moderation) · [Operator](#bootstrap-operator-account-operator) · [账号登录与验证](#账号登录与验证)

WebsiteCore applies three configuration layers in order. Later layers take precedence.

```text
1. Embedded defaults    internal/conf/config.yaml, compiled into the binary
2. External YAML file   ./config.yaml, or ./custom/config.yaml if the first is absent
3. Admin site settings  stored in the database, edited in the default web client at /#/admin/settings
```

The [loader](../../internal/conf/setting.go) searches relative to the working directory and merges **one** external file over the embedded defaults. Start from [config.yaml.sample](../../config.yaml.sample). Ports, databases and feature selection stay file-based. At startup the service reapplies registered overrides from the database. Use the default web client to edit them.

## Required secrets

Set `JWT.Secret` before migration. Configure a separate encryption key before saving secrets through the admin UI.

| Key | Generate with | Consequence if missing |
| --- | --- | --- |
| `JWT.Secret` | `openssl rand -hex 24` | Both `migrate` and `serve` exit during initialization. |
| `AdminSettings.EncryptionKey` | a long random string | Secrets saved through the admin UI (search API keys, storage secrets, SMS AccessKey ID/Secret) cannot be encrypted or read back. |

`EncryptionKey` is hashed with SHA-256 into a 32-byte AES key; every field marked as secret in the admin UI is stored in the database as AES-GCM ciphertext with an `enc:v1:` prefix. Rotating it makes previously stored secrets unreadable — re-enter them in the admin UI after a rotation.

## The `Features` section

`Features.Default` selects the runtime features used by a normal start.

```yaml
Features:
  Default: ["Web", "Frontend:EmbedWeb", "Meili", "LocalOSS", "Postgres", "BigCacheIndex", "LoggerFile"]
```

The embedded `Features.Default` is empty. The example above comes from the root sample. Keep all needed entries when replacing this list. The `serve` command accepts additional features through `--features`, or a replacement list with `--no-default-features --features`. Only names defined in your YAML can be used as named suites.

| Domain | Feature names | Notes |
| --- | --- | --- |
| Sub-services | `Web`, `Docs`, `Docs:OpenAPI`, `Pprof`, `Metrics` | `Web` runs the API. The docs viewer requires both docs flags and the `docs` build tag |
| Frontend | `Frontend:Web`, `Frontend:EmbedWeb` | `Frontend:EmbedWeb` mounts the [selected client](../INSTALL.md#build-tags-and-features) on the API listener |
| Database | `Postgres` | the only supported database |
| Search | `Meili` | Meilisearch is the recommended engine; without it, search falls back to PostgreSQL `ILIKE` |
| Cache index | `BigCacheIndex`, `SimpleCacheIndex`, `RedisCacheIndex` | Legacy index adapters. See the active Redis cache below |
| Object storage | `LocalOSS`, `AliOSS` | Select one explicitly. Sub-features `OSS:TempDir`, `OSS:Retention` control upload staging |
| SMS settings | None required | Alibaba Cloud SMS uses complete `SmsAliyun` settings; see [sms.md](sms.md) |
| Logging | `LoggerFile`, `LoggerOtlp` | |
| Observability | `Sentry`, `Pyroscope` | Pyroscope needs the `pyroscope` build tag |
| Migration | `Migration` | auto-migrate schema at startup; requires a binary built with the `migration` tag |
| Registration | `Web:DisallowUserRegister` | closes public registration |

The [sample](../../config.yaml.sample) selects `Meili` but leaves `Meili.ApiKey` blank. For registration, `WebProfile.AllowUserRegister` advertises availability to the UI. To close registration on the server, add `Web:DisallowUserRegister` alongside `Web` and set `WebProfile.AllowUserRegister: false` for the UI.

The feature matrix is in [../features-status.md](../features-status.md).

## Configuration sections

The [configuration package](../../internal/conf/) defines and validates these sections. Defaults live in [config.yaml](../../internal/conf/config.yaml). Only the sections relevant to your enabled features need to appear in your external `config.yaml`.

### Servers

Each sub-service has its own HTTP server block (`RunMode`, `HttpIp`, `HttpPort`, `ReadTimeout`, `WriteTimeout`):

| Section | Default port | Purpose |
| --- | --- | --- |
| `WebServer` | 8008 | main API + SPA (the only port users need) |
| `FrontendWebServer` | 8006 | standalone frontend static server (`Frontend:Web`) |
| `DocsServer` | 8011 | OpenAPI docs (`docs` build tag) |
| `PprofServer` | 6060 | pprof (`Pprof` feature and `pprof` build tag) |
| `MetricsServer` | 6080 | Prometheus metrics (`Metrics` feature) |

The embedded HTTP settings bind to `0.0.0.0`. Restrict auxiliary listeners to loopback or an internal interface. Behind a host proxy, bind `WebServer` to loopback too.

`WebServer.message_stream_origins` defaults to `[]` for same-origin WebSockets. For a separate UI add its exact browser origin with scheme and port. HTTP is accepted only on loopback. See [message routing](../development.md#message-websocket).

`WebServer.trusted_proxies` defaults to `[]`. With that default, client IP limits use the TCP peer address and ignore `X-Forwarded-For` and `X-Real-IP`. If an actual reverse proxy sits in front of the service, list only its IP addresses or narrowly scoped CIDRs:

```yaml
WebServer:
  trusted_proxies: ["127.0.0.1", "::1"] # Only when the reverse proxy runs on this host.
```

Invalid entries stop startup. Do not trust `0.0.0.0/0`, `::/0`, or a subnet containing untrusted clients. Configure the trusted proxy to replace incoming client IP headers or append the actual connection peer to its forwarding chain. Restrict direct access to the backend port when using a proxy. With an empty list behind a proxy, users share that proxy's IP limits; setting the correct trusted proxy addresses restores per-client limits without accepting forged headers from arbitrary peers.

### App behavior (`App`)

`RunMode` (`debug`/`release`), `MaxCommentCount`, `MaxWhisperDaily` (daily private-message cap), `MaxCaptchaTimes`, `DefaultContextTimeout`, `DefaultPageSize`, `MaxPageSize`.

### Database (`Database`, `Postgres`)

`Database` holds shared settings: `LogLevel` (`silent|error|warn|info`) and `TablePrefix` (default `p_`).

```yaml
Postgres:
  User: paopao
  Password: ""        # required
  DBName: websitecore
  Schema: public
  Host: 127.0.0.1
  Port: 5432
  SSLMode: disable    # use require/verify-full in production when available
```

See [database.md](database.md) for deployment, migration, and backup.

### Redis (`Redis`)

```yaml
Redis:
  InitAddress:
    - 127.0.0.1:6379
  Username:
  Password:
  SelectDB:
  ConnWriteTimeout: 60
```

### Auth (`JWT`)

`Secret` (required), `Issuer`, `Expire` (seconds, default 86400).

### Search (`Meili`, `TweetSearch`)

```yaml
Meili:
  Host: 127.0.0.1:7700
  Index: paopao-data
  ApiKey: ""          # Meilisearch master/admin key
  Secure: false       # true = https
```

`TweetSearch` tunes the async indexing bridge: `MaxUpdateQPS` (10-10000, default 100) and `MinWorker` (5-1000, default 10). The `Meili` values are also editable in the admin UI (search group). When the `Meili` feature is not enabled, search falls back to direct PostgreSQL `ILIKE` fuzzy matching — no external search service required.

An enabled but misconfigured Meilisearch service can fail to index or search. For the development key see [local setup](local.md#2-configure). On upgrade, if the server adds the `audit_status` filter to an existing index, call `GET /v1/sync/index` once with a signed-in account that has `site.manage`. This schedules an asynchronous rebuild and removes stale entries. Check logs and verify results after indexing. See the [search policy](../development/backend-structure.md#interface-contracts).

### Outbound link safety (`WebProfile.TrustedExternalDomains`)

External HTTP(S) links first open a leave-community warning. HTTPS links whose hostname matches a trusted domain, or one of its subdomains, skip the warning. Configure bare registrable hostnames without a scheme, path, port or user information:

```yaml
WebProfile:
  TrustedExternalDomains:
    - github.com
```

The operator can update the same list live from the admin settings page. HTTP links always keep the warning even when their hostname is trusted.

### Object storage (`ObjectStorage`, `LocalOSS`, `AliOSS`)

`ObjectStorage` is shared: `RetainInDays` (temp object expiry) and `TempDir`. Then one backend:

| Section | Keys |
| --- | --- |
| `LocalOSS` | `SavePath`, `Secure`, `Bucket`, `Domain` |
| `AliOSS` | `Endpoint`, `AccessKeyID`, `AccessKeySecret`, `Bucket`, `Domain` |

The default client exposes registered storage fields under the storage group. Configure `ObjectStorage.legacy_url_bases`, `AliOSS.media_base_url` and `AliOSS.download_endpoint` in YAML. `LocalOSS.SavePath` defaults to `custom/data/paopao-ce/oss` relative to the working directory — back this directory up. Keep `LocalOSS` in the feature list for local serving. The storage adapter falls back to disk, but the Web listener only registers local object routes with the flag enabled. Full setup guide — including AliOSS bucket/CORS preparation and browser-direct uploads — is in [object-storage.md](object-storage.md).

### Upload limits (`uploads`)

[Upload validation](../../internal/conf/uploads.go) accepts positive byte limits up to the defaults below. `GET /v1/site/profile` exposes the four byte limits as `upload_limits`. Match the proxy body limit to the upload path in [object storage](object-storage.md).

| Key | Default and maximum |
| --- | --- |
| `attachment_max_bytes` | 15 MiB |
| `course_attachment_max_bytes` | 50 MiB |
| `course_resource_max_bytes` | 2 GiB |
| `video_input_max_bytes` | 30 MiB |

`credential_ttl_seconds` defaults to 3600 and accepts 60–86400 seconds. This controls course upload credentials. Download links have their own lifetimes.

### Contact verification (`account_verify`)

Accounts created with a password use the configured contact verification channel. The default `mode: email` requires `account_verify.aliyun.client_id`, `client_secret` and `sender` for Aliyun Mail. Keep the configured HTTPS `endpoint`. In `mode: phone` configure SMS below. New GitHub and Codeberg accounts require phone verification in either mode. Check `account_verify_mode`, `contact_verification_available` and `phone_verification_available` in `GET /v1/site/profile`.

### SMS (`SmsAliyun`)

Configure `AccessKeyID`, `AccessKeySecret`, `SignName` and `TemplateCode` with an approved template that uses only `${code}`. Choose `account_verify.mode: phone` to require phone verification for password signups. The SMS provider can also serve OAuth signups, SMS login and account recovery while regular signups use email. The legacy `Sms` flag is unnecessary. Old Juhe settings have no effect. Restart after changing the four fields and follow the [delivery checks](sms.md).

`account_verify` controls code lifetime (`code_ttl_seconds`, default 300), resend cooldown (`cooldown_seconds`, 60), attempts (`max_attempts`, 5), and sends per account/address over the last 24 hours (`max_daily_sends`, 10). `dev_skip_code` defaults to `false`; only its explicit combination with `App.RunMode: debug` bypasses provider delivery and code matching for local development. Startup rejects it outside debug mode.

### Caching (`Cache`, `CacheIndex`, `SimpleCacheIndex`, `BigCacheIndex`, `RedisCacheIndex`)

The [Web timeline](../../internal/servants/web/loose.go) uses the [Redis application cache](../../internal/dao/cache/web.go) for page snapshots. `Cache.IndexTweetsExpire` controls their TTL in seconds. Other `Cache` entries cover comments, messages and related data. The `*CacheIndex` sections still load and their legacy adapters remain in the codebase. Selecting an index flag does not switch the current timeline handler to one of those adapters.

### Background workers (`EventManager`, `MetricManager`, `JobManager`)

Worker pool sizes and buffer limits; `JobManager` holds cron expressions (`MaxOnlineInterval`, `UpdateMetricsInterval`, both default `@every 5m`).

### Logging and observability (`Logger`, `LoggerFile`, `LoggerOtlp`, `Sentry`, `Pyroscope`)

`Logger.Level` accepts `panic|fatal|error|warn|info|debug|trace`. Each sink section carries its own connection settings; use `release` + `error` level in production.

### Content moderation (`Audit` and `ai_moderation`)

```yaml
Audit:
  Enabled: true
  DeadlineHours: 48
  AssignmentIntervalSeconds: 60
ai_moderation:
  enabled: false
  publications: queue
  conversations: true
```

These are the root sample values. `Audit.Enabled` controls ordinary review of non-private posts and other covered submissions. `content.publish_unreviewed` can exempt a user from ordinary review. AI-required submissions have a separate gate. Assignment deadlines accept 1–720 hours, and the scan interval accepts 5–3600 seconds.

**The sample holds both publications and covered discussions.** In `queue` mode no worker consumes them. The embedded default for `conversations` is `false` for configurations that omit it. With scoped `auto`, uncertain decisions and repeated failures can pass to manual reviewers. Global automation changes reviewer membership. Read the [moderation guide](ai-moderation.md) before changing scope.

### Optional product modules (`courses`, `projects`)

```yaml
courses:
  enabled: true
projects:
  enabled: true
```

`courses.enabled` controls course routes and APIs. `projects.enabled` controls the Projects navigation entry and route, project publishing, and project-specific rendering in the public timeline and post detail pages. Both default to `true` when their section is absent. Disabling Projects also rejects new posts carrying the reserved `项目` tag; existing posts remain ordinary posts and are still accessible through the timeline and their direct links. Submissions with `kind: project` or `kind: paper` allow 120 Unicode characters in the title and 30,000 in the introduction. Older requests without a kind use 30 and 800 respectively. Project tags are stored separately from post tags, and project introductions support Markdown (with raw HTML disabled).

A typed project may supply a body without a repository. A paper requires a body and accepts an optional HTTPS link. See [publication validation](../../internal/core/projects.go). Project cards accept GitHub repositories and public Codeberg repositories at `https://codeberg.org/owner/repo`. Codeberg links are verified anonymously through the Codeberg API when you create or edit a project. The request uses direct HTTPS to `codeberg.org`, so the server needs outbound access to that host. Existing GitHub DNS and relay settings apply to GitHub. [Forgejo API documentation](https://forgejo.org/docs/latest/user/api/usage/)

Restart the service after editing these module switches.

#### Projects database upgrade

After the column migrations `0034_columns` and `0035_column_returns`, run
`0036_project_module` before enabling Projects. The project migration preserves
historical external URLs in full, including long signed query strings; its URL
column is TEXT. The 2048-character limit applies only to newly submitted project
URLs. Existing post content remains intact during backfill and rollback.

A database that ran the unpublished `0034_project_module`
is a separate, unsupported automatic-upgrade path; this does not apply to a
deployment that used the main branch migration for version 35. Before running further migrations on such
a database, take and verify a backup, inspect its migration version/dirty flag
and actual tables, and inventory any project-only records created since that
migration. Prepare and review a data-preserving reconciliation for that specific
state before proceeding. Do not force the version to 35/36, drop the project
tables, or blindly run the old down migration: version 34 on main belongs to
Columns, and rollback deletes project-only metadata, members and follows.

### Bootstrap operator account (`Operator`)

```yaml
Operator:
  Username: ""       # disable provisioning
  Password: ""
  IdentityOwnerID: 0
```

The [startup routine](../../cmd/serve/) uses the username to identify the operator. The embedded and sample username is `kiana`. Set it explicitly before accepting registrations.

- If the username is empty, provisioning is disabled. An absent account is created only with a configured 6–16 character password.
- If the username already exists, the server sets `is_operator` and removes the account's group memberships **even with a blank password**. A valid nonempty configured password resets a differing password on restart. After initial setup change the password and clear the configured password.
- `IdentityOwnerID: 0` uses the normal delegation rules. A positive numeric ID reserves group, membership and badge changes for that active account. It grants no other operator powers. See [group administration](../starisle.md#group-administration) for recovery and access checks.

### Operations tools

`ops_sql.dsn` defaults to empty. Configure a separate, restricted PostgreSQL login to enable the SQL workbench. See [运维工具](ops-tools.md) for permitted operations, Redis cache refresh and isolated tests.

### Frontend profile (`WebProfile`)

The public profile includes visibility, post limits, attachment and video options, registration availability, copyright strings and trusted domains. Registered settings can override YAML defaults. `AllowUserRegister` is bootstrap-only. The server calculates phone binding from the active channel and its availability. Setting the legacy `WebProfile.AllowPhoneBind` alone cannot enable it.

## Admin-managed settings (`/#/admin/settings`)

The default web client's settings page uses the [registry](../../internal/sitesetting/registry.go) for Web profile and GitHub OAuth, application limits, search, storage, SMS and audit settings. The SMS section remains editable before SMS has been configured.

Each setting has an apply mode:

| Mode | Meaning |
| --- | --- |
| `live` | takes effect immediately |
| `restart_required` | saved to the database, active after the next process restart |
| `bootstrap_only` | read from YAML at startup only; shown read-only |

Secret fields (API keys, passwords, `sms_aliyun.access_key_id`, `sms_aliyun.access_key_secret`) are stored encrypted with `AdminSettings.EncryptionKey`. All four `sms_aliyun.*` fields require a restart after saving.

## Keeping sample and embedded config in sync

`config.yaml.sample` (repository root) is the canonical template for new deployments; `internal/conf/config.yaml` is the embedded default compiled into the binary. When you add or rename a configuration key, update **both** files in the same PR and check the applicable [PR template](../../.github/PULL_REQUEST_TEMPLATE/).

## 账号登录与验证

[通行密钥与两步验证](#通行密钥与可选两步验证) · [GitHub](#github-登录注册与绑定) · [Codeberg](#codeberg-登录) · [第三方注册](#第三方注册与手机号验证) · [找回密码与短信登录](#账号找回) · [Libera.Chat](#liberachat-登录)

### 阿里云验证码 2.0（账号、发帖、评论与高频访问）

默认关闭。此开关保护发送短信验证码的操作，不取代短信验证，也不取代现有图形验证码或邮件验证码。可独立开启登录、注册与高频访问挑战；未填新场景的已有部署不改变行为。启用后，普通及 Markdown 发帖、帖子评论和回复（包括项目讨论帖）提交时弹出阿里云验证码。项目发布、专栏和课程走独立接口，不在这个开关范围内。

在阿里云验证码 2.0 建立 **Web/H5** 场景，并允许部署站点的域名。推荐分别建立发帖、评论两个场景，在控制台选择交互验证形态（如滑块或图像复原）；配置成无痕场景时只有需要交互才会弹窗。未开启加密时，前端使用[客户端 V2 架构](https://help.aliyun.com/zh/captcha/web-and-h5-client-v2-architecture-access)；开启时使用[客户端 V3 加密模式](https://help.aliyun.com/zh/captcha/captcha2-0/user-guide/encrypted-mode-access-boot)。两种模式的 Go 服务端都通过 [VerifyIntelligentCaptcha](https://help.aliyun.com/zh/captcha/captcha2-0/user-guide/server-access) 按服务端选定场景验签，成功后才写入。验证码票据由供应商一次性校验。服务不可用时拒绝受保护的提交，用户可保留内容重试；已有发帖权限和内容审核仍然适用。

在服务端现有的 `config.yaml` 中添加以下配置；不读取验证码环境变量：

```yaml
write_captcha:
  provider: aliyun           # 默认 off
  region: cn                 # cn：中国内地；sgp：新加坡
  prefix: ""                 # 验证码实例身份标
  post_scene_id: ""          # 发帖场景 ID
  comment_scene_id: ""       # 评论和回复场景 ID
  sms_scene_id: ""           # 发短信验证码场景；account_verify.mode 为 phone 且启用人机验证时必填
  login_scene_id: ""         # 登录场景，留空不启用
  register_scene_id: ""      # 注册场景，留空不启用
  traffic_scene_id: ""       # 高频访问信任凭证场景
  traffic_requests_per_minute: 0 # 0 关闭；正数时必填独立的高频访问场景
  access_key_id: ""          # 专用 RAM AccessKey ID
  access_key_secret: ""      # 对应的 RAM AccessKey Secret
  security_token: ""          # 仅使用 STS 临时凭据时填写
  ekey: ""                    # 填控制台 Base64 密钥启用 V3 加密；留空走 V2
  allow_test_result: false   # 隔离测试 + App.RunMode: debug 时才可设为 true，以接受 T005
```

配置生效需要重启后端；发布后打开新的浏览器标签页验证。验证码配置无效时，后端在监听端口前退出，并在启动日志中报告 `write_captcha` 配置错误；错误不会输出密钥。实际 `config.yaml` 只应由部署账号和服务进程读取（例如同一用户运行时权限设为 `0600`），不要提交到 Git 或将 RAM 凭据复制到前端。加密场景须在控制台启用 V3 加密，并在服务器 `config.yaml` 填写正确的 `ekey`（Base64 解码后为 32 字节）；它与 RAM AccessKey 是不同凭据。启用加密后，公开配置只提示加密模式和前端必要信息；原发帖、评论、短信接口仍需登录；登录/注册场景允许未登录的客户端获取，高频访问场景只在触发挑战时提供。加密场景值有效期 5 分钟。后端仍按对应场景验签，不会回退到 V2。

前端只在需要验证时加载第三方脚本；首次触发至少等待 2 秒供厂商初始化资源，取消不会提交。如站点有 CSP，请按厂商最新接入文档允许相应的资源与验证域名。验证码会按厂商说明处理浏览器／设备和操作数据，请更新站点的隐私说明，不要向人机验证供应商附加用户标识、手机号或提交正文。短信仍由独立的短信配置和原有账号、手机号、IP 限制处理。不要在生产场景开启测试通过。关闭功能时改回 `off` 并重启后端。

启用新验证时，请为登录、注册、高频访问分别创建不同的 Web/H5 场景，并加入站点域名。使用手机号验证模式且已开启手机号绑定时，注册成功会登录并跳转到手机号绑定入口；邮件模式仍使用其现有验证入口。

高频访问按服务端识别的客户端 IP 统计过去约 60 秒的 `/v1/` HTTP API 请求。配置阈值后，第 N+1 次请求在进入业务处理前返回 HTTP 429。放行凭证仅发给通过挑战的浏览器，有效期 60 秒并绑定 IP；它不替代登录、注册、发帖等独立验证，也不把共享 IP 上的其他浏览器一并放行。安全读取可在验证通过后重试；写操作不会自动重放，原页面可重试。静态和签名媒体资源、凭票据直传的课程文件、站点配置读取、验证码端点、CORS 预检和私信 WebSocket 握手不纳入计数。独立 API 客户端也受此设置影响。

首次启用建议在隔离环境观察正常使用的请求频率，再设阈值。反代必须正确传递真实客户端地址，且仅将实际代理加入 `WebServer.trusted_proxies`，否则服务器可能按代理 IP 合并计数。计数和临时凭证仅在当前进程内有效；单实例直接使用，多实例不得将它当作全局 IP 限流。该功能是人机验证，不替代反代或云网络的硬限流。无需新增数据库迁移。

### 通行密钥与可选两步验证

升级前备份 PostgreSQL，运行项目的数据库迁移并确认版本不低于 **42**。新增的三张表只存账号安全数据，不修改已有密码。不能回滚到不理解两步验证的旧后端，否则它不会执行第二步；先制定保留账户保护的回滚方案。

```yaml
account_security:
  passkey_origin: "https://forum.example.com" # 浏览器实际访问的 HTTPS 源，不含末尾斜杠
  passkey_rp_id: "forum.example.com" # 与上面的主机名完全相同
  totp_encryption_key: "" # 可选；用 openssl rand -base64 32 在服务器生成
```

- 默认不开放新的通行密钥注册或两步验证绑定。配置只从服务端读取；不把 TOTP 密钥提交到 Git，不在浏览器、日志或截图中分发它。在多实例中保持同一配置并使用同一个 Redis；升级时不要混跑旧后端。更换域名会使原域名下的通行密钥无法用于新域名。
- 通行密钥使用 WebAuthn 和设备上的 PIN、生物识别等本地验证。保留密码登录；已配置的登录人机验证也适用于通行密钥。仅测试允许 `http://localhost:端口`。生产请用 HTTPS。
- 两步验证由用户在「设置 → 账号安全」自行打开。星屿的入口是「设置 → 账号与数据 → 验证器应用」，支持扫码和手动录入。绑定后通过密码、通行密钥、GitHub 或短信登录均需再输入动态码或一次性恢复码。服务器应保持时钟同步。已用于绑定或登录的动态码不能重复使用。恢复码只显示一次，请妥善保管。
- 开关两步验证或移除通行密钥会使旧登录令牌失效。移除密钥和关闭两步验证需重输密码，并在已开启两步验证时再提供新验证码或恢复码。不要为解决单个用户的恢复问题删表、回滚旧后端或关闭该用户的验证检查。
- TOTP 密钥是独立服务端加密密钥，需安全备份。设空不会让已启用两步验证的账号跳过第二步，但会使这些账号无法完成登录；恢复同一密钥后再继续运营。请在启用前测试独立恢复路径，不要把测试时的密钥用于生产。

### GitHub 登录、注册与绑定

GitHub OAuth 默认关闭。应用数据库迁移 **0044** 后，使用 `BZYA-Community` 所有的 GitHub OAuth App。该应用可为测试和生产登记各自的精确回调，保持通配匹配关闭。[GitHub OAuth App 注册](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app) · [回调匹配规则](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps#redirect-urls)

| 环境 | GitHub 授权回调 |
| --- | --- |
| 本机测试 | `http://127.0.0.1:8008/v1/auth/github/callback` |
| 生产 | `https://forum.aiyf.org.cn/v1/auth/github/callback` |

将组织 OAuth App 的 Client Secret 单独存放在服务账户可读的文件中。文件只包含密钥一行，Linux 部署可使用权限 `0600` 的文件或以只读方式挂载容器密钥。同一个 OAuth App 可以在两套环境使用自己的本地文件副本，数据库和 Redis 保持独立。每套环境的 `callback_url` 必须与用户浏览器访问站点的源及 GitHub 中登记的地址一致。

```yaml
github_oauth:
  enabled: true
  client_id: "<GitHub OAuth App Client ID>"
  callback_url: "https://forum.aiyf.org.cn/v1/auth/github/callback"
  client_secret_file: "custom/github-oauth.secret"
```

管理员可以在「系统配置 → Web 站点 → GitHub 登录」保存开关、Client ID 和回调地址，重启后生效。密钥文件路径只从服务端 YAML 读取，相对路径以服务工作目录为准。页面只显示文件的配置状态与 GitHub 登录可用状态。启用前按 [反向代理部署示例](production.md#6-nginx-reverse-proxy-with-https) 验证 `/v1/auth/github/callback` 的请求查询参数不会进入访问日志。

用户在登录或注册窗口选择 GitHub，已登录用户可在个人设置中绑定。GitHub 提供的账号标识用于登录。通过 GitHub 注册的账号遵循下文的「第三方注册与手机号验证」。已启用的社区两步验证仍适用于 GitHub 登录。

绑定用户的公开个人页优先显示 GitHub 的同名仓库 README，没有 README 时列出公开仓库。发言和留言可在活动标签查看。社区封停会关闭公开个人页。迁移 **0045** 提供个人设置中的 GitHub 头像同步开关，默认关闭。关闭同步或解除绑定后恢复社区头像。

### Codeberg 登录

在 Codeberg 的「设置 → 应用」中注册 OAuth2 应用，生产回调登记为 `https://forum.aiyf.org.cn/v1/auth/codeberg/callback`。测试站登记其浏览器实际使用的回调地址。本机测试支持 HTTP 回环地址。 [Codeberg 官方配置说明](https://docs.codeberg.org/integrations/keycloak/)

部署前执行 PostgreSQL 迁移。在服务端 `config.yaml` 中配置后重启。密钥单独存放在服务账户可读的文本文件中，相对路径以服务工作目录为准。

```yaml
codeberg_oauth:
  enabled: true
  client_id: ""
  callback_url: "https://forum.aiyf.org.cn/v1/auth/codeberg/callback"
  client_secret_file: "custom/codeberg-oauth.secret"
```

Codeberg 支持绑定、登录和注册，沿用论坛的人机校验、注册开关和已有的登录二次验证。论坛仅保留 Codeberg 账号的数字标识和用户名，OAuth 令牌在授权回调中用于读取账号标识。回调路径的访问日志配置见 [反向代理部署示例](production.md#6-nginx-reverse-proxy-with-https)。

### 第三方注册与手机号验证

用 GitHub 或 Codeberg 创建的论坛账号可以直接用该平台登录。登录后先验证中国大陆手机号，随后才能发帖、评论、上传、使用私信和其他需登录的社区功能。验证期间可浏览公开页面。通过密码注册后再绑定第三方的已有账号，继续沿用站点原有验证规则。

站内 `@用户名` 和昵称由论坛生成，第三方注册账号的昵称固定。验证手机号后，用户可以继续只用 GitHub 或 Codeberg 登录。需要备用密码时，可在「设置 → 账户安全 → 密码」将验证码发送到已绑定的手机号，设置首个论坛密码。后续改密继续使用现有的密码变更流程。

部署前执行迁移 **0050–0051**，并配置 [阿里云短信](sms.md)。站点可继续使用 `account_verify.mode: email` 为密码注册用户验证邮箱。未配置短信的站点暂停新用户的第三方注册，已有绑定仍可用于登录。配置完成后重启后端服务。

### GitHub 网络回退

服务优先使用系统 DNS 直连 GitHub，连接失败后按顺序使用指定的 TCP DNS 服务器重新解析。所有直连均验证证书与原 GitHub 主机名。公开个人页和项目卡片的 GitHub 读取在直连失败后可尝试候选的 HTTPS 前缀代理。授权码交换和带令牌的账号查询只走 GitHub 直连。

```yaml
github_network:
  dns_resolvers: ['1.1.1.1:53', '8.8.8.8:53']
  public_proxies: ['https://gh-proxy.org']
```

每项最多四个候选，按配置顺序尝试。将 `public_proxies` 设为 `[]` 可关闭第三方回退。前缀代理会接收公开 GitHub 资源的 URL。配置在服务启动时读取。[GH-Proxy 前缀格式](https://gh-proxy.com/en/docs/quick-start)

### 账号找回

配置完整的 [阿里云短信](sms.md) 和 `write_captcha.sms_scene_id` 后，登录窗口会显示「找回账号」。星屿中对应的入口为「忘记密码」。输入用户名和已绑定的手机号，通过人机验证后申请短信。发送接口统一提示。短信验证通过后，已开启两步验证的账号还需提供验证器动态码或一次性恢复码。修改密码、消耗凭证和注销旧会话在同一个事务中完成。之后需重新登录，已有的 TOTP、Passkey 和第三方绑定继续生效。

星屿的「验证码登录」使用上述短信和人机验证配置，依赖 **0075** 引入的验证码用途，部署时请执行全部迁移。登录码只用于登录，与绑定手机、设置初始密码及找回密码的验证码分开。服务端仍按账号、地址和 IP 限制发送频率。

### Libera.Chat 登录

启用 `account_security.totp_encryption_key` 后，可用独立的 Libera.Chat 机器人账号接收私聊验证。`password_file` 指向服务可读的一行文本文件，文件路径以服务工作目录为准。`realname` 应注明能在 Libera.Chat 联系到的机器人运营者或运营频道。生产部署中只启用一个使用同一机器人昵称的实例，并允许它出站连接 `irc.libera.chat:6697`。 [Libera.Chat 机器人规则](https://libera.chat/policies/)

```yaml
irc_login:
  enabled: true
  nickname: "StarisleBot"
  account: "StarisleBot"
  password_file: "custom/irc-bot.secret"
  realname: "Starisle login bot (operator contact: #starisle)"
```

用户先在论坛开启两步验证，并在「设置 → 账户安全与登录 → Libera.Chat 账号」绑定已注册的 IRC 账号。之后可从登录窗口生成一次性指令，在已登录的 IRC 客户端私聊机器人，再完成论坛两步验证。机器人通过 Libera.Chat 的 SASL 验证自身身份，并使用服务器提供的 `account` 消息标签确认对方的已注册账号。 [Libera.Chat SASL](https://libera.chat/guides/sasl) [IRCv3 account-tag](https://ircv3.net/specs/extensions/account-tag)
