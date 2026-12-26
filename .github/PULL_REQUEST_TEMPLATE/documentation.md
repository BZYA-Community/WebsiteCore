<!-- Documentation PR. CI runs on pull requests. Check the documentation itself below. -->

## Linked issue

<!-- closes #xx, if any -->

## What changed

<!-- Which pages, and what was wrong / missing / outdated. -->

## Documentation BVT (see [development guide](../../docs/development.md#build-verification-before-a-pr))

- [ ] Every link I added or touched resolves (relative paths checked from the file's own directory)
- [ ] Every command I documented matches the current `Makefile` / `scripts/` / workflows
- [ ] Version numbers, ports, image tags, and config keys match the code (`go.mod`, `docker-compose.dev.yml`, `internal/conf/`, `config.yaml.sample`)
- [ ] Followed the language of the guide and kept the English and Chinese project overviews aligned
- [ ] No secrets, internal hostnames, or personal data in examples
