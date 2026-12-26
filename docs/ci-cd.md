# Continuous integration and releases

The repository defines two GitHub Actions workflows. Check their source when changing the commands in the [development guide](development.md#build-verification-before-a-pr).

| Workflow | When it runs | Coverage |
| --- | --- | --- |
| [CI](../.github/workflows/ci.yml) | Pull requests and pushes to `main`, `beta` or `dev` | Backend and both Vue clients |
| [CodeQL](../.github/workflows/codeql.yml) | Pushes and pull requests targeting `main`, plus Mondays at 19:30 UTC | Actions, Go (autobuild), JavaScript/TypeScript and Python |

CI's push filter ignores changes confined to `README.md` and `docs/**`. The filter applies only to pushes. Documentation pull requests run CI. The push filter does not include `README_ZH.md`. New runs for the same pull request cancel older runs in progress.

## Backend Check

The backend job runs on Ubuntu with PostgreSQL 18.6 and Redis 7.4.11 service containers.

1. Set up Go from [go.mod](../go.mod), prepare `web/dist` and run `go build ./...`. This checks compilation with the tracked placeholder.
2. Provision a restricted SQL workbench role and schema. Run `go test ./...` with disposable PostgreSQL and Redis settings. A local run without those variables can skip integration tests.
3. Install golangci-lint v2.14.0 and run `golangci-lint run ./...`. The [configuration](../.golangci.yml) enables govet, ineffassign, gofmt and goimports.
4. Create a separate smoke database, compile the Web test binary and run [test_starisle.py](../scripts/test_starisle.py) and [check_starisle_extensions.py](../scripts/check_starisle_extensions.py). See [local verification](starisle.md#local-verification) for database isolation and separate browser tests.
5. Set up Node 22, enable Corepack and install `starisle/` dependencies with its frozen lockfile. Run `format:check`, `lint`, `i18n:check`, `typecheck` and `build`. Test the embedded static routes and compile a Linux binary with `CGO_ENABLED=0` and tags `embed migration starisle`.

## Frontend Check

The other Ubuntu job works in `web/` with Node 22, Corepack and `yarn install --frozen-lockfile`. It runs ESLint, locale validation, the [web regression commands](development.md#web-client-checks) and the Vite production build.

The job then installs Python 3.12, Playwright and Chromium. The five [browser tests](../web/scripts/) exercise projects, GitHub profile READMEs, content overflow, account dialogs and the sidebar using fixture APIs. On failure, CI looks for project screenshots in `web/browser-test-artifacts/projects/` and keeps uploaded artifacts for seven days. Check live services and other changed screens separately.

## Dependencies and deployment

[Dependabot version updates](../.github/dependabot.yml) are configured weekly for Go modules at the repository root, targeting `dev` with commit prefix `mod:`. Each client has a separate `package.json` and `yarn.lock`.

The workflows cover integration and code scanning. Releases and deployment are manual. Build the [selected client and binary](INSTALL.md#deploy-the-release-binary) at the tested revision and follow the [upgrade and rollback instructions](deploy/production.md#upgrades).
