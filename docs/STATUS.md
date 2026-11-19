# Project status

Last updated: 2026-11-19

## Current gate

Stage 5: implementation. P01 foundation is verified locally. Current API resource acceptance
is FAILED against 16 MiB; historical feasibility results do not establish current compliance.
P03–P07 functional implementation remains in progress; final mixed workload is unverified.

P01.11 is locally verified: all handwritten Go8929/10668=83.6989%, core943/971=97.1164%,
with actual nested tool profiles and complete compiled-source validation. Missing
nested profiles and zero-hit CLI records fail; exact isolated source passes race,
strict lint/tidy/source/CI checks. [Evidence and limits](reports/p01-nested-coverage-2026-11-19.md).
Earlier root83.8% remains root-only; hosted CI/clean-HEAD full collection are unverified.
P01.11 independent correction is complete. Goal is blocked awaiting the existing
owner decisions: exact Go1.27.4 upgrade (security acceptance cannot pass on the
approved1.27.3 pin) and proposed phase-order change (P02 still holds dependent
large features after measured RAM failures). Both have remained unanswered
across preceding goal checkpoints; no additional independent implementation task
is currently open. This does not prove16MiB impossible or relax any requirement.
Resume after the owner resolves the documented proposals; keep production/push
closed. No new approval request or inferred consent is recorded here.
P02.06o rejected DB maximum1 (16.984375MiB) and list workers1 (17.21484375MiB),
each7000 correct responses/701 samples. Exact ordinary policy/report/index restored.
[Evidence](reports/p07-api-resource-controls-2026-11-19.md). Security has0 high,
8 unresolved occurrences of the same Go1.27.3 advisory; its [17-file patch](plans/go-1.27.4-security-upgrade.md)
and the [phase-order proposal](plans/resource-gate-order-proposal.md) remain
unapproved. P04-P13 large-feature investment remains held; full CMS/final mixed
16MiB acceptance and hosted CI are incomplete. No SDK/config/constraint change.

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
rehearsals remain open. The phase-order proposal still has no owner answer; the
P02 large-feature stop condition and 16 MiB/full-mix gates remain in force.

- Capability map: approved.
- Specifications and constraints: approved on 2026-10-28; baseline `d22b1fe`.
- Owner-requested numeric-kind, metadata-history, and search refinements: recorded in ADR-0008.
- ADRs: accepted records of the approved architecture, not evidence of implementation.
- Implementation plan: approved by the explicit autonomous implementation request on 2026-10-28.
- Atomic tasks: recorded in `docs/tasks/`; task gate explicitly approved in the same request.
- Application code: Unicode post kind, strict API configuration, persisted locale registry and copied typed identity job inputs.
- Quality: default-all Go lint, stable-all Biome, strict TS, AST source sizes and core graph checks pass.
- Schema: Atlas through 20261108000100 verifies locale/CMS mappings, identity jobs, author/tag acceptance and shared/localized external-link history against real PostgreSQL. Claim/reclaim, lease/dispatch/result fences, retry and quarantine are verified; see [job persistence](runbooks/job-persistence.md).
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
4. P04.01b1 verifies Go static delivery with an owned fixture. P04.01b2a verifies the TypeScript manifest producer against export fixtures. Build the real export and finish client navigation, exported 404, browser/CSP and mounted resource acceptance. P04.02a/a1 verify same-origin recovery through the real API, owned Kratos queue and loopback SMTP delivery. P04.02b verifies the TypeScript flow, logout and viewer/cache controller boundaries. Static forms, real-browser acceptance and production SMTP configuration remain open.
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
Next backend slice is P04.05 external links/creation defaults; static admin still awaits
the recorded dependency/security gate and browser integration.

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
