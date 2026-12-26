# Object Storage Guide (LocalOSS / AliOSS)

All uploaded files — avatars, tweet attachments, course videos — live in an object storage backend. Exactly one backend is active, selected by the `Features` list:

| Backend | Feature flag | When to use |
| --- | --- | --- |
| `LocalOSS` (default) | `"LocalOSS"` | Single-server deployments; files stored on local disk and served by the app itself |
| AliOSS (Alibaba Cloud OSS) | `"AliOSS"` | Cloud deployments, CDN in front, large video files, browser-direct uploads |

Select the backend explicitly. The adapter defaults to disk, but the Web service registers local download routes only with `LocalOSS`. Database-backed storage settings can override YAML at startup. See [configuration](configuration.md).

## How uploads flow

Post attachments (`POST /v1/attachment`) and image hosting (`POST /v1/image-host`) pass through the API. Course uploads use a separate [three-step protocol](../../internal/servants/web/course_uploads.go). The uploader needs `course.upload` plus `course.manage` or `course.manage_own`.

1. Call `POST /v1/admin/course/upload/init` with the name, kind, MIME type and exact size. The response supplies an attachment ID, expiry, method and URL. Both backends use `mode: direct`.
2. For LocalOSS, send the raw bytes with the declared content type to the signed `PUT /v1/course/upload/:id` URL, preserving its query string. For AliOSS, use multipart `POST` to the returned bucket URL with all policy fields and the file last.
3. Call `POST /v1/admin/course/upload/complete` with the attachment ID. The server checks the staged object before promoting it. Reference the verified attachment when editing a lesson. See [storage verification](../storage-verification.md) for retention and failure handling.

The default maximum is 50 MiB for course attachments and 2 GiB for resources. Check [limits](configuration.md#upload-limits-uploads), credential expiry and proxy streaming. The local staging and destination paths need hard-link support on the same filesystem.

Image hosting requires a signed-in account with `image_host.upload`. Grant it through an identity group. The endpoint accepts a multipart `file` in PNG, JPEG, GIF, or static WebP up to `uploads.attachment_max_bytes` and 24 megapixels. It stores the original image under `public/image/hosted/` and returns a public `data.url`, with the image dimensions in `data.width` and `data.height`.

## LocalOSS

```yaml
LocalOSS:
  SavePath: custom/data/paopao-ce/oss   # relative to the working directory; back this up
  Secure: false                          # true = object URLs use https
  Bucket: paopao                         # path segment in URLs, not a real bucket
  Domain: 127.0.0.1:8008                 # host the app is reachable at (no scheme)
```

Object URLs are built as `http(s)://{Domain}/oss/{Bucket}/{objectKey}` and served by the app on the `/oss/*` route. Security behavior of that route:

- directory requests always 404 (no listing of uploaded files);
- path traversal outside `SavePath` is rejected;
- objects under `attachment/` require a valid, unexpired HMAC-signed URL (issued by the backend via `SignURL`, 60 s validity for downloads) — they are not publicly accessible.

Make sure `SavePath` exists and is writable by the service user; include it in your backups (see [database.md](database.md), 「Also back up」).

## AliOSS

### 1. Prepare on the Alibaba Cloud side

| Item | Requirement |
| --- | --- |
| Bucket | Keep restricted objects and course staging private. Use the [site redirect](#object-keys-and-private-buckets) for public media in private buckets, or restrict public reads to intended public objects |
| AccessKey | Create a **RAM sub-account** with OSS permissions scoped to this bucket only — never use the root account's AK |
| Endpoint | Choose a browser-reachable region endpoint such as `oss-cn-beijing.aliyuncs.com` for direct course uploads |
| Domain | Public object domain: either the bucket's external domain `{bucket}.oss-cn-{region}.aliyuncs.com`, or a custom/CDN domain bound to the bucket in the OSS console (CNAME resolved) |

### 2. Configure the app

```yaml
Features:
  Default: ["Web", "Frontend:EmbedWeb", "Postgres", "AliOSS", "BigCacheIndex", "LoggerFile"]

AliOSS:
  Endpoint: oss-cn-beijing.aliyuncs.com
  AccessKeyID: "<access key ID>"
  AccessKeySecret: "<secret>"
  Bucket: my-bucket
  Domain: my-bucket.oss-cn-beijing.aliyuncs.com   # no scheme; URLs are always https
```

Public-bucket URLs use `https://{Domain}/{objectKey}`. Direct course uploads target `https://{Bucket}.{Endpoint}` regardless of `Domain` (which may be a CDN domain).

### 3. Configure bucket CORS (required for course video direct upload)

Course files are uploaded by the **browser** directly to the bucket, so the bucket must allow cross-origin requests. Without this, the browser console shows `blocked by CORS policy: No 'Access-Control-Allow-Origin' header...` and the upload never happens.

OSS console → Bucket → **Data Security → Cross-Origin Settings (CORS)** → create rule:

| Setting | Value |
| --- | --- |
| Allowed Origin | your site origin, one per line, exact scheme+host+port (e.g. `https://forum.example.com`; use `http://127.0.0.1:8008` for local development) |
| Allowed Method | GET, POST, HEAD |
| Allowed Header | `*` |
| Exposed Header | `ETag` |
| Cache Time | 600 s |

Equivalent rule in XML

```xml
<?xml version="1.0" encoding="UTF-8"?>
<CORSConfiguration>
  <CORSRule>
    <AllowedOrigin>https://forum.example.com</AllowedOrigin>
    <AllowedMethod>GET</AllowedMethod>
    <AllowedMethod>POST</AllowedMethod>
    <AllowedMethod>HEAD</AllowedMethod>
    <AllowedHeader>*</AllowedHeader>
    <ExposeHeader>ETag</ExposeHeader>
    <MaxAgeSeconds>600</MaxAgeSeconds>
  </CORSRule>
</CORSConfiguration>
```

Origins must match **exactly** (scheme, host, port). `*` works for debugging but must not stay in production.

## Upload staging modes (sub-features)

These options control general object creation. Course uploads always use their dedicated staging and verification flow.

```yaml
ObjectStorage:
  RetainInDays: 2   # temp object expiry (Retention mode)
  TempDir: tmp      # temp object directory name (TempDir mode)
```

| Sub-feature | Behavior | Cleanup |
| --- | --- | --- |
| *(none — `OSS:Direct`, default)* | Every object is written to its final key immediately | none needed |
| `"OSS:TempDir"` | Unconfirmed objects are written under `{TempDir}/`; confirming moves (copy + delete) them to the final key | add an OSS **lifecycle rule** deleting prefix `{TempDir}/` after N days |
| `"OSS:Retention"` | AliOSS only. Non-persistent objects get an `Expires` header `RetainInDays` out; persisting rewrites it to 2049 | add a lifecycle rule honoring expiry for the temp prefix |

The debug log tells you which mode is active (`use OSS:Direct feature` / `OSS:TempDir` / `OSS:Retention`).

## Object keys and private buckets

Structured storage fields store an object key or keep an external URL unchanged. The default read paths preserve public-bucket and LocalOSS deployments. For a private AliOSS bucket, enable the opt-in site redirect for previously public media, using the API origin and a browser-reachable **public** OSS region endpoint:

```yaml
ObjectStorage:
  legacy_url_bases:
    - https://old-storage.example.com/
    # LocalOSS paths include the bucket: https://old-forum.example.com/oss/paopao/
AliOSS:
  media_base_url: https://forum.example.com
  download_endpoint: https://oss-cn-beijing.aliyuncs.com
```

Leave `media_base_url` empty for an existing public bucket. `AliOSS.download_endpoint` controls signed reads. Direct browser uploads still use `AliOSS.Endpoint`, so an internal-only endpoint will fail for external uploaders. The site URL must reach the backend at `/v1/media/object/*`; do not cache redirect responses at a CDN or reverse proxy.

When enabled, avatars and other already-public image/video namespaces use a stable site URL. Each request gets a fresh, 5-minute HTTPS OSS URL; the route accepts only site-issued tokens for public namespaces. Tokens are bearer links, as the original public object links were. This route does **not** support `attachment/`: post attachments and restricted course files continue through their existing authenticated, permission-checked APIs. A site signing-secret rotation invalidates previously issued media links; normal page reloads obtain new links.

### Upgrade and verify before changing bucket ACL

1. Back up PostgreSQL and inventory the exact historical storage origins. Set `legacy_url_bases` **before** upgrading; the current configured storage base is included automatically. Use only URLs you control, with a terminating slash and any required path prefix. Do not put credentials or wildcards in this list.
2. Upgrade normally. Migration `0041_object_keys` runs after `0040`, changes only known, safe object paths on trusted bases, and preserves external references and non-media blocks. Read `p_objectkey_migration_unmatched` for unmapped fields from trusted bases. Its rollback restores only a field still holding the migrated value, including active avatar review snapshots.
3. Test in staging against a private bucket: confirm current and migrated avatars, covers, inline media, post downloads and course media; confirm unprivileged users cannot obtain restricted links. Audit legacy Markdown or HTML that embeds raw OSS addresses; the structured-field migration does not rewrite arbitrary prose. Keep the production bucket unchanged until all such references have compatible links and private-bucket tests pass.
4. Only then apply the bucket permission change through your normal release process. If you need to roll back the application, restore any required storage visibility first. Take a database backup before rolling back the migration; the down script uses and removes its migration log.

### Signed URLs and expiry

Course video and lesson attachments are signed for `courseVideoSignExpireSec` (3600 s). Signing happens per request, after the caller's permission check (`CourseVideo`, `CourseAttachment` both require `authz.CourseView`), so a user without permission never receives a URL for a restricted resource.

A lecture longer than the TTL needs the player to re-request the resource when playback fails; the frontend does this on the video element's error path. Increasing the TTL is not a substitute, because a longer TTL widens the window in which a leaked URL still works.

## Troubleshooting

| Symptom | Cause / fix |
| --- | --- |
| Console: `blocked by CORS policy ... No 'Access-Control-Allow-Origin'` | Bucket has no CORS rule — see section 3. Verify with a preflight: `curl -i -X OPTIONS "https://{bucket}.{endpoint}/" -H "Origin: {your-origin}" -H "Access-Control-Request-Method: POST"` |
| Video upload returns `400` with `x-oss-ec: 0002-00000703` | PostObject form is missing/misplacing the signature. Required fields: `key`, `policy`, `OSSAccessKeyId`, `Signature` (V1 signature, capital S), `success_action_status`, and `file` **last** |
| Video upload returns `403 InvalidAccessKeyId` / `SignatureDoesNotMatch` | Wrong AK in config, or `AccessKeySecret` mismatched with the ID; RAM user lacks OSS write permission on the bucket |
| Uploaded images 403 when opened | Bucket is private; verify the configured site signer and that the resource uses a supported site URL |
| Avatar generation fails at registration (500, `avatar.Generate err` in logs) | Storage backend unreachable or not writable: LocalOSS `SavePath` missing/read-only, or AliOSS credentials/bucket wrong |
| Object URLs point at `127.0.0.1` in production | `LocalOSS.Domain` still the dev value — set it to the public domain (and `Secure: true` for https) |
| Local course upload fails | Check the signed PUT URL, declared type and size, expiry, proxy body limit and filesystem hard-link support |

## Related

- [configuration.md](configuration.md) — full config reference
- [production.md](production.md) — production layout (LocalOSS behind Nginx)
- [public-launch.md](public-launch.md) — pre-launch checklist (https object URLs, backups)
