# ADR-0003: Ory identity with CMS authorization

Status: Accepted with the specification baseline `d22b1fe` on 2026-10-28.

## Context

Identity/session security and editorial permissions have different owners. Authenticated legacy
users can edit all content, while user and operational administration needs a narrower role.

## Decision

Ory Kratos owns credentials, browser flows, recovery, verification, and sessions. CMS maps Ory
identity IDs to active users with the closed roles `OWNER` and `EDITOR`. The first imported user
ordered by `(created_at, id)` becomes owner; remaining users become editors.

The static admin uses same-origin Ory public browser flows and authenticated GraphQL requests.
Application use cases authorize independently of UI action visibility. Public registration is
disabled. Missing mappings, disabled users, and unknown roles fail closed.

The API binary has no Ory Admin adapter or network route. Owner provisioning/deactivation commands
write durable jobs; a private worker or importer calls Ory Admin. Local disablement is immediate.

## Alternatives

- Implement password/session management in CMS: expands the security surface without a need.
- Put roles in mutable Ory traits: moves domain authority away from the CMS transaction boundary.
- Expose Ory Admin behind the browser proxy: contradicts the private-network requirement.
- Call Ory Admin synchronously in resolvers: couples request availability to private admin effects.

## Consequences

Ory requires a separate database, backups, and a restore drill. Provisioning needs stable external
IDs and reconciliation after partial outcomes. Authentication outage affects protected operations;
published reads remain available. Password import requires an actual selected-Ory login fixture.

## Contracts

[GraphQL/auth](../specs/api-auth.md), [jobs](../specs/jobs-media-ai.md), and
[migration](../specs/operations-migration.md).


## Owner-approved safety addition — 2026-11-03

What: ordinary user-management commands cannot disable or demote the last active CMS OWNER.
Another persisted active OWNER mapping must exist first; queued provisioning without a completed
mapping does not count. Owner answer: "Так, захистити останнього OWNER".

Why: prevent administrative lockout, including two concurrent commands each assuming the other
owner remains. Count current local OWNER/active rows and apply authority-reducing changes in one
transaction under a common serialization guard, with consistent lock order and fresh requester/
target checks. A stale request principal or a non-atomic count cannot satisfy this requirement.

Status: decision approved; implementation/SQL concurrency acceptance belongs to P03.04d.
Bootstrap/import and production access/write enablement keep their separately approved boundaries.
