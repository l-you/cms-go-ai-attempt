# GitHub WIP checkpoint — 2026-12-12

## What

The owner requested saving all current CMS-Go work to GitHub. Preserve the
current tracked and nonignored source changes together with all existing local
commits in branch `codex/cms-checkpoint-2026-12-12`. This is a work-in-progress
checkpoint, not a completed implementation or release. The read-only legacy
`cms` submodule stays at its existing gitlink.

OS `.DS_Store` metadata is ignored. Existing dependency/runtime/build/snapshot
exclusions remain unchanged; no credentials or ignored runtime data are added.
The earlier partial generated-file staging is incorporated into the full
current working-file snapshot; no feature files are discarded or reverted.

## Why

Save the accumulated backend, schema, static admin, tag UI, tests and
operational documentation before further integration. This checkpoint avoids
publishing incomplete work as a finished `main` release.

## Actual verification and limits

- Git origin is `https://github.com/RevoTale/cms-go.git`; remote state fetched.
- Before this checkpoint, local history contained213 commits beyond origin/main.
- Read-only strong-pattern source inspection found zero private-key/API-token
  marker findings. This limited inspection is not a full gitleaks replacement.
- The previous CMS-Go Dev Container no longer exists, and the Dev Container CLI
  is unavailable. No container/tool installation, replacement or host project
  workload was attempted. Runtime, lint, scanner and browser gates were not
  rerun on2026-12-12.
- Existing passing test/resource reports remain dated historical evidence.
  The current20MiB read-subset evidence does not prove final full-mix acceptance.
- Tag create/list and optimistic edit have recorded native browser proof.
  Tag history transport is implemented; history/restore UI and retirement
  remain incomplete. The latest restore browser case is known RED because
  the Show tag history control is not implemented yet.
- Full public search/rebuild, AI workflows, complete importer, broader admin and
  final release/recovery acceptance remain open.

Push of this WIP branch is expressly authorized by the owner. Production
access, deployment, migrations, write enablement and a main merge are not part
of this checkpoint. Final push/remote equality is verified after upload.
