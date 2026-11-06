# Request-scoped authentication design

What: separate session verification, local identity mapping and authorization; coalesce only
authentication within one bounded GraphQL operation. Why: preserve immediate per-request local
disablement, prevent alias-driven provider fan-out and keep public reads independent of Ory.

Application scopes, public session adapter, gateway and native-token protected API mapping are
verified locally. Browser UI, remaining protected budgets/cancellation and memory acceptance
remain separate; this document is not full authentication/product acceptance evidence.
The approved permission matrix remains in api-auth.md and the identity core.

Credentials are opaque bounded cookie/bearer values. Formatting never exposes them. Ambiguous,
missing, malformed or oversized credentials fail closed for protected operations. Public-only
operations perform no provider/storage authentication I/O.

The long-lived Auth service and cache contain no context fields. A request-local callback captures
the bounded operation context and passes it explicitly to its worker/adapters.

The scope must be constructed AFTER the GraphQL operation deadline is established. It captures
that shared context, which inherits HTTP disconnect cancellation. Its first protected request
starts at most one bounded worker; only principal/error are cached. Each capability is checked
again against the role. A shorter field context cancels only its own wait; the shared operation
deadline/disconnect cancels actual provider and SQL work. Cache hits recheck cancellation.

Completion is published after result/recovery writes. Worker panic values are discarded and
become a generic internal authentication failure; no value, stack or credential is logged. No
additional explicit any type is introduced. There is no cross-request cache or revocation TTL.

Mutating use cases must still revalidate active actor/role within their transaction using the
shared deterministic locking protocol; a request principal alone is not transactional authority.
Reads use the verified request identity. Entity/job ownership remains a separate application check.

## Design review

A fresh-context adversarial reviewer found two actionable flaws in an initial synchronous
sync.Once proposal: first-resolver context coupling, and waiters that cannot cancel Once.Do.
The revised design binds the operation context before scope creation and uses cancellation-aware
waits around one completion channel. The second review found no concrete issue under the stated
contract. Review stopped after two cycles. Cross-model was skipped under the owner's autonomous
execution instruction; no external CLI was used.

Real boundary and process-memory checks remain required after implementation. Unit port fixtures
and virtual-time concurrency checks do not establish provider, SQL or load acceptance.

## Application verification

Credential factories bound cookie/bearer input to 4096 bytes, reject control/separator injection
and redact both normal and Go-syntax formatting. The bound is our request budget, while character
rules follow [cookie syntax](https://www.rfc-editor.org/rfc/rfc6265#section-4.1.1) and
[bearer syntax](https://www.rfc-editor.org/rfc/rfc6750#section-2.1). Opaque values are not normalized
or accepted as identity claims.

The service uses stable external UUID mapping, not mutable email, to obtain local authority.
Malformed verified facts, absent/disabled/wrong mappings deny. Unexpected provider/storage errors
retain internal cancellation classification but redact formatting. Scope panic recovery discards
the value using only a presence check and returns a stable internal fault.

Application tests pass with race detection over five runs, 95.4% statement coverage, strict Go
lint/source/architecture and build. Virtual-time tests cover independent field deadlines and shared
operation cancellation; no real I/O result is inferred from them. Alias permissions are rechecked,
public-only reads cause zero authentication calls, canceled cache hits deny and separate scopes
perform fresh verification. No linter or any-type exception was added. See Go's
[context lifetime guidance](https://go.dev/blog/context-and-structs).

## Public Ory HTTP boundary

internal/adapters/ory/session owns only the public origin and GET /sessions/whoami. Configure a
positive timeout of at most five seconds. Plain HTTP is for the intended private service network;
HTTPS uses Go certificate verification. Origins reject credentials, query/fragment and path prefixes.
No proxy environment or redirect is used. Connections are capped at 20; headers and decompressed
body at 64 KiB. Call CloseIdleConnections during shutdown. Never log credentials or provider bodies.

Only ory_kratos_session or the explicitly selected bearer token is sent. The name follows the
[pinned provider default](https://github.com/ory/kratos/blob/v26.2.0/driver/config/config.go);
custom provider cookie naming is unsupported and must change both sides together. Validity follows
the pinned [session model](https://github.com/ory/kratos/blob/v26.2.0/session/session.go): active,
future expiry and active identity, plus CMS schema/UUID/mailbox validation. 401/403 deny; other
failures report redacted authentication-unavailable. No cross-request cache is used.

Actual native-token verification/revocation and adversarial real HTTP transport tests pass.
Actual browser-flow CSRF and signed-cookie verification also pass; browser enforcement, HTTPS
proxy/admin UI and protected API resource acceptance remain pending. Private Admin adapters must live in a separate
package and must never become API dependencies.

## Actual CMS authority evidence

The real session/mapping fixture uses a restricted PostgreSQL API account and the production
public verifier/application service. Missing mapping denies. Committed role changes take effect
on the next authentication; changing local email does not transfer or remove UUID authority.
Local active=false denies even while the provider accepts the session. Provider identity
deactivation through private JSON Patch and actual expiry in the owned Ory database also deny.
These are real service/SQL checks; the API acceptance below additionally exercises GraphQL.

Only synthetic local fixture mappings are committed temporarily for cross-connection visibility.
Cleanup registers before INSERT, deletes only the owned external UUID through a fresh connection,
and removes that row before dropping fixture roles. A session advisory lock coordinates existing
destructive SQL fixtures; no SQL transaction remains open during provider HTTP calls. Post-run
CMS user/owned role/database counts are zero. Never apply this fixture to external databases.

## Signed-cookie protocol evidence

The fixture initializes /self-service/login/browser with JSON accept, reads the real UI CSRF node
and submits the password plus token. Omitting the matching CSRF cookie returns 403. Correct
submission yields an actual signed ory_kratos_session cookie with Secure/HttpOnly/Lax/path flags.
The production verifier accepts it and rejects a changed value or the same cookie after private
session revocation. CSRF and flow/session cookie values must not appear in captured logs.

The [pinned browser flow handler](https://github.com/ory/kratos/blob/v26.2.0/selfservice/flow/login/handler.go)
requires browser CSRF; native API flows cannot replace this admin login protocol. This fixture
manually sends cookies over loopback HTTP and does not prove real browser cookie enforcement,
public HTTPS routing, proxy-origin policy or rendered admin behavior. Those checks remain required.

The actual bounded /auth gateway now passes native browser login/CSRF, signed-cookie session and
logout/cookie-deletion checks, plus settings/recovery/verification flow retrieval. See the gateway
runbook. API runtime/GraphQL mounting, loopback SMTP delivery and recovery password enrollment
are verified. Rendered UI and real browser acceptance remain pending.

## Native protected API mapping evidence

The actual api.Run composition listens on owned loopback HTTP with the real native provider and
a restricted PostgreSQL role. Both viewer aliases return the local UUID and EDITOR, then OWNER
after a committed role/email update. Missing mapping, local disablement and provider revocation
return null without errors. Re-enabling the local user restores the still-valid session before
provider revocation, distinguishing the two authorities. API/provider logs exclude runtime secrets.

The restricted fixture role reads only locales, CMS mappings and Atlas revision metadata. No
Admin adapter or private provider origin enters the public API. Five full integration race runs
pass. This is an in-process real server/I/O acceptance test, not a separate process memory result.
Signed-cookie API, measured alias coalescing and selected pre-auth budgets are also verified below.
Actual disconnect/deadline are verified below; saturated runtime shared quota is verified below; protected VmHWM remains P03.06.

## Counted native lookup boundaries

A fixture-owned HTTP forwarder relays to actual native Ory with its own bounded transport. Two
viewer aliases using the real signed browser cookie make exactly one whoami request. Tampered
and revoked cookies return null. Skipping viewer, exceeding 20 aliases and a body over 256 KiB
make zero forwarder requests; a following valid request succeeds through the same hop. This
measures provider calls directly and retains real provider verification, without a stub session.
The skipped-field/budget tests do not prove all budgets, SQL query counts or saturated quotas.
Cookie sending is manual loopback HTTP; real browser HTTPS/Secure/CSRF enforcement remains P04.

## Actual cancellation evidence

The production API is tested through real client HTTP, native Ory and PostgreSQL. A bounded
forwarder waits after actual whoami response headers; client disconnect and operation deadline
close its outbound request context. A separate test holds an intentional test-only mapping-table
lock; restricted pg_stat_activity observes the API query waiting, then disappearing while the
lock remains held. Production code does not open a transaction across provider I/O.

Disconnect observation is 1s, separated from provider 5s and operation 10s deadlines. The deadline
scenario uses operation 1s and requires REQUEST_TIMEOUT. A temporary negative control detaching
the HTTP cancellation context fails both disconnect assertions, then restores production code.
Real time and I/O are used throughout; no synctest or fake successful session substitutes.

## Runtime quota evidence

A real 128-request mixed burst targets GraphQL viewer and gateway whoami on the mounted API.
Unique opaque runtime cookies let the native forwarding observer distinguish each lookup without
logging credential values. Each rejected request causes zero native lookups; each admitted invalid
cookie reaches actual Ory once and returns 401 or nullable viewer. Gateway 429 includes admission
and quota rejection; only GraphQL RATE_LIMITED is counted as its session quota rejection.

Combined native requests before recovery must fit 20 plus one token per 5ms between client burst
release and the last observed upstream arrival. This is a conservative monotonic upper bound,
not a throughput claim. Five runs observed 26–28 against ceilings 27–30. A temporary negative
control with an independent GraphQL limiter observes 52–57 against 27–30 and fails; source is then
restored. An actual signed-session viewer succeeds after refill. All fixtures remain local and
owned. Native mapping fixtures acquire the shared advisory lock before unmapped reads as well
as inserts, preventing deliberate cancellation locks from interfering with unrelated tests.

This acceptance does not measure a separate API process or establish the 16 MiB resource gate.

## Protected process memory evidence

The actual production API child now passes the current protected-subset resource probe through
real Ory and restricted PostgreSQL. The cookie remains in the caller-owned load transport; each
viewer response must match the mapped UUID/role. See ../reports/p03-protected-resource.md and
its raw JSON for 15.515625 MiB peak, 7000 correct responses and the 496 KiB remaining headroom.
This does not establish provisioning/import, browser UI or full CMS/P14 acceptance.
