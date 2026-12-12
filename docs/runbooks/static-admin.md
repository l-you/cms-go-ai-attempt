# Static admin delivery

**What:** `cms-api` accepts `CMS_ADMIN_EXPORT_PATH`, an absolute path to a verified static
export. **Why:** Go serves the administration UI on the same origin as GraphQL and Ory Public,
with explicit routes, caching and CSP. This avoids a production Node runtime.

Mount the export as a read-only release artifact. The configured directory is opened with
Go's root-scoped filesystem. Install a new immutable directory and restart the API to activate
it. The same directory must stay read-only for the lifetime of the process because asset
validation happens before the listener opens. An invalid configured bundle prevents startup.
An unset path selects API-only mode for existing probes and development. Production image
acceptance will require the real export and its configured path.

## Bundle contract

The export root contains `cms-admin.json` with two fields:

- `pages` maps a canonical route relative to `/admin`, including its trailing slash, to
  `sha256` and `scripts`. The root key is `/`. The route `/login/` maps to `login/index.html`.
  `sha256` is the full lowercase hex digest of the page file. `scripts` lists base64-encoded
  SHA-256 digests of the approved inline scripts as parsed by the browser.
- `assets` lists objects with `file` and `sha256`. Files currently use `_next/static/` and
  the extensions `.js`, `.css`, or `.woff2`. Every file must open and match its digest.

Keep the manifest with the exact HTML and assets it describes. It is private to the API and
is never served. Page startup validation is bounded to 512 KiB per HTML file. Static assets
are verified with a bounded stream, up to 32 MiB per file. The manifest is capped at 128 KiB
and 1,024 total route and asset entries.

GET and HEAD may serve a listed entry. HTML uses no-cache, a strong content ETag and a CSP
with exact inline script hashes. An asset whose filename includes a verified SHA-256 prefix
of at least 12 characters may use immutable caching. Other assets revalidate by ETag.
The API adds an explicit connect-src directive: self plus the exact configured
CMS_MEDIA_S3_ENDPOINT when present. Other directives remain unchanged; storage
is not a script, form or frame destination. HTTPS origins and loopback HTTP
origins are accepted, with no credentials, paths, queries or wildcard hosts.
Invalid origins fail bundle initialization before listening. The S3 bucket
still needs CORS for the configured administration origin and PUT headers.
Last-Modified is deliberately omitted so reused filesystem timestamps cannot produce a
stale 304. Malformed paths and unlisted files return 404. Admin requests never dispatch
to GraphQL, health or Ory.

## Verification and next gate

`task test:integration:ory -- -race -run '^TestStaticAdminExecutable'` runs the real API with
an owned fixture bundle. It proves delivery and refusal to start with an incomplete bundle.
Transport tests cover routing, ETags, CSP, corruption and invalid bundle entries.

The build-time TypeScript producer accepts explicit routes, assets and a bounded file reader.
It emits deterministic compact JSON data. It uses parse5 to hash script text after browser-style
HTML parsing, including newline normalization. Only listed local JavaScript assets can appear in
executable script `src` attributes. `task test:admin` verifies this with synthetic HTML.

Run `task build:admin` to create `admin/out` and its `cms-admin.json` manifest.
The build lists assets under `_next/static/` and registers the exported pages.
For each declared route except the 404 page, it also lists Next navigation payloads
named `index.txt` or `__next.*.txt`. Go serves these verified files as
`text/x-component` with ETag revalidation.
Go uses the verified 404 HTML for unknown page paths with HTTP 404 and `no-store`.
Unlisted asset and malformed paths use the plain 404 response.
Set `CMS_ADMIN_EXPORT_PATH` to the absolute path of the finished export.
`task test:integration:admin-export` rebuilds it and verifies the real API serves
the root HTML and its referenced JavaScript while keeping the manifest private.

Run `task test:load:admin-export` to rebuild the bundle and measure protected reads
with the export mounted in the standalone API. The command writes
`docs/reports/p04-admin-export-protected-resource.json`. It uses the existing
live, ready, publicLocales and viewer workload.

For the browser check, install the Playwright-pinned Chromium headless shell and
its libraries inside the Dev Container with
`pnpm exec playwright install --with-deps --only-shell chromium`.
Run `task test:browser` to verify the viewer request, script CSP, keyboard skip
link, rendered theme, viewport width and HTTP 404 against the standalone API.
The root page runs an axe audit in both mobile dark and desktop light profiles.
The login scenario checks a rejected password, a successful mapped editor login,
and Ory logout followed by an anonymous viewer after reload. The browser
also verifies one recovery email through loopback SMTP, redeems its code,
saves a new password and signs in with it in a fresh browser session.
The browser checks that login-to-recovery navigation preserves the document.
Keep the final slash on Kratos browser UI URLs so they match the exported
routes. The browser test uses the checked-in route paths and a loopback origin.
It follows a real Kratos error redirect, reads the error from the same-origin
gateway, and checks that the UI displays fixed text and a link back to login.

The full P14 mixed workload remains open.
See [P04 tasks](../tasks/p04.md).

The browser suite now requires the pinned RustFS fixture (task rustfs:install
once in the Dev Container). task test:browser verifies its checksum, builds
the static export and API/worker, and starts isolated Ory, PostgreSQL state,
RustFS and the restricted media worker. Storage CORS uses the exact test
origin. The upload acceptance covers a committed finalize response discarded
in transit, an exact retry without another PUT, READY after reload, localized
metadata, decoder dimensions and rejection of corrupt image bytes. This is
local acceptance; it does not access a production bucket or database.

## Private image presentation

Configure the complete CMS_MEDIA_DOWNLOAD_S3_* group described in
configuration.md. The runtime appends the exact download endpoint to img-src
alongside self. It separately retains the upload endpoint in connect-src.
No wildcard, data scheme, userinfo, path, query or fragment is accepted as
an origin, and unsafe sources fail before listening. Script hashes and
form restrictions keep the existing export manifest contract.

The final bucket must allow GET CORS for the exact admin origin, while
remaining private. Do not grant public bucket access. Image elements use
anonymous CORS and no-referrer; the presigned GET carries its own limited
authority. Native RustFS proves approved-origin GET headers and omission
of CORS permission for an outside origin. Production S3 policy/CORS still
requires validation on the authorized target before cutover.

Preview is an explicit user action. A lost grant response or failed image
read offers Retry image, which asks the API for fresh eligibility and a new
grant. No API byte proxy, Next image optimizer, service worker cache or
persisted signed URL is used. Image errors retain unsaved metadata fields.
A loaded bitmap is not erased when its original request grant expires.
