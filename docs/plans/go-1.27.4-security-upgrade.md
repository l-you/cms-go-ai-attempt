# Go1.27.4 security upgrade

Status: Accepted by the owner on2026-11-19; toolchain/security checks locally verified.
The prepared patch is applied, including the Dev Container feature pin.
No existing container rebuild/replacement is authorized or performed.

## What

Apply the [prepared17-file patch](go-1.27.4-security-upgrade.patch): update root/tool
module directives, strict Task/CI checks, active environment documentation and the
Dev Container Go feature to1.27.4. Pin CI to the inspected official multi-platform
image `golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d`.
Historical measurements and reports retain their original compiler version.

Validate with the official auto-downloaded Go toolchain inside the existing
matching Dev Container. This needs no host-tool installation or container rebuild.
Rebuilding/replacing that existing container is not included in this proposal.
The new feature pin applies when an independently authorized environment creation
or rebuild eventually occurs. Root/module Go minimums also select the patched
compiler through the normal Go toolchain mechanism.

## Why approval is needed

CONSTRAINTS.md explicitly says “Go 1.27.3 exactly until a dedicated upgrade”. The environment rules also require
approval before changing Dev Container configuration. This is that dedicated,
reviewable upgrade; the broad implementation authorization does not silently
change those boundaries. It does not lower any quality or memory threshold.

## Evidence and limits

The pinned govulncheck1.10.0 reports GO-2026-6859 for root and native/test builds
using Go1.27.3. Its database timestamp is2026-11-11T02:51:11Z. The
[official advisory](https://pkg.go.dev/vuln/GO-2026-6859) identifies1.27.4 as fixed;
[release history](https://go.dev/doc/devel/release#go1.27.4) records the security
release on2026-11-10.

The advisory's trigger requires HTTP/1, MaxBytesReader/MaxBytesHandler and concurrent
body reads/header writes. Current CMS GraphQL installs JSON POST only and buffers
its bounded body with io.LimitReader before execution. Auth proxy buffering also
uses io.LimitReader. Gqlgen's MaxBytesReader call is in its multipart transport,
which this handler does not install. Therefore current application exploitation
is not demonstrated by the broad symbol report. No security waiver or suppression
is proposed: the scanner gate remains failed until the patched toolchain is used
and verified. This distinction is recorded in the scan report.

## Verification after approval

Recheck the running container mount and Go version; use Go1.27.4 for all commands.
Run scanner positive/negative regressions and actual root/native scans, module
reproducibility, strict lint, unit/race and real native suites, SQL/gqlgen/admin
codegen drift and migration checks required by the existing workflow. Rebuild
ordinary API/worker binaries and rerun the current public/protected resource
probes without changing their limits, offered load or report aggregation. Keep
final full mixed acceptance explicitly open until that full workload exists.
A security fix is not proof that the16 MiB budget passes.

## Data, compatibility and rollback

No schema migration, stored data rewrite, API contract or production operation is
needed. Runtime/compiler fixes can change behavior, code generation and resource
usage; those checks are required, not assumed. The unapplied patch passes
`git apply --check --unidiff-zero` on its recorded working-tree base. Rebase/review it if the
source changes before approval; do not blindly apply stale context.

Reverting the patch/toolchain restores the old pin but also restores this known
scanner finding. Such a diagnostic rollback is not security acceptance or a
production release approval. No production access, deployment, push or write
permission is requested here.

Owner approval resolves the permission requirement described above. Historical
pre-approval evidence remains unchanged; acceptance requires actual checks below.

Actual verification, failures and preserved boundaries are in
[the upgrade report](../reports/p01-go1274-2026-11-19.md). Both RAM gates remain
failed; this accepted upgrade does not establish full CMS/resource completion.
