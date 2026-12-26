# Database Guide

## Supported database

WebsiteCore uses PostgreSQL. The [development stack](../../docker-compose.dev.yml) and [CI](../../.github/workflows/ci.yml) both use PostgreSQL 18.6. Leave `Database.TablePrefix` at `p_` with the shipped migrations, which reference those table names directly.

## Running the database with Docker

For local development, `make deps-up` starts everything (see [local.md](local.md)). For a server, run the dependency stack with a production compose file — a complete example is in [production.md](production.md). Key differences from the dev stack:

- Strong, unique passwords (not `paopao`/`paopao`).
- Ports bound to `127.0.0.1` (single-host layout) or not published at all (compose-internal network).
- Named volumes for data, included in your backup plan.
- Pinned image tags.

## Schema management

### Migrations

[PostgreSQL migrations](../../scripts/migration/postgres/) ship as numbered `NNNN_name.up.sql` and `NNNN_name.down.sql` pairs. This checkout contains 71 pairs, from `0001_initialize_schema` to [0076_program_image_limit](../../scripts/migration/postgres/0076_program_image_limit.up.sql). The version numbers skip 0027–0029, 0039 and 0071. Use the highest migration in the deployed revision, independent of the file count.

### Running migrations

Run one of these commands from the working directory containing the intended configuration. Both require `JWT.Secret` and PostgreSQL connection settings.

```sh
make migrate         # source checkout, adds the migration build tag
./paopao migrate     # installed binary built with the migration tag
```

On first use, run the migration before serving any requests. Compose creates only the database. On upgrades, back up data and configuration, stop old processes, run the **new** migration command once and check its exit status. When upgrading across migration 0041, inventory [historical storage URLs](object-storage.md#upgrade-and-verify-before-changing-bucket-acl) first.

The [migration runner](../../internal/infra/migration/) applies pending up migrations through golang-migrate. The [command](../../cmd/migrate/) also reconciles the automatic review policy when publication review requires it. Review the [moderation settings](ai-moderation.md) before running it, including after changing review scope.

Verify the result in the configured database and schema.

```sql
SELECT version, dirty FROM p_schema_migrations;
```

For this revision expect **76** and **false**. If the command failed, the version differs or the database is dirty, keep traffic off and investigate the failure before retrying. Review the migration and recover from a verified backup if necessary. Avoid forcing the version or running down migrations without checking for data loss.

The optional `Migration` runtime feature requests migrations on `serve` with a `migration`-tagged binary. [Startup](../../internal/internal.go) logs migration errors and continues initialization. Use the explicit command for deployments so an error stops the rollout. Restart after changes to discard cached statements. If password login returns 503 with code `23202`, check the schema and access to `p_account_totp`.

### Adding a migration (contributors)

Schema changes must go through migrations — never edit the production database by hand.

1. Create the next-numbered pair: `scripts/migration/postgres/NNNN_name.{up,down}.sql`.
2. Write a working `down` migration.
3. Run `make migrate` against a disposable database and verify the new schema version and rollback behavior.
4. Back up before applying anywhere that holds real data.

## Connection settings

```yaml
Postgres:
  User: websitecore
  Password: "<strong password>"
  DBName: websitecore
  Schema: public
  Host: 127.0.0.1
  Port: 5432
  SSLMode: disable      # prefer require / verify-full when your setup allows
```

`Database.LogLevel` controls GORM query logging (`silent|error|warn|info`); use `error` or `silent` in production.

## Backup and restore

Take regular backups and a final backup with writes stopped before migration. Keep them outside the repository. For the [native layout](production.md) with Dockerized PostgreSQL, run the following from the directory containing the Compose file. Use a new, isolated database for the restore drill.

```sh
umask 077
backup="websitecore-$(date +%Y%m%d-%H%M%S).dump"
docker compose exec -T postgres pg_dump -U websitecore -Fc websitecore > "$backup"
docker compose exec -T postgres pg_restore --list < "$backup"
```

After checking the dump command succeeded, restore to a fresh database on the test instance. The example assumes that the test Compose project has the same service and role names and that the backup file is available there.

```sh
docker compose exec -T postgres createdb -U websitecore websitecore_restore
docker compose exec -T postgres pg_restore -U websitecore --exit-on-error -d websitecore_restore < "$backup"
```

Also preserve the matching `config.yaml`, referenced secret files, admin encryption key, TOTP key and LocalOSS data or bucket versions. Redis holds transient state such as rate limits and sign-in challenges. Contact verification records live in PostgreSQL. Plan for interrupted sessions and limits if Redis is lost.

### Restore drill

A backup you have never restored is not a backup. Before launch, practice a full restore into a scratch database and verify the server starts and serves the timeline against it (see [public-launch.md](public-launch.md)).
