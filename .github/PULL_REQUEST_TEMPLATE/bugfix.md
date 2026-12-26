<!-- Bugfix PR. Pick the template that matches your change. -->

## Linked issue

<!-- closes #xx -->

## Root cause

<!-- What was actually broken and why. One or two sentences; reviewers check the fix against this. -->

## The fix

<!-- What you changed and why that is the correct fix rather than a workaround.
     Call out separately: migrations, config keys, docs. -->

## BVT — backend (see [development guide](../../docs/development.md#build-verification-before-a-pr))

- [ ] `go build ./...` clean
- [ ] `go vet ./...` clean
- [ ] `golangci-lint run ./...` clean
- [ ] `go test ./...` all green
- [ ] Touched schema: PostgreSQL up/down migration pair, verified with a `migration`-tagged build
- [ ] Touched config: `internal/conf/config.yaml` and `config.yaml.sample` updated together
- [ ] No build artifacts committed

## BVT — frontend (for affected clients)

- [ ] For `web/` changes, the default client passes [web checks](../../docs/development.md#web-client-checks) including lint, locale validation, regressions and build
- [ ] For `starisle/` changes, the opt-in client passes [Starisle checks](../../docs/starisle.md#build-from-a-clean-checkout) including type checking, build and embedded route tests
- [ ] No overlapping or overflowing content at the 7 standard viewports (`verify_sidebar_830.py` / `measure_width.py` / screenshots attached)

## Regression verification

<!-- How did you prove the bug is gone AND nothing else broke? -->

- Reproduced the bug before the fix: <!-- how (script / curl / UI steps) -->
- Verified the fix: <!-- paste the output or attach screenshots -->
- Relevant `scripts/test_*.py` results: PASS=__ FAIL=__ (delete lines that do not apply)

## Impact

<!-- Does any deployment need action: config change, migration, Redis flush? Any behavior change beyond the bug? -->
