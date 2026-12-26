# WebsiteCore documentation

Start with the [project overview](../README.md) or [简体中文介绍](../README_ZH.md). WebsiteCore serves one of two Vue clients from the same Go API. The default build uses `web/`. The `starisle` build tag selects `starisle/`.

## Run or change the project

| Goal | Guide |
| --- | --- |
| Start a local instance, configure search and test a new account | [Local development](deploy/local.md) |
| Build either client, package a binary or open API docs | [Installation](INSTALL.md) |
| Work on a client | [Default web client](../web/README.md) · [星屿客户端](../starisle/README.md) |
| Verify Starisle accounts, permissions, reviews, courses and programs | [Starisle integration and cutover](starisle.md) |
| Add an API, change a schema or run checks | [Development](development.md) · [Backend modules](development/backend-structure.md) · [CI](ci-cd.md) |
| Trace an HTTP request | [OpenAPI subset](openapi/openapi.json) · [Gin routes](../internal/servants/web/routes.go) · [Authorization policies](../internal/servants/chain/permissions.go) |
| Report a vulnerability privately | [Security policy](../SECURITY.md) |

## Deploy and operate

| Goal | Guide |
| --- | --- |
| Choose a deployment layout | [Deployment overview](deploy/README.md) · [Native service](deploy/production.md) · [Compose example](deploy/docker-compose.md) |
| Configure features, account access and bootstrap settings | [Configuration](deploy/configuration.md) · [Feature flags](features-status.md) · [阿里云短信](deploy/sms.md) |
| Select a publication and discussion review policy | [Automatic moderation and manual handoff](deploy/ai-moderation.md) |
| Migrate PostgreSQL, back up data and manage uploads | [Database](deploy/database.md) · [Object storage](deploy/object-storage.md) · [Storage verification](storage-verification.md) |
| Check readiness and maintain the instance | [Public launch checklist](deploy/public-launch.md) · [运维工具](deploy/ops-tools.md) |
| Understand how authors recover deleted articles | [Column returns](column-returns.md) |

## History and verification records

- [Changelog](CHANGELOG.md) summarizes changes in this fork.
- [Community framework](community-framework.md) summarizes the original scope and links to current guides. [Community verification](community-verification.md) records the October 2026 local test results. Use the current development and deployment guides for new installations.

Keep operational steps next to their source and update them with behavior changes. Use English for new general guides, keep the two root overviews aligned and preserve the language of existing Chinese guides. Keep dated verification results as historical records.
