# Public Launch Checklist

Use this checklist with the [production guide](production.md) and the [configuration reference](configuration.md). Verify each item against the selected client, enabled features and hosting environment.

## Network exposure (blocking)

- [ ] The firewall / cloud security group allows inbound traffic on **80 and 443 only** (plus SSH from known addresses).
- [ ] The native service binds to `127.0.0.1`, or the container publishes the API on host loopback only. Nginx forwards WebSocket upgrades and `WebServer.trusted_proxies` matches the actual proxy peer.
- [ ] PostgreSQL, Redis and any Meilisearch listener are restricted to loopback or the private service network. Check the published ports and firewall rules.
- [ ] Auxiliary servers stay disabled or internal: `Pprof` (6060), `Metrics` (6080), `Docs` (8011) are not reachable from the internet. Pprof in particular allows arbitrary profiling of the live process.
- [ ] HTTPS is enforced: valid certificate, HTTP redirects to HTTPS, `LocalOSS.Secure: true` and `LocalOSS.Domain` set to the public domain so attachment URLs are https.

## Secrets (blocking)

- [ ] `JWT.Secret` is a fresh random value (`openssl rand -hex 24`), not the sample placeholder. Leaking it allows forging any user's session.
- [ ] `AdminSettings.EncryptionKey` is a fresh long random string.
- [ ] Database, Redis (`requirepass`), and Meilisearch (`MEILI_MASTER_KEY`) passwords are strong and unique per service.
- [ ] `config.yaml` and compose `.env` are mode `600`, owned by the service user, and **never committed to git**.
- [ ] The Operator bootstrap password has been changed through the UI and removed from `config.yaml`.
- [ ] Live secrets, OAuth callbacks with query strings, private media links and personal data stay out of repository files, screenshots and shared logs.

## Application hardening

- [ ] `App.RunMode` and `Logger.Level` set to `release` / `error`.
- [ ] Select [moderation scope](ai-moderation.md) and staff manual review, escalation and reports. Keep `Audit.Enabled: true`. With `publications: queue` and global automation off, AI-required work stays pending. Confirm the expected approval path before launch.
- [ ] Choose registration policy. For closed registration enable `Web:DisallowUserRegister` and set `WebProfile.AllowUserRegister: false`. For open registration test a new account and contact verification.
- [ ] Configure [email or SMS](configuration.md#contact-verification-account_verify) and verify actual receipt. New GitHub and Codeberg accounts require phone verification even in email mode. Disable `account_verify.dev_skip_code` and `write_captcha.allow_test_result`.
- [ ] Confirm `Operator.Username` belongs to the intended operator or disable provisioning. Check `Operator.IdentityOwnerID` and group administration on every instance.
- [ ] Daily private-message cap (`App.MaxWhisperDaily`) and captcha attempt limits are at sane values.
- [ ] `client_max_body_size` in Nginx matches the largest upload you intend to allow.

## Compliance (blocking for servers in mainland China)

- [ ] **ICP filing (ICP 备案)** completed for the domain, and the filing number is displayed in the site footer (`WebProfile.Copyright*` settings are the natural place).
- [ ] **Public security filing (公安备案)** within 30 days of launch, where required.
- [ ] Privacy policy published, written for a minor-user audience and their guardians: what is collected (account, posts, phone number if bound), why, how long it is kept, how to request deletion.
- [ ] Collect only required user data; restrict access to exports and document their purpose and retention.
- [ ] An abuse/report contact is reachable (email or in-site), and someone checks it.
- [ ] Real-name/phone-binding requirements, if enabled, follow current regulations for community platforms.

## Data durability

- [ ] Daily automated database backups (cron + `pg_dump`, see [database.md](database.md)), stored off-box, mode 600.
- [ ] `custom/` directory (LocalOSS uploads, logs) or the object storage bucket is in the backup scope.
- [ ] **A restore has been rehearsed** into a scratch database, and the application was verified to start against it.
- [ ] Rollback procedure written down: previous binary + pre-migration dump (see [production.md](production.md), Upgrades).

## Operational readiness

- [ ] The [schema version](database.md#running-migrations) matches the binary, the dirty flag is false and account access works as configured.
- [ ] The systemd or Compose restart policy has been tested in staging.
- [ ] Logs are being written and rotated (`LoggerFile` under `custom/`, plus journald for the service itself). Consider `LoggerOtlp`/Sentry for centralized error tracking — do not expose their endpoints publicly.
- [ ] Monitoring in place (uptime check on the homepage; Prometheus scrape of the internal `Metrics` port if enabled).
- [ ] Upgrade and rollback procedures agreed, using tested revisions as described in [production.md](production.md).
- [ ] Review Go and frontend dependency updates. The weekly Dependabot version update job covers Go modules on `dev` ([../ci-cd.md](../ci-cd.md)).
- [ ] Vulnerability reporting channel published: GitHub private security report, per [../../SECURITY.md](../../SECURITY.md).

## Launch-day smoke test

1. Check sign-in, the registration policy and advertised capabilities at `/v1/site/profile`.
2. Publish as an ordinary test user. Check pending visibility, the configured decision or handoff and the author's notification.
3. Upload an image and test a signed course resource with authorized and unauthorized accounts.
4. Search for a known approved public post. Check that pending and private content stays out of results.
5. Test messages between an eligible pair and confirm that two ordinary students cannot start a private conversation. Verify unread updates.
6. Check `/v1/identity` for the operator, group owner and reviewer. Test the selected client's administration pages, including group change logs.
7. Force a backup, restore it to a scratch instance, and confirm the site comes up.
