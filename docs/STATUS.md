# Project status

## Repository archival decision

The owner decided to archive this CMS-Go rewrite and use ordinary Excel with a
simpler personal architecture instead of reproducing the CMS one for one.
The owner describes this as a fully AI-generated project, with an attempt to do
almost everything through a single prompt. Active implementation is discontinued;
the unfinished tasks and verification records below remain historical evidence.
The checkpoint branch is approved for merge into main with this notice.

Last implementation checkpoint: 2026-12-12

## GitHub checkpoint2026-12-12

Owner requested saving all current work to GitHub as a WIP checkpoint.
[Scope, verification and remaining work](reports/github-checkpoint-2026-12-12.md).
No runtime checks were rerun today: matching container and Dev Container CLI are
unavailable. Earlier passing reports remain historical; tag history/restore UI
is incomplete and its latest browser case remains RED. Production remains closed.

## Current gate

Stage 5: implementation. P01 foundation is verified locally. Current API resource acceptance
passes fresh public/protected read subsets at the owner-approved20MiB ceiling. Historical16MiB
failures retain their original meaning; final mixed workload remains unverified.
P03–P07 functional implementation remains in progress; final mixed workload is unverified.

P01.11 is locally verified: all handwritten Go8929/10668=83.6989%, core943/971=97.1164%,
with actual nested tool profiles and complete compiled-source validation. Missing
nested profiles and zero-hit CLI records fail; exact isolated source passes race,
strict lint/tidy/source/CI checks. [Evidence and limits](reports/p01-nested-coverage-2026-11-19.md).
Earlier root83.8% remains root-only; hosted CI/clean-HEAD full collection are unverified.
Owner approval2026-11-19 resumes autonomous implementation: dedicated Go1.27.4
upgrade and P04-P13 continuation with open RAM acceptance are approved. P01.11
is complete; P01.12 security/toolchain checks are locally verified onGo1.27.4
in the existing container, without rebuilding/replacing it. The plan reflects
the accepted phase-order decision.20MiB/full mixed workload and all final
checks remain mandatory. SDK scanners/strict/native checks pass; RAM probes remain
FAILED at17,989,632 public /18,186,240 protected bytes. [Actual evidence](reports/p01-go1274-2026-11-19.md).
Owner instruction resumes work without goal mode or per-task stops.
[ADR-0012](adr/0012-api-memory-budget-20mib.md) records20MiB; old reports are unchanged.
Fresh20MiB probes pass:18,038,784 public /18,251,776 protected bytes,7000 correct responses each.
Current: P04.04f metadata tag administration; full final mix remains open. Production/push remain closed.

P01.07 reporter checkpoint: pinned v2.23.0 with exact nonempty90/80 gates;
core collection passes907/971. Tool fixtures/race and strict lint pass. Unit-only
handwritten4144/10072 correctly fails80%; native/process completeness remains
pending. See [What/Why and limits](reports/p01-exact-coverage-reporter-2026-11-19.md).

P01.07 native checkpoint: real unit/PostgreSQL/Ory/S3 race suites plus separate
API/worker counters pass core943/971=97.1164% and handwritten8514/10151=83.8735%.
Compiled native file completeness passes; removing an entrypoint is rejected.
These are dirty-working-tree results, not clean-HEAD global acceptance. Independent
selector/completeness source passes targeted clean-schema native verification.
Full native Task/S3 integration and global CI wiring remain pending. See
[native evidence and scope](reports/p01-native-coverage-2026-11-19.md).

P01.07 S3 fixture foundation is independently verified on an isolated source
snapshot: private signed I/O, versioning, foreign-credential refusal, store
isolation, strict lint and module/source checks pass. RustFS1.0.5 is checksum-pinned;
arm64 ran locally, amd64 runtime remains unverified. Global CI wiring is next.
[Fixture evidence](reports/p01-s3-fixture-2026-11-19.md).

P01.07 Task/Woodpecker wiring is implemented and configuration-verified. Fresh
current-tree native/race collection passes exact core943/971 and handwritten
8513/10151 with complete source validation and56 API/19 worker counter files.
Ordinary binaries are unchanged. Hosted CI and clean-HEAD full collection remain
unverified; no overall completion is claimed. [Evidence and limits](reports/p01-native-ci-2026-11-19.md).
Next independent quality gap: enforce the existing Go vulnerability-scanning contract.

Current source/evidence inventory: [all92 requirements](reports/requirements-audit-2026-11-19.md).
39 CODE,35 PARTIAL,16 MISSING,1 UNKNOWN,1 FAILED; CODE means an implementation
and targeted evidence were found, not a passed full requirement. This audit covers
HEAD `d7cdd94` plus the dirty working tree; no complete acceptance suite was rerun.
Public search/rebuild, AI workflows, full importer, remaining admin and operational
rehearsals remain open. The owner approved functional continuation on2026-11-19;20MiB/full-mix gates remain mandatory.

- Capability map: approved.
- Specifications and constraints: approved on 2026-10-28; baseline `d22b1fe`.
- Owner-requested numeric-kind, metadata-history, and search refinements: recorded in ADR-0008.
- ADRs: accepted records of the approved architecture, not evidence of implementation.
- Implementation plan: approved by the explicit autonomous implementation request on 2026-10-28.
- Atomic tasks: recorded in `docs/tasks/`; task gate explicitly approved in the same request.
- Application code: Unicode post kind, strict API configuration, persisted locale registry and copied typed identity job inputs.
- Quality: strict Go lint passes with Q-018 and Q-019 applied only to the approved signatures. The SQL, gqlgen, admin and Atlas drift checks pass.
- Schema: Atlas through 20261113000300 verifies locale/CMS mappings, identity jobs, author/tag acceptance and shared/localized external-link history against real PostgreSQL. Claim/reclaim, lease/dispatch/result fences, retry and quarantine are verified; see [job persistence](runbooks/job-persistence.md).
- Identity worker: native Ory/SQL outcomes and bounded fair polling are verified. Restricted-role native workflows, explicit private configuration and read-only startup authority checks and the private executable/SIGTERM lifecycle are verified; actual kill/restart is verified; identity-worker resources are measured separately at VmHWM16453632 bytes; future job kinds remain unmeasured. See [worker execution](runbooks/worker-execution.md) and [worker role](runbooks/worker-database-role.md).
- API: gqlgen publicLocales, request budgets, error redaction and HTTP-to-SQL cancellation pass.
- Runnable API: public/protected startup/query/refusal/SIGTERM and HTTP correctness pass. The current full-duration protected-read memory gate FAILS; see the latest P02.06f checkpoint.
- Identity: native private directory create/find/deactivate and typed provider failure evidence are verified; core/SQL mapping and real Ory private configuration/database isolation, native/signed-cookie sessions, actual CMS authority and gateway transport/peer quotas/native protocol pass; public runtime mount verified; native protected mapping and actual cancellation verified; runtime shared-quota exhaustion verified; protected-read resource acceptance passed twice on the P04.03e3 build. Full mix remains pending.
- Admin/content/importer: static transport and auth clients are implemented. Author core values and the PostgreSQL metadata change ledger are verified. Media identity, blob schema, and typed author snapshots are verified. Author and scoped tag commands are verified through PostgreSQL and GraphQL. Built admin and importer acceptance remain pending.

## Working tree

- `.devcontainer/` bootstrap is committed and runtime-verified.
- Specifications, constraints, decisions, plan, status, and worklog preserve the current gate.
- `cms/` remains pinned and unmodified.

## Verified environment

The rebuilt `cms-go_devcontainer-app-1` is running. Verified inside it on 2026-10-28:

- Compose configuration parses;
- PostgreSQL `cms` and `atlas_dev` are reachable on PostgreSQL 18.6;
- Go 1.27.3 is active on Linux arm64;
- Node 26.8.1, pnpm 11.22.0, Task 3.54.0, and Atlas 1.3.0 are available.

## Next action (historical P03/P04 checkpoint)

1. Private identity worker authority, executable, SIGTERM/SIGKILL/restart and separate identity-work resource report are verified locally. See [worker resource report](reports/p03-worker-resource.md).
2. P03.04a1 canonical provision request/fingerprint is verified. a2 application-owned fresh OWNER/transaction policy is verified through port fixtures. b1 strict idempotency/audit schema and real complete/failed commits are verified. b2a UUIDv7 and b2b real pgx/sqlc transaction/lock/replay/conflict/rollback acceptance are verified; b2c restricted API grants/standalone authority probe are verified; b2d real commit-acknowledgment-loss recovery is verified. P03.04c is verified through native Ory login, API/worker executables, restricted SQL roles, exact origin, replay and job quota. P03.04d1 application policy and d2 typed PostgreSQL acceptance schema are verified. P03.04d3 verifies guarded pgx/sqlc writes, restricted grants and concurrent last-owner protection. P03.04d4 verifies both GraphQL mutations and native deactivation from API acceptance to Ory session refusal. Bootstrap/invitation and password import remain open.
3. P03.05a/b verify bounded Payload credential conversion, private native import, login and persisted rehash. P03.06 verifies executing SQL cancellation and protected-read VmHWM 15.766 MiB. P03.07a verifies native recovery and password enrollment for an identity created by the worker. Next is the P04 static admin shell and same-origin browser flows. Full importer checkpoints, first-owner assignment and invitation delivery remain open.
4. P04.01b1 verifies Go static delivery with an owned fixture. P04.01b2a verifies the TypeScript manifest producer against export fixtures. Build the real export and finish client navigation, exported 404, browser/CSP and mounted resource acceptance. P04.02a/a1 verify same-origin recovery through the real API, owned Kratos queue and loopback SMTP delivery. P04.02b verifies the TypeScript flow, logout and viewer/cache controller boundaries. Static login, recovery, settings, verification and persisted-error flows have local Chromium evidence. Metadata editors and production SMTP acceptance remain open.
5. P04.03a verifies the author profile and localized text values. P04.03b1 verifies the append-only metadata change ledger. P07.03a provides the media identity target for author avatar foreign keys. P04.03b2 verifies author heads and immutable snapshots with exact scope provenance. P04.03b3 verifies sqlc create, locale edit and locale restore. P04.03c1 verifies the author-create application guard and fingerprint. P04.03c2 verifies PostgreSQL receipts and redacted audit. P08.01a verifies the author search projection and its create-commit requirement. P04.03c3 verifies restricted PostgreSQL author creation and replay with transactional search and audit. P04.03c4 verifies GraphQL create/replay with native Ory and the standalone API. The protected-read resource probe passed at 16,609,280 bytes VmHWM with the mutation mounted. P04.03d1 verifies exact-locale public author lookup. P04.03d2 verifies protected author edit detail with both versioned heads. P04.03d3 verifies bounded author history summaries with scope-bound cursors. P04.03d4 verifies exact immutable author snapshots and restore provenance. P04.03d5 verifies the protected author index. P04.03e1 verifies typed author translation edit/restore commands and stable fingerprints. P04.03e2a verifies fresh application authority, optimistic preconditions and replay policy. P04.03e2b verifies PostgreSQL receipt, audit, snapshot and search acceptance. P04.03e2c verifies the restricted translation transaction, author lock and exact-scope restore. P04.03e3 verifies GraphQL translation edit and restore through native Ory and the restricted PostgreSQL role. The production API build passed two protected-read probes, with a maximum independent VmHWM of 16,408,576 bytes. P04.03f1a verifies adding an absent author locale in the restricted PostgreSQL transaction. P04.03f1b verifies the GraphQL add mutation and exact-locale public readback. The protected-read subset peaked at 16,150,528 bytes. P04.03f2 verifies no-op locale edits and stable replay through PostgreSQL and GraphQL. P04.03g1 verifies typed shared author commands and application authority, replay and optimistic policy. P04.03g2a verifies the PostgreSQL acceptance schema and upgrade of existing localized receipts. P04.03g2b verifies restricted SQL writes and transactional search across locales. P04.03g3 verifies shared author GraphQL commands through Ory. The protected-read subset peaked at 16,523,264 bytes. Author browser integration remains open. P04.04a/b verify typed tag values and PostgreSQL history with exact-scope restore. P04.04c1 verifies typed tag search projection and upgrade of existing author rows. P04.04c2 verifies transactional tag creation through the restricted role. P04.04c3 verifies GraphQL tag creation through native Ory. The protected-read subset peaked at 16,166,912 bytes. P04.04d1 verifies scoped tag-write commands and application policy through transaction-port fixtures. P04.04d2 verifies restricted scoped tag writes. P04.04e1 verifies six tag-write mutations through Ory and the standalone API; the protected-read subset peaked at 16,404,480 bytes. P04.04e2a/b verify exact public tag lookup and protected edit detail. P04.04e2c1 verifies the protected tag index. P04.04e2c2a/b verify scoped tag history and exact immutable snapshots. Next backend slice is P04.05 external links/creation defaults while the static dependency gate remains in effect. P06 must add and verify the retirement guard for canonical post references. Keep admin/content/media/search/AI/import and final P14 mixed acceptance intact. Existing worker figures cover identity only, not future media/AI work.

Woodpecker configuration is locally validated; a remote run and merge protection are unverified.
No images/containers were created or started, and no push was performed.
P02.02 verifies real SQL constraints, cancellation and generation drift. Atlas Community is pinned
locally because the preinstalled standard distribution required Pro for migration lint. The next
owner-controlled container rebuild will select Community; current work uses verified `bin/` tooling.
Short standard-runtime probes exceeded 16 MiB. One API scheduler processor + GC 25 produced
15136/15032/15044 KiB in three five-second paced runs. The historical P02 public-subset complete-duration measurement passed: VmHWM 15220736 bytes, no failures across 7000 requests,
maximum concurrency 20. Final-mix acceptance remains unverified. See docs/reports/p02-resource.md
and the API process runbook for every kept/rejected experiment.
After provisioning wiring, the public and native protected read subsets pass at VmHWM
15,994,880 and 16,052,224 bytes respectively. Each completed 7,000 correct requests with
maximum concurrency 20. See docs/reports/p03-api-provision-resource.md. Full CMS acceptance
remains pending.

Approval evidence: after the specification summary, the owner replied "так" and confirmed
continuation with "ьак". No implementation or production cutover approval is inferred from this.

The owner explicitly authorized passing the plan and task gates without further confirmations.
Production deployment/access/write enablement and Docker lifecycle remain separately controlled.

### P04.04d2 tag-write persistence checkpoint

PostgreSQL commit acceptance now covers shared/localized tag writes, restores, locale
addition, retirement and unchanged receipts. The populated upgrade preserves existing
author/tag creation receipts. The restricted SQL writer is verified below; the API
now also mounts the six scoped tag-write mutations described below. Full browser and P14 mixed-load gates remain open.

P04.04d2b1 verifies generated shared/localized tag write queries against real PostgreSQL,
including exact restore scope, unchanged heads, locale addition and retirement/reactivation.

P04.04d2b2 verifies the restricted tag command transaction with exact replay, fresh actor
authority, scoped snapshots, unchanged receipts, audit/search effects, observed root-lock
waiting and deferred commit rollback. Canonical reverse-link retirement conflicts remain open and require P06 post relations.

P04.04e1 verifies six typed tag-write mutations through native Ory and the standalone API.
Real requests cover shared/localized edit and restore, locale addition, retirement, replay,
stale heads and redacted field/scalar errors. Public/admin tag detail is verified below; history/index and browser/editor
acceptance remain open.

The P04.04e1 production API build passed the protected-read subset at target 100 req/s
and concurrency 20: 7,000 correct requests, no failures and maximum independent VmHWM
16,404,480 bytes (15.64 MiB). Raw evidence: `docs/reports/p04-tag-writes-protected-resource.json`.
This covers mounted-schema protected reads; full content/write/media/AI mix remains P14.

P04.04e2a/b verify exact case-sensitive public tag lookup and protected tag edit detail
through the standalone API, native Ory and restricted PostgreSQL. Public delivery excludes
missing/disabled translations and retired tags. OWNER/EDITOR detail retains disabled
locales and retired tags with separate current heads. Anonymous/inactive mappings are
refused, and malformed tag selector UUIDs use redacted BAD_REQUEST. Tag history, immutable snapshot inspection, browser/editor integration and P06 reverse
links remain open.

The P04.04e2a/b production API build passed the existing protected-read probe: 7,000
correct responses at target 100 req/s and concurrency 20, maximum independent VmHWM
16,601,088 bytes (15.83 MiB). Raw evidence: `docs/reports/p04-tag-reads-protected-resource.json`.
This is the mounted-schema health/locales/viewer subset, not full P14 mixed acceptance.

P04.04e2c1 verifies the protected tag index with stable UUID ordering, bounded SQL rows
and exact stored locale titles, including retired tags and disabled locales. Its canonical
cursor is bound to the tag namespace and locale. Author pagination retains its old wire
format; both indexes now share authority, page bounds and cursor handling. Subsequent
history and immutable snapshot acceptance are recorded below.

The P04.04e2c1 production API build passed the existing protected-read probe: 7,000
correct responses, target 100 req/s, concurrency 20 and maximum independent VmHWM
16,666,624 bytes (15.89 MiB). Evidence: `docs/reports/p04-tag-index-protected-resource.json`.
This measures health/locales/viewer with the tag index mounted; the final P14 mix remains open.

P04.04e2c2a verifies protected shared/exact-locale tag history with bounded summary pages,
descending immutable keysets, scope-bound canonical cursors and retained retirement/disabled
locale history. The author wire format is preserved through shared metadata read mechanics.
The role script additionally permits the existing global revision timestamp; exact grants
must match the binary version. Exact snapshot acceptance follows below; browser/editor
acceptance remains open.

Tag-history protected-read resource acceptance now passes twice. The initial GOGC 25
build and GOGC-only 20/10 experiments failed; all raw evidence is retained. The selected
API-only runtime target is 9.5 MiB with GOGC 25 and one processor, honoring explicit
standard overrides. Two runs peaked at 16,375,808 and 16,404,480 bytes with 7,000 correct
responses each. The 16 MiB kernel gate is unchanged; full P14 mix remains unverified.
See ADR-0010 and docs/reports/p04-tag-history-resource.md for cost, precedence and rollback.

P04.04e2c2b verifies exact immutable tag snapshots and same-scope restore provenance.
Shared and localized SQL queries retain required field types, select at most one snapshot
and never consult live heads or locale fallback. OWNER/EDITOR reads, inactive/anonymous
refusal, malformed scalar redaction, foreign scope absence, and retained retired/disabled
snapshots pass through the real standalone API/Ory/restricted PostgreSQL boundary.
No schema or role expansion is required. Metadata browser/editor integration and P06
reverse-link retirement protection remain open.

The snapshot build passed codegen/Atlas drift, strict lint, source/architecture limits,
all Go race tests, PostgreSQL integration race (24.644 s), and full native Ory race
(50.309 s). Its protected-read resource probe passed (71.099 s): 7,000 correct responses,
target 100 req/s, concurrency 20, maximum independent VmHWM 16,510,976 bytes (15.75 MiB).
Raw evidence: docs/reports/p04-tag-revision-protected-resource.json. The workload remains
health/readiness/publicLocales/viewer; the final P14 content/write/media/AI mix is unverified.
P04.05 covers external links and creation defaults. The static admin dependency
gate passed on 2026-11-13 with Next 16.4.5 and React 19.3.1.
The first Next static export builds with the session-status route and exported 404.
The build now generates the manifest from the actual export. The standalone API
serves the root page and referenced JavaScript with PostgreSQL and Ory running.
Two protected-read probes with the actual export mounted passed at VmHWM
16,117,760 and 16,060,416 bytes. Each completed 7,000 requests without errors.
Browser acceptance and full P14 mixed measurement remain open. Biome reports
four required default exports.

P04.05a1 verifies typed normalized HTTPS URI and exact-locale title core values. The
normalization contract preserves meaningful query/fragment/path distinctions and rejects
userinfo and malformed input without echoing targets. Strict lint/source/architecture,
all Go race tests, normal-form/rejection/distinction tables and 48,381 fuzz cases pass;
content statement coverage is 96.0%. See docs/specs/data-model.md and docs/tasks/p04.md.

P04.05a2 IDNA acceptance follows below. Persistence/history/API/editor work is still open.
Creation defaults require P05 post persistence to reproduce the verified legacy hook;
do not substitute latest-author-only behavior. No new API route or resource acceptance
was added by the core slice.

P04.05a2 verifies Unicode DNS input through the application mapper port and the real
IDNA adapter. Nontransitional UTS 46 lookup mapping includes label, context and Bidi
validation; the core checks DNS wire lengths after mapping and retains the terminal root dot. Unicode, decomposed text, width variants and matching punycode share
one target; ß remains distinct from ss. IPv4/IPv6 retain core normalization and scoped
IPv6 remains refused. Only the authority is replaced, so raw invalid suffixes are still
rejected and an explicit empty query/fragment survives.

Strict lint, source/architecture checks, all Go race tests and actual SDK acceptance
tables pass. The IDNA adapter has 100% statement coverage through application tests.
Module checksums verify; govulncheck v1.9.0 reports no vulnerabilities. The dependency is
pinned to golang.org/x/net v0.62.0 with no other root module version changes.
The SDK remains outside core/application and is not mounted in the API composition yet.
Next is P04.05b: PostgreSQL target uniqueness and typed immutable history.

P04.05b1 verifies the PostgreSQL https_target domain in migration 20261107000200.
Go/IDNA normal forms pass, direct noncanonical assignments fail, all 256 percent octets
are checked in path/query/fragment and a 96,020-byte URI round-trips without truncation.
Owning columns require NOT NULL; the scalar itself permits null. The prior-schema
upgrade preserves accepted metadata. SchemaVersion matches the new exact Atlas head.

Atlas replay/local apply/drift, strict lint, source/architecture, Go race, PostgreSQL
integration race (23.190 s) and native Ory race (58.489 s) pass. Role grants and content
are unchanged. An older binary still fails exact-version readiness after this additive
migration; use a matching build and do not rewrite Atlas rows as a rollback shortcut.
Next: P04.05b2 exact uniqueness for long targets under real concurrent writes, then
typed shared/localized history and the restricted API. Scalar acceptance does not close
P04.05, and it adds no new full-mix resource or browser acceptance claim.

P04.05b2 base schema persists shared external-link heads and immutable snapshots. Exact
long-target equality uses a native HASH lookup and fixed tuple-lock buckets, with full
text comparison and no digest uniqueness shortcut. Native base tests verify retired
reservations, immutable heads, 20-writer single-winner commits, all three isolation levels
and preservation of prior metadata on upgrade. Atlas head/SchemaVersion is 20261107000300.

Replay/local apply/drift, lint/format, source/architecture, Go race and PostgreSQL integration
race pass. Native Ory passed its repeat after an initial password-settings timeout/EOF;
the unreproduced cause remains an explicit P14 verification issue. Auth limits are unchanged.
P04.05b2a adversarial restore/released-target acceptance follows before b2 closes; b3
localized titles and restricted API/editor work remain open. This adds no API resource claim.

P04.05b2a adversarial acceptance is verified. Foreign identical historical targets,
future-version restore sources and mismatched retirement state are refused. Released
old targets wait on their old bucket before Read Committed acceptance or fixed-snapshot
restart. The final PostgreSQL race suite passes at 22.875 s; strict lint/format/source
limits pass. The native Ory repeat passed at 50.182 s without changed auth policy/limits.

The initial native password-settings timeout/EOF remains an unresolved P14 verification
item, with the failing and passing runs preserved in
[the shared-link verification report](reports/p04-external-link-shared-verification.md).
P04.05b2 is verified for shared SQL storage/uniqueness only. Next is b3 exact localized
title history, then restricted commands/API. The overall rewrite and full P14 mix remain open.


P04.05b3 verifies exact registered-locale title heads and immutable snapshots. Deferred
checks reject mismatched title/origin, foreign entity/locale, shared-only and future-version
restore sources. Restore adds a new revision without rewinding the shared URI or another
locale. Upgrade from the shared-link schema preserves retained rows. Atlas
head/SchemaVersion is 20261107000400.

Atlas replay/local apply/drift, strict lint/format, source/architecture and Go race pass.
Final PostgreSQL integration race: 23.072 s; full native Ory race: 54.625 s. The earlier
password-settings timeout/EOF remains an unresolved P14 issue. No API grants or resource
claim were added. Next: P04.05c typed commands, receipts/restricted transactions and
GraphQL, followed by editor/defaults gates. Full rewrite and P14 acceptance remain open.

GraphQL cancellation before dispatch now returns the existing stable timeout/cancellation
error instead of a nil envelope. Completed data survives a later cancellation. Deterministic
RED/GREEN, 100 focused race repeats, full Go/PostgreSQL/Ory regressions and drift checks
pass; see [the cancellation report](reports/p02-graphql-cancellation.md). The verified
working tree's protected-read probe passes at maximum VmHWM 16,121,856 bytes with 7,000
correct responses. This adds no final P14 acceptance or external-link API claim.

P04.05c1a verifies the typed external-link create value and domain-separated, length-framed
fingerprint. Canonical target equivalence and exact title/locale/query/fragment identity
are covered; unconstructed values fail. Tag commands reuse the same internal typed
component with unchanged golden fingerprint bytes. Core content coverage is 96.3%.
Full Go race, strict lint/format/source/architecture, drift and native regressions pass.
The current protected-read probe remains 16,121,856 bytes maximum recorded VmHWM;
it does not include external-link mutations. Next: P04.05c1b fresh editorial authority,
replay and commit/error policy, then real restricted transactions and GraphQL.


P04.05c1b verifies external-link create application policy through transaction-port
fixtures: fresh OWNER/EDITOR authority before replay, canonical fingerprint conflicts,
committed-receipt validation, failed commit/cancellation withholding and error redaction.
Strict lint/format/source/architecture, full Go race and codegen/checksum drift pass.
The new service has 100% statement coverage; the application package reports 75.4%,
so this is not final coverage acceptance. No API composition, SQL grant or schema changed.
Next: c2a typed PostgreSQL receipts/audit and populated upgrade, c2b sqlc, c2c restricted
transaction acceptance; native Ory/GraphQL and the new resource workload follow in c3.

P04.05c2a verifies PostgreSQL operation 9 link-create receipts, typed revision foreign
keys, exact initial snapshot/command provenance and redacted audit action 18 / target
type 5. Native tests reject pending/partial/foreign receipts, inactive actors, wrong
commands, unknown operations, cross-operation result fields, duplicate audits and
payload-bearing or wrong-subject audits. Failed bundles leave no content/history/
receipt/audit rows. Populated upgrade preserves every operation 1–8, old audit records
and shared/localized link heads/history, then accepts the new operation.

Atlas head/SchemaVersion is 20261108000100. Replay/local apply/drift, strict lint/format,
source/architecture and Go race pass. PostgreSQL/Ory race: 23.053/48.552 s. Two Atlas
MF101 advisories remain visible and are justified in the data model/worklog. No API
write grants or GraphQL field changed. Next: c2b sqlc creation queries and c2c restricted
transaction/replay/concurrency acceptance; mounted mutation/resource and browser follow.
The prior native password-settings timeout/EOF and final P14 mix remain open.


P04.05c2b verifies generated sqlc link-create claim/read/create/audit/complete queries
against real PostgreSQL. Core fingerprint bytes, a 96,020-byte target, exact Unicode/
whitespace title and initial heads round-trip unchanged. Pending receipts stay absent,
actor/command reads are isolated and completion occurs once. Invalid locale/title/URI,
duplicate target/claim and missing-audit commit leave no new partial bundle.

Strict lint/format/source/architecture, Go race and generation/checksum drift pass.
Full PostgreSQL/Ory race suites pass at 25.615/50.858 s. Schema remains 20261108000100;
no API write grant, transport field or resource claim changed. Next: c2c restricted
actor-locked application store, replay/conflict and actual rollback/contention evidence.
The full rewrite, editor/browser and P14 load/recovery gates remain open.

P04.05c2c is verified. The restricted PostgreSQL store commits and replays link creation,
serializes both concurrent callers on the actor row, and rolls back the bundle on deferred
commit failure. SQLc drift, strict Go lint, architecture and source checks, Go race, and native
PostgreSQL/Ory race suites passed. Next is GraphQL wiring and mutation acceptance.

P04.05c3 GraphQL creation is in the worktree. Native Ory tests passed for creation,
failed commit and rejection of a valid Ory session without an active CMS mapping.
The protected read probe reached 16,457,728 bytes with the mutation mounted.
A fresh native Ory race run passed all three creation tests, including normalized IDNA replay,
exact localized title, duplicate target, command conflict, inactive/absent CMS mapping and failed
commit followed by a successful retry. `task generate:check` passed. The strict lint gate awaits
owner approval for scoped gqlgen union return exceptions. With the current link mutations mounted,
the protected-read recheck passed at 15,917,056 bytes maximum observed VmHWM with 7,000 successful
requests. See [the recheck report](reports/p04-link-current-protected-recheck.json).
Public and editorial external link lookups are wired through the application,
restricted PostgreSQL and GraphQL. The version-paginated history SQL now reads one
exact scope under the restricted role. The editorial GraphQL history query exposes that
scope with bounded, scope-bound pagination and exact revision detail. The typed restore
command validates the scope, expected head and source. The application service checks
fresh editorial authority before replay, then checks the locked head on new requests.
PostgreSQL restore queries atomically append matching snapshots for shared and locale
heads. Atlas 20261113000100 adds the commit-time restore receipt and audit invariants.
The restricted PostgreSQL store locks actor and owning link, writes audit and receipt,
and replays the committed immutable head. The GraphQL restore mutation exposes shared
and exact-locale restore with typed receipts, stale heads and rejections.
After restore wiring, the protected read probe completed 7,000 requests without errors.
The maximum VmHWM across observations was 16,457,728 bytes at warm-up. The final
observation was 16,248,832 bytes. See `docs/reports/p04-link-restore-protected-resource.json`.
The read probe covers live, ready, publicLocales and viewer. Full P14 remains open.
P04.05c4 has typed target/title edit, locale addition and retirement commands with
scope-bound fingerprints. The application enforces live-link, enabled-locale and scoped-head
preconditions. PostgreSQL statements for target edit, title edit and locale addition now
append scoped snapshots atomically. Atlas 20261113000200 checks the receipt, matching audit
and enabled locale at commit. The restricted writer commits edits, locale additions and
retirement with audit and replay. Atlas 20261113000300 serializes locale registry changes
with localized link writes. GraphQL exposes target edit, exact-locale title edit and
locale addition. The native Ory acceptance covers IDNA readback, exact title bytes,
replay, disabled-locale refusal and unauthenticated refusal. Strict Go lint reports
six `ireturn` diagnostics across external link creation, restore and editing. P06
published-reference guards and GraphQL retirement remain open.
The protected read probe with link edit mutations mounted completed 7,000 requests
without errors at target 100 req/s and concurrency 20, but peaked at 16,896,000
bytes VmHWM against the 16,777,216-byte limit. See
`docs/reports/p04-link-write-protected-resource.json`. A fresh-process repeat with
the same runtime defaults also failed at 16,941,056 bytes VmHWM. See
`docs/reports/p04-link-write-protected-repeat.json`. Both runs executed only live,
ready, publicLocales and viewer. A 9 MiB runtime override passed once at
16,752,640 bytes and failed on repeat at 16,846,848 bytes, with higher GC counts
and p99 in both runs. The runtime default stays at 9.5 MiB. The source of the peak
and full P14 mixed acceptance remain open. A diagnostic run sampled the same API
child through Linux procfs. It recorded 17,526,784 bytes VmHWM and zero request
failures. Near the first observation of that peak, file-backed mappings accounted
for about 10.5 MiB and anonymous mappings for about 5.8 MiB of current RSS. See
`docs/reports/p04-link-write-protected-rss.json` and its companion RSS samples.
The selected API build disables compiler inlining. With the existing runtime
settings, two experiments and the default Taskfile build passed the protected
read workload. The largest VmHWM across these three runs was 16,068,608 bytes.
Full P14 mixed acceptance and the strict Go lint gate remain open.

P05.03a adds the localized post revision schema at Atlas `20261113000400`.
Replay, local apply, scoped PostgreSQL race tests and integration lint passed.
The API readiness version now matches the migration. All three native
`createExternalLink` race cases passed on the updated schema. Current gqlgen
output is reproducible, but `task generate:check` reports an index mismatch
for the generated external-link list schema. SQLc and admin codegen checks
passed. The current protected read probe served 7,000 successful requests and
peaked at 15,826,944 bytes VmHWM after local migration. The native create tests
exercise both OWNER and EDITOR, including OWNER rollback and successful retry.
P05.03b adds shared revision heads and ordered author/tag snapshots at Atlas
`20261113000500`. P05.03c adds storage for localized Markdown occurrences at
Atlas `20261113000600`, with typed targets and one order across both target kinds.
P05.04a adds the sqlc statement for advancing an existing localized draft with
its immutable Markdown links. Expected-revision conflicts and failed link writes
leave the previous head intact. P05.04b adds locale-scoped draft slug reservations.
P05.04c adds typed save fingerprints. P05.04d adds exact receipt provenance at
Atlas `20261113000800`. P05.04e verifies application authorization before replay,
fingerprint conflicts and receipt withholding after a failed commit. P05.04f
adds the restricted PostgreSQL adapter and exact grants at Atlas `20261113000900`.
P05.04g writes a redacted audit event in the same transaction as the draft
receipt at Atlas `20261113001000`. P05.04h mounts `savePostTranslationDraft`
and verifies native Ory save, replay, conflicts and input/authorization refusal.
P05.04i verifies atomic initial post creation SQL, with both revision heads,
ordered authors and links, and rollback on slug collision. Creation command,
restricted adapter, receipts, GraphQL, shared saves, editor and full P14 remain open.
P05.04j adds the typed create command. P05.04k verifies creation receipts and
redacted `POST_CREATED` audit at Atlas `20261113001100`. P05.04l adds the
application service and restricted create path. P05.04m mounts `createPost`
and verifies the native Ory path. P05.04n adds the SQL statement for optimistic
shared draft saves. P05.04o adds the typed shared save command and verifies
application authorization, replay and commit handling. P05.04p adds PostgreSQL
receipts and shared draft audit. P05.04q verifies restricted PostgreSQL shared saves,
replay, stale rejection and publication privilege boundaries. P05.04r mounts
`savePostSharedDraft` and verifies the native Ory path. P05.05b adds Lexical to
initial draft creation. The Chromium scenario passed against the built export,
native Ory and PostgreSQL. Existing-draft editing and autosave remain open.

Current P04.05c3 recheck: all three native Ory race cases passed. Chromium
verified one identical retry after a lost response, exact-locale readback and
preservation of form fields after a duplicate URL rejection. SQLc diff, repeat
gqlgen file hashes, admin codegen drift and Atlas validation passed. The combined
`task generate:check` still stops at the generated Go diff against the staged
baseline. Strict Go lint reports nine `ireturn` diagnostics, including
`CreateExternalLink` in `link_creation_resolver.go`. The latest protected-read
probe before the Markdown dependency change served all 7,000 requests, but peaked
at 17,121,280 bytes VmHWM against the 16,777,216-byte limit. A [baseline repeat](reports/p05-markdown-protected-before.json)
also exceeded the limit at 16,891,904 bytes.
The full mixed P14 scenario remains open.

P05.04s removes Goldmark's HTML renderer from the API dependency graph. The
Markdown adapter uses the same default parser rules. Both fresh-process protected
read probes passed after the change, with maxima of 16,596,992 and 16,691,200 bytes.
The second run had 86,016 bytes of headroom. See the [first run](reports/p05-markdown-protected-parser.json)
and [repeat](reports/p03-protected-provision-resource.json). Full mixed P14 still requires
its own measurement.

P05.06a reads the current exact-locale draft snapshot and draft/published
pointers through sqlc under the restricted PostgreSQL role. PostgreSQL race,
strict integration lint and sqlc drift passed. P05.06b adds the protected
GraphQL `adminPostDraft` read. Native Ory tests verify exact locale, both revision
heads and anonymous refusal. P05.06c opens an exact-locale draft by post ID in
static admin and serializes Markdown autosave. Chromium verifies that a stale
save preserves local work, shows the current server revision and allows an
explicit new revision. Post discovery and editing of other fields remain open.

P05.07a adds the restricted SQL post index with exact locale, draft text search,
publication, kind, author and tag filters, and timestamp/ID keyset ordering.
PostgreSQL race, strict integration lint and sqlc drift passed. P05.07b exposes
the protected GraphQL `adminPosts` page. Native Ory acceptance covers continuation,
cursor scope and anonymous refusal. P05.07c adds the static admin list with
URL filters and cursor navigation. Chromium verified reload and opening a draft
from a filtered row. P05.07d verifies real cursor pages in Chromium and refreshes
the list after successful creation. Author/tag filters currently accept UUIDs.
P05.06d adds title, slug and text SEO to the same localized autosave as Markdown.
Chromium verified two-tab conflict and readback of the explicitly saved local
fields. Shared relations and media editing remain open.

P05.06e returns ordered author/tag IDs and the nullable attachment alongside the
exact-locale draft from one protected snapshot. Native Ory race, full PostgreSQL
race, scoped integration lint, sqlc drift and admin codegen passed. P05.06f adds
explicit shared saves in static admin. Chromium verified tag write, conflict and
resubmission independently of localized autosave. P05.06g adds paginated author
and tag pickers to shared editing. P05.07e reuses them in the post-list filters.
Chromium verified author selection on page two and cursor reset on apply.
Media still uses IDs.

P06.01a adds the SQL primitive for atomically moving published pointers.
Tests cover stale heads, missing locale, the first publication timestamp and
rollback. P06.02a activates the reserved slug and repoints older routes in the
same statement. P06.02b adds the restricted SQL lookup for the published
canonical slug or redirect in one enabled locale. P06.02c exposes that result
through `publicPostBySlug`. Publication receipts, audit and the authenticated
publication command remain open.

P06.01b verifies typed publication requests and the application transaction
contract. The fingerprint binds both expected draft revisions, exact locale
and mode. Unit tests cover fresh editorial authority, replay and conflict,
and withholding the receipt after a failed commit. Full Go race and scoped
strict lint passed. Publication still needs a restricted PostgreSQL writer
with audit, receipts and transactional search before GraphQL acceptance.

P04.05c3 recheck on 2026-11-18 passed all three native Ory creation cases
and the Chromium scenario against the freshly built static admin export.
Full strict Go lint passed with owner-approved Q-018. The complete
`task generate:check` passed in an isolated index seeded with the current
generated output before regeneration. The normal index retains the earlier
staged GraphQL baseline. The protected-read recheck completed 7,000 requests
with zero failures at 16,564,224 bytes peak VmHWM. See the
[recheck report](reports/p04-link-creation-protected-2026-11-18.json).
Full mixed P14 accepting reads and writes remains open.

P06.01c1 adds the Atlas publication receipt and audit at `20261113001300`.
Real PostgreSQL tests verify that the committed heads and first publication
timestamp match the immutable receipt, reject unpublished heads, and roll back
pointers, the route and audit on a mismatch. A populated upgrade preserves the
existing post, creation receipt and audit. The restricted publication writer
and the POST search projection it needs remain open.

P08.01c1 verifies POST search storage at Atlas `20261113001400`. The typed
source keys bind each document to one post and locale. The generated vector
weights title/body/SEO separately. A populated upgrade preserves existing
AUTHOR and TAG documents and vectors. Atlas replay, local apply, full
PostgreSQL race, strict integration lint and sqlc drift passed. The P08.01c2
writer still needs to derive text and refresh documents from the current
published pointers under the post lock.

P08.01c2a adds typed sqlc queries to read exact published source revisions,
write documents only while those revisions remain current, and prune
ineligible documents in the selected locale or across the post. PostgreSQL
tests cover draft isolation, two-locale scope, disabled-locale pruning and
rollback of pointers plus projection. The application transaction and
Markdown-to-text writer remain open in P08.01c2b and P06.01c2.

P08.01c2b adds the Markdown-to-text projection and transactional refresh
writer. The restricted API role can refresh one locale or all published
locales. A migration-owner transaction verifies a shared revision reaches
both documents and rollback restores both documents and the published head.
P06.01c2 still needs to call the writer from the protected publication command.

P06.01c2 connects protected publication to the restricted PostgreSQL
transaction. The actor and locale fence precede the owning post lock.
The same transaction moves heads and routes, refreshes post search and
stores the immutable receipt with redacted audit. Real PostgreSQL verifies
retry after a failed commit, exact replay, changed-input conflict, stale
rejection and two-locale scope with a stable first publication time.
P06.01c3 still needs protected GraphQL, Ory and client acceptance.

P06.01c3 exposes `publishPost` through gqlgen and the standalone API. Both
native Ory tests passed, including a two-editor race with both HTTP writes
observed waiting on the post lock. The older expected head is rejected after
the competing draft commits. The complete codegen check passed with an
isolated index. The exact generated `PublishPostResult` resolver signature
is now covered by the exact owner-approved Q-019 `ireturn` rule.

The P06 protected-read subset with publication mounted completed all 7,000
requests with zero failures. Peak VmHWM was 17,276,928 bytes against the
16,777,216-byte limit. See the
[failed default report](reports/p06-publication-protected-read-2026-11-18.json).
The resource gate remains open.

A run with explicit `GOMEMLIMIT=9MiB` reduced the peak to 16,867,328 bytes,
still over the gate, with p99 50.449 ms. The production defaults are unchanged.

P06.03a adds exact shared and localized history queries and immutable
snapshot reads under the restricted PostgreSQL role. Sequence-based pages
identify the current draft and published snapshot without loading revision
bodies. Snapshot lookup binds both post and scope. Disabled locales retain
their historical reads. The protected application cursor, GraphQL history,
restore and retention remain open.

P06.03b adds the protected application page and immutable snapshot reads.
Pages use a canonical `posts:1` cursor tied to the post and selected locale
or shared scope. The application checks `ReadDrafts` and rejects malformed or
cross-scope cursors before reading history. A restricted PostgreSQL reader
returns typed revision provenance and shared or localized snapshots.
GraphQL wiring and native acceptance remain in P06.03c.

P06.03c exposes protected `adminPostHistory` and `adminPostRevision`.
Native Ory verifies exact snapshots, page continuation, anonymous denial,
and rejection of a cursor from a different locale or shared scope. Go race,
codegen and integration lint passed. Transport lint still reports the
previous `PublishPost` signature. Restore and autosave retention remain open.

P06.03d1 adds shared and localized restore primitives. Each creates a new
draft at the next sequence using a retained snapshot from the exact scope.
PostgreSQL tests verify stale refusal, cross-scope refusal, copied content
and relations, restore provenance, and unchanged published pointers and
timestamp. The protected command, receipt, audit and retention remain open.

P06.03d2a adds the typed restore request and application flow. The request
fingerprint binds post, optional exact locale, expected draft and retained
source. The flow checks current actor authority before receipt lookup,
rejects changed input and accepts only a matching receipt after commit.
The PostgreSQL audit and receipt schema and restricted adapter remain open.

P06.03d2b adds immutable restore receipts and redacted audit at Atlas
`20261113001500`. Scoped foreign keys and deferred checks bind the source,
result, actor, command and active draft. Existing create/publish audit
survives a populated upgrade. Restricted restore transactions and GraphQL
remain open.

P06.03d2c connects post restore to the restricted PostgreSQL role. Focused
race tests cover both scopes, deferred commit rollback, exact replay, stale
heads, unavailable sources and an occupied historical slug. GraphQL, native
Ory and retention are still pending.

P06.03d3 exposes `restorePost` for shared and exact-locale drafts. Native
Ory race acceptance and complete codegen drift checks passed. Q-019 records
exact lint exceptions for the generated `PublishPost` and `RestorePost`
result signatures. Browser acceptance and durable autosave retention remain open.

The protected-read subset on the restore build served 7,000 requests with
zero failures and reached 17,297,408 bytes VmHWM. The 16,777,216-byte gate
remains open. See the
[restore build report](reports/p06-post-restore-protected-read-2026-11-18.json).

P06.03e1 adds bounded pruning at Atlas `20261113001600`. The PostgreSQL
tests cover both scopes, preserved current and historical heads, retained
SEO media and restore provenance, receipt replay after deletion, API-role
refusal, shared post locking and populated upgrade. Atlas applied locally.
P06.03e2 still requires retrieval and execution through the durable worker.

P06.03e2a adds kind 12 and the lease-fenced batch action at Atlas
`20261113001700`. PostgreSQL tests cover restricted access and reclaim of
a job after a committed batch. Editorial scheduling, atomic job completion
and private process wiring remain open.

P06.03e2b adds transactional scheduling, upgrade backfill and fenced
settlement at Atlas `20261113001800`. PostgreSQL verified that an API
write blocked by settlement schedules a successor after the original job
and attempt close. The private worker process wiring remains in P06.03e2c.

P06.03e2c1 adds the restricted retention LOGIN grant manifest and typed Go
claim, renew and batch execution at Atlas `20261113001900`. Real PostgreSQL
acceptance covers scoped claim, independent renewal, durable settlement
and fail-closed readiness. Private command selection and process lifecycle
acceptance remain open.

P06.03e2c2 exposes `cms-worker retention`. The compiled process was killed
while waiting for the post lock. A replacement claimed attempt two,
settled cleanup and stopped on SIGTERM. Startup rejects owner and Ory
Admin configuration. Browser acceptance for publication and history
continues in P06.04.

P06.04a adds publication controls to the static post editor. The panel
shows locale publication state, requires the shared scope for first
publication, and sends both locally confirmed draft heads. An unknown
response can be retried with the exact pending command. History comparison
and restore UI remain in P06.04b.

P06.04b adds scope-specific paginated history, side-by-side comparison
and optimistic restore to the static editor. Chromium verified that
localized and shared restore load a new draft and leave the public
snapshot unchanged. P06.05 unpublish and delete remain open.

P06.05a1 adds the exact-locale unpublish SQL primitive and retained route
state at Atlas `20261113002000`. PostgreSQL verifies route and search
removal, rollback, retained ownership, republish aliases, and preservation
of another locale and history. A typed unpublish command binds both
published heads. Receipt/audit persistence, protected application execution,
GraphQL and the editor action remain open.

P06.05a2 adds committed withdrawal receipts, audit and protected
`unpublishPost` at Atlas `20261113002100`. Focused PostgreSQL and native
Ory race tests passed. They cover stale heads, public visibility, replay
after republication and rollback on an incomplete acceptance. Q-021 records
the exact Go lint exception for the generated result signature.
The editor action follows in P06.05a3.

P06.05a3 adds confirmation and exact retry to the static editor. Chromium
discarded the first reply after PostgreSQL committed, then verified the
retry payload and that the withdrawn public route was absent.

The protected-read recheck on the withdrawal build served 7,000 requests
with zero failures at concurrency 20 and about 100 req/s. VmHWM reached
17,387,520 bytes against 16,777,216. The memory gate and final mixed
workload remain open. See the
[withdrawal build report](reports/p06-post-unpublish-protected-read-2026-11-18.json).

The scoped SQL command rejects disabled locales under its locale fence.
The focused PostgreSQL race suite and sqlc drift passed after that guard.
P06.05b1 tracks atomic withdrawal of the complete publication set.

P06.05b1 adds the independent core command and internal sqlc transition
for the complete publication set. Focused PostgreSQL race tests cover
the real post lock, partial-set rejection, rollback and disabled locales.
The durable receipt and application boundary follow in P06.05b2a/b.

P06.05b2a adds the durable complete-batch receipt and redacted audit at
Atlas `20261113002200`. Local replay, apply and populated upgrade passed.
The restricted PostgreSQL tests verify atomic rejection of a missing or
incomplete receipt and preservation of referenced autosaves.

P06.05b2b adds the protected `unpublishAllPostLocales` mutation. Native
Ory and PostgreSQL race tests cover stale heads, exact replay after
republication and the changed-command conflict. `adminPostPublication`
reads all current published heads, including disabled locales, in one
protected snapshot. The browser control follows in P06.05b2c.

The protected-read recheck on the whole-post withdrawal build served
7,000 requests at target rate and concurrency with zero failures.
VmHWM reached 17,686,528 bytes against 16,777,216. The memory gate
remains open. See the
[whole-post withdrawal report](reports/p06-whole-post-unpublish-protected-read-2026-11-18.json).

P06.05b2c adds whole-post withdrawal to the static admin. Chromium
verified confirmation, cancellation and exact replay after a dropped
committed response, plus the change in public route visibility.
TypeScript, strict Biome, source limits, 95 admin tests, and admin
codegen drift passed. Reference-protected post deletion is next in
P06.05c1.

P06.05c1 protects retained internal links at Atlas `20261113002300`.
PostgreSQL race tests observed real database waits in both commit
orders and the populated upgrade preserved an existing linked revision.
The live-key rule includes retained history and self-references.

P06.05c2 has the Go deletion token for the complete observed state.
The protected delete transaction, receipt and public projection cleanup
are the next implementation slice.

P06.05c2 adds the transactional deletion receipt and redacted audit at
Atlas `20261113002400`. PostgreSQL verified rollback of both language
projections, exact retry and a typed retained-reference conflict under
the restricted API role. Atlas replay, local apply and populated
upgrade passed.

P06.05c3a exposes the protected `adminPostDeletion` state token and
`deletePost` mutation. Native Ory verified authority, stale-state
refusal, receipt replay and route removal. Editor confirmation and
Chromium acceptance remain in P06.05c3b.

The protected-read recheck on the deletion build served 7,000 requests
without failures at concurrency 20. The highest VmHWM sample was
17,084,416 bytes during warm-up, above 16,777,216. The final sample was
16,633,856 bytes. The memory gate remains open. See the
[post deletion report](reports/p06-post-delete-protected-read-2026-11-18.json).

P06.05c3b adds deletion confirmation to the static editor. Chromium
verified cancellation, a dropped committed response, byte-identical
retry, editor dismissal and focus on the success message. TypeScript,
strict Biome, source limits, codegen drift and all 97 admin tests passed.
P06.05d1 protects author retirement and restore to retired snapshots at
Atlas `20261113002500`. PostgreSQL verified the competing canonical
writer and an upgrade with retained membership. Native Ory and
GraphQL returned the typed `REFERENCED` result. The published external-
link guard remains in P06.05d2.

P06.05d2a protects current published external-link memberships at Atlas
`20261113002600`. Real PostgreSQL verified both lock orders, withdrawal,
restore refusal, and populated backfill. The restricted API role can
publish but cannot directly alter membership rows. Typed API results and
the retirement action remain in P06.05d2b.

P06.05d2b1 exposes protected `retireExternalLink`. Native Ory verified
`REFERENCED`, rollback, successful retry after withdrawal, exact receipt
replay, `EXTERNAL_LINK_UNAVAILABLE` on publication, and a successful
publication after restoring the live snapshot. P06.05d2b2 covers the
static editor action and Chromium.

P06.05d2b2 adds external link retirement to the static admin. Chromium
verified cancel focus, exact retry after a dropped committed response,
and refreshed retirement status with keyboard focus. The latest native
P06 regression selection passed with `-race`, as did all 99 admin unit
tests, TypeScript, strict Biome, source limits and admin codegen drift.
The phase checkpoint still carries the open 16 MiB resource gate.

P06 functional checkpoint evidence covers publication and competing
editors, routes and redirects, revision restore and retention, and
withdrawal, deletion and retirement in the static admin. The resource
gate stays open. The last protected-read high-water mark was 17,084,416
bytes against 16,777,216, and the complete mixed workload still needs
measurement. This does not prevent work on independent P07 core values.

P07.01a defines validated image upload metadata, the temporary object
key and the exact declaration fingerprint. Go race and strict lint
passed. The isolated core slice is commit `6ca3064`. PostgreSQL upload
intents, the direct S3 signer and finalization are still pending. The
current Dev Container has app and PostgreSQL services; no configured
S3 fixture is running in that Compose project.

P07.01b persists media upload declarations at Atlas `20261113002700`.
The application rechecks `ManageMedia` under the actor row lock, and
an exact retry returns the original ID and 15-minute expiry. Restricted
PostgreSQL verified conflict, revocation, commit rollback and populated
upgrade. Signing, S3 PUT, GraphQL exposure and finalization remain open.
No S3 fixture executable was found in the current Dev Container.

P07.01c signs direct PUTs after an upload intent commits. The application
withholds the signer on commit failure. Real RustFS 1.0.5 under the
existing Dev Container verified a PUT, HEAD, expiry, mismatched length,
MIME, checksum and the configured browser-origin CORS preflight. The
GraphQL route, browser transfer and HEAD-to-job finalization are pending.

P07.01d1 adds the atomic media finalization receipt and verification
job at Atlas `20261113002800`. The restricted role can insert an
observed object for the original actor and command. PostgreSQL validates
expiry, byte length, MIME and any declared SHA-256, then commits
`UPLOADED` and one kind 11 job together. Concurrent replay, rollback,
orphan job refusal and a populated upgrade have PostgreSQL coverage.
The runtime S3 HEAD and replay orchestration remain P07.01d2.

P07.01d2 connects actor-scoped finalization to signed S3 HEAD. A committed
retry returns the original job without consulting storage. A new request
releases the first transaction before HEAD and rechecks authority and
expiry under the acceptance transaction. Restricted PostgreSQL verified
replay with storage unavailable, mismatched object and actor revocation
during HEAD. The real RustFS adapter verified checksum, ETag and a
missing object.

P07.01e1 exposes the upload grant and verification receipt through two
protected GraphQL mutations. The direct PUT grant includes the signed MIME
and optional checksum. The verification receipt remains replayable when the
temporary object is gone. Static admin transfer and verification polling
remain open under P07.01e2.

The native GraphQL test passed with Ory, restricted PostgreSQL and RustFS.
It verified unauthenticated rejection, intent replay, changed input
conflict, missing S3 object, direct PUT, and receipt replay after removing
the object. Strict Go lint, Go race, RustFS integration and codegen drift
checks passed. No new migration was needed.

The protected-read probe finished 7,000 requests with zero request
failures at concurrency 20 and 100 requests/s. Peak VmHWM reached
17,346,560 bytes during warm-up against the 16,777,216-byte limit. Media
storage was disabled in this probe. The memory gate and the full mixed
scenario remain open. See the
[protected-read report](reports/p07-media-upload-protected-read-2026-11-18.json).

P07.02a verifies the S3 reader for the worker. RustFS without versioning
rejected reading a replaced or deleted object with the old HEAD metadata.
With versioning it returned exactly the accepted bytes after replacement.
The adapter validates response identity and metadata before handing out
the bounded stream. Strict Go lint, Go race, RustFS and the native GraphQL
media regression passed. Worker job composition and image validation
remain open.

P07.02b1 verifies bounded staging and SHA-256. The core accepts exactly
the declared byte count up to 20 MiB and rejects extra bytes before writing
them. Live RustFS exercised staging both unversioned and pinned-version
streams. Decoder and worker publication remain open.

P07.02b2 verifies staged PNG, JPEG and WebP including format, full decode
and dimension limits. The live RustFS test exercised signed PUT, HEAD,
fenced GET, SHA-256 and decode together. Strict Go lint, Go race and
module verification passed. Runtime job composition, copy/publication
and legacy format parity remain open.

P07.02c1/c2 verify S3 blob storage and the worker's object operation.
On RustFS the final PNG had the verified bytes and the same object
version after replay. A malformed PNG never created a final object.
HTTP cases also cover key collisions and retryable conflicts. Strict
Go lint, Go race and native media GraphQL passed. Lease-based queue
execution, PostgreSQL registration and cleanup remain open.

P07.02d1 adds Atlas 20261113002900 and the private completion command.
The PostgreSQL transaction binds a live job and attempt to the accepted
upload, reuses the blob only when its metadata matches and commits the
media ID, completion receipt, upload state and job settlement together.
Restricted-role tests exercised the typed sqlc path, distinct media IDs
sharing one blob, stale replay, denied direct access, metadata conflict
and expiry during a real blob lock wait. The populated Atlas upgrade and
local migration replay/apply passed. Worker polling, end-to-end crash
recovery and localized metadata remain open.

P07.02d2 adds Atlas 20261113003000 and the restricted kind-11 lease
operations. PostgreSQL verifies SKIP LOCKED, five-attempt exhaustion,
refusal after expiry, same-attempt renewal, accepted-observation loading
and known failure settlement through the typed sqlc store. Media access
to retention and common internal helpers is denied. Existing retention
callers retain their fixed-kind function signatures. Atlas validated and
applied the migration locally without diagnostics. Compiled media-worker
composition and kill/restart acceptance remain open.

P07.02d3 wires the compiled private media worker through validated
database and S3 settings, exact role readiness and supervised leases.
Native PostgreSQL/RustFS tests killed the process after the final blob
write, reclaimed the job after lease expiry and committed one media
registration without changing the S3 version. A malformed PNG reached
FAILED with no final object. Localized media metadata, cleanup, format
parity, browser UX and CI acceptance remain open.

P07.04a adds the localized media text value and Atlas 20261113003100.
The database binds each current head to a matching immutable snapshot
and checks exact media, locale and text when restoring. Atlas replay,
local apply and upgrade of a registered media row passed. Upload
metadata capture, editor commands and GraphQL remain open.

P07.04b1 binds exact initial localized text to uploads. The protected
GraphQL path rejects a new disabled-locale request and preserves receipt
replay. Atlas 20261113003200 carries the declaration through the immutable
upload receipt to revision one at worker completion. Older uploads keep
their original compatibility path. Edit, restore and metadata read API
remain open.

P07.04b2 adds anonymous publicMedia lookup for exact enabled locales.
The API returns current text and verified image metadata after a locale
edit, and returns null for disabled, missing or deleted media. The
public projection omits object keys, creators and media history.
Worker status, protected editorial history, mutation and binary
delivery remain open.

P07.04b3 adds protected current media text, bounded locale history and
exact historical revision lookup. ManageMedia authority is checked
before reading. The current head and restore source carry their own
revision IDs and versions; pagination cursors bind to media and locale.
Write commands and browser integration remain open.

P07.04b4 adds Atlas 20261113003300 and typed SQL for add-locale, edit and
restore receipts. PostgreSQL serializes writes on the live media row,
checks the expected locale version, and commits the head, immutable
snapshot, audit and original receipt together. Exact retries retain the
first receipt. Identical edits keep the original head and create no audit.
Go application wiring and GraphQL mutations remain open.

P07.04b5 connects add-locale, edit and restore to the Go service and
restricted PostgreSQL adapter. Atlas 20261113003400 binds optimistic
writes to both the expected revision ID and row version, including
backfill for existing receipts. Go rechecks ManageMedia and withholds
receipts until commit. GraphQL mutations and browser UX remain open.

P07.04b6 exposes the addMediaLocale, editMediaTranslation and
restoreMediaTranslation mutation unions. The native Ory/compiled API test
under the restricted PostgreSQL role verified anonymous denial, accepted
edits and restore, exact replay, stale versions, input conflicts and
immediate public visibility. Media editor UI and retained-reference
deletion remain open.

The protected read resource probe after P07.04b6 measured 17.21 MiB
VmHWM with 6,000 successful requests at 100 req/s and concurrency 20.
This exceeds the 16 MiB gate. See
docs/reports/p07-media-translation-protected-resource.json.

P07.04c installs the live-media key on retained post attachment and SEO
references. Real PostgreSQL verified both commit orders for each scope
and a populated Atlas upgrade. The existing author avatar restrictions
still pass. Media delete commands and worker scheduling are pending.

The repeated protected read probe still exceeds 16 MiB. At the sampled
peak RSS, file-backed pages account for 11,935,744 of 18,096,128 bytes.
See docs/reports/p07-protected-resource-memory-breakdown.json. Attribution
to a mapped segment and optimization remain pending.

P07.04d adds Atlas 20261113003600 and the Go/pgx deletion command.
ManageMedia is rechecked under the actor lock. The database retires one
unreferenced media record and commits its immutable receipt and audit.
Restricted-role tests cover replay, rollback, commit failure, revoked
authority, retained references and preserving another active media record
sharing the blob. GraphQL deletion and delayed blob cleanup remain open.

P07.04e exposes deleteMedia through the compiled authenticated GraphQL
API. Native Ory/PostgreSQL verifies retained-attachment rejection,
exact replay, changed-target conflict, public disappearance and protected
history after retirement. Blob cleanup scheduling and execution remain open.

P07.05a1 adds the durable kind-7 request after the last live blob reference,
with a 24-hour recovery delay. New registration cancels pending cleanup.
PostgreSQL serializes both commit orders on the blob identity. Full S3
execution fencing, recovery and the cleanup worker remain open.

P07.05a2 retains final verified HEAD metadata in the media worker result,
including ETag and optional version ID. Actual RustFS confirms the stored
version survives conditional reuse. Persistence and cleanup execution
await the storage contract decision requested from the owner (versioned
final bucket versus generation-scoped keys).

P07.06a adds actor-scoped mediaUploadStatus with waiting, verifying,
ready, failed and expired phases. Real PostgreSQL verifies all phases
and owner isolation. Native Ory/API/RustFS verifies the query through the
normal upload flow. Media listing and browser integration remain open.
The physical cleanup storage-contract decision is still pending.

P07.06b adds the bounded adminMedia list with exact-locale text, stable
IDs, filenames and verified blob metadata. Media authority precedes reads
and cursor parsing. Real PostgreSQL/Ory tests cover pagination, locale
isolation, missing translation and soft deletion. The media browser UI
and selection controls remain open.

P07.06c adds the static /admin/media/ library and shared navigation.
It displays committed IDs as stable row keys, filenames, exact-locale
alt text and verified MIME, dimensions and byte counts in 20-item pages.
Changing locale resets pagination. Native Ory/API/PostgreSQL browser
acceptance passed with 21 records, including a 390px dark viewport and
no serious/critical axe findings (34.977 s). Strict admin/Go lint,
admin typecheck, 99 frontend tests and admin codegen drift passed.
Upload/editor controls, binary presentation and media pickers remain open.
The physical cleanup storage-contract decision and 16 MiB gate remain open.

P07.01e2a permits the configured temporary-upload origin only in static
admin connect-src, retaining self and the existing script/form policy.
Unsafe or noncanonical sources fail initialization before listening.
Native Ory/PostgreSQL with the compiled API verified actual header
propagation (1.527 s). Full Go race and strict Go lint passed.
The direct browser PUT and upload UI remain pending.

P07.01e2b implements direct File uploads from the static media library.
The attempt retains one command and its completed declaration/transfer
stages for retry. After finalize, an opaque upload ID restores observation
after reload. Native Chromium/Ory/API/PostgreSQL/RustFS/media-worker
acceptance passed (36.973 s): one credential-free PUT, exact replay after
a discarded real finalize response, READY after reload, exact Ukrainian
alt, verified 3x2 dimensions and FAILED for corrupt image bytes.
Strict admin/Go lint, TypeScript, 99 frontend tests, full Go race and
admin codegen drift passed. Browser-tagged Go fixtures are now included
in strict lint. The picker exposes PNG/JPEG/WebP up to 20 MiB.
Other legacy image formats, metadata editor/pickers, binary delivery,
physical cleanup and API resource acceptance remain open.

P07.06d adds exact-locale media text editing and locale creation from
row buttons. Save captures the current head; a lost response retries
the same command and payload. Stale writes retain the draft and require
explicit reload. Optional text distinguishes null from an empty value.
Native Ory/API/PostgreSQL/RustFS/worker browser acceptance passed in
39.188 s, including a concurrent real API edit, focus restoration,
390px dark layout and no serious/critical axe findings. Strict admin
lint, both TypeScript projects, 99 frontend tests and admin codegen
drift passed. Media history/restore, deletion controls and pickers
remain open, alongside binary delivery, format parity, cleanup and
the 16 MiB API gate.

P07.06e adds bounded media text history, immutable revision comparison
and confirmed restore. Opening history refreshes the current head and
locks competing editor/selection controls. Unknown results retain the
command; a changed target requires an explicit reload. Native browser
acceptance passed in 39.280 s: unchanged edits keep their head, exact
restore replay stays at version 5, a new restore creates version 6,
and real history pages contain 20 then 1 of 21 revisions. Restore source
provenance, current-head comparison and the 390px dark/axe checks passed.
Strict admin lint, both TypeScript projects, 99 frontend tests and admin
codegen drift passed. Media deletion controls, binary delivery, pickers,
format parity, physical cleanup and API resource acceptance remain open.

Configuration checkpoint 8b439ce commits the generated Next.js artifact
exclusions and exact Q-029 media-page export exception. It includes only
Biome configuration and its quality documentation. Existing staged Go
GraphQL entries were preserved; media UI/runtime prerequisites remain
in the worktree. No push was performed.

P07.06f adds confirmed media removal and exact retry after response loss.
A real retained post revision blocks removal; its media stays available.
A successful removal leaves the live list and public API, while retained
history remains read-only in the selected editor. Closing that record
focuses library results after its row disappears. Native Ory/API/PG/S3/
worker browser acceptance passed in 39.299 s, including identical delete
commands and receipt bodies after dropping a real committed response.
The 390px dark confirmation fits and has no serious/critical axe findings.
Strict admin/Go lint, both TypeScript projects, 99 frontend tests and
admin codegen drift passed. Media pickers, binary delivery, remaining
formats, physical cleanup and API resource acceptance remain open.

P07.06g1/g2 add protected selected-file lookup and post attachment/SEO
media selection. Selected live metadata resolves outside the first library
page without locale fallback. Attachment uses shared save; SEO media is
included in localized autosave/equality/conflict snapshots and clearing
writes null. Native PostgreSQL race (1.710 s), compiled API/Ory/S3 race
(2.848 s) and browser acceptance (52.096 s) passed. The browser selects a
real verified upload from page two and reloads both persisted references;
390px dark layout and axe checks pass. Strict Go/admin lint, both TypeScript
projects, 101 frontend tests, full Go race, sqlc/gqlgen/admin drift and Atlas
validation passed. Q-030 limits one React htmlFor lint exception to the
choice component under the owner's existing delegation. Media prerequisites
and UI remain in the worktree. Binary delivery, avatar selection, remaining
formats, physical cleanup and API resource acceptance remain open. The
previous 16 MiB miss is unresolved; this slice did not remeasure it.

Quality checkpoint b58c854 commits only Q-030, its
Biome override and checkpoint rationale. All staged generated Go entries
were preserved; feature implementation remains in the worktree. No push.

P07.06g3 adds the New author form with verified avatar selection. Native
browser acceptance passed in 57.945 s: selected uploaded file, committed
response loss, exact command/receipt replay, public avatar readback, 390px
dark layout and axe. Strict admin lint/source checks, both TypeScript
projects, 101 frontend tests and admin generation drift passed. This is
the creation path; author edit/history and the CMS user picker remain open.

The owner approved a private final bucket with signed GET validity capped
at 60 seconds (2026-11-19), accepting existing grants until original expiry
after removal. P07.07a adds the redacted application grant and S3 signer.
Real RustFS verified exact bytes, refused unsigned/expired GET, changed
method, changed cache-control and changed key. S3/raster race passed in
1.214/1.349 s. Full Go race and the complete strict Go lint matrix passed.
GET validity is further capped by temporary credentials; response caching
is private/no-store. API eligibility checks, read-only storage configuration,
wire delivery and browser previews still need implementation. The API RAM
miss and physical cleanup storage-contract decision remain open. No push.

Checkpoint 5ed8f73 commits the independently runnable application download
port/grant, redaction tests and approved delivery decision. Clean HEAD plus
only those two source files passed application race in 1.026 s. The S3
adapter and author/avatar UI remain verified in the worktree with existing
prerequisites. The original two staged GraphQL files are preserved. No push.

P07.07b1/b2/c add live-blob eligibility, separate optional final-bucket
read configuration and public mediaDownload(selector:{id}) {url expiresAt}.
Missing/retired IDs return null. Missing delivery configuration returns
MEDIA_UNAVAILABLE; malformed IDs return BAD_REQUEST. The legacy shared
read:anyone policy is preserved independently of metadata locale. Only
SELECT(sha256_digest) is added to the exact API DB role. It still cannot
read object_key or mutate blobs; missing/excess privileges fail readiness.
Native PostgreSQL race passed in 4.445 s. Native API/Ory/PG/RustFS race
passed in 4.028 s for download/upload/translation, including real PNG bytes,
retirement denial, a usable already-issued grant and no fallback
credentials when delivery is disabled. Static browser regression passed
in 52.607 s. Full Go race, strict Go lint and sqlc/gqlgen/admin drift plus
Atlas validation passed. No rule or threshold was weakened.

The current read resource probe FAILED: maximum VmHWM 17,928,192 bytes
(17.09765625 MiB), limit 16,777,216 bytes. Warm-up 1000 and measurement
6000 requests succeeded without failures, concurrency cap 20 and target
100 req/s. Measurement achieved 99.998 req/s. See
reports/p07-media-download-protected-read-2026-11-19.json. This is the
existing health/locales/viewer mix, not full media/mutation load. API
resource acceptance remains open. No binary image presentation/CSP,
production S3 credential policy validation, production grant changes,
physical deletion or push is claimed. Next: browser image delivery/CSP
and the remaining media checkpoint while retaining the memory failure.

Checkpoint 79685ca commits only the independently runnable application
eligibility service/store contract and its task/worklog. Clean HEAD plus
those two files passed application race (1.028 s). SQL/configuration/API
integration stays in the worktree with the failed resource gate explicit.
No push. Next task is P07.07d: bounded image delivery in the static admin.

P07.07d adds on-demand private image previews to selected references and
the media text editor. CSP separates upload connect-src from final-object
img-src and rejects unsafe/mixed origins before listening. The static image
bypasses the Next optimizer, uses anonymous CORS and no-referrer, and requests
fresh eligibility for refresh/retry. Component-only grants are never query
cached or persisted; expired/unsafe URLs are rejected before rendering.
The final native browser acceptance passed in 53.864 s: real worker-verified
PNG bytes, lost real grant response, interrupted first S3 read, three grants
for two direct image attempts, no CMS cookies/Referer, natural 3x2 dimensions,
unsaved alt retention, 390px dark layout and no serious/critical axe findings.
The preview screenshot was inspected. Native configured CSP passed in
1.460 s; private S3/CORS race passed in 1.452 s. Full Go race, strict Go/admin
lint, both TS projects, 105 frontend tests and admin codegen drift passed.
No new lint exception, DB change or relaxed gate. Production S3 policy/CORS,
format parity and physical cleanup remain open. Memory was not remeasured;
last read probe is still failed at 17.09765625 MiB and full mix is unverified.

Checkpoint 19940e4 commits only the pure expiring preview grant parser, its
four tests and task/worklog. Isolated clean-HEAD tests and strict TypeScript
passed with the same pinned tools. CSP, UI and native integration remain in
the worktree; the two staged generated Go entries were preserved. No push.
Next: close remaining media format parity and cleanup acceptance, then the
P07 checkpoint and downstream public/search/job/admin features. The pending
final-bucket deletion contract and failed memory gate remain explicit gaps.

P07.02b3 adds complete animated GIF verification with the owner's approved
1024-frame / 16,777,216 cumulative logical-canvas-pixel limits. Descriptor
geometry and frame budgets are checked before DecodeAll; malformed later
frames fail verification. Original animation bytes and canvas dimensions
survive worker finalization. Native S3 race passed in 1.182 s; final native
Chromium/Ory/API/PostgreSQL/RustFS/worker acceptance passed in 67.652 s,
including upload, READY, image/gif metadata and private preview retries.
Strict Go/admin lint, full Go race, both TS projects, 105 frontend tests and
admin codegen drift passed. No migration, dependency or lint exception.

Checkpoint eb75a50 commits the independently verified GIF validator and
its approved limits. Checkpoint f4f4058 adds the short fuzz Taskfile target
and Woodpecker Go step. Its exact clean candidate passed strict pipeline
lint and 297,302 fuzz executions (6.009 s wall time). Hosted CI was not run;
no push occurred. Original staged GraphQL entries were preserved. Broader
worker/API/admin integration remains in the worktree. Remaining format and
animation-container parity, physical cleanup and full resource acceptance
remain open. No new memory measurement: last read probe still fails at
17.09765625 MiB; the full mixed-load scenario is unverified.

P02.06d strengthens the API resource probe with 100 ms parent-owned kernel
observations and constant-space maxima. A larger observed value cannot be
discarded by a lower final snapshot; observer failure also fails the gate.
Four real Linux tests and the exact clean candidate's full Go race/lint pass.
The current native protected-read run completed all 7000 responses at the
unchanged rate/concurrency, with 701 samples and 18,067,456 bytes maximum
VmHWM (17.23046875 MiB). The 16 MiB gate remains FAILED; full mixed load is
unverified. See reports/p07-media-gif-protected-sampled-2026-11-19.json.
An eight-entry parse cache reduced allocations but failed RAM acceptance
and was reverted. No runtime/build/cache policy, schema or lint rule changed.
Continue profiling file-backed and anonymous residency before further large
feature expansion. Physical cleanup still awaits its storage decision;
remaining formats, downstream capabilities and production actions stay open.

P02.06e records four rejected memory experiments and restores all original
source/build/runtime settings. Every probe completed 7000 correct responses;
none passed 16 MiB. The largest actually observed peak in the latest normal
mapping-attribution run was 18,182,144 bytes (17.33984375 MiB), above its
regular sampler's 18,108,416-byte maximum. Keep the larger observed failure.
The native mapping/ELF data separates executable from read-only RSS; it does
not yet establish per-section residency or retained schema allocations.
A fresh-context read-only review identified the required attribution gaps.
See reports/p07-api-memory-experiments-2026-11-19.md. Next: investigate schema,
Go metadata and existing observation work before another source change;
large feature expansion stays held under the plan. No candidate or weaker
resource gate was retained. Full rewrite/mixed workload remains incomplete.

P02.06f provides direct owned-PID page-present observations. At60 s, .text
held 5,386,240 bytes, .gopclntab 3,686,400 and .go.type 1,736,704. These are
adjacent non-atomic section reads with overlapping boundary pages, not an
exact summed breakdown or proof of removable memory. Native workload again
completed all 7000 responses; its regular peak 18,173,952 bytes still FAILS.
See reports/p07-api-section-attribution-2026-11-19.md. Scratch gqlgen/pgx
builds were not adopted and do not establish database or RSS acceptance.
The draft plans/resource-gate-order-proposal.md awaits owner decision;
current large-feature stop rule remains active. Continue independent
P02.06g aggregate runtime class/live-heap attribution while waiting.

P02.06g verifies typed aggregate system classes, previous-GC live heap,
last limiter cycle, forced-GC count and actual profiling interval through
real runtime tests and native API snapshots. Exact clean-HEAD and complete
worktree Go race/lint passed. Every native run completed all 7000 responses;
the normal class run still FAILED at 17,977,344 bytes, while two command-local
profiling/soft-target experiments failed at 19,181,568 and 18,190,336 bytes.
No experimental policy was retained. Sys classes are not RSS; the live/limiter
metrics can belong to an adjacent cycle. See
reports/p07-api-runtime-classes-2026-11-19.md. The order proposal remains
pending and final full-scope/16 MiB acceptance is not achieved.

### P02.06i: typed JSON preflight experiment rejected

Direct decoder allocations fell in a temporary candidate, but native API/Ory/PG
VmHWM still FAILED at18,112,512 bytes with7000 correct responses and701 samples.
Candidate also tightened nested extension duplicate-key rejection. Exact original
decoder/contract restored; normal API rebuilt, transport race/strict lint pass.
[Evidence and reproduction](reports/p07-api-typed-envelope-2026-11-19.md).
The phase-order proposal remains unanswered; no requirement or gate changed.

### P02.06j: compiler metadata experiment rejected

Pinned Garble Tiny with current no-inlining policy failed build/startup controls;
normal-inlining Tiny reached7000 correct native responses but FAILED at19,910,656
bytes VmHWM. Startup-only samples are not memory passes. Ordinary Go binary/build
policy restored, source/manifests unchanged; no diagnostic loss adopted.
[Exact evidence](reports/p07-api-garble-2026-11-19.md). Phase-order decision remains
unanswered; full implementation/mixed acceptance and16 MiB remain mandatory.

### P02.06k: CPU attribution and collector control

Observer projection increased allocations and was rejected without production change.
An owned private CPU profile completed real native requests and exposes GC/query
parse/validation cost; its instrumented RSS is not normal acceptance. The separate
unprofiled classic-GC control completed7000 correct responses/701 samples but FAILED
at18,243,584 bytes. Exact ordinary binary/default report restored, no collector,
observer or source change retained. [Evidence](reports/p07-api-cpu-attribution-2026-11-19.md).
16 MiB/full mix and the pending phase-order decision remain unchanged.

### P02.06l/m: upstream compiler and retained-allocation checkpoint

New immutable upstream Tiny/runtime-only-inlining source starts the API but still
FAILED at22,282,240 bytes with7000 correct responses. No compiler change adopted.
[Compiler evidence](reports/p07-api-garble-upstream-2026-11-19.md).
A separate private count/stack allocation profile identifies sampled schema/runtime/
HTTP/pgx sites without object contents or forced GC. Its instrumented RSS is not
acceptance;1850.31 pprof kB≈1.81 MiB corrects the earlier1.85 MiB conversion.
[Allocation evidence](reports/p07-api-allocation-attribution-2026-11-19.md).
Exact ordinary binaries/default reports restored; production source/flags unchanged.
The large-feature stop rule/proposed phase-order change remains unchanged.

Independent next action: enforce the already-approved quality contracts. A fresh
unit-only profile gives core93.4089%, but41.1438% for non-generated files present
in that profile. Native/cross-process coverage is not merged, and existing Task
only reports; those numbers do not certify all-handwritten80% acceptance.
P01.07 tracks scope/completeness, native counter collection and strict enforcement.

### P02.06n: all-source reporting maximum

Added maximumObserved across all stored discrete/periodic kernel reads. TDD/load
and full Go race/coverage, strict Go lint/source limits pass. Actual unprofiled
normal API7000 correct requests/701 samples emits18,063,360 bytes and correctly
FAILS16 MiB. Original gates/settings unchanged; no profiling/compiler adopted.
[Evidence](reports/p07-api-report-maximum-2026-11-19.md). Current unit/race baseline
is core93.4089%, handwritten files present in that profile41.1438%; native counters
are still absent and all-handwritten80% acceptance remains unproven. P01.07 next.
