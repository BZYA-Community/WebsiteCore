# Starisle · 星屿

[CI](https://github.com/BZYA-Community/WebsiteCore/actions/workflows/ci.yml) · [简体中文](README_ZH.md) · [Documentation](docs/README.md) · [Security policy](SECURITY.md)

Starisle is a self-hosted forum for teenagers growing up with AI. This repository, WebsiteCore, builds on [paopao-ce](https://github.com/rocboss/paopao-ce). One Go service runs the Gin API and serves a Vue 3 client. Both clients use the same PostgreSQL data, Redis instance and permission checks.

## Choose a client

| Client | What you get | Build output |
| --- | --- | --- |
| [web/](web/README.md) (default) | Forum, projects, columns, courses, chat, site settings and operations tools | `web/dist/` |
| [starisle/](starisle/README.md) (opt-in) | Community feed, collaborative projects and papers, learning dashboard, programs, points, rewards and review tools | `starisle/service-dist/` |

Each client has its own Yarn lockfile. Build one and embed it in the server. The [Starisle integration guide](docs/starisle.md) covers shared code, permissions and browser checks.

## Quick start

Use Go 1.26.6 or newer, Node.js 22.12+ in the 22.x line, Corepack, GNU Make and Docker Compose. Run commands from the repository root. For an existing installation, follow the [upgrade guide](docs/deploy/production.md#upgrades).

```sh
corepack enable
make deps-up
cp config.yaml.sample config.yaml
openssl rand -hex 24
```

Edit the existing keys in `config.yaml` before migrating.

- Put the generated value in `JWT.Secret`. Both `migrate` and `serve` require it.
- Set `WebServer.HttpIp` to `127.0.0.1` for local testing.
- Set `Meili.ApiKey` to `paopao-meilisearch` for the [development stack](docker-compose.dev.yml), or remove `Meili` from `Features.Default` to use PostgreSQL search.
- Choose an operator username and a 6–16 character bootstrap password for admin access. Set `Operator.Username` to `""` to skip provisioning. An existing account matching the configured username becomes an operator even when the password is blank.

```sh
make migrate
yarn --cwd web install --frozen-lockfile
make build-web
make run TAGS='embed'
```

Open <http://127.0.0.1:8008/>. For the other client, replace the last three commands with the [Starisle build](docs/INSTALL.md#starisle-client). See [local setup](docs/deploy/local.md) for hot reload, test accounts and troubleshooting.

## Before testing publication

- **Accounts.** Password signups use email verification by default. The sample has no delivery credentials. GitHub and Codeberg signups require phone verification. See [account configuration](docs/deploy/configuration.md) and [SMS](docs/deploy/sms.md).
- **Access.** Groups grant individual permissions. The operator is independent of group membership. Private messaging also requires a trusted contact in the conversation.
- **Review.** The sample sets `ai_moderation.publications: queue` and `conversations: true`. Publications and covered discussions wait privately without a running AI worker. Choose a [review policy](docs/deploy/ai-moderation.md) before expecting submissions to go public.
- **Storage and search.** LocalOSS stores uploads on disk. AliOSS supports private media and signed course uploads. Meilisearch is optional. Search checks approval and visibility.

## Contributing and deployment

- [Development](docs/development.md) covers Gin routes, authorization, migrations, client checks and tests. [CI](docs/ci-cd.md) lists the checks run on pull requests.
- [Installation](docs/INSTALL.md) covers both binaries and the [OpenAPI subset](docs/openapi/openapi.json). [Deployment](docs/deploy/README.md) covers configuration, backups and launch checks.
- See the [documentation index](docs/README.md) and [changelog](docs/CHANGELOG.md) for the full set of guides and changes.

Released under the [MIT License](LICENSE). Thanks to the upstream [paopao-ce](https://github.com/rocboss/paopao-ce) contributors.
