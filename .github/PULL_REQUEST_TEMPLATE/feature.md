<!-- Feature PR: new capability or behavior change. Pick the template that matches your change. -->

## Linked issue

<!-- closes #xx — one PR does one thing; split cross-cutting work into multiple PRs. -->

## What changed

<!-- Bullet list: what was added, what behavior changed, what it replaces.
     Call out separately: migrations, config keys (embedded + sample), docs. -->

## BVT — backend (see [development guide](../../docs/development.md#build-verification-before-a-pr))

- [ ] `go build ./...` clean
- [ ] `go vet ./...` clean
- [ ] `golangci-lint run ./...` clean
- [ ] `go test ./...` all green
- [ ] Touched schema: up/down pair in `scripts/migration/postgres/`, verified with a `migration`-tagged build
- [ ] Touched config: `internal/conf/config.yaml` and `config.yaml.sample` updated together
- [ ] No build artifacts committed

## BVT — frontend (for affected clients)

- [ ] For `web/` changes, the default client passes [web checks](../../docs/development.md#web-client-checks) including lint, locale validation, regressions and build
- [ ] For `starisle/` changes, the opt-in client passes [Starisle checks](../../docs/starisle.md#build-from-a-clean-checkout) including type checking, build and embedded route tests
- [ ] No overlapping or overflowing content at 1920 / 1600 / 1366 / 1200 / 1000 / 821 / 375 viewports:
  - [ ] `python scripts/verify_sidebar_830.py` — ALL PASS
  - [ ] `python scripts/measure_width.py` — all viewports pass
  - [ ] `python scripts/screenshot.py` — screenshots attached below

## Regression scripts (run the ones relevant to this change; delete the rest)

<!-- Paste the summary/count lines from each script's output. Explain anything not run. -->

- [ ] [Starisle API or browser checks](../../docs/starisle.md#local-verification)
- [ ] [Review, column or course upload checks](../../docs/development.md#end-to-end-and-verification-scripts)
- [ ] Attached results and explained skipped checks

## Impact

<!-- API semantics, config keys, dependencies added/removed (justify any new dependency),
     data migrations, and what deployment side must do (config change, run migration, flush Redis). -->

## Evidence

<!-- Behavior changes: curl output or Playwright screenshots. UI changes: before/after screenshots. -->
