# GraphQL cancellation before dispatch

## What and why

The P04.05c1a Go race run exposed TestGraphQLReadDeadline failing with zero
store calls and no GraphQL error. The unchanged focused test passed 100 repeats;
the original one-millisecond wall-clock test was timing-sensitive.

Inspection of the pinned [gqlgen v0.17.97 executor](https://raw.githubusercontent.com/99designs/gqlgen/v0.17.97/graphql/executor/executor.go)
confirms that its response handler returns nil when the operation context is already
canceled before response dispatch. The single-response POST transport needs a stable
CMS error envelope at that boundary.

Two deterministic pre-dispatch cases reproduce the defect: an already expired parent
deadline and an explicitly canceled parent. Both fail RED with no error list, while
zero store calls confirm no content read occurred.

The operation middleware now converts only a nil response with a canceled context
into the existing redacted REQUEST_TIMEOUT or REQUEST_CANCELED error with the trusted
request ID. Existing non-nil responses remain intact, including successful data whose
store cancels its context immediately before returning. No command is retried and no
accepted receipt is replaced merely because its context was canceled afterward.

The waiting-store unit test keeps its one-millisecond deadline and exact call/error
assertions inside [testing/synctest](https://pkg.go.dev/testing/synctest@go1.27.3).
Its fake clock advances when the in-process wait blocks; native SQL/Ory and resource
tests continue to use real I/O and wall-clock time.

## Verification

The three cancellation boundaries pass 100 race-enabled repeats: expired/canceled
before dispatch, waiting-store deadline and completed data after cancellation.
Strict Go lint, gofmt/goimports, source limits, architecture, full Go race and codegen
drift pass. Full native PostgreSQL/Ory race suites pass at 23.404/47.769 s.

The production API passed the unchanged protected-read probe: 10-second warmup,
60-second measurement, 100 req/s target and maximum concurrency 20. All 7,000 responses
were correct; measured rate was 99.9915 req/s, p50/p95/p99 10.495/25.057/29.088 ms.
Maximum independent recorded VmHWM was 16,121,856 bytes (15.375 MiB), below 16,777,216.

[Raw resource evidence](p04-link-command-cancellation-protected-resource.json) covers
the verified working tree, including the separate external-link create value and shared
tag/link fingerprint component. The new link command is not mounted in the API yet.
Binary SHA-256: 6e5cbdcba1a5a81a00a130bb66b6283d80c32515d055a5bcd74b9447ef67be25.

Production deadlines, security policy, API scheduler/GC/memory defaults, assertion
strength and request mix are unchanged. This evidence covers live/ready/publicLocales/
viewer, not final CMS writes, content, media or AI load.

## Scope

This fixes single-response POST cancellation behavior; subscriptions are not enabled.
Full CMS browser/content/media/write/AI mixed-load acceptance remains P14. The older
native Ory password-settings timeout/EOF is a distinct unresolved verification issue.
