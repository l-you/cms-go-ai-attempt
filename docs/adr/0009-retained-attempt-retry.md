# ADR-0009: Retained attempts and durable no-effect retry

Status: Implementation decision under the owner-approved automatic retry requirement and
autonomous plan/task gates. This records implementation semantics, not production authorization.

## What

Keep job_state values 1..6. A proven retryable no-effect response may close the current attempt
as FAILED / RETRYABLE_NO_EFFECT4 and move the job from RUNNING to QUEUED. The job retains its
attempt_count and immutable failed head until the next due claim appends a fresh attempt/owner.
No attempt is created merely to wait, and no lease/worker memory is held during backoff.

Only the dedicated typed retry path authorizes this edge. Generic State.CanTransition still
rejects RUNNING -> QUEUED without proof. Unknown terminal jobs never re-enter automatic retry.
The approved lifecycle diagram gains this explicitly proof-gated scheduling edge.

The initial budget is five total claims, including expired undispatched claims. Default delay
after attempts1..4 is1/2/4/8 seconds. A provider minimum is rounded upward to whole milliseconds
and never shortened. The maximum supported scheduled delay is24 hours; larger hints are
unsupported and cannot become an eligible shorter retry.

Persist retry_at, retry_delay_ms and retry_minimum_ms on the closed attempt. Job next_run_at
must equal retry_at; fields are bounded and coupled to finished_at. Retry attempts cannot be
claimed before that time or scheduled past budget. Closed history and terminal immutability
remain enforced.

Queued retry cancellation finishes the job without editing its already failed head. This is
distinct from active-attempt cancellation, which still requires no dispatch and a canceled head.
No false canceled attempt is inserted.

## Why

The initial-only queue constraint cannot implement the accepted429/backoff requirement.
Reopening a failed attempt loses history and weakens ownership; sleeping in a running claim
wastes capacity and couples retry survival to a process. A durable queued retry preserves
semantic deduplication, releases the lease and makes every subsequent claim a separate attempt.

Provider evidence remains application-owned. The SQL function never calls a provider; it
requires a validated plan and fresh exact ownership after job/head locks. It records only
proven no-effect retry, never a generic timeout. API roles gain no execution privilege.

## Verification boundary

Core plans, strict schema/head/history/cancellation checks, atomic scheduling and due claims
require real PostgreSQL acceptance and forward migration replay. Native rate-limit admission
before forwarding a real Ory creation must prove no early/duplicate effect. Full outcome policy,
polling, private worker role/process and kill/restart remain separate gates.
