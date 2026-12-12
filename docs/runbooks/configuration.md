# API configuration

The API reads configuration once from an explicit process environment snapshot. The current
process mounts the public auth gateway and scoped viewer; full protected native/resource
acceptance is tracked separately in P03.02d4/P03.06.
Unknown `CMS_` keys and duplicate owned keys fail closed. Unrelated OS/tool variables are ignored.
There is no implicit environment mode, `.env` loader or migration-on-start behavior.

| Key | Required/default | Validation |
| --- | --- | --- |
| `CMS_ENV` | required | `production`, `development`, `test` |
| `CMS_LISTEN` | required | literal IP and port, or `:port`; port 1–65535 |
| `CMS_DATABASE_URL` | direct or file | PostgreSQL URL with host and database; no fragment |
| `CMS_DATABASE_URL_FILE` | direct or file | mounted secret, at most 4096 bytes |
| `CMS_ALLOWED_ORIGINS` | required | comma-separated exact origins; HTTPS in production |
| `CMS_PUBLIC_ORIGIN` | required | canonical browser origin; exact allowed-origin member |
| `CMS_ORY_PUBLIC_ORIGIN` | required | canonical Ory public service origin on the private network |
| `CMS_ORY_TIMEOUT` | `2s` | positive Go duration, at most `5s` |
| `CMS_DB_MAX_CONNS` | 4 | 1–20; fixed small pool for memory feasibility |
| `CMS_GRAPHQL_BODY_BYTES` | 262144 | 1–1048576 |
| `CMS_GRAPHQL_DEPTH` | 12 | 1–32 |
| `CMS_GRAPHQL_ALIASES` | 20 | 1–100 |
| `CMS_GRAPHQL_ROOT_FIELDS` | 20 | 1–100 |
| `CMS_GRAPHQL_COMPLEXITY` | 600 | 1–2000 |
| `CMS_GRAPHQL_VARIABLE_DEPTH` | 20 | 1–32 |
| `CMS_READ_TIMEOUT` | `10s` | positive Go duration, at most `30s` |
| `CMS_WRITE_TIMEOUT` | `15s` | positive Go duration, at most `30s` |

Origins have no path, trailing slash, query, fragment, credentials or wildcard. Development/test
may use HTTP for local browser tests. Direct and file database secrets cannot both be nonempty.
Mounted files are opened relative to their parent with `os.OpenInRoot`; symlinks cannot escape
that parent. File errors omit the path, URL and underlying error. Formatting secret wrappers
redacts their values, including Go-syntax configuration dumps. Never log `Secret.Value()`.

The configurable ceilings prevent accidentally unbounded memory/query work; approved production
defaults remain those in the API specification. Higher configurations still must pass the same
16 MiB process peak gate and must not be treated as performance evidence by themselves.

Development PostgreSQL connection variables supplied by the container are tooling inputs.
Pass the database reference explicitly as `CMS_DATABASE_URL` when composing the API. The API never
silently falls back to a tooling `DATABASE_URL`. Do not paste resolved credentials into commands,
logs, screenshots or reports.

What: explicit validated composition-root settings and bounded secret-file loading.
Why: fail startup on typos/unsafe origins while keeping credentials out of error reporting.

## Authentication origins

Public origin is the browser-visible scheme/host/optional nondefault port and must match the Ory
public base URL before its /auth/ suffix. Production requires HTTPS; development/test HTTP is
limited to localhost and literal loopback. Both origins reject path/slash, credentials, query,
fragment, wildcard, uppercase/trailing-dot DNS names, zones, empty/default/zero/out-of-range or
zero-padded ports. DNS names use lowercase ASCII labels; IPs use canonical unmapped IPv4/IPv6.
Mapped IPv6 origins are unsupported because browser and Go spellings differ; socket-peer mapping
remains supported by quotas. DNS hosts ending in decimal/hex numbers are rejected rather than
being interpreted as browser shorthand IPv4. This parser performs no DNS/network operation.

ORY_PUBLIC identifies the provider's public API surface, not an internet-exposed address. Use
for example http://ory:4433 behind the CMS gateway. Never use port 4434/Admin. There is no API
Admin-origin key; unknown CMS_ORY_ADMIN_* keys fail closed. Ory private administration belongs
only to the later worker composition. Browser and upstream origins cannot be identical.

Owned public/process/load fixtures explicitly use https://cms.example.test and an unreachable
loopback provider. This preserves public-only readiness checks without mocking provider health.
When running the process, supply both required origin keys; no hidden test-mode defaults exist.

Host parsing reference: https://url.spec.whatwg.org/#ends-in-a-number-checker

What: explicit typed auth origins and bounded timeout, plus matching owned process environments.
Why: prevent browser origin rewriting, accidental Admin wiring and unbounded provider waits.

## Temporary media storage

Provide all five settings together to enable the GraphQL upload mutations.
An empty set leaves both mutations unavailable. A partial set fails startup.

- `CMS_MEDIA_S3_ENDPOINT` is the pathless S3 endpoint visible to the API and
  the browser receiving the signed URL. Production requires HTTPS. Static admin
  CSP permits this exact origin only for connections; configure bucket CORS
  separately for the administration origin and signed PUT headers.
- `CMS_MEDIA_S3_BUCKET` names the temporary upload bucket.
- `CMS_MEDIA_S3_REGION` is the signing region.
- `CMS_MEDIA_S3_ACCESS_KEY_ID` and `CMS_MEDIA_S3_SECRET_ACCESS_KEY` supply the
  bucket credentials. The API redacts these in formatted configuration.

What: explicit configuration for signing temporary PUTs and reading object metadata.
Why: keep upload bodies in object storage and make incomplete configuration fail at startup.

## Private media download storage

Provide all five settings together to enable mediaDownload:

- CMS_MEDIA_DOWNLOAD_S3_ENDPOINT: pathless browser-visible S3 origin; HTTPS
  is required in production. No URL credentials, query or path are accepted.
- CMS_MEDIA_DOWNLOAD_S3_BUCKET: private final blob bucket, separate from the
  temporary upload bucket.
- CMS_MEDIA_DOWNLOAD_S3_REGION: signing region.
- CMS_MEDIA_DOWNLOAD_S3_ACCESS_KEY_ID and CMS_MEDIA_DOWNLOAD_S3_SECRET_ACCESS_KEY:
  a dedicated identity with only s3:GetObject on that bucket's blob prefix.

These settings do not inherit upload or worker credentials. A partial set
fails initialization; an absent set keeps delivery explicitly unavailable.
The API signs GET URLs only and performs no S3 object request for a grant.
Its read identity needs neither ListBucket nor PutObject/DeleteObject.
Use ordinary regional/path-style S3-compatible storage; special S3 Express
endpoint/session modes are not implemented. Keep bucket public access off.

Production credential permissions must be verified on the target storage
before cutover; local RustFS fixtures use isolated synthetic credentials.
No production access or policy update has been performed. Browser image
presentation/CSP and final-bucket CORS configuration remain the next slice.
