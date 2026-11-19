# Candidate-source export, 2026-11-19

What: sourcesnapshot and cmd/source-snapshot in tools/security export current
Git-candidate bytes without modifying the index. The legacy cms gitlink and
coverage output are excluded. Ignored runtime data is never enumerated.

Why: history/staged scans inspect different bytes from an unfinished worktree;
scanning the whole directory could inspect unrelated authentication state.

The Linux Dev Container helper rejects authentication namespaces, symlinks in
source/destination paths, multiple hardlinks and nonregular files. os.Root
confines reads/writes; fresh output must be a direct child of repository/coverage.
The helper reports a file count, never file contents. Source mutation during an
export is not claimed as an atomic filesystem snapshot; CI runs export before
codegen/build steps that write sources. It is a development tool, not API code.

Real Git/filesystem tests cover current versus staged bytes, index preservation,
ignored/legacy exclusions, authentication state, symlinks, existing output,
external hardlinks and destination-parent escape. Added boundary tests failed
before the fixes, then passed with race detection. Independent read-only review
found no remaining issue in the documented Linux scope; cross-model review was
skipped under the autonomous goal. No external AI CLI or credentials were used.

Current-tree checks: tools/security race (securityintegration) passes;
strict default-all lint reports zero issues; root source limits pass.
Exact clean candidate: source-export race passes in1.025s, strict lint has zero findings, and root source limits pass. Scanner integration,
policy/history acceptance and hosted CI are separate from this export checkpoint.
Go1.27.3/RAM acceptance and the pending upgrade/order decisions are unchanged.
