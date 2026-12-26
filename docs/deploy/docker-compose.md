# Full Docker Compose Deployment (Alternative)

The recommended production layout runs the binary natively with only the dependencies in Docker ([production.md](production.md)). This page describes the fully containerized alternative: application, database, cache, and search all managed by Compose.

The repository ships a [development dependency stack](../../docker-compose.dev.yml). The following production files are examples for the default `web/` client. Use a clean source checkout as the build context. Keep secret files, data, Git metadata and local assets out of it. For a Starisle image, use the [Starisle build](../starisle.md#build-from-a-clean-checkout) with the complete source and copy the matching binary into the runtime stage.

## 1. Dockerfile

Example `.dockerignore` for this multi-stage build

```text
.git
.env
config.yaml
custom/
data/
release/
*.dump
*.secret
**/node_modules/
**/.env*.local
web/dist/
starisle/service-dist/
```

```dockerfile
# ---- frontend stage ----
FROM node:22 AS frontend
WORKDIR /src/web
COPY web/package.json web/yarn.lock ./
RUN corepack enable && yarn install --frozen-lockfile
COPY web/ .
RUN yarn build

# ---- backend stage ----
FROM golang:1.26.6 AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -tags 'embed migration' \
    -o /out/paopao .

# ---- runtime stage ----
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --create-home --uid 10001 websitecore
WORKDIR /app
RUN mkdir /app/custom && chown websitecore /app/custom
COPY --from=backend /out/paopao /app/paopao
USER websitecore
EXPOSE 8008
ENTRYPOINT ["/app/paopao"]
CMD ["serve"]
```

The image runs as UID 10001. Grant that user read access to the mounted configuration and write access to `/app/custom`, including any pre-existing data volume.

## 2. Compose file

`docker-compose.prod.yml`:

```yaml
name: websitecore-prod

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
      meilisearch:
        condition: service_healthy
    ports:
      - "127.0.0.1:8008:8008"      # Nginx on the host proxies to this
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - appdata:/app/custom        # LocalOSS uploads + logs
    healthcheck:
      test: ["CMD-SHELL", "curl -fsS http://127.0.0.1:8008/ >/dev/null"]
      interval: 15s
      timeout: 5s
      retries: 10

  postgres:
    image: postgres:18.6
    restart: unless-stopped
    environment:
      POSTGRES_USER: websitecore
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?set in .env}
      POSTGRES_DB: websitecore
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
    command: ["redis-server", "--appendonly", "yes", "--requirepass", "${REDIS_PASSWORD:?set in .env}"]
    volumes:
      - redisdata:/data
    healthcheck:
      test: ["CMD-SHELL", "redis-cli -a ${REDIS_PASSWORD} ping | grep PONG"]
      interval: 10s
      timeout: 5s
      retries: 10

  meilisearch:
    image: getmeili/meilisearch:v1.54.0
    restart: unless-stopped
    environment:
      MEILI_MASTER_KEY: ${MEILI_MASTER_KEY:?set in .env}
      MEILI_ENV: production
      MEILI_NO_ANALYTICS: "true"
    volumes:
      - meilidata:/meili_data
    healthcheck:
      test: ["CMD-SHELL", "curl -fsS http://127.0.0.1:7700/health"]
      interval: 10s
      timeout: 5s
      retries: 10

volumes:
  appdata:
  pgdata:
  redisdata:
  meilidata:
```

Secrets live in a `.env` file next to the compose file (mode `600`, never committed):

```text
POSTGRES_PASSWORD=...
REDIS_PASSWORD=...
MEILI_MASTER_KEY=...
```

## 3. Application config

Start with the [native configuration](production.md#4-write-the-application-config), including the generated JWT and admin keys. Edit its existing sections with these changes. Use the real values from `.env` in the mounted YAML. Compose does not substitute them inside a bind-mounted file. The process must listen on the container network interface. Only the host loopback port is published.

```yaml
WebServer:
  HttpIp: 0.0.0.0
  HttpPort: 8008
  trusted_proxies: [] # Set the actual proxy peer seen by the container.
Postgres:
  Host: postgres
  User: websitecore
  DBName: websitecore
  Password: "<same as POSTGRES_PASSWORD>"
Redis:
  InitAddress:
    - redis:6379
  Password: "<same as REDIS_PASSWORD>"
Meili:
  Host: meilisearch:7700
  ApiKey: "<same as MEILI_MASTER_KEY>"
LocalOSS:
  SavePath: custom/data/oss     # inside the appdata volume
```

Keep the explicit migration flow from the native configuration. Use the actual trusted proxy IP seen by the container for client IP limits. Verify the proxy path before enabling traffic challenges. Keep PostgreSQL, Redis and Meilisearch on the internal Compose network.

## 4. Launch and verify

```sh
docker compose -f docker-compose.prod.yml config --quiet
docker compose -f docker-compose.prod.yml build app
docker compose -f docker-compose.prod.yml up -d --wait postgres redis meilisearch
docker compose -f docker-compose.prod.yml run --rm app migrate
docker compose -f docker-compose.prod.yml exec -T postgres psql -U websitecore -d websitecore -c 'SELECT version, dirty FROM p_schema_migrations'
```

After the [migration check](database.md#running-migrations) passes, start the app.

```sh
docker compose -f docker-compose.prod.yml up -d --wait app
curl -fsS http://127.0.0.1:8008/
curl -fsS http://127.0.0.1:8008/v1/site/profile
docker compose -f docker-compose.prod.yml logs -f app
```

Put [Nginx and TLS](production.md#6-nginx-reverse-proxy-with-https) in front of the app, including the WebSocket and upload routes.

## Operations

Before upgrading, stop writers, preserve the old image and configuration and take a backup. Include `appdata` and any referenced secrets in the backup plan.

```sh
docker compose -f docker-compose.prod.yml stop app
umask 077
docker compose -f docker-compose.prod.yml exec -T postgres \
  pg_dump -U websitecore -Fc websitecore > "backup-$(date +%Y%m%d-%H%M%S).dump"
```

Verify the backup, then repeat the build, migration and launch steps with the selected revision. Follow the [upgrade guide](production.md#upgrades) for search index synchronization, service checks and rollback.
