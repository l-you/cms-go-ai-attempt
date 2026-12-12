# Jobs, media, and AI

This document defines external-effect workflows. These paths are durable, bounded, and isolated
from the API memory budget.

## Job lifecycle

Valid transitions are:

```text
QUEUED -> RUNNING -> SUCCEEDED
                  -> FAILED
                  -> OUTCOME_UNKNOWN
QUEUED -> CANCELED
RUNNING -> CANCELED only before external dispatch
RUNNING -> QUEUED only through the proven no-effect retry gate (ADR-0009)
```

`FAILED` means the effect is known not to have completed or the returned result was rejected.
`OUTCOME_UNKNOWN` means an external paid or non-idempotent effect may have completed but the system
cannot prove which result belongs to the attempt. It is never retried automatically.

Workers claim ready rows using `FOR UPDATE SKIP LOCKED`, assign a unique lease owner, increment the
attempt number, and commit before doing work. Heartbeats extend leases with compare-and-set on job
and owner. Completion also uses compare-and-set so an expired worker cannot overwrite a reclaimed
job.

A claim must finish its storage commit before the worker receives ownership. The current atomic
statement adapter uses an exclusively owned idle connection and rejects caller transactions.
Grant/expiry share one database clock instant after candidate locking. Current lease durations
are whole milliseconds in 1..60000. A returned snapshot never replaces fresh owner/attempt/expiry
checks at dispatch or result application. Expired undispatched attempts close as FAILED with
LEASE_EXPIRED before a fresh owner/attempt is atomically committed. Reclaim rechecks the dispatch
marker when updating the old attempt; a concurrent committed marker prevents replacement.
Expired dispatched attempts are excluded from automatic reclaim. QuarantineExpired locks one
requested-kind expired marked job, then its exact open head, then checks DB time. It atomically
closes job/head as OUTCOME_UNKNOWN/LEASE_EXPIRED with matching finish time and no new attempt.
A fresh renewal, unmarked attempt or terminal job is untouched; unknown never becomes claimable.
Runtime writers lock the job before its
attempt to preserve one lock order. Dispatch, heartbeat and terminal completion capture the
authorizing clock only after both locks, so an attempt-lock wait cannot extend stale authority.
See the job persistence runbook for verified scope.

Active-owner terminal failures use numeric KNOWN_FAILURE2 -> FAILED or UNCERTAIN_EFFECT3 ->
OUTCOME_UNKNOWN. The latter requires persisted dispatch evidence. Both require a fresh exact
lease after job and attempt locks, one atomic finish instant and retained immutable history.
LEASE_EXPIRED1 is reserved for expiry reconciliation. These storage classes do not replace
provider-specific evidence or the retry classification below.

## Retry classification

- Validation, authorization, moderation, unsupported input, and ordinary provider `4xx` are
  permanent.
- `429` and explicit provider responses proving no generation occurred are retryable with bounded
  exponential backoff and `Retry-After` support.
- Network loss, timeout after dispatch, process crash after dispatch, or ambiguous provider `5xx`
  for a paid generation becomes `OUTCOME_UNKNOWN` unless the provider documents and accepts a
  stable idempotency key for that exact endpoint.
- Local projection/index jobs are idempotent and may be reclaimed automatically.

The OpenAI Go SDK is configured with `WithMaxRetries(0)` for paid generation. Application policy,
not SDK defaults, owns every retry and records every attempt.

Implementation semantics: [ADR-0009](../adr/0009-retained-attempt-retry.md). Five total claims
include expired undispatched claims. Attempts1..4 use1/2/4/8 second backoff, increased to the
provider minimum rounded upward to milliseconds. Supported delay is at most24h; larger hints
are refused, never shortened. Only explicit no-effect evidence can authorize retry. Its closed
attempt is FAILED/RETRYABLE_NO_EFFECT4 with immutable retry timestamp/delay/minimum, while the
job releases its lease into QUEUED. A due claim appends a fresh owner/attempt; generic state
transitions alone cannot authorize this edge. Queued retry cancellation preserves its failed head.
An exhausted undispatched fifth claim closes as FAILED/LEASE_EXPIRED without a sixth claim.
Unknown terminal effects never enter this path. Typed identity eligibility, fenced scheduling
and supervised native success/rejection/retry/uncertainty composition are verified locally.
Expired-marker quarantine, bounded identity polling, restricted worker role and read-only startup
validation, private identity executable/SIGTERM and actual kill/restart are verified.
Identity-worker resources are measured separately; future worker kinds remain unmeasured; see the
[worker role/configuration contract](../runbooks/worker-database-role.md).

### Identity outcome policy implementation

IdentityOutcomeExecutor settles each supervised identity claim using the verified result,
known rejection, eligible no-effect retry or current-dispatch unverified-failure fence. Unsupported
retry hints/horizons and exhausted budgets retain known no-effect failure; they never shorten a
delay or repeat a request. Parent cancellation/explicit ownership loss forbids a new settlement
call. Storage false/error never becomes nil. Nil confirms durable claim settlement, including
QUEUED retry or terminal failure/unknown, and does not assert provider success.

Only sealed validated response evidence is decisive. Outermost value/pointer evidence precedes
nested causes; unary joins are transparent, but multi-operation errors cannot turn a later lookup
rate limit into proof an earlier Create did not occur. See the worker runbook for native evidence.

## Worker concurrency

Initial per-process limits are configurable but default to:

- translations: 1;
- image generation: 1;
- SEO text generation: 1;
- social publication: 1;
- identity administration: 1;
- local maintenance/search/media verification: 2.

A semantic resource lock prevents concurrent translation of the same source revision and target
locale. Limits may increase only after provider-rate, correctness, cost, and worker-memory evidence.

## Media upload flow

1. `createMediaUpload` validates actor, filename, MIME, byte length and initial localized text.
2. The API inserts a `CREATED` upload with that text, a random temporary key and 15-minute expiry.
3. The API returns a short-lived presigned PUT URL restricted to the expected key, content length,
   checksum when supported, and MIME metadata. S3 may technically accept replay before expiry;
   only one successful application finalization is accepted.
4. The browser uploads directly to S3 and calls `finalizeMediaUpload` with the command ID.
5. Finalize performs `HEAD`, checks length/metadata, atomically marks `UPLOADED`, and enqueues one
   `VERIFY_MEDIA_UPLOAD` job. It never reads the object body in the API process.
6. The worker streams the object through size, signature, decoder, dimension, pixel, and checksum
   bounds, then copies it to a content-addressed final key outside a database transaction.
7. One transaction creates or reuses the verified blob, creates the media record and initial
   localized metadata, and marks the upload `FINALIZED`. A failed transaction leaves a detectable
   unreferenced object for cleanup.
8. The browser observes job/media state and receives stable metadata, never storage credentials.

The initial static admin uses an in-memory attempt with one command UUID.
It sends a File body directly to the returned URL with omitted credentials,
no referrer, refused redirects and the signed content type/checksum headers.
It retains completed declaration/transfer stages for retry after a lost
finalization response. After finalization, the upload ID in the page URL
restores status polling after reload. No file body, signed grant or command
is persisted in browser storage. The current picker exposes the implemented
PNG/JPEG/WebP/GIF decoders; other legacy image formats remain pending.

The initial upload declaration preserves the exact UTF-8 display basename
up to 255 bytes and rejects paths, control characters and blank or dot names.
Declared MIME is a lowercase `image/` label of at most 127 bytes without parameters.
SVG is excluded and the worker verifies the actual decoder and bytes. Length is
1 byte through 20 MiB. An optional SHA-256 digest has exactly 32 bytes.

The temporary key is `uploads/<uuidv7>`, generated independently of the filename.
A scoped command UUID binds to the filename, MIME, length and optional digest.
The base fingerprint is SHA-256 over the `cms.media.upload/v1` namespace plus a zero
byte, then the filename and MIME each prefixed by the Go signed varint of
their UTF-8 lengths, the length as a signed varint, and the 32 digest bytes
when present. Localized declarations hash the base digest with
`cms.media.upload.localized/v1`, a zero byte and length-prefixed locale, alt,
description and caption. The length is a signed varint, with -1 for null.
The old base digest remains valid for declarations stored before this change.

The application requests a SigV4 PUT grant after the intent transaction commits.
The configured path-style HTTPS endpoint determines the signed Host and key.
The signature covers the exact Content-Length and Content-Type, plus
`X-Amz-Checksum-Sha256` when supplied. The browser sends the selected file as a
known-length File body and sets the returned Content-Type and checksum header.
The browser supplies Content-Length from that body. See the
[Fetch header rules](https://fetch.spec.whatwg.org/#forbidden-request-header).

The grant rounds the earlier of the stored intent expiry and expiring provider
credentials down to whole seconds. A replay cannot renew that deadline. The
object store CORS policy allows only configured browser origins for the PUT
preflight. Keep grants out of logs. See [S3 SigV4 query authentication](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-query-string-auth.html).

The API never proxies upload/download bodies. Multipart upload is excluded initially because the
20 MiB cap does not require it. Raising the cap requires a multipart lifecycle and abandoned-part
cleanup specification.

## Media validation and deletion

Declared MIME is untrusted. Validation checks magic bytes, supported decoder, dimensions, total
decoded pixel bound, and metadata limits. SVG is excluded initially because it is active content.

Object reads use bounded buffers and timeouts. Generated and uploaded files share the same
verification pipeline.

The raster adapter verifies PNG, JPEG, WebP and bounded GIF animation. It scans up to 1 MiB for decode configuration, caps each side at
8192 pixels and caps the decoded image at 16,777,216 pixels. It fully decodes
the staged image and compares its dimensions to the configuration before
returning dimensions. These are worker budgets; the API still never decodes
image bodies. Legacy uploads accepted any image MIME. Additional formats and
animation coverage remain part of the media parity gate.

The temporary-object reader sends a signed `If-Match` for the persisted ETag
and selects `versionId` when finalization recorded a version. Before exposing
the response body, it checks the version, ETag, byte length, MIME and any
persisted SHA-256. It declines redirects, encoded content and ranged
responses. The request has a 30-second deadline that covers body reads.
Without a version, a changed ETag produces a mismatch and a missing object
produces a missing-object result. With versioning, the accepted version can
still be read after replacement of the current object. The worker must still
validate the actual bytes before publication. See the
[S3 GetObject contract](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html).

The verification operation stages the accepted bytes in a private temporary
file and removes it when the attempt returns. After a valid decode it rewinds
the staged file and sends a signed conditional PUT with `If-None-Match: *`
and SHA-256 to the final digest/length key. A successful write or an existing
key must pass a checksum-enabled HEAD check for SHA-256, length and MIME.
The operation can reuse an identical object and does not overwrite an
occupied key. PostgreSQL registration and job completion remain a separate
lease-fenced operation. See the [S3 PutObject contract](https://docs.aws.amazon.com/AmazonS3/latest/API/API_PutObject.html).

Delete first checks all retained revision and author references. An accepted delete marks the media
unavailable. When no media record references its blob, it emits a blob-deletion job with a recovery
delay. The job rechecks references before deleting. Failure remains visible and retryable.


The current kind-7 queue uses an initial recovery delay of 24 hours.
A last-media retirement and its cleanup request commit together. A new
registration sharing the blob cancels pending cleanup while holding
the blob lock. The execution protocol must also fence uploads that have
already written S3 bytes but have not yet registered a media identity.
Process recovery and external delete require further implementation.

Expired temporary uploads are listed from database state, not an unbounded bucket scan. S3
lifecycle rules provide defense in depth but do not replace application reconciliation.

## Translation workflow

Translation accepts only the numeric `POST`, `AUTHOR`, `TAG`, and `MEDIA` subjects. This replaces
the legacy arbitrary collection name with a closed contract. The translated fields are:

- post: title, Markdown content, SEO title, and SEO description;
- author: name and biography;
- tag: display title;
- media: alt text, description, and caption.

External links are not AI-translated because legacy did not expose `AutoTranslate` for them.

`post_kind` is never an AI output field. After translation, Go derives its numeric value from
target content and validates the matching title rule. A translation crossing the 255-scalar
boundary changes kind; the worker cannot preserve a source kind that no longer matches.

### Input

A post translation job contains IDs only:

- source translation revision ID;
- target locale;
- expected target revision ID, nullable when missing;
- prompt policy version;
- requester CMS user ID;
- publication intent derived from the source at queue time.

The worker re-reads the immutable revision and current pointers. It does not trust a raw document
blob stored in job payload.

Author, tag, and media translation jobs instead store subject ID, source locale, target locale,
immutable source metadata revision ID, and expected source/target row versions. The worker reads
the immutable source and checks both current localized rows before dispatch and apply. Successful
compare-and-set atomically appends a typed metadata snapshot, moves current state, updates search
where applicable, and records provenance. These entities preserve immediate visibility without
drafts; a changed source/target produces a typed stale result.

### Provider request

Only translatable fields are sent. Internal IDs, users, audit data, provider credentials, job
diagnostics, and unrelated relations are excluded.

The Responses API uses strict Structured Outputs with a generated JSON Schema matching exactly the
allowed fields. Model and reasoning settings are explicit configuration recorded on the attempt.
Migration parity starts with the legacy model behavior; model upgrades require a fixed multilingual
fixture evaluation and separate documented change.

### Validation

The worker validates before any content pointer moves:

- output schema and exact field set;
- required/non-empty values;
- Unicode scalar length limits;
- Markdown parser acceptance and reversible subset;
- unchanged code spans, fenced code, placeholders, and stable link tokens;
- every `micro_post://` and `external_link://` target exists;
- source revision remains the expected source;
- target draft/published pointer has not moved beyond the expected target revision.

### Apply

A valid result creates an immutable AI-origin revision. When the source revision remains published
and the queued intent is auto-publish, the transaction publishes the target revision immediately,
updates search, and records audit/provenance. Otherwise it becomes the current target draft.

The preceding draft/publication rule applies to posts. Non-post metadata applies immediately with
its own immutable history under the version checks above; it has no publication pointer.

No AI result overwrites a newer human revision. A stale result finishes with a typed stale outcome
and remains inspectable without becoming current.

## AI SEO text workflow

The job references an immutable translation revision, expected current pointer, requested field,
locale, and prompt policy. It sends only title, Markdown content, and resolved author display names.

Structured output returns the requested plain-text fields only. Local validation enforces:

- title length 30–60 Unicode scalar values;
- description target 100–155 and hard maximum 160;
- no Markdown or surrounding quotes;
- one line per field;
- prompt-policy tone and punctuation invariants covered by fixed fixtures.

Applying accepted output creates a new translation revision. If the expected pointer moved, the
result is stale and remains inspectable without changing content.

## AI image workflow

The job references an immutable translation revision, its expected current pointer, and expected
SEO media. The worker:

1. derives a bounded prompt input from canonical content;
2. asks the configured text model for an image prompt using a versioned policy;
3. records the prompt-generation response;
4. invokes the configured image model with automatic retries disabled;
5. accepts base64 output only;
6. rejects decoded data above 20 MiB before allocation/copy growth;
7. validates signature, MIME, dimensions, and pixel bound;
8. stores the object by content hash through the media pipeline;
9. creates localized media metadata;
10. creates a new translation revision carrying the generated SEO media only when the expected
    pointer is unchanged;
11. publishes that revision only when the referenced source is still the current published
    revision; otherwise it becomes a draft or a typed stale result.

No provider-supplied URL is fetched. This removes the legacy SSRF and unbounded-download path.
Filenames and keys are deterministic; wall-clock milliseconds are not identity.

## AI retention

Default retention:

- provider IDs, model, policy, usage, hashes, size, timing, and outcome: durable audit metadata;
- full prompt and output: 30 days, encrypted at rest when stored;
- secrets, auth headers, cookies, and raw HTTP dumps: never stored;
- rejected image bytes: never retained unless an owner starts a time-bounded diagnostic capture.

Changing retention is an owner-level configuration and audit event. Cleanup is a durable job with
counts and failure reporting.

## Social publication

Social intent is captured in an explicit publication record tied to a published revision. The
worker uses the immutable revision, stores the provider external ID, and never marks success before
receiving a positive provider result.

Ambiguous delivery becomes `OUTCOME_UNKNOWN`; only an owner may resolve or retry it. Publishing a
new revision does not silently republish unless a new publication intent exists.

## Identity administration

`PROVISION_IDENTITY` and `DEACTIVATE_IDENTITY` run only in a worker that can reach the private Ory
Admin endpoint. Payloads contain stable IDs and normalized traits, never plaintext passwords. Ory
recovery/invitation flows establish credentials. Worker input ports use a closed copied typed
provision/deactivate command, never raw JSON. Immutable input reads do not grant dispatch authority;
the after-lock owner/attempt/expiry fence remains mandatory. Provider responses are redacted, and retries
resolve the stable external command ID before creating anything.

Local user disablement is synchronous and authoritative for CMS access. Ory deactivation is a
durable follow-up effect; failure keeps the job visible but cannot re-enable CMS access.


Private provider failures expose closed typed response evidence, separate from job error classes:
rejected (1), retryable (2) and uncertain (3). A complete bounded ordinary 4xx response may establish
rejection; 429 carries validated Retry-After eligibility/minimum delay. Invalid or unrepresentable
hints block automatic retry rather than silently shortening that delay. Broken/partial responses
remain uncertain even when a 4xx header was received. These facts do not replace lease/dispatch
fences, stable-command reconciliation or durable retry limits. Provider bodies/headers are never
application job payloads or diagnostic output.


An uncertain provision Create may perform one positive read-only stable-command lookup within
the still-active caller context. Verified positive facts may complete the same claim; a negative
or unavailable lookup never authorizes a second Create or disproves a possibly completed effect.
Generic unverified failure settlement reads the exact locked current dispatch marker before
selecting known failure versus unknown. This per-attempt evidence does not prove a provider
identity never existed; verified outcomes retain their own fenced result path.

## Cancellation

Cancellation is cooperative. A queued job cancels immediately. A running job may cancel before
external dispatch. After dispatch, cancellation cannot claim the effect did not occur; the attempt
must reach success, failure, or unknown based on evidence.

## Observability

Each job and attempt logs stable IDs, kind, state transition, lease timing, provider request ID when
safe, duration, retry class, and bounded usage. Logs never include full content or prompt bodies.
Metrics use bounded labels: job kind/state/error class, never entity IDs or locale-generated text.

## Binary delivery decision (owner, 2026-11-19)

The final blob bucket stays private. Verified live media is delivered through
short-lived signed S3 GET URLs with a 60-second maximum validity. API services
return/redirect to the URL and never proxy object bodies. A grant already issued
may remain usable until its original expiry even after the media is retired;
the owner accepted this bounded revocation delay. Public CDN URLs are not the
initial delivery contract. Credential expiry may shorten a grant, never extend
it. Signing secrets and signed URLs must not enter logs or persistent browser
storage. The API's final-bucket identity requires read-only object access;
worker write permissions remain distinct. Physical deletion's version/key
contract is still a separate open decision.

## Animated GIF verification limits (owner, 2026-11-19)

Preserve original GIF bytes and animation. Accept at most 1024 frames and
16,777,216 cumulative logical-canvas pixels: canvas width * canvas height *
frame count. The existing 8192-per-side and static canvas pixel caps still
apply. For example, 512x512 allows 64 frames. This is an approved bounded
compatibility difference from the legacy image/* upload declaration.

Preflight the GIF block framing and every image descriptor before retaining
frames in the standard-library DecodeAll. Reject out-of-canvas geometry,
excess frame/pixel budgets and truncated framing before decode allocation.
Then DecodeAll validates actual pixel streams in every frame, including
later frames that Decode would not inspect. API processes never decode GIF
bodies. Other animation/container formats remain explicitly unverified until
their own complete validator exists; this is not a claim of all-format parity.
