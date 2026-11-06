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

Bind the producer to the actual Next filesystem export. Verify browser hydration, exported 404
behavior, and client navigation payload URLs. Then measure the
protected workload with the actual bundle mounted. See [P04 tasks](../tasks/p04.md).
