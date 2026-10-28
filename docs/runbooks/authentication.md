# Request-scoped authentication design

What: separate session verification, local identity mapping and authorization; coalesce only
authentication within one bounded GraphQL operation. Why: preserve immediate per-request local
disablement, prevent alias-driven provider fan-out and keep public reads independent of Ory.

The application credential/authentication/scope slice is unit/race verified. Real session adapter,
proxy and protected endpoints remain pending; this document is not their acceptance evidence.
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
