# Administration source rules

Follow root AGENTS.md, accepted admin/API specifications, and CONSTRAINTS.md.

- TypeScript/TSX source only. Use the pinned pnpm, TypeScript, and Biome versions.
- Keep source at most 100 columns, 80 physical function lines, and 250 physical file lines.
- Use shadcn primitives and Lexical when UI is introduced; Markdown remains canonical.
- The administration app is a static Next export; no server-only feature or production Node.
- Do not copy server authorization into UI logic. GraphQL/Ory remain authoritative.
- Store authenticated data only in memory; clear it on logout or principal change.
- Use root Taskfile lint/typecheck/test commands and real-browser checks for UI changes.
- No suppression comments, explicit any, JavaScript configs, skipped tests, or placeholder views.
