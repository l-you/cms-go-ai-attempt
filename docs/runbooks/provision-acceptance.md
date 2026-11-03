# Provision acceptance persistence

What: the idempotency/audit schema binds an accepted owner provision body to one immutable job.
Why: replay must identify the same accepted work, without a partial receipt or audit-free command.
Schema version:20261103000200. Runtime pgx/sqlc adapter and GraphQL wiring remain P03.04b2/c.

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

Expected adapter sequence, inside one local transaction:
1. Lock/revalidate the active OWNER through the application callback.
2. Claim actor/operation/client UUID with the canonical request fingerprint.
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
migration owner; API runtime grants, fresh actor-lock serialization, replay/conflict/contention
and acknowledgment-loss acceptance must be verified through the real adapter next. No production
role, migration or write enablement is authorized by these local results.
