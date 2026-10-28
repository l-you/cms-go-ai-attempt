# Local CMS identity mapping

What: cms_users maps one external Ory UUID to one CMS v7 UUID, canonical email, numeric role and
active state. Why: credentials/session ownership stays with Ory; transactional CMS authority stays
with PostgreSQL. This table and its reader do not authenticate a request by themselves.

Apply through task migration:apply inside the existing local Dev Container. The API now requires
schema version 20261028000200 and never migrates at startup. No migration was run against production.

SQL requires CMS UUIDv7, a non-nil supported RFC external UUID, unique Ory ID/email, role 1 or 2,
canonical lowercase/trimmed email, bounded mailbox bytes and finite ordered timestamps. UUID version
checks explicitly reject NULL from PostgreSQL's unsupported-variant extraction. There is no
cross-database FK into Ory and no stored credential/hash.

The core email parser accepts one plain mailbox, rejects invalid UTF-8/header/display syntax,
trims surrounding whitespace and lowercases the identifier. The SQL check enforces canonical
shape/size/uniqueness; Ory's identity schema owns identity trait validation. Ory lowercases password
identifiers in [the pinned extension](https://github.com/ory/kratos/blob/v26.2.0/identity/extension_credentials.go).
Mailbox ownership is verified through Ory flows, not by normalization.

UserReader.Find uses the sqlc-authored parameterized query. It returns inactive mappings intact,
an explicit found=false for absent identities, and redacted storage failures with cancellation
preserved in the error chain. Application authentication must require both a verified active Ory
session and an active local mapping. No protected endpoint is wired yet.

Verify with task test:integration -- -race -run TestIdentityMapping, strict Go/source/architecture
checks, task migration:replay and task generate:check. Constraint fixtures roll back; no actual
identity/account was provisioned. The schema uses PostgreSQL 18
[UUID extraction](https://www.postgresql.org/docs/18/functions-uuid.html).
