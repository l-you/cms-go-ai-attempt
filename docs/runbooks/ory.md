# Private Ory configuration and local fixture

What: pinned Kratos configuration and a real native-process integration fixture.
Why: verify the provider's own behavior and database authority before wiring CMS authentication.

Run task atlas:install and task ory:install, then task test:integration:ory -- -race inside the existing
cms-go Dev Container. The fixture validates the local cms database target, copies/hash-verifies
the exact executable into its owned directory, uses constant process arguments and bounded file
roots, and creates only uniquely named temporary roles/database. Secrets are generated at runtime;
they are not committed or printed. Startup diagnostic redaction includes split DSN password values.

The test requires the existing local administrative test database account to create fixture
resources. Ory and API fixture accounts are non-superusers without create-role/create-database
authority. Ory owns only its isolated database; API can read current CMS tables. Both cross-database
denials are exercised with real logins. Cleanup stops/reaps the native process, drops only owned
resources and revokes/removes fixture roles. Native identities live only in the isolated Ory database. The mapping test temporarily commits
one owned synthetic CMS mapping for restricted cross-connection reads, then removes it.

Each fixture runs Ory's upstream migrations separately from Atlas CMS migrations. Migration has
a 30-second deadline, startup 15 seconds, the owned server 2 minutes and graceful cleanup 5 seconds.
The server uses no --dev shortcut. CLI/environment opt-out disables provider telemetry. Fixtures
default to a closed loopback SMTP address and leave the courier off. The recovery delivery case
alone enables the courier against its own loopback receiver.

## Runtime configuration

deploy/ory/kratos.json defaults both listeners to loopback, disables registration/profile editing,
uses secure Lax cookies, explicit password/code settings, bcrypt cost 12, redacted JSON logs and a
strict email-only identity schema. Roles are never identity traits. DSN, cookie and 32-byte cipher
secrets must be injected at runtime. Deployment must replace example public/UI/SMTP URLs and bind
only the intended private service interfaces. Run the courier alongside the single Kratos instance
with `serve --watch-courier`. SMTP credentials, TLS/private-network deployment and production secrets
remain operator-controlled configuration.

Public and private provider endpoint behavior is verified with native v26.2.0 on Linux arm64:
private identity listing works, missing session returns 401 and disabled registration returns 400
with error ID self_service_flow_disabled.

Kratos deliberately returns 307 from public /admin/identities (and legacy /identities) to its
private Admin URL. An HTTP client inside the private network can follow that redirect and see 200.
The fixture disables redirects and checks the exact destination. This is verified in the pinned
[redirect implementation](https://github.com/ory/kratos/blob/v26.2.0/x/redir/port_redirect.go) and
[route registration](https://github.com/ory/kratos/blob/v26.2.0/identity/handler.go).

The CMS /auth proxy must explicitly allow only required public self-service/session/schema routes,
deny both Admin and legacy identity paths before forwarding, and never follow provider redirects
to Admin. Raw Ory public listeners are not an Internet-facing gateway. The proxy and protected
request client have separate acceptance evidence in the auth gateway/authentication runbooks;
provider configuration alone never proves those composed runtime boundaries.

## Actual verification

The real configuration/role test passes with race detection, including three repeated runs.
Full implemented foundation, ordinary/integration default-all lint, source/architecture checks,
PostgreSQL integration and codegen drift pass. Post-run catalog counts show zero owned fixture
roles/databases. Woodpecker configuration lints and contains the real provider check; remote CI
execution is unverified because no push was authorized.

No container/image was started or rebuilt. Ory resource sizing, credentials import/rehash,
real browser UI enforcement, SMTP delivery and final mixed API memory acceptance remain pending.
The protected-read subset has a separate [measured report](../reports/p03-protected-resource.md).
The upstream fixture binary uses Go 1.26.0; production vulnerability/image acceptance is pending.

## Native session protocol proof

Real private synthetic identity creation and public native password login produce a token whose
whoami response identifies the correct active identity. Invalid tokens/passwords fail; private
DELETE /admin/sessions/{id} invalidates the actual token. Both listeners use owned loopback ports.

Log level is warning: the pinned [login hook](https://github.com/ory/kratos/blob/v26.2.0/selfservice/flow/login/hook.go)
logs raw session_id at info even with sensitive-value leakage disabled. Success info events are
therefore omitted. Complete captures for tested success/rejection/revocation paths assert absence
of correct/rejected passwords, email, session ID and token. This is scenario evidence, not a
claim about every possible upstream error path. Five race-enabled suite runs and strict lint pass.

Concurrent fixture ACL changes use advisory lock (763002, 2); only shared GRANT and role cleanup
are serialized. Provider startup and session tests remain parallel. External wire DTO applicability
scopes are recorded in CONSTRAINTS.md (Q004/Q007); only the Password/password G117 fixture
diagnostic is scoped.
Other JSON keys and other paths remain checked, as verified with restored negative probes.

The real mapping/state checkpoint passes joint Ory/PostgreSQL race suites ten times, then three
more after cleanup corrections. Native port reservations remain open throughout migration and
release immediately before process start. This narrows the CLI release-to-bind handoff without
retrying or skipping tests. Post-run owned mapping/role/database counts are zero.

Actual browser-flow CSRF and signed-cookie verification now pass: missing CSRF cookie returns
403, correct login issues secure HTTP-only Lax cookies, tampering and revocation deny. Flow CSRF
and cookie values are absent from captured logs. This is loopback HTTP protocol evidence; actual
browser enforcement, HTTPS proxy and admin UI acceptance remain pending.

Actual native browser login/CSRF and nonce logout now run through the bounded CMS gateway,
including actual cookie deletion, session invalidation and required public flow reads. Joint
provider/PostgreSQL race suites pass five times; full foundation/drift pass with zero owned
fixture catalog residue. SMTP/code submission and browser UI remain pending. Protected runtime has separate native
acceptance and the current-subset resource report above.


## Private identity directory

What: application IdentityDirectory with the worker/importer-only admin adapter.
Why: verify stable provider identity effects without introducing Admin dependencies or role
authority into the public API. The actual API dependency test still excludes this package.

Create sends cms schema, active state, canonical external command UUID and email traits only.
It accepts no password, credentials, CMS role or metadata. Native external-ID lookup and
uniqueness return the same identity or a safe 409 conflict. Lookup verifies schema, active state,
exact external command and expected email before returning a core UUID. This is provider
evidence, not completed CMS mapping, invitation or provisioning.

Deactivate first GETs the exact target, checks cms schema/known state and returns true if already
inactive; otherwise it PATCHes state and verifies the resulting exact identity. A native
second-schema fixture reproduces the old mutate-before-rejection defect and proves it is fixed.

The pinned provider does NOT support JSON Patch test operations: see its
[operation allowlist](https://github.com/ory/kratos/blob/v26.2.0/oryx/jsonx/patch.go) and
[identity handler](https://github.com/ory/kratos/blob/v26.2.0/identity/handler.go).
Thus preflight plus PATCH is not a schema CAS. Deployment owns a dedicated CMS Ory database/schema;
worker/importer never change schemas, and concurrent privileged out-of-band schema changes are
unsupported. Restrict Admin access accordingly. No atomic protection against such changes is claimed.

One directory admits one exchange, rejects saturation without queuing, uses HTTP/1 with keepalive
disabled, no environment proxy, redirects or automatic retries. Headers/body are each capped at
64 KiB. Timeout is positive and at most 5s; GET+PATCH share one operation deadline. Caller cancel
closes a stalled actual response. Errors expose stable classification and preserve cancellation;
provider bodies/identity traits are never diagnostic output.

Verification: go test -race -cover ./internal/adapters/ory/admin; native
task test:integration:ory -- -race -run TestIdentityDirectory. Real native create/find/duplicate,
session invalidation and foreign-schema preservation complement HTTP protocol/adverse tests.
API import exclusion, 92.5% HTTP adapter coverage and full foundation/drift/native x5 checkpoint pass.
Q007 permits only schema_id/external_id wire names; a different live snake-case tag still fails.

Application storage dispatch/fencing and atomic CMS mapping/success now have separate verified
PostgreSQL evidence in the job-persistence runbook. Claimed executor/provider/result composition now has native verification in that runbook,
including same-unexpired-lease reconciliation after canceled SQL and actual session deactivation.
Full worker scheduling/heartbeat/error policy, crash restart, first owner, API owner mutations
and recovery/invitation remain pending.

## Typed private-provider failure evidence

What: IdentityFailureError carries a copied validated IdentityFailureEvidence with numeric
`IdentityRejected = 1`, `IdentityRetryable = 2` or `IdentityUncertain = 3`. Why: workers need provider facts
without parsing arbitrary diagnostics, leaking response bodies or inventing no-effect proof.
These application evidence kinds are distinct from persisted jobs.FailureClass values.

Only a complete bounded response can establish ordinary 4xx rejection. HTTP 429 is retryable
evidence; HTTP 409 retains ErrIdentityCommandConflict for existing stable-command resolution.
GET/PATCH 404 stays explicit absence; POST 404 is rejected. Transport/protocol errors, truncated/
oversized bodies, unexpected success facts, redirects and 5xx remain uncertain. No provider
request is retried by this adapter.

Retry-After accepts nonnegative decimal seconds or an HTTP date, following
[RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3). Missing header permits ordinary
backoff eligibility with zero minimum delay. Valid future delay is preserved, not clamped down;
past dates mean zero remaining minimum delay. Duplicate, empty, malformed, overflowing or
unrepresentable hints yield RetryAllowed=false and no automatic retry eligibility. This flag
never grants dispatch/retry authority; durable attempt history, budgets and policy remain pending.
Duration representability is not an approved operational retry lifetime.

Evidence exposes no raw header/body. Error/GoString remain stable; Unwrap preserves explicitly
requested cause classification. Unknown/zero evidence and contradictory retry facts are invalid.
Actual HTTP fixtures cover POST/GET/PATCH, body truncation, absence semantics, delta/date hints,
overflow/duplicates and no implicit retries. The overflow negative control that converts an
unrepresentable hint into an eligible zero delay fails its real HTTP assertion, then source is
restored in finally.

Pinned native Ory duplicate 409 yields typed rejection while one identity remains. A miswired
public endpoint actually returns 307, rather than an assumed 404; its redirect is not followed,
evidence stays uncertain and the real Admin lookup confirms no identity was created. No
production classifier was relaxed to satisfy that corrected fixture assumption.

Run go test -race ./internal/application ./internal/adapters/ory/admin and native
task test:integration:ory -- -race -run TestIdentityDirectory, followed by foundation/drift and
sequential shared-database native checks. Typed evidence does not yet persist terminal outcomes,
reconcile uncertain results or implement durable backoff/polling/process restart.

### Provisioned identity recovery evidence

`task test:integration:ory -- -race -run '^TestProvisionedIdentityNativeRecovery$'` creates an
identity without a password hash through GraphQL and the private worker. A synthetic account receives a
code from the private Admin endpoint. The fixture verifies no stored session after a wrong code,
one session after the valid code, and still one after replay. It sets the initial password through
native settings, signs in again and reads the mapped EDITOR principal through GraphQL.

Only this fixture enables `FEATURE_FLAGS_USE_CONTINUE_WITH_TRANSITIONS=true` to consume native
JSON settings and token continuations. Production browser configuration stays as recorded above.
No recovery code is returned through CMS GraphQL. The test does not send mail. P04 still needs to
verify the browser forms, CSRF, same-origin continuations and invitation delivery.

[Kratos v26.2.0 recovery implementation](https://github.com/ory/kratos/blob/v26.2.0/selfservice/strategy/code/strategy_recovery.go)

### Same-origin browser recovery protocol

`task test:integration:ory -- -race -run '^TestProvisionedIdentityBrowserRecoveryThroughAPI$'`
exercises the standalone CMS API with pinned Kratos and the actual worker. A missing CSRF cookie
returns 403 and leaves zero messages for the synthetic recipient. A valid submit queues one
message. The native courier sends it to an ephemeral loopback SMTP receiver. The fixture checks
the envelope, decodes the plain-text MIME part and redeems the delivered code. It validates the
exact provider form actions, the same-origin settings redirect and the scoped session cookie
before setting the password. Fresh browser-protocol login through `/auth` yields the
mapped EDITOR in GraphQL. The fixture checks that recovery codes, CSRF values, cookies and the
synthetic password do not enter captured Kratos logs.

This verifies HTTP protocol and loopback SMTP delivery using explicit cookies and an owned queue.
The rendered admin UI, browser cookie enforcement and production SMTP remain separate checks.
