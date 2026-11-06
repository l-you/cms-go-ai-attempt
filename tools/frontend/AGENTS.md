# Frontend quality tooling

This directory contains development-only TypeScript checks; it is not bundled into the admin.
Use the root pinned workspace dependencies, strict tsconfig, Biome, and Taskfile commands.

TypeScript 6.0.3 is pinned for the stable compiler AST API used by source checks. TypeScript 7.0.2
exposes unstable API entrypoints; adopt its replacement API only in a separately verified tooling
upgrade. No API/core runtime dependency is added by this development tool choice.

The manifest producer pins parse5 as a development-only dependency for HTML parsing. It hashes
parsed script text for CSP and original file bytes for integrity. Keep build inputs explicit.

Keep checks below the same 100-column, 80-function-line, and 250-file-line limits. Parse TypeScript
AST and comment tokens; do not infer functions or suppression comments from regex over raw text.
