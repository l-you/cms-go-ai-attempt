# P04 external-link shared-schema verification

Scope: PostgreSQL shared targets, immutable snapshots and exact uniqueness. This is
neither the external-link API/editor nor final P14 API resource acceptance.

| Check | Actual result |
| --- | --- |
| Atlas replay of 20261107000300 | No diagnostics |
| Local Atlas apply and codegen/checksum drift | Pass |
| Strict Go lint and gofmt/goimports drift | Pass |
| Source limits, architecture and Go race | Pass |
| Focused schema/concurrency acceptance | Pass |
| Final PostgreSQL integration race suite | 22.875 s, pass |
| Initial full native Ory race suite | 95.769 s, two password-settings failures |
| Focused repeat of those two native cases | 2.936 s, pass |
| Full native Ory race repeat | 50.182 s, pass |

## Exact data and transaction evidence

A 96,020-byte canonical target is persisted and read unchanged. Exact duplicate inserts,
same-statement duplicates and reclamation of a retired row's current URI fail. Different
targets sharing a SHA-256 lock bucket remain valid; target equality uses full C-collated
text, not a unique digest or a truncated URL.

Twenty started writers leave exactly one committed root, immutable snapshot and metadata
change. Backend PIDs demonstrate real lock waits before the holder commits. Duplicate
inserts and competing updates are verified at Read Committed, Repeatable Read and
Serializable. Distinct same-bucket inserts pass after the necessary fixed-snapshot retry.
A released old URI waits on its old bucket: Read Committed accepts the newly free target,
while fixed snapshots restart before accepting it. The release fixture deliberately uses
different old/new buckets so the old-bucket fence is exercised.

Shared heads require matching immutable fields and sequential versions. Restore rejects
a foreign snapshot even when its historical target and retirement fields are identical.
A deliberately constructed future-version source fails deferred constraints and rolls back.
Selected active/retired state is preserved; current uniqueness is rechecked after another
link claims a historical URL. Previous-schema upgrade preserves existing accepted metadata.

## Retained native recovery issue

The first full native suite failed TestProvisionedIdentityNativeRecovery with a settings
request deadline and TestProvisionedIdentityBrowserRecoveryThroughAPI with EOF during
password enrollment. Both then passed together, and a complete unchanged suite passed.
The 5 s fixture password-setting budget, provider policy and scheduling cap were not changed.

Post-failure container counters showed no OOM kill or CPU-throttle events. No trace captured
the causal runtime/provider state during the failure, so its cause is unproven. The pinned
[Kratos password-policy defaults](https://raw.githubusercontent.com/ory/kratos/v26.2.0/driver/config/config.go)
enable an external breach lookup and ignore its network errors by default; the repository
does not override those fields. That is a diagnostic lead, not evidence that this lookup
caused the observed timeout/EOF. No password policy was disabled or mocked.

P14 retains a follow-up to diagnose these observed settings failures without weakening
security or request budgets. Later passing tests do not erase the initial failure.

## Remaining boundaries

Localized title history, restricted commands/grants, public/editorial GraphQL, defaults,
the editor/browser flow and full content/write/media/AI resource mix remain open.
This migration was applied only locally. No production access/apply, write enablement,
container lifecycle change or push was performed.
