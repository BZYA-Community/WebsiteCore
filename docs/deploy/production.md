# Production Deployment (Recommended)

Run WebsiteCore under systemd with PostgreSQL, Redis and optional Meilisearch in Docker on the same host. Nginx terminates TLS and forwards requests to the application.

This guide assumes a Linux server (Debian/Ubuntu or similar) with Docker installed, and a domain name pointing at it. Work through [public-launch.md](public-launch.md) before opening the site to real users.

## 1. Build the release binary

For the default client run these commands from the repository root with the [source toolchain](../INSTALL.md#run-from-source).

```sh
corepack enable
yarn --cwd web install --frozen-lockfile
make build-web
make linux-amd64 CGO_ENABLED=0 TAGS='embed migration'
```

For the [Starisle client](../starisle.md#build-from-a-clean-checkout), install and build `starisle/` instead and use `make linux-amd64 CGO_ENABLED=0 TAGS='embed migration starisle'`. Either path produces `release/linux-amd64/paopao-ce/paopao`. Transfer that artifact to the server as `paopao` and install it in step 2.

> `make release TAGS='embed migration'` builds all four platforms (linux-amd64, darwin-amd64/arm64, windows-amd64) and zips each with LICENSE, README, config sample, scripts, and docs.

## 2. Prepare the application user and directories

```sh
sudo useradd --system --create-home --home-dir /opt/websitecore websitecore
sudo mkdir -p /opt/websitecore/custom
sudo chown websitecore:websitecore /opt/websitecore/custom
sudo install -m 0755 paopao /opt/websitecore/paopao
```

`custom/` holds runtime data (LocalOSS uploads, logs) and must be writable by the service user and included in backups.

## 3. Start the dependency stack with Docker

Create `/opt/websitecore/docker-compose.yml`, replace every placeholder and restrict access to this file. This example includes Meilisearch.

```yaml
name: websitecore-prod

services:
  postgres:
    image: postgres:18.6
    restart: unless-stopped
    environment:
      POSTGRES_USER: websitecore
      POSTGRES_PASSWORD: CHANGE-ME-strong-password
      POSTGRES_DB: websitecore
    ports:
      - "127.0.0.1:5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U websitecore -d websitecore"]
      interval: 10s
      timeout: 5s
      retries: 10

  redis:
    image: redis:7.4.11
    restart: unless-stopped
    command: ["redis-server", "--appendonly", "yes", "--requirepass", "CHANGE-ME-redis-password"]
    ports:
      - "127.0.0.1:6379:6379"
    volumes:
      - redisdata:/data
    healthcheck:
      test: ["CMD-SHELL", "redis-cli -a CHANGE-ME-redis-password ping | grep PONG"]
      interval: 10s
      timeout: 5s
      retries: 10

  meilisearch:
    image: getmeili/meilisearch:v1.54.0
    restart: unless-stopped
    environment:
      MEILI_MASTER_KEY: CHANGE-ME-meili-key
      MEILI_ENV: production
      MEILI_NO_ANALYTICS: "true"
    ports:
      - "127.0.0.1:7700:7700"
    volumes:
      - meilidata:/meili_data
    healthcheck:
      test: ["CMD-SHELL", "curl -fsS http://127.0.0.1:7700/health"]
      interval: 10s
      timeout: 5s
      retries: 10

volumes:
  pgdata:
  redisdata:
  meilidata:
```

```sh
cd /opt/websitecore && sudo docker compose up -d --wait
```

All ports are bound to `127.0.0.1`, so the services are reachable only from the server itself. See [database.md](database.md) for backup procedures.

Compose creates the database. The explicit migration step below creates the tables before systemd starts the service.

## 4. Write the application config

Create `/opt/websitecore/config.yaml` (owner `websitecore`, mode `600`). Replace the placeholders, generate separate secrets and choose a dedicated operator account.

```yaml
App:
  RunMode: release

Features:
  Default: ["Web", "Frontend:EmbedWeb", "Meili", "LocalOSS", "Postgres", "BigCacheIndex", "LoggerFile"]

WebServer:
  HttpIp: 127.0.0.1        # Nginx proxies to it; do not expose directly
  HttpPort: 8008
  trusted_proxies: ["127.0.0.1"] # Nginx on this host
  message_stream_origins: []

Database:
  LogLevel: error
  TablePrefix: p_

Postgres:
  User: websitecore
  Password: CHANGE-ME-strong-password
  DBName: websitecore
  Host: 127.0.0.1
  Port: 5432
  SSLMode: disable

Redis:
  InitAddress:
    - 127.0.0.1:6379
  Password: CHANGE-ME-redis-password

Meili:
  Host: 127.0.0.1:7700
  Index: paopao-data
  ApiKey: CHANGE-ME-meili-key
  Secure: false

LocalOSS:
  SavePath: custom/data/oss
  Domain: your-domain.example.com   # public domain, no scheme
  Secure: true                      # served over https

JWT:
  Secret: ""            # REQUIRED: openssl rand -hex 24
  Issuer: websitecore
  Expire: 86400

AdminSettings:
  EncryptionKey: ""     # REQUIRED: long random string

Logger:
  Level: error

Audit:
  Enabled: true         # keep content moderation on

Operator:
  Username: "" # set a dedicated account name before initial provisioning
  Password: "" # set a 6–16 character initial password

ai_moderation:
  enabled: false
  publications: queue
  conversations: false
```

- `LocalOSS.Domain` must match the public site. Back up `custom/data/oss` for this example.
- Configure [email or phone verification](configuration.md#contact-verification-account_verify) before inviting users. This example keeps ordinary discussions under manual review. Provide eligible reviewers. New projects, papers and articles remain queued until a [worker is configured](ai-moderation.md).
- Verify the [operator account](configuration.md#bootstrap-operator-account-operator) before starting, especially when migrating existing users.

Run the migration from the service working directory. Stop here if it fails or the [version check](database.md#running-migrations) reports an unexpected or dirty schema.

```sh
cd /opt/websitecore
sudo -u websitecore ./paopao migrate
sudo docker compose exec -T postgres psql -U websitecore -d websitecore -c 'SELECT version, dirty FROM p_schema_migrations'
```

## 5. Install the systemd service

Create `/etc/systemd/system/websitecore.service` (adapted from `scripts/systemd/paopao.service`):

```ini
[Unit]
Description=Starisle community server
After=network-online.target docker.service
Wants=network-online.target

[Service]
Type=simple
User=websitecore
Group=websitecore
WorkingDirectory=/opt/websitecore
ExecStart=/opt/websitecore/paopao serve
Restart=always
RestartSec=3
Environment=USER=websitecore HOME=/opt/websitecore
# Hardening
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/websitecore/custom
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now websitecore
sudo journalctl -u websitecore -f      # watch the first startup
```

On first boot the server provisions the configured operator. Once HTTPS is available, sign in, change the password and clear `Operator.Password` in YAML so later starts do not reset it. Keep control of the configured username.

## 6. Nginx reverse proxy with HTTPS

Install Nginx and the Certbot plugin for HTTPS.

```sh
sudo apt install nginx certbot python3-certbot-nginx
```

Create `/etc/nginx/sites-available/websitecore` with your site domain.

```nginx
server {
    listen 80;
    server_name your-domain.example.com;

    client_max_body_size 100m;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 120s;

    location = /v1/user/messages/stream {
        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_pass http://127.0.0.1:8008;
    }

    location ^~ /v1/course/upload/ {
        client_max_body_size 2g;
        proxy_request_buffering off;
        access_log off;
        proxy_pass http://127.0.0.1:8008;
    }

    location ~ ^/v1/auth/(github|codeberg)/callback$ {
        # OAuth callback URLs can contain authorization codes.
        access_log off;
        proxy_pass http://127.0.0.1:8008;
    }

    location / {
        proxy_pass http://127.0.0.1:8008;
    }
}
```

```sh
sudo ln -s /etc/nginx/sites-available/websitecore /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d your-domain.example.com   # installs and auto-renews TLS
```

The [message stream](../development.md#message-websocket) needs WebSocket upgrade headers and a PostgreSQL session supporting LISTEN. The signed LocalOSS course PUT uses the separate streaming location. Adjust its limit for [your upload configuration](object-storage.md#how-uploads-flow). For Starisle, forward the stable asset names to the same build as `/v1/` and preserve revalidation headers.

Before enabling GitHub or Codeberg OAuth, verify that the HTTPS virtual host uses the callback location above and that upstream proxies omit callback queries from request logs. For a logging smoke test, use a synthetic query value and check that it is absent from the deployment's request logs.

## 7. Smoke test

```sh
curl -fsS http://127.0.0.1:8008/            # SPA index served
curl -fsS https://your-domain.example.com/  # public entry
```

Check `/v1/site/version` and `/v1/site/profile` through the public origin. Verify sign-in, a submission by an ordinary account, its expected review path, signed media and search. Use the [launch checklist](public-launch.md) and the [Starisle cutover checks](../starisle.md#cutover-checklist) for that client.

## Upgrades

Record the running revision and configuration. Stage the new executable as `/opt/websitecore/paopao.new`. Stop all writers and take a [recoverable backup](database.md#backup-and-restore) of the database, configuration, keys and media before replacing the executable. Keep the previous binary separately.

```sh
cd /opt/websitecore
sudo systemctl stop websitecore
# Complete and verify the backup here.
sudo install -m 0755 paopao.new /opt/websitecore/paopao
sudo -u websitecore ./paopao migrate
sudo docker compose exec -T postgres psql -U websitecore -d websitecore -c 'SELECT version, dirty FROM p_schema_migrations'
```

After the [schema check](database.md#running-migrations) passes, start the service and inspect logs.

```sh
sudo systemctl start websitecore
sudo journalctl -u websitecore -n 50
```

For an existing Meilisearch index, check for a filter upgrade and run the [index sync](configuration.md#search-meili-tweetsearch) when needed. Repeat the smoke test. On failure, stop writes and restore the previous binary, configuration and matching database snapshot together. Reconcile any later writes before reopening.

## Running dependencies without Docker

If Docker is not an option, install PostgreSQL, Redis, and Meilisearch from your distribution's packages and point `config.yaml` at them. The application makes no assumptions beyond the connection settings. A fully containerized deployment (application included) is described in [docker-compose.md](docker-compose.md).
