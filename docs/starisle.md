# Starisle community integration

The optional [Starisle client](../starisle/) uses WebsiteCore's same-origin `/v1` API. The existing `web` application, its GitHub OAuth registration and callbacks, and the default embedded build stay in place. The Starisle binary embeds the client at build time and uses the same server-side permission checks. No alternate sign-in host is provided.

## Browser sessions and installation

Serve the frontend and `/v1` at the same HTTPS origin and preserve the original Host, Origin, Authorization and Cookie headers. The Starisle client exchanges the result of a completed login at `POST /v1/auth/session`. A host-only HttpOnly cookie and a matching per-login tag are both required. The JWT's original expiry and password-change checks still apply. Sharing a login does not share GitHub callback state between tabs. Sign-out clears the browser session at `POST /v1/auth/session/logout`. Existing Bearer clients require no changes.

Keep `/manifest.json` and `/sw.js` at stable root URLs. The previous worker can update without intercepting requests. Revalidate HTML, the manifest and the legacy icon paths on deployment. The build adds a content version to icon references. Check the installed application separately from an ordinary browser tab, since device launchers can update later.

## Build from a clean checkout

Use Node 22.12 or newer. Use the same Corepack-managed Yarn version as `web/`. The result lives in `starisle/service-dist`. This target needs only its own locked dependencies and the adjacent repository source. Keep its input JSON stubs empty. The offline file preview and test records are excluded from this build.

From the repository root, build one immutable Linux artifact for an isolated staging environment. Run these commands in a clean checkout of the exact commit being evaluated.

```sh
corepack enable
yarn --cwd starisle install --frozen-lockfile
yarn --cwd starisle format:check
yarn --cwd starisle lint
yarn --cwd starisle i18n:check
yarn --cwd starisle typecheck
yarn --cwd starisle build
go test -tags 'embed migration starisle' ./internal/servants/statick
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -tags 'embed migration starisle' -o paopao-starisle .
sha256sum paopao-starisle
```

The `starisle` tag opts into the alternative embedded frontend. Use the repository's `Frontend:EmbedWeb` mode and forward `/`, `/app.js`, `/app.css` and `/NOTICES.txt` to the same revision as `/v1/`. Do not use the `slim` target for this build. Keep any CDN or proxy from caching these stable names across revisions. If you combine this change with another commit, rebuild and test the exact result.

The application imports `web/src/utils/account-security.ts` directly. The Starisle build resolves its HTTP dependency to `src/service/security-request.ts`. Configure the existing WebAuthn origin and RP ID for the site being tested. A passkey registered for localhost belongs to that RP. The server's `passkey_available` flag controls whether the client offers it. The client also imports the existing GitHub OAuth client. Building it and running the isolated tests require no GitHub credentials.

### Account access

- The server advertises available methods at `GET /v1/site/profile`. GitHub uses the existing `/v1/auth/github/callback` and returns to `/#/github-auth`. Signups still require phone verification. Suggested public profile fields can be edited before saving. Avatar synchronization is opt-in.
- `POST /v1/auth/sms/code` starts a login challenge. `POST /v1/auth/sms/login` verifies it. Password recovery uses `/v1/auth/password/recovery/code`, `verify` and `reset`. The password recovery ticket authorizes one reset. No login session is created by resetting a password.
- A first factor can return `two_factor_ticket` in place of a session token. Complete `POST /v1/auth/totp` with the current authenticator code or one recovery code. Password recovery reports `totp_required` after the SMS check. For an enrolled account, send the second factor as `code` with the password reset. The server checks enrollment again in the transaction that changes the password.
- The existing [account configuration](deploy/configuration.md) controls SMS, CAPTCHA, GitHub and TOTP. Preserve the server-side TOTP encryption key and keep the clock synchronized. The QR code is rendered locally. Enrollment secrets, recovery codes, cookies and verification tokens must stay out of logs and screenshots.

## Shared code and state

- Both clients share the ESLint policy, Biome settings, locale validation script and passkey source in this checkout. Each installs from its own frozen Yarn lockfile. The Go embed target, client and API ship at the same revision.
- Pinia setup stores own the workspace, the active user and notification counts. Only the workspace uses the existing per-account v1 persistence format. The service restores the current identity from the API. Vue I18n compiles UI translations from paired JSON namespaces. Author-provided content remains plain data.
- `internal/application/community` contains feed selection, ranking and point rules. Its feed store scopes reads to a request. The GORM adapter retains access checks, deduplication and transaction boundaries. Run `go test ./internal/application/community` to exercise policy without PostgreSQL.

## Local verification

Use disposable databases on an isolated loopback host. The browser harness creates temporary schemas and synthetic users and runs the real Gin router, JWT login, storage and permission checks in a Go test binary. Model responses are controlled fixtures. No port is published. The harness does not test provider accuracy or the production proxy. Its GitHub flow uses a local issuer and the real OAuth callback. The isolated account tests use a new TOTP encryption key per process and simulated phone delivery. Run `TestContactVerificationTransactions` with the dedicated test database for real code matching, concurrency and rollback coverage.

1. Set `TEST_POSTGRES_DSN` to a **test-only** database for PostgreSQL integration coverage. Run `go test -count=1 -timeout=5m ./...` and `go vet ./...`.
2. For the smoke scripts, prepare an empty database named `starisle_service_smoke_<suffix>` at `127.0.0.1:5432` owned by `paopao`. Use only lowercase ASCII letters, digits and underscores for the suffix. Set `STARISLE_SMOKE_DB` to that name and supply `STARISLE_SMOKE_PG_PASSWORD` in the test process environment. The harness creates a random schema, applies migrations and drops the temporary schema on normal exit. CI runs both API suites against its own disposable PostgreSQL and Redis services. Browser tests remain a separate local check.
3. Reserve Redis `127.0.0.1:6379` DB 15 exclusively for the tests. Start with an empty logical DB or a matching `websitecore:local-smoke:owner` marker. Run one session at a time.
4. For the browser suite install Playwright for Python and Chromium. Supply a new `$NewScreenshotDir` outside the checkout. The optional `--video` argument accepts a local WebM clip (24 seconds, 2 MiB maximum) to exercise file delivery, playback coverage, seeking, resuming and certificate rules.

```powershell
python '.\scripts\test_starisle.py'
python '.\scripts\check_starisle_extensions.py'
$WebDir = (Resolve-Path '.\starisle\service-dist').Path
python '.\scripts\test_starisle.py' --browser-only --web-dir $WebDir --artifacts $NewScreenshotDir
```

## Access and content

- Check `GET /v1/identity` and `GET /v1/admin/identity/access?user_id=…`. Use effective group grants for decisions, never a badge, nickname or claimed project role. The access editor submits the policy version it read. Reload on conflicts. Audit visibility alone cannot grant membership, process a review or read a private conversation.
- `GET /v1/community/feed` serves visible approved material. `view=recommended` ranks a bounded recent candidate set with recency, engagement and optionally prior author and topic preferences. Negative feedback removes the item from recommendations. Use `view=hidden` to find and undo it. `view=contributed` includes accepted collaborators. Private progress and submissions are in `/v1/community/dashboard` and `/v1/community/submissions`.
- `POST /v1/community/feedback` records per-reader reactions. Likes and shares of a public work credit its publishing account 10 and 15 points respectively, once per other reader and action. Removing a like reverses its credit. A team invitation does not distribute points. `/v1/community/wallet` uses server activity, recorded participation and the UTC+8 check-in day. See `internal/application/community/points.go` for caps and `internal/dao/jinzhu/community_wallet.go` for deduplication.
- `POST /v1/course/library` with `{"course_id":123,"action":"enroll"}` records explicit enrollment. Existing bookmarks and the last lesson survive repeated requests. The course shelf exposes this as `started`. A visit to the syllabus or a bookmark leaves the course off the private learning dashboard. Submit `open`, `complete` and answers only after enrollment. Answers to `/v1/course/answer` are graded on the server against the current checkpoint version. Opening a lesson alone grants no points. For video lessons, the signed attachment handler records the first authorized stream request per viewer and current lesson reference. A download does not count. Each answer supplies `videos` with one continuous interval in milliseconds per required clip (`ref_id`, `attachment_id`, `duration_ms`, `from_ms`, `to_ms`, `ended`). The server checks current attachment membership, viewer, elapsed time, completeness and the answer. The player reports duration and coverage. This discourages accidental skipping and does not prove attention. Resume positions are per device until the assessment passes. Verify teacher ownership with a second course. Program registration and confirmed participation are separate. Never credit a mere registration.
- `#/review?tab=manual` reads a single paginated view from `GET /v1/admin/audit/manual`. Category filters apply before pagination. Only the existing scoped decision endpoints can resolve a request. AI work stays out of the queue until handoff. Reports have their own queue, and the local history tab requires `audit.view_all`. A detail link uses `#/review/<task>?rev=<revision>`. The server applies the same assignment and revision checks to `GET /v1/admin/audit/manual?task_id=<task>&revision=<revision>`. A reviewer can read the complete submission and verified attachments there. Only an eligible operator or current assignee may act, and rejection requires feedback. Reports link to the relevant publicly visible thread without trusting reporter-supplied links. Only `audit.view_all` accounts may also request `?filter=history`, which includes current automation and completed decisions. Report submissions use their own inbox.
- Program bodies support 48 verified images in addition to the cover. Two or more consecutive image-only Markdown lines with local attachment references form a gallery. Blank lines separate galleries. For historical recaps with only a calendar date, the UTC+8 day from midnight through 23:59:59 displays as a date without invented event times.
- `#/columns?tag=个人专访` filters approved interviews by the managed tag. Article Markdown can refer to a 1-based reviewed attachment with `![caption](#asset-1)`. The client resolves it only against the article's verified local media. The original text and image evidence remain available to reviewers. A long illustrated submission may require human review. The optional Windows test importer runs only on an explicit local catalog launch. Source bundles, original images and credentials stay outside this repository.
- `/v1/community/directory` and `/v1/community/team` support exact account lookup, invitations and accepted credit. `/v1/community/team/change` controls invitation and role changes. The same project or paper can credit multiple first and second authors. Pending invitations do not grant membership. Publication approval precedes accepting invitations. A credit of `first`, `second` or `author` grants no editorial, administrative or messaging permission.
- Use existing `/v1/user/chat/*` endpoints for one-to-one messages. Both parties must be active. At least one must be a trusted contact. Eligible contacts include operators, administrators and course authors with an explicit `course.manage_own` teaching grant. The existing `teacher.contact` key now marks a trusted messaging contact independently of teaching, initiating a chat or replying. A student can send one initial message and waits for a reply. Trusted contacts with permission to initiate may send follow-ups before the first reply. Check `message.initiate` and `message.reply` independently on each deployment. Check contacts, history, unread counts and sending again after removing the staff grant. There is no group chat.

## Operations

### Group administration

The `is_operator` account runs the site. To assign policy management to a different account, resolve an existing, active account to its immutable numeric ID, then set `Operator.IdentityOwnerID` in the existing `Operator` section on **all** instances and restart them together. Keep the operator username and password unchanged. No migration or membership rewrite is needed.

- With a positive ID, only that user can maintain groups, assign members or customize badges. An operator with `user.manage` retains read-only membership inspection. Existing group grants of `identity.manage` are inactive, and the permission cannot be delegated. A missing or inactive owner leaves policy writes disabled. To recover, correct the ID in the server configuration. Omitting the option or setting it to `0` restores the original delegation rules, including existing grants.
- The owner can delegate ordinary permissions without receiving them. This grants no site settings, account suspension or manual review privilege. Self-assignment, adding privileges through the owner's own groups and assigning groups to operators are prohibited. Use `GET /v1/identity` to verify both accounts and check the operation log with the owner.
- In `#/manage?tab=groups`, create a group, select its permissions and optionally set the badge label, hex color and priority (1–100). The service commits grants and styling together. Choose **Add member**, look up the exact username or ID, check the account and changes, then confirm. The server checks the policy revision before writing. Test a second account after changes and verify the denied actions as well.
- `POST /v1/admin/identity/badge` updates presentation alone. A stale style is rejected. Highest priority wins, then lowest group ID. The operator has an independent style. No badge confers any permission.
- Authors withdraw their own posts, comments, replies and submissions through the corresponding resource endpoints. Each handler checks ownership. Moderation of other people's work still uses the audited review flow. The publishing dialog retains its draft while the verification popup is open.

| Area | Access and behavior |
| --- | --- |
| Groups and membership | `identity.manage` maintains groups and scoped assignment. Use a username or numeric ID. `user.manage` alone cannot delegate groups. |
| Course studio | `course.manage` or `course.manage_own` permits the corresponding scope of editing. Upload and media reuse also require `course.upload`. Cover uploads require `content.upload`. |
| Programs | `content.manage` maintains the public schedule and confirms attendance. Registration alone never pays points. |
| Labels | `taxonomy.manage` manages project directions, article categories, program types and suggested tags. |
| Rewards | `rewards.manage` controls the catalog, fulfillment and cancellation. Product images also require `content.upload`. |

The personal dashboard at `#/home?tab=mine` includes the signed-in author's pending and returned posts, with a reason when available. Once approved, posts enter `community/feed?view=all&kind=post` in time order. Recommendations combine several content types in ranked order. AI-required items can be resolved by a human only after an explicit handoff for review. Reports on users, posts, comments, replies, projects, papers and articles use a separate human queue. Validate the reviewer grant and target revision before removing content. A moderator can track their own report but cannot act on it. The server withholds private reviewer notes from this read-only copy.

`GET /v1/community/updates` returns counts for unread private messages and actionable reviews, a separate count of the moderator's own pending reports, and the signed-in author's latest decision and pending count. Queue counts exclude audit-only access, AI processing, recused and unassigned tasks outside the actor's scope. The browser checks about every 6.5 seconds in the foreground and every 1.7 seconds while following submissions. Hidden tabs pause until visible. Open review forms defer the list update. Run the multi-session browser checks to cover assignment, recusal, live decisions, report arrival while drafting a resolution, message counts and badge editing.

## Existing course media

Run [course_media_inventory.sql](../scripts/course_media_inventory.sql) under a read-only role on the isolated PostgreSQL copy **before** importing media. It targets the original `p_` schema at migration 0032 or later. No object storage calls or data changes occur. Rows are ordered by course, lesson sort and lesson ID. A null lesson indicates a course without lesson rows. The `has_course_video` flag indicates a legacy recording reference. The final `unlinked` row counts verified course assets without an active lesson reference. Check `invalid_refs` before enabling those materials. An unlinked file may be intentionally unused. Keep it private until its owner and purpose are confirmed.

1. Retain the source IDs, order, ownership and verified attachment references. The old `course/video` route signs a single course recording. The lesson flow requests `course/attachment` per reference after access checks. No object key is embedded in the public catalog.
2. On a staged private bucket, verify each recording's segment order, length and access as an enrolled student. Preserve the separate handout steps, check byte-range playback and refresh expired URLs. Keep course files and object keys outside Git.
3. For new material use `admin/course/upload/init`, the signed private upload and `admin/course/upload/complete`. The picker at `admin/course/materials` lists only the uploader's verified files. Existing bindings can be retained when another authorized editor arranges the course. Check upload policy and media routing on staging with a separate storage namespace.
4. For ungraded courses, the `course/library` action `complete` checks the current lesson revision, signed file access and required playback coverage. It does not award points or grades. An optional completion certificate becomes visible once all current lessons qualify. Material changes invalidate old completion. Courses with a final use the existing assessment flow.

## Migration and release review

Apply the 21 migrations from 0054 through 0070 and 0072 through 0075 in order on an isolated copy before release. Back up data and review down migrations before rollback. Migration 0054 refuses to discard pending AI decisions, papers, long titles or article tags. Later down migrations can discard community, course, event or invitation records. Migrations 0058 and 0059 add publication categories and lesson metadata, 0060 adds moderated profiles, 0061 adds the operations catalog and orders, and 0062 adds revision-bound lesson progress. Migrations 0063–0067 add handoff, reports, the course studio, the program editor and the model name on decisions. Migrations 0068–0070 add ungraded course certificates, badge overrides and the review-status index. Version 0071 is intentionally unused. Migration 0072 registers the interview tag and 0073 adds explicit course enrollment. Migration 0074 raises the event body image limit to 48. Before downgrading, check for events with more than 20 images. The down migration refuses to truncate their galleries. Migration 0075 adds `sms_login` to the verification purpose constraint. Its down migration discards only SMS login challenges. The enrollment backfill preserves real lesson completions and assessment attempts. A mere visit or bookmark stays unenrolled. Avoid mixing old and new binaries on a database.

For projects, papers and articles, including revisions, keep the [publication review gate](deploy/ai-moderation.md). The default `queue` holds pending jobs without sending content anywhere. `auto` requires an authorized provider. Configure model support for each evidence type before accepting it. Enabling global moderation changes manual reviewer membership and covers additional content. Check the scope before migration. A failed call, unsupported evidence or a stale verdict must never release a pending publication. The client keeps unsupported media in drafts. Verify real model decisions and private asset delivery with approved test data in an isolated environment before deploying.

### Cutover checklist

1. Record the running commit, schema version and dirty flag, current binary digest, service features, storage origin and approved rollback point. Rehearse restoring a fresh backup in isolation. Never replace a production database with a test schema. Migrations do not import articles, course arrangements or program content from another instance.
2. Before enabling new registrations, confirm the site operator, approved terms, youth safeguards, consent process, reporting contacts, data retention and processor configuration. Browser checkboxes alone do not verify a guardian. Review all new grants, especially course publication, badge administration and adult contact eligibility.
3. Verify `ai_moderation` on the target. Use `enabled: false`, `publications: auto` and `conversations: true` for scoped AI review with a human queue. Set the endpoint, secret reference and suitable model lists via protected configuration. With `publications: queue` no worker consumes submissions. Ensure a human reviewer and an independent operator are provisioned. Check queued work and report counts before switching traffic.
4. Quiesce writes and stop old workers. Take a final recoverable backup of the database and protected configuration, retaining access to the old private media versions. Run the [documented migration command](deploy/production.md) exactly once using the approved configuration. For the default table prefix, verify that `SELECT version, dirty FROM p_schema_migrations` returns version 75 with `dirty = false` before starting the new workers. Keep old and new services from handling traffic concurrently.
5. Check anonymous entry, approved sign-in, read-only and write permissions, playback and signed-media renewal, an authorized submission, escalation, a separate report and the author notification in staging. Check asset response types and rate/size limits at the reverse proxy. Watch error rate, review backlog, database errors and media failures while switching traffic.
6. Stop the rollout on access failures, unexpected visibility, a stuck queue or failed media delivery. Preserve logs and new submissions, stop writes and restore the previous release, configuration and its matching database backup in a coordinated window. Reconcile post-backup writes before reopening. Avoid blind down-migrations or forcing the migration version.
