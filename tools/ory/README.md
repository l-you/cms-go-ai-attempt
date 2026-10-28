# Pinned Ory fixture executable

What: official Ory Kratos v26.2.0 Linux arm64/amd64 archives and extracted executable hashes.
Why: real identity integration must run reproducibly in the existing Dev Container without starting
another container or trusting an unpinned installer.

Source: [official release](https://github.com/ory/kratos/releases/tag/v26.2.0),
published 2026-03-20 14:10:32 UTC, commit 9d7085948039ffb8960160d4979f71527b5cf4d5.
Archive digests match the official release asset metadata. Binary digests were independently
computed after verified extraction; only the named kratos entry is extracted.

Run task ory:install, then task ory:check. The Dev Container post-create hook persists this tool
for the next owner-controlled creation; no container was rebuilt by this change. Runtime checks
verify the extracted binary, not merely the cached archive.

The official binary reports v26.2.0 and upstream Go 1.26.0. This pin enables a local fixture;
production vulnerability/image acceptance and deployment remain separate unverified gates.
No server is started, database migrated or account created by either tooling task.
