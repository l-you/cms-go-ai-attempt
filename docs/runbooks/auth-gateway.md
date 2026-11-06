# Public browser auth gateway

What: internal/transport/authproxy implements a narrow bounded browser gateway.
Why: Ory public routes include private redirects and methods the CMS does not expose.

## Current acceptance

Exact route policy and real HTTP transport tests pass. The gateway is mounted in the API with
the same session lookup bucket used by GraphQL. Native protected API acceptance remains separate.
Per-IP abuse buckets and actual native Ory browser protocol behind the gateway pass locally. Real browser,
protected GraphQL and resource acceptance remain separate.

NewHandler receives only a validated upstream public-service origin, canonical browser origin and
positive timeout at most five seconds. It never receives an Admin origin. Public HTTP origins are
restricted to localhost/loopback; deployed public origins use HTTPS. Configured private HTTP
transport is allowed. Do not derive either origin from incoming requests.

## Boundaries

- Exact route/method allowlist in routes.go; native/Admin/registration/extra session paths deny.
- Exact canonical Origin for POST and every supplied Origin; originless callback GET remains usable.
- Twenty active requests before body allocation, no wait queue; the next request receives 429.
- Incoming body 16 KiB, query 4096 bytes, response body/headers 64 KiB, lifetime at most five seconds.
- ResponseController sets actual read/write deadlines even for rejected requests.
- HTTP/1 and disabled keepalive prevent reused-connection GET retries; no redirect or environment proxy.
- Outgoing network scheme/authority use immutable configuration; Host is the canonical public host.
- Only Accept, validated content type, validated Origin and selected credentials are forwarded.
- Only exact session/continuity/derived-CSRF cookies pass; cookie+bearer ambiguity and duplicates deny.
- Response cookies require configured names, root path, Secure, HttpOnly, Lax and the canonical domain.
  Expiry and deletion survive Go cookie serialization.
- Only canonical same-origin /admin or /admin/... and allowlisted /auth GET locations pass.
- JSON public 4xx errors survive; 5xx, malformed/oversized/truncated bodies or bad cookies/locations
  return generic 502 without partial provider headers/body. Responses are no-store and nosniff.

The current native fixture proves the CSRF name uses SHA-256 of normalized public /auth/ URL:
[pinned cookie derivation](https://github.com/ory/kratos/blob/v26.2.0/x/nosurfx/nosurf.go).
Session/continuity names are pinned protocol constants, not broad prefixes.

## Runtime integration requirements

Dispatch/reject raw auth paths before ServeMux path cleaning can turn noncanonical input into a
redirect to an allowed route. Set the ordinary HTTP server header/read/write bounds too. Keep
ResponseController available through any response-writer wrapper. CloseIdleConnections during
shutdown releases the owned transport. No auth gateway call is retried after an ambiguous result.

Location validation does not validate ui.action, redirect_to or logout URLs inside JSON. The static
admin must validate those URLs before submitting credentials or navigating. It uses browser flows,
not native /api initialization.

## Verification

The gateway suite runs actual loopback HTTP and raw TCP. It verifies malformed origins/bodies,
encoded/private paths, credential filtering, secure cookie/deletion semantics, safe/unsafe redirects,
truncated body fail-atomicity, oversized headers, public 4xx preservation, stateful GET no-replay,
slow incoming body deadline, actual upstream disconnect/deadline cancellation, request-21 denial
and admission recovery. Five race repetitions pass with 92.1% statement coverage.

task validate:foundation, task generate:check, strict ordinary/integration lint and source/import
checks pass. Q-006 applies only to one fixed-origin exchange source line; a restored temporary
negative probe proves another request-controlled HTTP call in that same file remains rejected.
These adversarial transport fixtures do not substitute for the required native Ory gateway tests.

## Bounded process-local peer quotas

The gateway uses only parsed RemoteAddr, canonicalizes mapped IPv4 and strips zones. Forged XFF
does not select a key. Seven independent integer token buckets follow the specification defaults.
At most 256 peer records exist. Two-minute idle expiry is lazy and longer than every full refill;
new keys at saturation receive 429, with no live eviction/reset. Backward timestamps cannot
replenish or move the last-seen clock backwards. Production callers supply time.Now, never
request data. State is process-local; behind ingress all users deliberately share its peer IP
until an explicit trusted-proxy contract exists. Retry-After is a minimum retry hint, not a quota
availability guarantee. The session/read budget allows 200 requests/s with burst 20; this is not
a substitute for the protected/final resource probe.

Rejected requests with known or unknown body length set Connection: close before headers. Go
HTTP/1 otherwise drains unread body before sending a response; real fixed-length and chunked
slow-upload tests exposed and verify this behavior. Read/write deadlines remain active.

Five combined gateway race runs pass with 93.5% coverage, plus strict lint/source/import checks.
Protected GraphQL must separately apply the session-lookup quota before its private provider
call when wired; current gateway-only verification does not establish aggregate API abuse policy.

## Native provider compatibility

The real pinned Ory process now runs behind this actual gateway in integration tests. Its
browser CSRF/password flow, signed session cookie, private revocation and browser nonce logout
work. Logout deletes the actual cookie and old credentials subsequently fail. Typed logout
URL/nonce parsing verifies the configured public boundary and never follows a provider URL
directly. Settings/recovery/verification browser initialization and flow reads, /schemas/cms and
public errors pass. Bad signed cookies, foreign Origin, oversized bodies, private/extra method
paths and excess flow creation fail as expected. Native logs omit generated credential/email/
session/logout values in the exercised scenarios.

Joint actual Ory/PostgreSQL suites pass five race repetitions; full foundation, codegen drift,
strict lint/source/import and build checks pass. No fixture mapping, role or database remains.
The Ory runbook records separate standalone API recovery, password enrollment and loopback SMTP
evidence. Rendered UI, real browser enforcement and final mixed-load memory remain separate checks.
