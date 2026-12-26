# Documentation Index

Start here if you are looking for anything beyond the project overview in the [root README](../README.md).

## Getting started

| Document | For whom |
| --- | --- |
| [INSTALL.md](INSTALL.md) | Anyone running the project for the first time |
| [deploy/local.md](deploy/local.md) | Developers setting up a local stack |
| [development.md](development.md) | Contributors writing code |
| [../SECURITY.md](../SECURITY.md) | Private vulnerability reporting and supported versions |

## Deployment and operations

| Document | Topic |
| --- | --- |
| [deploy/README.md](deploy/README.md) | Deployment overview and path selection |
| [deploy/configuration.md](deploy/configuration.md) | Full `config.yaml` reference, feature flags, admin-managed settings |
| [deploy/database.md](deploy/database.md) | PostgreSQL setup, migrations, backup and restore |
| [deploy/object-storage.md](deploy/object-storage.md) | Object storage: LocalOSS / AliOSS, CORS, direct uploads, troubleshooting |
| [deploy/sms.md](deploy/sms.md) | Alibaba Cloud SMS credentials, templates, and phone-binding configuration |
| [deploy/production.md](deploy/production.md) | Recommended production layout: native binary + Dockerized dependencies + Nginx |
| [deploy/docker-compose.md](deploy/docker-compose.md) | Fully containerized alternative |
| [deploy/public-launch.md](deploy/public-launch.md) | Checklist before opening a site to the public internet |
| [ci-cd.md](ci-cd.md) | GitHub Actions pipelines, AI review, weekly report |

## Reference

| Document | Topic |
| --- | --- |
| [features-status.md](features-status.md) | Feature flag maturity matrix |
| [CHANGELOG.md](CHANGELOG.md) | Starisle change history |
| [column-returns.md](column-returns.md) | Private author retrieval after administrator article deletion |
| [openapi/](openapi/) | OpenAPI assets served at `/docs/openapi` with the `docs` build tag |
| [archive/](archive/) | Historical upstream paopao-ce documents, kept for reference only |

## Reading paths

**New contributor**: root [README](../README.md) → [INSTALL.md](INSTALL.md) → [development.md](development.md) → [ci-cd.md](ci-cd.md).

**Operator / self-hoster**: [INSTALL.md](INSTALL.md) → [deploy/production.md](deploy/production.md) → [deploy/configuration.md](deploy/configuration.md) → [deploy/database.md](deploy/database.md) → [deploy/object-storage.md](deploy/object-storage.md) → [deploy/public-launch.md](deploy/public-launch.md).

**API / integration work**: [openapi/](openapi/) (run with `make run TAGS='docs'`) → [development.md](development.md) (how APIs are registered in `internal/servants/web/routes.go` and authorized in `internal/servants/chain/permissions.go`).

## Conventions

- Documentation is maintained in English; the root [README_ZH.md](../README_ZH.md) provides a Chinese overview.
- Docs live next to the code they describe and change through the same PR flow. If a PR changes behavior, it updates the affected page in the same change.
- Anything under `archive/` is frozen history; do not link to it from user-facing guides.
