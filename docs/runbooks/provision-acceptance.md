# Provision acceptance persistence

What: the idempotency/audit schema binds an accepted owner provision body to one immutable job.
Why: replay must identify the same accepted work, without a partial receipt or audit-free command.
Schema version:20261103000200. Local pgx/sqlc adapter and restricted API login acceptance are verified,
including real commit acknowledgment loss. The API requires its authority probe before
listening and exposes the typed provisionIdentity mutation.
See [API database role](api-database-role.md) for exact grants and the standalone probe boundary.

## Typed records

| Record | Current invariant |
| --- | --- |
| idempotency_keys | actor/operation/client UUID primary key,32-byte body hash, closed state1/2 |
| jobs | kind9, creator equals actor, provider commandId equals globally unique job UUIDv7 |
| audit_events | action1/target1 JOB, same actor/operation/client key and target job |
| Audit metadata | exactly one numeric role1/2; arbitrary fields/PII/string/decimal roles rejected |

Operation1 is provision identity. Other operations, actions and target bindings require forward
migrations; no arbitrary operation strings or untyped result JSON are accepted. A client UUID is
scoped by actor/operation. It never replaces the globally unique accepted job/provider identity.

Implemented local sequence, inside one READ COMMITTED transaction:
1. Lock/revalidate the active OWNER through the application callback.
2. Read actor/operation/client UUID: equal canonical fingerprint replays the stable job without
   another audit; changed body conflicts. For a new key, insert its canonical fingerprint.
3. Insert an application-generated job UUIDv7 and immutable typed payload/creator.
4. Insert an application-generated audit UUIDv7, trusted request ID and numeric requested role.
5. Complete the receipt with job UUID and database completion time.
6. Commit. Deferred checks require the complete matching bundle.

The schema permits IN_PROGRESS1 only within the local transaction. COMPLETED2 means the local
command receipt is accepted, not that private provider work succeeded. Deferred validation re-reads
the final command row, binds job creator/provider ID/body SHA256 and requires matching audit/time.
No matching audit or a partial/wrong receipt fails commit. The audit's composite deferred FK also
prevents linking it to an unrelated command/receipt. Accepted job references are retained by FKs.

Canonical hash framing is the core provision-v1 frame: fixed domain prefix plus zero, role byte
and normalized UTF8 mailbox. PostgreSQL's built-in SHA256 verifies it independently; no extension
or cloud service is needed. See [binary functions](https://www.postgresql.org/docs/18/functions-binarystring.html).
Deferred checks run at commit and may be forced for rollback-owned tests; see
[constraint triggers](https://www.postgresql.org/docs/18/sql-createtrigger.html).

## Mailbox and history protection

The original job regex is insufficient for canonical provision receipts: a..b@example.test
cannot construct a Go request. Forward migration20261103000200 adds a plain-mailbox guard based on
pinned Go1.27.3 net/mail consumeAtom/consumeAddrSpec/consumeDomainLiteral/isAtext. It preserves
the existing stored-job bounds and checks dot atoms, specials and supported IP literals.
The earlier applied migration remains unchanged. Tests compare SQL with the Go parser over every
ASCII insertion in local/domain atoms plus Unicode and IP-literal cases within stored-job bounds.

Completed keys cannot change their identity/hash/receipt/time; deletion/truncation is refused.
Audit update/delete/truncate is refused. Even pending keys cannot change actor/operation/client/
hash/creation identity. Roll back the entire local transaction on failed acceptance; do not
delete the pending key to compensate. Commit connection loss may be indeterminate; recover by
replaying the same scoped key, never by assuming rollback or creating another provider identity.

## Actual evidence and limits

Run task test:integration -- -race -run '^TestProvisionAcceptanceSchema'.
Tests prove canonical Go/SQL hash agreement for requested OWNER/EDITOR, incomplete/wrong bundle
refusal, strict UUID/hash/state/JSON/request/time checks and immutable history. A fresh owned CMS
database is migrated by actual Atlas, a complete bundle commits and a second connection sees it.
Failed deferred commit removes its tentative job. Other structural tests roll back their rows.

Committed immutable test history is cleaned by dropping only its newly created isolated database.
Never disable history triggers or weaken constraints for cleanup. This schema proof uses the
migration owner. Restricted runtime grants and transport acknowledgment loss have separate
acceptance tests.
The real local adapter now verifies actor-lock serialization, replay/conflict/contention and
rollback/cancellation; these isolated SQL fixtures still use migration-owner credentials. No production
role, migration or write enablement is authorized by these local results.


## Local transaction adapter

Authored queries: db/queries/provision_acceptance.sql. Handwritten transaction/finalization lives
in internal/adapters/postgres/provision_store.go; receipt comparison and typed inserts live in
provision_acceptance.go. Application still owns authorization and calls these transaction ports.
The bounded API pool owns each connection; pgx does not automatically roll back on cancellation.
Cleanup therefore uses a fresh one-second context, independent of the canceled operation.

Run task test:integration -- -race -run '^TestProvisionStore'. Tests commit requested OWNER/EDITOR
bundles, inspect them independently, compare normalized replay, reject changed-body and active
mailbox conflicts, and verify scoped client keys across owners.20 concurrent callers produce one
job/key/audit. Actual SQL failure and cancellation roll back all three. An observed PostgreSQL
actor lock wait precedes fresh authority refusal after disable/demotion; a cancelled waiter can
retry successfully. Sessions here use fixture verified facts, not a fake PostgreSQL transaction.

Only unique violation23505 from jobs_active_semantic maps to expected ErrCommandConflict; no
receipt from another command is returned for semantic collision. Other SQL failures remain
redacted infrastructure errors with private causes preserved.
A commit error can mean the server committed: never compensate with another command ID or claim
rollback. Restricted grant evidence is recorded in the API role runbook.

## Commit transport loss

Run `task test:integration -- -race -run 'TestProvisionStoreCommitTransport|TestCommitFaultPassThrough'`.
The fixture connects a restricted API login to real PostgreSQL in an owned database. It
intercepts the pinned pgx simple-query COMMIT and uses a 64 KiB cap on backend length fields.
The local fixture disables TLS to inspect frames and redacts socket formatting. The fault
pool allows one dial. Recovery uses a fresh connection.

| Cut | Application result | Independent SQL before retry | Same-key retry |
| --- | --- | --- | --- |
| Before sending COMMIT | Unavailable, empty receipt | Zero job/key/audit records | Accepts one bundle |
| After server COMMIT and idle | Unavailable, empty receipt | One committed bundle | Returns its exact job ID |
| Pass-through control | Valid committed receipt | One committed bundle | Stable receipt |

Both cuts verify the owned backend exits. The post-commit cut withholds CommandComplete and
ReadyForQuery from pgx. PostgreSQL wire behavior follows the
[message formats](https://www.postgresql.org/docs/18/protocol-message-formats.html) and
[simple-query flow](https://www.postgresql.org/docs/18/protocol-flow.html#PROTOCOL-FLOW-SIMPLE-QUERY).

## Native acceptance

Run `task test:integration:ory -- -race -run '^TestProvisionNativeAPIAndWorkerProcesses$'`.
The test uses the pinned Ory binary, an owned Atlas-migrated CMS database and the production
API and worker binaries with separate roles. The OWNER logs in to Ory, accepts and replays
one job, receives a conflict for changed input, and hits the separate job quota on request
four. Independent SQL verifies one queued job and audit before the worker starts. The
worker completes one attempt and creates the Ory identity and active EDITOR mapping.
