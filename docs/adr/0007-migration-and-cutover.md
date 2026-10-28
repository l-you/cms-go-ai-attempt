# ADR-0007: Read-only migration and one controlled cutover

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

## Context

Legacy contains localized records, revisions, relations, files, credentials, and author intent in
Git history. The new GraphQL interface is allowed to differ, but content and access must survive.

## Decision

Keep the pinned `cms/` git submodule read-only. Before porting each behavior, record the source
path and relevant history. Import into the new system with stable ID mappings, checkpoints,
idempotent phases, anomaly reports, and read-only legacy credentials.

Preserve legacy PBKDF2 parameters in Ory's import representation, validate a known synthetic
password through the selected Ory release, and prove rehash after successful login. Sessions are
not imported. Protect and expire temporary credential exports.

Rehearse before production. Freeze legacy writes, run final incremental import, verify with new
writes disabled, and obtain explicit cutover approval. Enabling new writes is the irreversible
boundary; later rollback needs a data-reconciliation decision.

## Alternatives

- Dual writes: adds consistency failure modes and contradicts the selected single-cutover scope.
- Modify legacy during extraction: makes migration evidence and rollback harder to trust.
- Assume a matching hash string proves authentication: misses parser, salt, and rehash behavior.
- Treat backup creation as recovery proof: a restore drill is required.

## Consequences

The importer must cover historical as well as current rows and preserve references to media.
Production credentials, snapshots, object access, deployment, and write enablement need explicit
owner authorization. Consumer contract fixtures and read smoke tests are prepared in cms-go;
changes to external consumer repositories need separate scope authorization.

## Contracts

[Operations/migration](../specs/operations-migration.md) and
[requirements](../specs/requirements.md).
