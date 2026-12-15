# Database Guide

## Supported database

| Engine | Status | Default |
| --- | --- | --- |
| PostgreSQL | Fully supported, only choice | `postgres:18.6` in the dev stack |

Enable the `Postgres` feature and fill in the config section. MySQL and SQLite support were removed in this fork (2026-09-27 / 2026-09-25 respectively).

For all deployments, PostgreSQL is the only supported database — it is what the development stack and CI-adjacent tooling standardize on.

## Running the database with Docker

For local development, `make deps-up` starts everything (see [local.md](local.md)). For a server, run the dependency stack with a production compose file — a complete example is in [production.md](production.md). Key differences from the dev stack:

- Strong, unique passwords (not `paopao`/`paopao`).
- Ports bound to `127.0.0.1` (single-host layout) or not published at all (compose-internal network).
- Named volumes for data, included in your backup plan.
- Pinned image tags.

## Schema management

### Migrations

The schema is defined by versioned SQL migrations under `scripts/migration/`:

```text
scripts/migration/
└── postgres/   0001_initialize_schema ... 0023_remove_friendship   (23 pairs)
```

Each migration is a pair of `NNNN_name.up.sql` / `NNNN_name.down.sql` files, embedded into the binary at build time (only when the `migration` build tag is present) and executed by [golang-migrate](https://github.com/golang-migrate/migrate). The applied version is tracked in the `p_schema_migrations` table (`Database.TablePrefix` + `schema_migrations`).

### Running migrations

```sh
make migrate
```

This compiles the binary with `-tags migration` and runs the `migrate` subcommand against the database configured in `config.yaml`. Run it:

- once after first deploying (creates the full schema);
- for each upgrade that ships new migration files, after stopping the old service and before starting the new one.

A production binary built with `TAGS='embed migration'` can also migrate automatically at startup. Add `"Migration"` to `Features.Default` to run migrations before serving requests. Check the startup logs for migration errors. The explicit `migrate` command exits with an error if the binary lacks the build tag or the migration fails.

If you apply migrations while the service is running, restart it afterward so PostgreSQL connections discard prepared statements for previous table layouts. For a password login that returns HTTP 503 with app error `23202` after upgrading from before migration `0042_account_security`, check `p_schema_migrations` and confirm the application role can read `p_account_totp`.

> **Never skip this on a fresh database.** A newly started PostgreSQL instance contains no tables — the compose stack only creates the database itself. If the app runs against an unmigrated database, every request fails with `relation "p_user" does not exist (SQLSTATE 42P01)` (login returns 401, register returns 500). Run `make migrate` (or enable the `Migration` feature) before first use, and again after every upgrade that adds migration files.

### Adding a migration (contributors)

Schema changes must go through migrations — never edit the production database by hand.

1. Create the next-numbered pair: `scripts/migration/postgres/NNNN_name.{up,down}.sql`.
2. Write a working `down` migration.
3. Verify locally with a build that carries the tag: `make migrate`, or start the server with `TAGS='migration'` and the `Migration` feature.
4. Back up before applying anywhere that holds real data.

## Connection settings

```yaml
Features:
  Default: [..., "Postgres"]

Postgres:
  User: websitecore
  Password: "<strong password>"
  DBName: websitecore
  Schema: public
  Host: 127.0.0.1
  Port: 5432
  SSLMode: disable      # prefer require / verify-full when your setup allows
```

`Database.LogLevel` controls GORM query logging (`silent|error|warn|info`); use `error` or `silent` in production. `Database.TablePrefix` defaults to `p_` — if you change it, change it before the first migration, not after.

## Backup and restore

Back up before every migration and on a daily schedule. Store backups outside the repository with restrictive permissions (mode 600 on Unix).

```sh
# Backup (custom format, compressed, restorable selectively)
docker exec <pg-container> pg_dump -U websitecore -Fc websitecore > websitecore-$(date +%F).dump
chmod 600 websitecore-*.dump

# Restore
docker exec -i <pg-container> pg_restore -U websitecore -d websitecore --clean --if-exists < websitecore-2026-09-26.dump
```

Also back up:

- `config.yaml` (contains connection settings and secrets — store it encrypted);
- the `LocalOSS` upload directory (`custom/data/paopao-ce/oss` by default) or your object storage bucket;
- Redis is a cache and can be rebuilt, but phone-verification codes and counters live there — losing it is tolerable, restoring it is not required.

### Restore drill

A backup you have never restored is not a backup. Before launch, practice a full restore into a scratch database and verify the server starts and serves the timeline against it (see [public-launch.md](public-launch.md)).
