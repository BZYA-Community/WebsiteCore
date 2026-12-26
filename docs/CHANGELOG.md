# Changelog

This file summarizes notable changes in WebsiteCore. See the [documentation index](README.md) for current setup and operations and [database guide](deploy/database.md) for the migration sequence.

## Unreleased

### Added

- A second Vue 3 client in `starisle/`, selected at build time. The original `web/` client remains the default. Both use the same Gin service and PostgreSQL schema.
- Configurable permission groups, automatic Guest and Member identities, independent operators, audited changes, optional exclusive group ownership and public badges.
- Review assignment, deadlines, revision checks, automated moderation modes, handoff to reviewers and a separate report queue.
- Contact verification by email or SMS, optional CAPTCHA, passkeys, TOTP and recovery codes, GitHub and Codeberg OAuth, IRC login, SMS login and password recovery.
- Direct messaging with trusted-contact and first-message rules, system notifications and WebSocket updates for the default client.
- Course groups, lessons, signed uploads and playback, enrollment, progress tracking, assessments and completion certificates.
- Columns, private retrieval of administrator-deleted articles, projects, papers, team invitations, profile contributions, recommendations and feedback.
- Program registration and participation, galleries of up to 100 body images, community points and reward fulfillment.
- Operator tools for Redis cache refresh and a separately provisioned PostgreSQL workbench.
- Outbound link safety: external HTTP(S) navigation uses a leave-community warning, with live operator-managed HTTPS trusted domains and `WebProfile.TrustedExternalDomains` bootstrap configuration.
- Local development stack: `docker-compose.dev.yml` with pinned PostgreSQL 18.6 / Redis 7.4.11 / Meilisearch v1.54.0, `make deps-*` targets, and migration-based schema setup (`make migrate`).
- Admin-managed site settings center (`/#/admin/settings`) with encrypted secret storage (`AdminSettings.EncryptionKey`, AES-GCM).
- Bootstrap operator account provisioning from configuration (`Operator` section).
- CI checks for Go, isolated Starisle API flows, both clients, embedded static routes and fixture-based browser flows. CodeQL scans Actions, Go, JavaScript/TypeScript and Python.
- End-to-end and visual verification scripts under `scripts/` (audit flow, course flow, whisper permission matrix, sidebar overlap at 830px, 7-viewport width measurement).
- ESLint and Biome for both Vue clients. The default client uses Artplayer for video playback.

### Changed

- Desktop middle column adapts to viewport width; right sidebar breakpoint moved to 1140px.
- Configuration loading: embedded defaults plus external overrides; conf initialization failures return an error instead of killing the process (#14).
- Post visibility checks consolidated into `CanViewTweet` (#12); user status validated across the JWT chain so banned users lose access immediately (#26).
- Direct-message risk control fails closed when Redis is unavailable (#15).
- Rebranded the repository as BZYA-Community/WebsiteCore and reorganized the documentation around development and deployment.
- Replaced generated HTTP routes with a centralized Gin route table, explicit authorization policies and route coverage tests.
- Extracted application modules for content, community, post indexing and column search. Indexed posts are checked for approval and visibility on write and read. Existing Meilisearch installations may need a [full index sync](deploy/configuration.md#search-meili-tweetsearch).
- Course uploads use signed staging credentials, verification and promotion. Structured media references support object keys and private bucket redirects.

### Removed

- MySQL, SQLite and Zinc support. PostgreSQL is the sole database, with optional Meilisearch.
- The old Alipay payment wallet. Community points are tracked separately.
- Friendship system — private messaging rules now derive from identity groups; migration `remove_friendship` drops the legacy schema.
- Docker/Tauri packaging inherited from upstream (re-added in documentation form for Compose deployments).

### Fixed

- LocalOSS object keys are validated against path traversal before persistence (#25).
- Swallowed/misused error returns corrected across servants (#13).
- Search results missing `audit_status` no longer mark posts as pending incorrectly.
- Page flicker on navigation (scrollbar-induced layout shift), keep-alive stacking, blank tabs, stuck spinner.
- Publish/registration validation returns HTTP 400 properly; admin sidebar overlap at narrow widths.
- Removed clear-text logging of sensitive information identified during earlier code scanning.

### Security

- JWT algorithm verification added; hardcoded secrets removed from the embedded configuration.
- `JWT.Secret` is mandatory — the server refuses to start without it.
- Banned-user enforcement moved into the authentication chain (#26).
