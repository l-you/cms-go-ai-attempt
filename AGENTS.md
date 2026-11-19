# Overview

RevoTale CMS is a strict, lightweight Go rewrite of the upstream Payload CMS. PostgreSQL is the
system of record; gqlgen exposes GraphQL; Ory Kratos owns identity/session; CMS owns RBAC; S3 owns
objects; a static Next.js application provides administration.

The `cms/` git submodule is read-only evidence for behavior and Git history. Never reproduce
Payload framework structure when an explicit Go domain model is clearer.

# Base Policy Links (Load First)

- https://github.com/RevoTale/agent-docs/blob/main/doc.md
- https://github.com/RevoTale/agent-docs/blob/main/modules/common/doc.md
- https://github.com/RevoTale/agent-docs/blob/main/modules/taskfile/doc.md
- https://github.com/RevoTale/agent-docs/blob/main/awesome/index.md

Load matching Go, Node.js, TypeScript, React, and Next.js modules when those source boundaries
exist. Local rules and owner-approved specifications remain authoritative for this repository.

# Project structure

```text
<repo-root>/
  AGENTS.md
  CONSTRAINTS.md
  docs/
    STATUS.md
    WORKLOG.md
    specs/
    adr/
    plans/
    tasks/
    runbooks/
  cmd/
  internal/
  db/
  admin/
  cms/                  # read-only submodule
```

Directories after `docs/specs/` are created only when their workflow gate opens. Add nested
`AGENTS.md` files for `admin/`, Go services, and migration tooling once those boundaries exist.

# Strict rules

## Session start and recovery

1. Read `CONSTRAINTS.md`, `docs/STATUS.md`, and the narrow owning specification.
2. Inspect `git status`, the pinned `cms/` revision, and recorded verification evidence.
3. Resume the exact current gate; conversation summaries are not authority.
4. Do not infer approval from code or intent. Approval must be recorded in durable status/specs.

## Gated workflow

The mandatory order is capability map -> specifications -> plan -> atomic tasks -> TDD
implementation -> verification -> migration/cutover.

Stop after each gate and obtain explicit owner approval. Do not create artifacts belonging to a
later gate. Current state is recorded in `docs/STATUS.md`.

The owner explicitly approved the current rewrite plan/task gates and autonomous TDD execution on
2026-10-28. Continue the ledger without repeatedly requesting those approvals. Material requirement
changes, production access/deploy/write enablement, and Docker lifecycle retain their boundaries.

The owner approved the dedicated Go1.27.4 upgrade and continued functional implementation
with an open early RAM gate on2026-11-19. Follow the updated implementation plan;
20MiB/full mixed workload and all final checks remain mandatory. The upgrade may
change the Go feature pin but does not authorize rebuilding/replacing this container.

The latest owner instruction on2026-11-19 continues autonomous work without goal mode
or per-task stops, with an API20MiB ceiling. Every final check remains mandatory.

## Architecture and quality

- Follow `docs/specs/` and `CONSTRAINTS.md`; never weaken them to pass a change.
- Keep `internal/core` independent of gqlgen, pgx/sqlc, Ory, S3, providers, and Next.js.
- Use strict Go, TypeScript, and PostgreSQL types. Closed internal sets are numeric/enums.
- Canonical content is Markdown; Lexical is a reversible editor adapter.
- Use Atlas Community/self-hosted, pgx, sqlc, gqlgen, shadcn/ui, Lexical, and Woodpecker.
- No GitHub Actions, generic Bash wrappers, hidden workflow extensions, or Node production runtime.
- Keep API `VmHWM` at or below 20 MiB under the specified workload. Report, never hide, misses.
- Use `testing/synctest` only for deterministic internal concurrency, never real I/O substitution.

## Source CMS

- Never edit files inside `cms/` or advance its gitlink unless explicitly requested.
- Before porting behavior, inspect matching code and relevant Git history.
- Record every intentional compatibility difference in the owning specification or ADR.
- Avoid recursive submodule initialization because legacy repositories contain nested references;
  initialize only the required pinned `cms` submodule unless explicitly directed.

## Development and checks

- Run project commands inside the matching `cms-go` Dev Container.
- In the existing pre-upgrade container use `GOTOOLCHAIN=go1.27.4` explicitly for workloads; its installed default remains1.27.3 until a separately authorized rebuild.
- Reuse the matching running Dev Container. If stopped or missing, run `devcontainer up --workspace-folder <project-path>` with the installed CLI and existing configuration. The owner authorized this workflow for the cms-go goal on 2026-11-13, including configured dependencies and lifecycle commands.
- Ask before rebuilding or replacing an existing container, deleting containers or volumes, or changing the Dev Container configuration, unless the task already authorizes the action.
- Use Taskfile commands once they exist. Until then, report unavailable checks precisely.
- Generated files are regenerated and drift-checked, never manually edited.
- Finish generation before lint/build/test: gqlgen temporarily replaces generated packages.
- Use TDD for behavior changes and real PostgreSQL/S3/Ory integration evidence at boundaries.
- Use `task test:integration:ory` for native Ory acceptance: its two-case scheduling cap matches
  Woodpecker and bounds shared-fixture acquisition. Combined native packages use `-p=1 -parallel=2`.
  Operation timeouts and internal 20-connection contention remain unchanged.

## Documentation and Git

- Every non-trivial change updates `docs/WORKLOG.md` with **What**, **Why**, verification, and gate.
- Update the canonical specification, ADR, runbook, plan, or task in the same change when affected.
- Commits are small and atomic. Commit bodies include `What:` and `Why:`.
- The owner has authorized commits in this repository. Never push without separate permission.
- Never commit a change whose required verification is missing unless the commit and status clearly
  mark a non-runnable documentation-only gate.

# Working Agreements

- Be brief, factual, and explicit about verified versus proposed behavior.
- Ask only when ambiguity materially changes architecture, security, data, public behavior, or scope.
- Preserve unrelated user changes and report exact files changed and checks run.
- Do not use Python or create Python scripts without explicit permission and justification.
- Do not modify legacy CMS, push, deploy, migrate production, or cross an irreversible cutover
  boundary without explicit authorization.
