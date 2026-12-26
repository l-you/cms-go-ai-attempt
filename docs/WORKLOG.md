# Worklog

This append-only log preserves compact session recovery evidence. Each non-trivial repository
change records **What**, **Why**, verification, and approval/gate state. It does not replace Git,
specifications, ADRs, plans, or task tracking.

## 2026-10-27 — Dev Container bootstrap

**What:** Added a Debian Trixie Dev Container with pinned Go, Node/pnpm, Task, Atlas, Docker CLI,
and ephemeral PostgreSQL databases `cms` and `atlas_dev`.

**Why:** Project commands must run inside a matching container, but `cms-go` had no development
environment and could not progress beyond research.

**Verification:** After the user-run rebuild, the container parsed Compose, connected to PostgreSQL
18.6 databases `cms` and `atlas_dev`, and reported Go 1.27.3, Node 26.8.1, pnpm 11.22.0,
Task 3.54.0, and Atlas 1.3.0.

**Gate:** Runtime-verified; ready for an atomic bootstrap commit.

## 2026-10-27 — Rewrite specification draft

**What:** Added requirements, architecture, data, API/auth, admin, jobs/media/AI,
operations/migration, and enforceable constraint drafts.

**Why:** The approved capability map requires a complete owner-approved specification before any
plan or implementation. Durable files prevent architectural decisions from living only in chat.

**Verification:** Markdown/source consistency review and repository checks are pending after all
draft files are complete.

**Gate:** Awaiting owner specification approval; a documentation-only commit is allowed, but no
plan or implementation is authorized.

## 2026-10-27 — Legacy metadata parity audit

**What:** Corrected author, tag, external-link, media-localization, and typed AI-translation
contracts from the pinned legacy collection definitions and history.

**Why:** The first draft incorrectly localized the tag identifier, allowed HTTP external links,
and did not distinguish post revision translation from non-versioned localized entities. The
unused plaintext author Twitter key is intentionally replaced by deployment-owned secret
references.

**Verification:** Compared the specifications with pinned author, tag, media, external-link,
search-plugin, and social-field source plus the introducing Git commit.

**Gate:** Included in the unapproved specification draft.

## 2026-10-28 — Specification consistency audit

**What:** Separated media identity from deduplicated blobs, made upload verification worker-only,
added typed author/tag search results, required both global/translation concurrency tokens, and
routed Ory Admin operations through private durable jobs. Clarified the verified Payload PBKDF2
conversion and legacy credential handling.

**Why:** The prior draft could reject duplicate media records, let image decoding affect the API
RSS budget, omitted legacy author/tag search results, and contradicted its own rule that the API
binary cannot reach Ory Admin.

**Verification:** Compared the pinned Payload 3.82.1 password implementation and collection/search
behavior with current Ory credential-import documentation; completed a cross-document contract
review. The rebuilt project environment and databases are verified separately above.

**Gate:** Included in the unapproved specification draft; no plan or application code created.

## 2026-10-28 — Accepted specifications and implementation plan

**What:** Recorded owner approval of specification baseline `d22b1fe`, accepted the constraint
contract, added seven architecture decisions and a full 15-phase implementation plan, and moved
the status to the planning gate.

**Why:** The owner confirmed the specification after its summary and approved continuation. The
plan makes risky memory/auth assumptions testable early and preserves complete feature/migration/
production scope while defining small task breakdown as the next gate.

**Verification:** Reviewed the current clean Git state, legacy pin, accepted specifications,
constraints, and matching running cms-go Dev Container. A read-only Node check inside that
container passed relative-link and 120-column checks for 14 documents and range coverage for all
12 requirement groups. `git diff --check` passed. These are documentation checks; no new application
runtime or implementation is claimed.

**Gate:** Specifications accepted. Plan awaits owner review. Atomic tasks and application code
are not created at this gate. Commits are authorized locally; push/deployment remains separate.

## 2026-10-28 — Research-backed metadata and search refinement

**What:** Kept post kind numeric/derived, removed it from AI output, added typed immutable metadata
history without drafts, and specified transactionally synchronized all-locale search projections,
stored generated vectors, and rebuild/write serialization. Added ADR-0008 with official sources
and updated requirements, API/admin/job/migration contracts and plan coverage.

**Why:** The owner requested research and adaptation of the three reported design conflicts.
History and draft workflows are independent CMS capabilities; recoverable metadata and explicit
cross-table projection ownership meet the existing strictness and correctness requirements.

**Verification:** Read official Payload, Directus, PostgreSQL 18, and GraphQL references and the
pinned legacy collection/history paths. The Node documentation check inside the matching running
Dev Container passed for 22 files: relative links, 120-column limits, unique requirement IDs, and
all 12 requirement-group ranges. `git diff --check` passed. No application schema or runtime
behavior is implemented or claimed.

**Gate:** Authorized specification refinement; the implementation plan still awaits owner review.

## 2026-10-28 — Autonomous implementation authorization and task ledger

**What:** Recorded explicit plan/task-gate approval and created the full phase/task ledger with
acceptance, dependencies, owning paths, and verification contracts. Selected P01.01 as the first
TDD slice.

**Why:** The owner requested complete implementation and removed repeated plan/task confirmations.
Tasks preserve the full CMS/recovery/cutover scope while keeping increments independently testable.

**Verification:** Inspected clean cms-go Git state and the matching running container; Go 1.27.3
and golangci-lint 2.15.0 are available. Ledger commands are future contracts until actually added.

**Gate:** Implementation authorized. Production and container lifecycle boundaries remain intact.

## 2026-10-28 — Go foundation and first TDD slice

**What:** Added the Go 1.27.3 module, Taskfile test/race/coverage commands, numeric `PostKind int16`
derivation, external-package Testify boundary tests, and initial Go service instructions. Added
golangci-lint 2.15.0 in an isolated tools module with all linters enabled and explicit import rules.

**Why:** A real domain invariant provides meaningful early tooling evidence. Unicode scalar counts
preserve the approved content contract; test/tool dependencies must not inflate the API module.

**Verification:** RED failed because the implementation did not exist. GREEN and race passed.
Statement coverage for the content package is 100%. Initial lint reported depguard/assertion
diagnostics, which were corrected through explicit architecture configuration and assertions;
subsequent lint reported zero issues with no disabled linters. Deprecation warnings are retained.

**Verification extension:** All available Taskfile lint, format, test, race, and coverage commands
passed through the pinned isolated tools module. A temporary unformatted core file importing
Testify made lint fail specifically with depguard and formatting return nonzero. The fixture was
removed; no suppression or disabled linter was introduced.

**Gate:** P01.01–02 complete; architecture/size enforcement follows. No API/RSS completion claim.

## 2026-10-28 — Core boundaries and Go source limits

**What:** Added dependency-boundary fixtures plus the actual core dependency graph check, and an
AST-based physical source limit scanner wired to Taskfile. Included Go function literals,
Unicode columns, malformed source, file boundaries, and generated convention fixtures.

**Why:** Strictness must reject violations mechanically. Quality scanning stays outside API/core
runtime. A separate CLI is unnecessary while Taskfile can invoke the complete check directly.

**Verification:** Each checker first failed before implementation. Default-all lint has zero
findings without disabled linters. Source/architecture tasks and race pass. Statement coverage is
100% for core content and 96.3% for quality. Deprecated-linter warnings remain visible.

**Gate:** P01.03 complete; Go part of P01.04 verified. TypeScript size/tooling follows. A first
documentation patch failed due to a wrapped path; this follow-up records the code commit evidence.

## 2026-10-28 — Biome Node CLI rule applicability

**What:** Recorded Q-001, a single-file applicability exception for Biome `noNodejsModules` in
`tools/frontend/check.ts`. Browser/admin source retains the rule and all other stable rules.

**Why:** The all-stable preset rejects Node fs/path/process imports even in an explicitly Node-only
development CLI. These are required to scan source files; the exception does not relax the static
admin or production-runtime contract. The owner's strictness policy allows demonstrated harmful
checks to be scoped with written evidence; no source suppression is added.

**Verification:** The unscoped configuration reports exactly three builtin-import warnings in that
CLI. Verify acceptance of the CLI and rejection of the same imports under admin before completing
P01.05. Source-size/any/type protections remain enabled.

**Gate:** Documented applicability decision; full frontend tooling verification continues.

## 2026-10-28 — Strict TypeScript foundation

**What:** Added exact workspace packages and frozen lockfile, all-stable Biome, strict TypeScript,
the approved locale whitelist, and parser-based full physical size/suppression/TS-only checks.
Added `task validate:foundation` to run meaningful existing gates without pretending later product
features already exist. TypeScript 6.0.3 provides the stable compiler API used by source tooling.

**Why:** Biome's body-only function limit cannot alone enforce the whole-function physical limit.
Parser-aware comments avoid false positives in template fixtures. Tooling remains outside the API.

**Verification:** TDD exposed missing implementations and a template-interpolation false positive,
then all ten TS tests passed. Frozen install and `task validate:foundation` passed. Actual temporary
fixtures were rejected by TS7006, Biome noExplicitAny/noNodejsModules, and the JS source gate, then
removed. Q-001 is limited to the Node CLI; no suppression comments were introduced. The initial
stdin Biome attempt produced a generic error, so actual-file diagnostics were used as evidence.

**Gate:** P01.04–05 complete. Woodpecker and full-product coverage/integration/RSS gates remain open.

## 2026-10-28 — Woodpecker foundation workflow

**What:** Added a configuration-first quality DAG with official Go/Node/CLI/native clone images
pinned to registry manifest digests. Pinned the CLI in a separate development module and added
`task ci:check` to the foundation aggregate. Recursive legacy submodule checkout is disabled.

**Why:** Available quality gates must run reproducibly before application work expands. Explicit
native workflow commands avoid hidden remote composition and shell wrappers. CLI dependencies
remain outside the API runtime graph.

**Verification:** Official Woodpecker 3.18.1 strict lint accepts the workflow. A temporary malformed
boolean command fixture is rejected and removed. `task validate:foundation` passes. Registry
metadata was read without pulling/running images. Remote CI and merge protection are unverified;
no push or lifecycle operation was performed.

**Gate:** P01 complete locally; P02.01 is next. Coverage thresholds, security scans, product
integration, codegen, browser and full RSS acceptance remain pending, not silently passing.

## 2026-10-28 — Strict API configuration

**What:** Added typed deployment modes, explicit owned environment keys, bounded pool/GraphQL
settings, exact origins, redacted database secrets and bounded rooted mounted-file reading.
Documented the exact configuration surface. Corrected nested Task argument routing so focused
Go flags do not leak into Vitest.

**Why:** Invalid production configuration must fail before starting listeners. Unknown settings,
ambiguous secret sources and unsafe origins cannot silently become defaults. Pool and request
ceilings limit accidental unbounded work without weakening the approved production defaults.

**Verification:** RED failed before implementation; GREEN covers required/unknown/duplicate keys,
URL/origin safety, every numeric boundary, duration bounds, modes and secret diagnostics. Strict
default-all lint, source-size checks and race/coverage were run. No linter exclusion was added.
The first focused command exposed inherited Task CLI arguments; explicit empty child args fixed
the error and the same focused command then ran both intended suites successfully.

**Gate:** P02.01 complete. Server composition, real database/gqlgen transport and RSS remain P02.

## 2026-10-28 — Atlas Community and real locale SQL path

**What:** Added the strict locale registry migration, sqlc query/output, pgx adapter, core locale
type and real DB constraints/cancellation tests. Added deterministic SQL drift/replay tasks and
Woodpecker PostgreSQL workflow. Verified official Community checksums and persisted the correct
Dev Container flavor without rebuilding. Scoped pgx imports to its adapter and integration tests.

**Why:** The first working path must prove database and generator behavior before expanding the
schema. Legacy CMS regional codes differ from website short paths; source/history confirm the
approved eight-code registry. Exactly-one-default includes commit-time and truncate protection.

**Verification:** RED first lacked generated queries, then the real DB returned relation-missing
42P01. Community replay/lint/apply, seeded reads, SQL checks/FK/default triggers, adapter cancellation,
ordinary/integration lint, complete foundation gate and generation drift pass. Core locale coverage
is 100%. Copied-directory checksum drift and temporarily changed authored SQL fail as expected;
applied/generated files were not edited. First FK fixture exposed PostgreSQL's temp/permanent
restriction and was corrected to rollback-scoped DDL. A race run exposed a shared-fixture deadlock;
reduced/full retries did not reproduce it. Transaction fixture isolation then passed ten race runs.

**CI boundary:** Automatic review rejected secret-provided migration URLs because they could point
at shared/production databases. The accepted safer configuration fixes targets to the isolated CI
postgres service; only its disposable password is secret. Fixed-target PGPASSWORD authentication
was verified locally with migration status. Both workflow configs lint; remote CI remains unrun.
The standard Atlas Pro-gated lint was not bypassed; official Community 1.3.0 performed the check.

**Gate:** P02.02 complete locally. P02.03 gqlgen transport is next. No push, production access,
write enablement or container/image lifecycle operation was performed.

## 2026-10-28 — Required gqlgen interface signature

**What:** Recorded Q-002 before applying a narrow golangci `ireturn` applicability exception.

**Why:** gqlgen's generated ResolverRoot requires Query to return the exact QueryResolver
interface. A concrete return cannot implement the framework signature. The actual default-all
diagnostic identifies that one method. Application/core returns are not exempted.

**Verification:** Read the generated interface and actual lint diagnostic. This is an isolated,
non-runnable documentation decision; the uncommitted GraphQL slice still requires full checks.

**Gate:** P02.03 continues. Owner's strictness policy authorizes demonstrated narrow exceptions.

## 2026-10-28 — Schema-first real GraphQL locale read

**What:** Added a public locale application port/use case, explicit GraphQL schema/enums,
handwritten mapping resolvers and generated gqlgen executable/models. Enabled only POST transport.
Pinned generator/runtime 0.17.97 in separate dependency graphs; 0.17.98 was younger than seven days.
gqlgen's required dependency graph advances test-only Testify to 1.12.1, released 2026-08-17.

**Why:** A real vertical read verifies architecture and generator behavior before expanding the
schema. Application owns enabled-locale visibility; resolvers map values without SQL/policy.
The generator does not rewrite handwritten resolvers or add CLI dependencies to the runtime.

**Verification:** Application RED failed before implementation; GREEN has 100% unit statement
coverage. Real PostgreSQL-to-GraphQL data/enum assertions pass. The initial cancellation test
incorrectly expected a response after request cancellation; its JSON assertions failed. A stronger
real-network test holds a PostgreSQL table lock, observes query start, cancels the HTTP client and
asserts the actual pgx query terminates with context.Canceled. Three full integration race runs
pass. Cleanup unlocks before closing the server to avoid hanging the failure path.

Default-all ordinary/integration lint, complete foundation, generation drift and compilation pass.
Q-002 is scoped to one exact mandatory framework signature. Corrected depguard globs to include
root-level adapter/transport/application files. An initial blank-import fixture produced other
same-line diagnostics, so it was not counted; isolated depguard with a normal import proves the
application rejects adapters. Temporary schema documentation drift changes generated output and
fails the actual Git-baseline comparison; restoration regenerates cleanly. No generated file was
hand-edited. Remote CI remains unrun; its configuration now includes the real codegen checks.

**Gate:** P02.03 complete locally. Request budgets/redacted errors and runnable lifecycle are next;
no production-ready API, memory result or full-product acceptance is claimed.

## 2026-10-28 — Approved opaque panic argument

**What:** Recorded Q-003 for the ignored argument required by gqlgen's recovery callback.

**Why:** The default recovery prints the panic value and stack to stderr. A custom redacted
callback requires the framework's exact `any` signature; the opaque value must be discarded.

**Verification:** Read the pinned RecoverFunc/default implementation. The owner explicitly
approved only this argument. This isolated documentation commit does not claim recovery tests pass.

**Gate:** P02.04 request budgets continue under the narrowly approved floor exception.

## 2026-10-28 — Bounded GraphQL request execution

**What:** Added explicit handler budgets, strict unique-key JSON envelopes, bounded bodies/variables,
lexer preflight, bounded fragment/AST traversal and official weighted complexity calculation.
Added configured operation deadlines, POST/media enforcement, server-generated request IDs,
redacted error/panic presentation and nosniff. Q-003 discards the one approved opaque argument.

**Why:** Untrusted input crosses the HTTP/parser/application boundary. Abuse can allocate memory,
multiply SQL work or leak credentials through framework default errors/recovery. Rejections must
precede resolvers and preserve safe protocol metadata on every transport path.

**Verification:** RED lacked handler options/types. GREEN initially exposed additional duplicate-key
and HTTP-200 limit gaps; regression tests then drove strict parsing and canonical protocol errors.
A valid-JSON unsupported-media test exposed framework errors missing code/request ID; explicit
transport rejection fixes it. Tests cover numeric boundaries, chunked-style unknown lengths,
fragment expansion, parser limits, introspection, deadline and secret-bearing error/panic fixtures.
Real pgx tracing proves a rejected query does not start SQL. Real HTTP-to-blocked-SQL cancellation
still passes. Full foundation, generation drift and integration race pass. Handwritten GraphQL
transport statement coverage is 86.1%. No lint rule, assertion or threshold was weakened.

**Gate:** P02.04 complete for the current read schema. First real mutation will verify the wired
write deadline. P02.05 starts the runnable API; no RSS or full-product acceptance is claimed yet.

## 2026-10-28 — Bounded PostgreSQL pool and schema readiness

**What:** Added verified API pool construction with explicit small connection/cache limits and
DSN-redacted failures. Added sqlc readiness against the exact expected Atlas version, complete
applied counts and empty/null error state. A sqlc-only external metadata contract reflects fields
verified from the running Atlas table; it is never applied as an app migration.

**Why:** API startup must fail before listening when storage is unavailable or revision state is
incompatible. URL pool hints cannot bypass the memory-bound composition settings. Runtime checks
must not migrate the database or depend on worker/provider availability.

**Verification:** RED lacked pool/readiness adapters. Real PostgreSQL GREEN covers overridden pool
hints, cache/connect/ping settings, redacted parse/dial failures, missing/wrong/partial/error Atlas
states and compiled-version/filename consistency. Initial healthy tests exposed Atlas success
using empty string rather than NULL; the actual row confirmed it and both absence forms now pass.
Only a test-owned backend PID is terminated to verify session loss. All metadata fixtures roll
back. Strict ordinary/integration lint, source sizes, codegen drift, full integration race and Go
compilation pass. No server container or production process was altered.

**Gate:** P02.05a complete. P02.05b HTTP health/service lifecycle and release binary are next.

## 2026-10-28 — HTTP health and shared correlation

**What:** Added the application readiness port, HTTP live/ready routes, atomic draining state and
short probe context. Shared trusted request correlation and JSON-safe headers now cover GraphQL,
health and standard router responses. Incoming request IDs never become trusted correlation.

**Why:** Process health must remain independent of PostgreSQL, while readiness must reflect local
schema/storage and shutdown. One correlation source avoids conflicting IDs across HTTP layers.

**Verification:** Health RED initially lacked implementation. Unit live/ready/drain, existing
GraphQL and transport race checks pass. Real PostgreSQL healthy/mismatch/terminated-owned-session
states produce 200/503 through the actual HTTP health handler, with no underlying diagnostic in
the body. Ordinary/integration default-all lint, source limits and codegen drift pass.

**Gate:** P02.05b1 complete. TCP lifecycle/API command and early RAM experiments remain the next
working slice; no full API memory or product acceptance is asserted by this commit.

## 2026-10-28 — Runnable API lifecycle and early memory experiments

**What:** Added thin API CLI/composition, storage/schema verification before bind, bounded HTTP
settings, graceful draining and force-close on deadline. Added production-flags build and real
binary startup/query/SIGTERM/unknown-schema tests. API defaults to one scheduler processor and
GC 25 unless explicit standard Go overrides are supplied; worker/host settings are unchanged.

**Why:** The real stack must run and demonstrate failure boundaries before identity/admin work.
Initial memory probes exceeded 16 MiB even at 100 req/s. GC traces identified 15 default processors
and small live heap; measured scheduler/GC overhead warranted a small-process API profile.

**Verification:** TCP lifecycle and API process first failed before their implementations. Real
in-flight graceful completion, forced cancellation, startup refusal before listening and SIGTERM
pass. Foundation, strict ordinary/integration lint, race, replay, drift and stripped CGO-free API
build pass. Process tests scrub inherited CMS test keys and close/reap only owned children.

Fresh five-second paced probes: standard 19844 KiB; GC 25 alone 17968; one processor alone 16984;
combined environment 14768; combined binary defaults 15136/15032/15044. The 8 MiB soft-limit attempt
at 15 processors reached 18820 KiB and 589 GC cycles and was rejected. The unpaced 1000-request
340 ms burst reached 20600 KiB. Full experiment context is in the API process runbook.

**Gate:** P02.05 complete locally. P02.06 must add reproducible complete-duration load/runtime
evidence; no final-mix or full CMS completion is asserted. No container lifecycle or production
operation occurred.

## 2026-10-28 — Private aggregate memory observation

**What:** Added typed runtime memory counters and a private SIGUSR1 observer in the API command.
No new HTTP route, pprof endpoint, heap dump or forced collection is introduced. Added a
thread-safe test log collector and actual process-signal/counter assertions.

**Why:** The Linux peak gate needs real heap/GC context to distinguish live data, allocator
headroom and scheduling overhead. Runtime metrics are supporting evidence, never a replacement
for API `/proc/<pid>/status` peak.

**Verification:** RED failed because a real API process emitted no memory event. GREEN observes
the actual signal, decodes typed counters and checks nonempty/internally valid runtime values.
Real process/race, ordinary/integration default-all lint and physical source checks pass. Camel
JSON tags follow the strict linter; no exception was added. Only owned child processes were used.

**Gate:** P02.06a complete. Kernel parser, workload invariants and the complete-duration gate remain
pending; no additional resource acceptance is claimed here.

## 2026-10-28 — Strict load measurement primitives

**What:** Added strict Linux RSS/peak parsing, non-mutating nearest-rank latency summaries and
read-only probe response invariants for health and the complete seeded locale selection.

**Why:** Missing counters, malformed units, overflow, duplicate locales, GraphQL errors and incorrect
responses must fail the resource gate rather than yield an apparently small memory result.

**Verification:** RED failed because the load package had no implementation. Unit/race tests pass
with 100% statement coverage, including reader failure, duplicate/missing/overflow counters and
corrupted response data. Ordinary/integration default-all lint and physical source limits pass.

**Gate:** P02.06b complete locally. No load-duration, throughput or peak acceptance is claimed;
owned-process execution and report generation remain P02.06c.

## 2026-10-28 — Complete-duration owned API resource gate

**What:** Added local-only owned-child execution, private kernel/runtime snapshots, a fixed mixed
real HTTP schedule, response validation, latency/actual throughput reporting, JSON artifacts and
Taskfile/Woodpecker wiring. Exact 16 MiB is accepted; a one-byte excess is rejected.

**Why:** Short probes cannot establish the approved complete-duration feasibility checkpoint.
Malformed responses, missing counters, late completions and failed child shutdown must fail,
while load-generator memory must remain outside API accounting.

**Verification:** Local-only/environment tests first failed on missing functions; invalid duration
first panicked before validation. Exact peak test first failed on the absent gate function.
Real HTTP mixed-success/failure, virtual-time cancellation and parser/response tests pass with
race detection. Full foundation, PostgreSQL integration/race, Community replay and generated drift
pass. Two real 10+60-second probes pass with peaks 15310848 and 15220736 bytes. Latest run: 1000
warm-up plus 6000 measurement responses, zero errors/late completions, maximum concurrency 20,
99.9926 observed req/s including final scheduler overhead, p99 11.523 ms. Full raw counters and
scope are committed in docs/reports/. No API/runtime setting was changed after the first full run.

**Gate:** P02 complete locally; P03 identity is next. This is the read-only feasibility subset,
not full CMS acceptance. Woodpecker config lint passes; no remote run, push, production operation,
container/image creation/start or legacy modification occurred.

## 2026-10-28 — Closed CMS roles and capability matrix

**What:** Added standard-library-only identity core with explicit OWNER=1 / EDITOR=2 storage
values and the full approved role/public capability matrix. Unknown values fail closed; public
access is separate from an invalid authenticated role. No Ory/session type enters the core.

**Why:** Preserve legacy editorial permissions while restricting identity/system control to owners.
Pinned legacy Users collection and its a283fda/36cb7b8 history retain authenticated collection
access; the narrower owner boundary is the explicit ADR-0003 decision, not assumed legacy behavior.
Capability grants do not replace checks on job ownership or resource state.

**Verification:** RED failed with no identity implementation. GREEN covers every matrix cell,
unknown roles/capabilities and exact stored role values, with race and 100% statement coverage.
Ordinary/integration default-all lint, physical source and core architecture checks pass.

**Gate:** P03.01a complete; SQL mapping and real Ory configuration remain pending. No sessions,
login, credential import or protected-load result is claimed.

## 2026-10-28 — Strict UUID boundary values

**What:** Added comparable binary UUID values with canonical text parsing/formatting and copied
byte conversion. RFC variant, versions 1–8 and nil rejection are enforced; CMS v7 is distinguishable
from external Ory identity UUIDs. No vendor/database/transport dependency enters core.

**Why:** The CMS uses application-generated v7 IDs, while Ory owns its identity identifiers and
currently returns v4. Conflating the two would either reject valid sessions or weaken CMS ID rules.
RFC 9562 defines layout/version semantics; PostgreSQL 18 uuid_extract_version returns NULL for
unsupported variants, so a future SQL version check must reject NULL explicitly.

**Verification:** RED failed with no UUID implementation. GREEN covers mixed hex case, canonical
layout, extra/missing hyphens, malformed hex, nil, invalid variant/version and copied values.
Race and 100% statement coverage pass, as do strict ordinary/integration lint/source/architecture.

**Gate:** P03.01b1 complete. SQL mapping, ID generation and session validation remain pending.

## 2026-10-28 — Strict persisted CMS identity mapping

**What:** Added validated core email/user bindings, cms_users with strict UUID/role/email/time
constraints, a sqlc lookup and domain reader. Bumped required schema version with the migration.
Inactive mappings remain inactive; not-found and unavailable storage are distinct results.

**Why:** Ory owns external identities and credentials while CMS owns local transactional authority.
Plain mailbox normalization follows Ory's lowercase identifier rule without treating email as
authentication. NULL-safe UUID checks prevent PostgreSQL's unknown-variant result from silently
passing a CHECK.

**Verification:** Core/lookup tests first failed on missing implementations; real SQL first failed
with 42P01 before migration. Community lint/replay/apply, complete PostgreSQL integration/race,
strict ordinary/integration lint, source/architecture, generated drift and API build pass.
Core identity/UUID coverage is 100%. Real SQL rejects invalid UUID variants, roles, duplicate
identity/email, malformed/case/length email values and invalid timestamps. Lookup cancellation
and disabled-state preservation pass. A prior fixture set every migration version to zero;
with two rows that collided on the PK. It now changes only the latest row and still asserts
readiness failure/HTTP 503, without weakening the requirement.

**Gate:** P03.01b complete locally. Real Ory configuration, role/database isolation and session
validation remain pending; no credential import or protected API acceptance is claimed.

## 2026-10-28 — Reproducible native Ory fixture tooling

**What:** Pinned official Ory Kratos v26.2.0 Linux arm64/amd64 archive and extracted executable
hashes, repeatable Task install/check and future Dev Container post-create installation. No server
or container is started by these tasks. Only the named executable is extracted into ignored bin/.

**Why:** Real identity tests need the actual provider in the existing container, without violating
the owner-controlled Docker lifecycle. The release is older than the quarantine period; the
upstream executable reports Go 1.26.0, so this fixture pin does not establish production security
acceptance. Future release/vulnerability gates remain explicit.

**Verification:** Official release metadata is dated 2026-03-20 and identifies commit 9d7085948039.
Both archive checksums and extracted binary hashes verify. Arm64 task --force ory:install and
ory:check execute successfully and report v26.2.0. Native migration/serve CLI flags were inspected;
no migration/server action was run. Amd64 executable bytes were hashed, not executed. The Dev
Container hook parses and retains all existing settings; no rebuild was performed.

**Gate:** P03.01c1 complete. Real private Ory configuration, isolated roles/database and session
integration remain pending; no credentials/accounts or browser flow acceptance is claimed.

## 2026-10-28 — Real private Ory configuration and database boundaries

**What:** Added strict provider configuration/identity schema, a checksum-verified native-process
fixture with owned files, ephemeral roles/database, real endpoint/privilege checks and Woodpecker
integration wiring. No container lifecycle action is performed. Migration/startup/shutdown are
bounded; test cleanup reaps the child and removes only owned database resources.

**Why:** Provider routing and privilege isolation cannot be established from configuration text
or mocks. The native provider intentionally redirects public Admin paths to the private listener,
so the CMS gateway must explicitly deny Admin and legacy identity routes before forwarding.

**Verification:** RED first failed on the missing fixture. The initial 404 assumptions failed:
automatic client redirects reached private Admin (200), and registration-disabled is 400. Pinned
source confirms the actual 307 redirect and stable self_service_flow_disabled contract. The test
now checks those semantics without following redirects; it does not claim a public gateway exists.
A first cleanup was killed because testing cancels t.Context before cleanup; an independently
bounded owned-process context now allows real SIGTERM/exit-zero cleanup. Startup redaction first
failed on split DSN password output; the corrected test uses boolean assertions to avoid printing
synthetic secrets on failure.

Real Ory/SQL isolation passes, including three race runs and both cross-database denials. Full
implemented foundation, strict ordinary/integration lint, source/architecture, PostgreSQL
integration and codegen drift pass. Post-run catalogs contain zero fixture roles/databases.
Executable/config copies use bounded roots and constant process arguments; no lint exception was
added. Woodpecker config lint passes; remote execution remains unverified.

**Gate:** P03.01 complete locally. P03.02 must implement real sessions, application authorization
and the explicit public auth proxy. Browser/SMTP/import/rehash/protected-memory acceptance remain
pending. No account, production action, push, image or container startup occurred.

## 2026-10-28 — Request authentication task and cancellation contract

**What:** Decomposed P03.02 into credential/scope, actual provider, public proxy and runtime/schema
slices with concrete acceptance commands. Recorded the request-scope cancellation/cache contract.

**Why:** A fresh-context adversarial review found first-resolver context coupling and uncancelable
sync.Once waiters. The revised contract uses the bounded shared operation context, one completion
channel and independently cancelable waits; permission decisions are never cached across aliases.
Transactional actor revalidation remains mandatory for writes.

**Verification:** Both initial findings were actionable. A second review of the revised artifact
and cancellation contract found no concrete issue; review stopped at two cycles. Cross-model was
skipped under the explicit autonomous execution instruction, with no external CLI invocation.
Runtime acceptance is not claimed by a design review.

**Gate:** P03.02 tasks recorded within the approved task gate; start RED credential/application
tests next. No implementation, session or resource claim is inferred from this design record.

## 2026-10-28 — Opaque credentials and bounded request authentication

**What:** Added typed opaque cookie/bearer credentials, narrow session/user ports, local principal
mapping, redacted infrastructure failures and request-scoped authentication callbacks. Only the
principal/error is cached; each capability is checked independently. One bounded worker and
completion channel allow cancelable waits without coupling field deadlines. Panic values are
discarded and become a stable internal fault.

**Why:** Prevent header/diagnostic credential leaks and alias-driven privilege reuse while keeping
public reads independent of provider failures. Stable Ory identity UUID determines the mapping;
a mutable email is validated but never used to transfer authority. Long-lived services/cache have
no context fields; request-local callbacks capture the explicit bounded operation lifetime and
pass it into worker I/O, preserving the strict containedctx rule without an exclusion.

**Verification:** Credential/service/scope RED failed on absent types/functions. Application tests
pass with race over five runs and 95.4% statement coverage, plus default-all ordinary/integration
lint, source/architecture and build. Tests cover both roles, malformed/disabled/missing/wrong
mapping, provider/storage error formatting, cancellation, no public authentication I/O, separate
request freshness, per-alias permissions, independent waiter deadlines, operation cancellation,
canceled cache hits and panic redaction. Virtual time is used only for internal concurrency;
actual Ory/SQL session and resource checks remain pending. No additional explicit any type or
linter exception was introduced.

**Gate:** P03.02a complete at the application/unit boundary. P03.02b must verify actual native
login/session behavior and implement the public HTTP adapter. No protected API/browser/load
acceptance is claimed.

## 2026-10-28 — Narrow Ory wire diagnostic decisions

**What:** Recorded Q-004 for exact native-fixture snake-case DTO paths and Q-005 for the exact
G117 Password/password serialization diagnostic in the local login fixture. Configuration/code
application follows separately; no inline suppression or global disabled linter is authorized.

**Why:** The pinned provider requires snake-case keys. A real native login also requires typed
password serialization into an HTTP request; treating that intentional transport as a log leak
would force untyped/manual encoding and reduce reviewability without preventing a real leak.
Runtime-generated fixture secrets, fixed loopback ownership and actual log privacy assertions
remain mandatory. Internal/application wire naming and all unrelated gosec checks remain strict.

**Verification:** Default-all lint produced the concrete tagliatelle and G117 diagnostics on the
real protocol fixture. Native valid/invalid-password/revocation/privacy behavior passes; strict
lint remains red until the narrowly recorded applicability rules and routine style fixes land.

**Gate:** Isolated documentation-only quality decision under the owner's existing harmful-rule
policy; this commit does not claim the implementation slice passes its final checks.

## 2026-10-28 — Real native session protocol and log privacy

**What:** Added real private synthetic identity creation, native password login, public whoami,
invalid token/password and private session revocation tests. Actual captured provider logs must
contain neither correct/rejected passwords, email, session ID nor token. Applied exact Q-004/005
scopes. Serialized only shared fixture ACL catalog mutations with an advisory lock.

**Why:** Public session integration needs actual provider evidence. The pinned login hook writes
raw session_id at info despite sensitive-value redaction; warning level avoids those success
events while retaining warnings/errors. Parallel GRANT on the same schema caused PostgreSQL
tuple-concurrently-updated errors; short catalog locking preserves parallel provider execution.

**Verification:** task test:integration:ory -- -race -count=5 passes (5.969s); task lint:go and
task check:source pass. Negative temporary probes confirmed tagliatelle still rejects another
fixture path and G117 still rejects Password with JSON key secret_password in the allowed path;
all probe changes were restored. Captures stay below the ring limit, preventing truncated-log
false success. No external credentials or production data were used.

**Gate:** P03.02b1 native protocol proof complete; public HTTP adapter, CMS mapping integration,
cookie/browser flows and protected-resource acceptance remain pending.

## 2026-10-28 — Production Ory response DTO applicability

**What:** Extended Q-004 only to internal/adapters/ory/session/response.go.
**Why:** Default-all lint concretely rejects expires_at/schema_id, but the actual pinned whoami
response uses those required external keys. No internal JSON naming or other lint rule changes.
**Verification:** Adapter behavioral tests pass; full lint is deliberately red until this isolated
record is applied with routine complexity/style corrections in the following implementation slice.
**Gate:** Documentation-only applicability decision; no public adapter acceptance claimed.

## 2026-10-28 — Bounded public Ory session adapter

**What:** Added a standard-library-only public whoami client in the separate session package.
It forwards only the supplied cookie or bearer token, follows no redirects, ignores environment
HTTP proxies, bounds connections to 20 and response headers/body to 64 KiB, and requires a positive
timeout no greater than five seconds. It validates active/unexpired session, both UUIDs, active
cms identity and mailbox. Infrastructure errors redact all provider bodies/URLs and retain only
context cancellation classification. Idle sockets close explicitly. Applied Q-004 only to the
external response DTO file. No private Admin client/import is present in this package.

**Why:** Keep credential verification small, fail closed and independently replaceable without
passing vendor payloads into application/core. Each call contacts Ory; no cross-request auth cache
or revocation delay is introduced. Cookie name follows the pinned default provider configuration.

**Verification:** Initial RED failed because the adapter package had no implementation. Controlled
real HTTP tests cover credential forwarding, invalid origins, 401/403/outage, redirect destination
count zero, malformed/trailing/oversized/truncated responses, malformed identity facts and actual
handler cancellation. Five race runs pass; coverage 95.9%. Real native Ory issued-token verification,
invalid token and revocation pass, including three complete provider suite runs. Foundation, build,
strict lint/source/architecture and sqlc/gqlgen/Atlas drift pass. A fresh-context independent review
found no concrete defects; its cancellation-test suggestion was applied with handler-entry/end
channels, avoiding timing-based ordering. No fixture substitutes for native acceptance.

**Gate:** P03.02b2 public client complete. Real SQL mapping, actual signed-cookie/browser flow,
protected GraphQL/runtime wiring and resource probe remain pending.

## 2026-10-28 — Parallel API fixture executable ownership

**What:** Each actual API process test now builds its own temporary executable and runs fixed
./cms-api from that owned directory. Build output uses constant /dev/stdout into an os.Root-created
exclusive executable descriptor; no variable executable/build-output argument or lint exclusion.

**Why:** Joint repeated Ory/PostgreSQL testing reproduced ETXTBSY: parallel API tests overwrote
the same bin/cms-api while another test executed it. Independent files eliminate the shared-write
race and isolate tests from development/load builds without serializing all API tests.

**Verification:** Original joint -race -count=3 run failed with text file busy. After ownership
fix, both suites pass together five times; PostgreSQL 2.946s and native Ory 6.701s. All default-all
ordinary/integration lint and source limits pass. No production behavior or requirement changed.

**Gate:** Test reliability correction found by real concurrent verification; P03 remains active.

## 2026-10-28 — Actual CMS authority and provider session state

**What:** Added real Ory-to-PostgreSQL authentication tests using the restricted API role. A
missing CMS mapping denies, EDITOR maps correctly, committed OWNER/email changes are read on the
next authentication, and local disablement denies while Ory still accepts the same session.
Real private identity deactivation and a fixture-only expired session also deny.

**Why:** Provider credentials do not confer CMS authority; stable identity UUID, not mutable
email, determines the mapping. These checks exercise the actual application service and both
external boundaries without a production bypass or mock. The isolated Ory session row is expired
only in its owned fixture database so whoami expiry is verified without simulated network time.

**Verification:** Joint Ory/PostgreSQL race suites pass ten times after fixing the port reservation
lifetime (13.303s Ory / 4.948s PostgreSQL), then three more times after final cleanup corrections
(4.679s / 2.365s). Default-all ordinary/integration lint and source limits pass. Post-run catalog
counts are zero for CMS users, owned fixture roles and owned fixture databases. Privacy assertions
remain enabled for deactivated/expired sessions. An earlier repeated run exposed a real bind
collision: both ports had been released before migrations. They now remain reserved through
migration until immediately before Start; no test retry or weakened assertion was added.

**Review:** Registered owned mapping cleanup before INSERT and keyed it by external UUID; a fresh
connection cleans even a committed INSERT whose original response is lost. Shared destructive SQL
fixtures coordinate through an advisory lock without holding a transaction across provider I/O.
API test processes now have 10-second contexts and one-second WaitDelay; builds have one-minute
contexts. If the second native port reservation fails, the first is closed before test exit.
The CLI still requires a small release-to-bind handoff; socket activation is not available here.

**Gate:** P03.02b3 actual authority/provider-state proof complete. Signed-cookie/browser, public
proxy, protected GraphQL/runtime and resource acceptance remain pending. No production writes.

## 2026-10-29 — Actual signed browser-session cookie

**What:** Added the real browser login HTTP protocol to the existing native fixture: initialize
browser flow, read its CSRF node, reject submission without the matching CSRF cookie, then submit
the actual password/CSRF pair and use the provider-issued signed session cookie with the public
verifier. Secure, HTTP-only, Lax and root-path flags are checked. Tampering and private session
revocation both deny. Captured logs must omit the CSRF token and flow/session cookies as well as
the existing password/email/session identifier checks. No additional quality exception was added.

**Why:** Native bearer tokens alone do not prove browser-session verification. This exercises the
pinned provider's real browser CSRF and cookie-signing behavior rather than fabricating a cookie.
The test manually transports cookies over owned loopback HTTP; browser enforcement, HTTPS/proxy
and admin UI acceptance remain separate. Native API login is never substituted for browser login.

**Verification:** Initial RED failed on the absent browser-flow helper. Actual issued cookie
passes; missing CSRF cookie returns 403; tampered/revoked cookies deny. Joint native Ory/PostgreSQL
suites pass five race-enabled repetitions (6.953s / 3.108s); all strict lint and source limits pass.
No mock provider, production access, container/image lifecycle or new lint suppression was used.

**Gate:** P03.02b4 and public session adapter acceptance complete locally. Next is the explicit
public auth proxy allowlist, then protected GraphQL/runtime and resource acceptance.

## 2026-10-29 — Explicit browser gateway contract and route policy

**What:** Added the exact public /auth method/path classifier with closed numeric rate classes.
Documented the bounded forwarding/admission/rate contract and missing required static account,
recovery, verification and auth-error routes. Native browser fixture now verifies exact CSRF
cookie derivation from normalized public /auth/ URL. No network gateway is wired yet.

**Why:** Pinned Ory exposes private redirects and additional methods; a deny-by-default gateway
needs actual route evidence. Recovery/password settings and GET callbacks must remain usable.
Fresh-context review identified missing error retrieval, unbounded queued handler buffers, implicit
GET retries, incomplete JSON URL validation and read deadlines; these are now explicit next-slice
acceptance requirements. Map expiry cannot reset a bucket before full refill.

**Verification:** Route-policy RED failed on absent implementation; race tests now pass with
100% policy statement coverage, scoped default-all lint and source limits. Real signed-cookie
test rejected the initial hash without trailing slash and passes the normalized /auth/ hash;
integration lint/source pass. Required route/cookie behavior was checked against pinned upstream
login/logout/settings/recovery/verification/error/schema/nosurfx/continuity source. Two review
cycles were completed; corrections are recorded rather than treated as gateway implementation.

**Gate:** P03.02c1 complete for policy only. P03.02c2-c4 forwarding/admission/native gateway proof
and protected GraphQL/runtime/resource acceptance remain pending. No production surface changed.

## 2026-10-29 — Gateway query taint applicability

**What:** Recorded Q-006 only for G704 at the private auth gateway exchange call site.
**Why:** Untrusted query bytes are request data, while transport scheme/authority are immutable
validated configuration. The taint diagnostic does not distinguish those URL fields. Requests
use exact allowlisted paths, pinned public Host, no environment proxy and no redirects.
**Verification:** Actual HTTP forged-host/header and independent private-canary tests pass over
three race repetitions; query data never changes the network destination. Concrete default-all
lint remains red on this diagnostic until the narrow recorded rule is applied.
**Gate:** Isolated documentation-only quality decision; gateway forwarding acceptance is pending.

## 2026-10-29 — Bounded browser gateway HTTP transport

**What:** Added fixed-origin forwarding, exact cookie/bearer controls, atomic bounded response
validation, canonical origin/Host/redirect rules and twenty-request admission. Actual read/write
deadlines cover rejections and body I/O; context bounds upstream work. HTTP/1 with keepalive off
prevents automatic replay of effectful GETs. Applied Q-006 only to its exact exchange source line.
Added nested gateway recovery rules and a runbook; no runtime API mount yet.

**Why:** Connection caps alone do not bound queued body buffers. Context alone cannot interrupt
blocked incoming reads. Provider redirects, cookies and partial bodies must be validated before
any client-visible response. Raw paths must be guarded before ServeMux canonicalization at runtime.

**Verification:** Initial RED failed on absent constructor/options. Real HTTP/raw TCP tests pass
five race repetitions (4.086s), with 92.1% gateway coverage. Tests prove provider cancellation on
disconnect/body deadline, incoming body deadline, request-21 rejection and recovery, stateful GET
no replay, oversized headers, public 400/401/403/410/422 preservation and truncated response
cookie/Location atomicity. Negative cases use otherwise-valid payloads/cookies so independent
failures cannot mask missing validation. Secure cookie/deletion comparisons use canonical cookie
semantics rather than attribute order. Full foundation, codegen/Atlas drift, default-all ordinary/
integration lint and source/import checks pass. Independent review found no implementation defect;
its missing transport acceptance cases were added. A restored same-file negative taint probe
confirms Q-006 does not suppress another HTTP call. No new explicit any or inline suppression.

**Gate:** P03.02c2 transport complete locally. Per-IP buckets, native provider gateway proof,
protected runtime/GraphQL and memory/browser acceptance remain pending. No production exposure.

## 2026-10-29 — Bounded peer quotas and prompt slow-upload rejection

**What:** Added mutex-protected integer token buckets for all seven gateway route classes,
canonical actual-peer IP keys, a hard 256-peer map cap and two-minute lazy idle expiry. New keys
fail closed at saturation; live budgets are never evicted/reset. Admission and quota checks both
precede body reads. Unknown/malformed peer state denies; XFF is not trusted. Rejected body-bearing
HTTP/1 requests close the connection, preserving prompt 429 without implicit body draining.

**Why:** Login/recovery abuse must not share normal session/read budgets or create an unbounded
attacker-key cache. Expiry must follow full refill. The initial actual-HTTP quota test returned
200 instead of 429; raw TCP then exposed Go HTTP/1 draining a slow body before writing 429. Both
fixed-length and chunked RED cases timed out before the explicit connection-close correction.
Refill counts are dimensionless integers; bounded arithmetic needs no narrowing exemption.

**Verification:** Five gateway race repetitions pass (4.131s), 93.5% statement coverage; default-all
ordinary/integration lint and source/import checks pass. Tests verify every exact budget and
refill boundary, full refill before expiry, backward-time safety, independent classes/peers,
100 concurrent consumers, saturation without resetting an existing depleted login quota, mapped
IPv4 normalization, real forged-XFF rejection, and prompt fixed/chunked slow-body 429. Pure
internal quota time advances do not substitute for real HTTP/raw TCP checks. Independent review
found no quota/cap/reset/race defect; its unknown-length body case was added. No new exception.

**Gate:** P03.02c3 gateway abuse controls complete locally. Native Ory behind-gateway acceptance
is next. Protected GraphQL must apply the session-lookup quota when wired; job/query budgets
remain with their later entrypoints. Browser and final resource acceptance are still pending.

## 2026-10-29 — Native browser logout wire applicability

**What:** Extended Q-004 only to gateway_fixture_integration_test.go for its typed external logout
URL/nonce response. No other rule or path is added.
**Why:** The pinned provider issues logout_url and logout_token; default-all tagliatelle demands
camel-case keys, which would break the actual browser logout protocol.
**Verification:** Native login/session/revocation and browser logout behind the actual gateway
pass. Strict integration lint concretely reports these two casing diagnostics; applying the
recorded scope and ordinary client-cookie metadata corrections follows separately.
**Gate:** Isolated documentation-only applicability decision; full native gateway acceptance pending.

## 2026-10-29 — Real Ory browser protocol behind the gateway

**What:** Added real pinned Ory behind the actual bounded gateway. Browser CSRF login issues a
signed cookie; whoami works, private revocation denies and browser logout consumes the actual
nonce, deletes the actual cookie and invalidates the session. Settings/recovery/verification
initialization plus flow retrieval, cms schema and public error retrieval work. Invalid cookies,
foreign Origin with a signed cookie, oversized submissions, Admin paths/extra schema methods
and native flow-init excess are rejected. Existing complete-log privacy assertions remain on.

**Why:** Generic adversarial HTTP servers cannot prove compatibility with the actual provider.
The initial logout test failed on an absent helper; actual logout URL/nonce parsing now verifies
the canonical public boundary without printing secret-bearing URLs. Shared client-cookie
metadata matches the native issuer. Applied only the recorded Q-004 typed-wire fixture scope.

**Verification:** Joint actual Ory/PostgreSQL suites pass five race repetitions (8.568s / 4.067s).
Full implemented foundation, default-all ordinary/integration lint, source/import checks, build
and sqlc/gqlgen/Atlas drift pass. Post-run CMS-user/owned-role/owned-database counts are all zero.
Native malformed method/schema tests keep real signed cookies away from upstream unexpected
routes; session IDs/tokens, email/password and logout nonce stay out of captured provider logs.
Native excessive init returns 429 after ten accepted browser flows. No provider mock, production
access, container lifecycle or API production mount was used.

**Gate:** P03.02c4 native gateway protocol acceptance complete locally. P03.02d protected
GraphQL/runtime mounting is next, including raw-path guarding before ServeMux and shared
session-lookup quotas. SMTP code delivery/recovery/password submission, real browser UI and
protected/final resource acceptance remain required in their provisioning/admin/operations gates.

## 2026-10-29 — Protected viewer execution breakdown

**What:** Split approved P03.02d into application, GraphQL binding, runtime composition and real
service acceptance slices. Recorded nullable viewer UUID/role behavior and ReadSelf capability
13; prior capability IDs/role grants remain unchanged.
**Why:** Keep policy in application use cases and bind shared quota/canonical deadlines at the
transport boundary. Ordinary anonymous state is data; infrastructure failure must stay visible.
Builtin UUID binding reuses the already pinned dependency without another any callback.
**Verification:** Plan/spec clarification only; application/schema/runtime acceptance is pending.
**Gate:** Existing approved implementation/task gate; proceed to TDD without a new approval stop.

## 2026-10-29 — Application current-principal boundary

**What:** Added ReadSelf capability 13 for both known roles and a request-scoped Authorization
port. CurrentViewer returns the authenticated CMS principal with an explicit presence flag;
ordinary anonymous/revoked/unmapped/inactive state is absent data. Provider/storage/cancellation
errors remain distinguishable. Existing IDs and all previous grants stay unchanged.

**Why:** Keep identity/role authority and private-access policy in application code. The explicit
presence result follows the existing user-reader convention and separates valid absence from
failure without relaxing nil-result lint. Nullable GraphQL remains the planned transport mapping.

**Verification:** New tests initially failed on missing CurrentViewer/ReadSelf. Repeated role/
viewer/auth race tests pass; missing credentials perform zero session/store calls and repeated
viewer calls share request authentication. Full implemented foundation, strict default-all lint,
source/import checks, build and sqlc/gqlgen/Atlas drift pass. No new exception or external-service
acceptance claim. Legacy pin remains unchanged.

**Gate:** P03.02d1 verified locally. Proceed to d2 schema, credential/deadline binding and shared
session quota; actual protected API/native-provider and resource acceptance remain pending.

## 2026-10-29 — Request authentication admission boundary

**What:** Added strict single cookie/bearer parsing, actual-peer/trusted-correlation input and a
reusable request scope. Gateway exposes its existing session-read bucket to protected entrypoints.
Application AuthScope now accepts a narrow Authenticator port; the transport decorates actual Auth
with admission. Public and unknown capabilities never spend quota; concurrent private checks
share application authentication and admission, while each capability remains rechecked.

**Why:** GraphQL needs a separately testable credential/quota boundary without provider or role
policy in resolvers. Independent review found admission originally preceded unknown-capability
validation. A RED regression observed quota consumption and ErrSessionQuota replacing ErrForbidden.
Moving admission inside the existing application-controlled authentication cache fixes ordering
and removes the duplicate transport once/canonical-context callback. Second review found no
remaining issue. The unsupported literal nil-context test was replaced with a zero-configured
scope and valid context, retaining the fail-closed assertion without suppressing SA1012.

**Verification:** Five repeated race runs pass: application 95.8%, request authentication 98.5%,
gateway 93.2% statement coverage. Parser rejects duplicates, broken/quoted cookies, mixed forms,
empty/extra-space/wrong-scheme headers. Twenty concurrent checks make one auth/store/quota call.
Unknown capabilities with available or denied quota make none; actual HTTP gateway shares the
same depleted bucket and performs no upstream call. Synctest verifies only internal deadline
scheduling; socket/correlation extraction rejects forwarded authority. Strict targeted lint and
source/import checks, full implemented foundation and sqlc/gqlgen/Atlas drift pass.

**Gate:** P03.02d2a transport prerequisite; GraphQL schema/deadline binding, actual API/native
service and protected resource acceptance remain pending. No new constraint exception.

## 2026-10-29 — Nullable GraphQL current principal

**What:** Added viewer with builtin UUID and closed OWNER/EDITOR role, paired auth/quota options,
request input binding and application scope creation after the operation deadline. Resolver only
calls CurrentViewer and maps data; no policy or provider access. Partial public data survives
private failure, GraphQL responses are no-store, and auth/quota errors remain redacted. UUID
promotes existing google/uuid v1.6.0 to direct dependency without version changes or handwritten
any/scalar callbacks. Existing public-only process composition explicitly remains unconfigured
until d3; a private query fails AUTH_UNAVAILABLE rather than succeeding.

**Why:** Static admin needs a small local-principal contract, separate from provider traits and
outage behavior. Fresh review exposed anonymous requests spending quota before Auth rejected
missing credentials. The denied-budget/ambiguous-input RED case returned RATE_LIMITED. Application
authentication now short-circuits invalid credentials before invoking its port; cancellation and
capability validation retain precedence. Second review found no remaining issue. Error classifiers
were split to retain strict complexity; no lint/constraint applicability changed.

**Verification:** Five GraphQL race runs pass, 85.5% handwritten package statement coverage;
application 95.8% and auth transport 98.5%. Tests cover both local roles, UUID, coalesced aliases,
single cookie/bearer, missing/ambiguous/unmapped/inactive/revoked states, no auth for public/skipped
fields, zero lookup quota for absent credentials, outage/quota partial public data, paired/missing
composition, and pre-auth body/depth/alias/root/complexity budgets. Synctest covers internal fake
lookup cancellation only. Full implemented foundation, normal/integration strict lint, build,
module tidy and sqlc/gqlgen/Atlas drift pass. Real Ory/PostgreSQL suites pass three race repetitions
(5.878s / 3.664s; public verifier 1.120s); owned CMS-user/role/database counts return to zero.
Builtin scalar contract: https://github.com/99designs/gqlgen/blob/v0.17.97/docs/content/reference/scalars.md

**Gate:** P03.02d2 verified locally. Actual API auth/gateway mounting, strict origins/raw-path
routing and protected API/native-service/resource acceptance remain d3/d4 and P03.06. No native
protected-endpoint, real-browser or final-product acceptance is claimed from these unit fixtures.

## 2026-10-29 — Strict authentication runtime configuration

**What:** Added required typed public-browser and Ory-public origins, default two-second/max-five
timeout and matching owned process/load environments. Browser origin must match AllowedOrigins,
use production HTTPS or explicit local-only HTTP, and remain canonical. No Admin key exists.

**Why:** Fixed provider/browser destinations and CSRF cookie namespace must not depend on client
headers or silently normalized strings. Independent review found Go DNS fallback accepted 127.1,
octal/whole-number/hex hosts that browsers rewrite as IPv4. Matching-allowlist RED tests reproduced
every case; the parser now rejects WHATWG numeric endings after canonical IP handling. Mapped
IPv6 origins are explicitly unsupported, avoiding a second browser/Go spelling mismatch.

**Verification:** Config race x5 passes at 100% statement coverage; default-all normal/integration
lint, source/import checks, full implemented foundation and sqlc/gqlgen/Atlas drift pass. Existing
load/GraphQL fixtures use explicit origins, not special test-mode defaults. Actual PostgreSQL/API
process suites pass three race repetitions (2.368s). WHATWG host semantics were checked against the primary standard
and container Node URL behavior; no new runtime dependency or constraint exception.

**Gate:** P03.02d3a parser prerequisite. Actual protected runtime/client ownership/raw routing
remain d3b; actual native protected endpoint and memory/resource acceptance remain d4/P03.06.

## 2026-11-02 — Public authentication runtime mount

**What:** Mounted the public Ory verifier, CMS user mapping and shared gateway/GraphQL session
quota in the actual API. Exact raw-path routing replaces ServeMux normalization. Owned clients
close after HTTP drain and before the pool. Added actual-process outage/public/readiness/path
checks and an API dependency graph allowlist excluding private adapters.

**Why:** Unit composition does not prove the executable uses authentication or rejects private
alternate paths. Raw TCP RED also exposed Go's implicit slow-body drain delaying rejected paths;
body-bearing root rejection now closes the connection before headers. No budget or lint exception
was relaxed. Prior bounded runtime review found no remaining issue.

**Verification:** Full foundation (strict ordinary/tagged lint, TS checks, unit/race, source/import
limits, build) and sqlc/gqlgen/Atlas drift pass. PostgreSQL/Ory suites pass five real race runs:
3.349s and 8.916s, public verifier 1.155s. Router covers declared/chunked slow bodies, raw/encoded/
absolute/dot/double-slash paths. First integration rerun found the current local database empty;
destination was guarded to local cms, existing Atlas CE migrations applied, replay passed with
no diagnostics, then integrations passed. Owned user/role/database counts are 0/0/0; legacy pin
ee21e311dc38e5353cfb5ca1218b4613484cb687 unchanged.

**Gate:** P03.02d3/d3b verified locally. Next d4 must prove successful real Ory/PostgreSQL/API
protected reads, fresh roles/disablement, budgets and cancellation, then protected memory probe.
No protected native success, browser UI, provisioning/import or full-product completion is claimed.

## 2026-11-02 — Actual protected API identity mapping

**What:** Added an owned real HTTP api.Run fixture connected to native Ory and a restricted
PostgreSQL reader. Both GraphQL viewer aliases return the CMS UUID/role. The fixture checks
anonymous/unmapped absence, EDITOR to OWNER freshness despite changed email, immediate local
disablement/re-enable and separate provider revocation, plus complete redacted API/provider logs.

**Why:** Application/provider tests alone cannot prove the runtime GraphQL path honors current
local authority. The initial actual-server RED failed readiness because the restricted fixture
role lacked Atlas metadata access. Added only schema usage and revision SELECT grants, retaining
provider database/Admin isolation. No production authorization or constraint change was needed.

**Verification:** Full implemented foundation and generation drift pass. After final review fixes,
tagged strict lint and physical source checks pass; joint PostgreSQL/Ory race x5 passes (5.184s /
10.930s; public verifier 1.252s). Fresh review found three actionable test-fixture defects:
reservation release on config failure, cleanup headroom over the server shutdown deadline and
log capture completeness/individual secret checks. All were fixed; second review found none.
Cross-model skipped in autonomous context. No external CLI, container lifecycle or push.

**Gate:** P03.02d4a locally verified. d4 still requires signed-cookie API, measured alias/quota/
budget and cancellation evidence, plus preliminary protected resource measurement. Provisioning,
credential import and full protected/final mixed resource gates remain pending.

## 2026-11-02 — Counted native API lookup boundaries

**What:** Extended the owned API fixture to accept an explicit provider fixture origin and send
actual signed cookies. Added a counting forwarder to native Ory, with owned bounded transport and
cleanup. Two viewer aliases make one whoami; changed/revoked cookies deny. Skipped private
selection, 21 aliases and over-256-KiB body make zero upstream requests; the same hop then
successfully forwards a valid native lookup.

**Why:** A fake authentication counter cannot establish the combined HTTP/API/native behavior.
The forwarder only observes and forwards; native Ory still validates every accepted credential.
This establishes selected pre-auth rejection/coalescing without changing production policy,
limits, framework code or quality exceptions. It is not browser cookie-enforcement evidence.

**Verification:** Full implemented foundation (strict normal/tagged lint, Go/TS source/type,
unit/race and build), generation drift and joint native integration race x5 pass: PostgreSQL
3.924s, Ory 11.206s, public verifier 1.172s. Adversarial scoped fixture review found no actionable
issue. Cross-model skipped in autonomous context. Post-run owned user/role/database counts are 0/0/0; legacy gitlink unchanged.

**Gate:** P03.02d4b verified locally. d4c actual cancellation and saturated shared quota, d4d
preliminary protected process memory, provisioning/import and P03.06/P14 remain pending.

## 2026-11-02 — Actual protected HTTP and SQL cancellation

**What:** Added actual API/provider and API/SQL disconnect/deadline tests. Provider responses
pause only after real native Ory whoami headers. SQL tests deliberately lock cms_users and use
an independent restricted pg_stat_activity reader to observe the blocked API lookup and its
release before rolling back the test lock. API fixture accepts explicit test-owned timeout settings.

**Why:** Unit contexts and successful session fixtures do not prove cancellation reaches actual
sockets or PostgreSQL. Review identified a false-positive disconnect test: its 1s operation
deadline could satisfy a 5s cancellation assertion. Disconnect cases now require cancellation
within 1s against independent provider 5s/operation 10s deadlines; operation-deadline cases retain 1s
and require REQUEST_TIMEOUT. A temporary negative control removes parent HTTP cancellation and
fails both disconnect assertions. Production source is restored and drift checked.

**Verification:** Five targeted cancellation race runs pass (10.884s). Full implemented foundation,
ordinary/tagged strict lint, source/type/import checks, unit/race, build and generated drift pass.
Joint PostgreSQL/Ory integration race x5 passes: 5.281s/17.255s; public verifier 1.191s. Fresh second
review found no remaining actionable timing issue. Cross-model skipped in autonomous context;
no external CLI or quality exception added. Owned user/role/database cleanup counts are 0/0/0.

**Gate:** P03.02d4c1 cancellation verified locally. d4c2 runtime shared-quota saturation and d4d
preliminary protected process memory remain next, without replacing P03.06/P14 resource gates.
Provisioning/import, admin/content/workers and full product acceptance remain pending.

## 2026-11-02 — Actual mounted shared session quota

**What:** Added mixed gateway/GraphQL quota acceptance with 128 requests, per-credential native
lookup observation, conservative monotonic combined-budget accounting and signed-session recovery.
Rejected credentials never reach native Ory; admitted invalid credentials reach the real provider
exactly once. Combined calls fit one 20-token bucket with 5ms refill.

**Why:** Independent endpoint rejection does not prove shared runtime wiring. The negative control
assigns a separate GraphQL limiter and fails the combined bound: 52–57 native lookups against
ceilings 27–30, versus 26–28 in normal five-run observations. Production source is restored with no
drift. Review found no quota-test defect. Full integration exposed unrelated unmapped reads
outside the mapping fixture lock; the existing balanced/reentrant advisory lock now covers those
first reads too. This prevents deliberate SQL cancellation locks from exhausting another test's
HTTP budget without weakening production timeouts or assertions. Coordination review found none.

**Verification:** Full implemented foundation, strict normal/tagged lint, source/type/import gates,
unit/race/build and generated drift pass. Joint real PostgreSQL/Ory integration race x5 passes:
3.765s/17.937s; public verifier 1.151s. Targeted quota race x5 passes. Negative independent-bucket
control fails in three runs and restores wiring. No quality exception, Docker lifecycle or push.
Owned user/role/database cleanup counts are 0/0/0; legacy gitlink unchanged. Cross-model skipped in autonomous context.

**Gate:** P03.02d4c/c2 runtime quota criteria verified locally. Next is d4d preliminary protected
API-process memory with native Ory/PostgreSQL; P03.06 and final P14 remain required. No memory,
browser/UI, provisioning/import or full-CMS completion is inferred from this burst test.

## 2026-11-02 — Protected workload principal contract

**What:** Added ExpectedViewer with strict CMS UUIDv7/role, equal live/ready/publicLocales/viewer
mix, exact principal response checks and RunProtectedWorkload. Shared the existing HTTP pacing,
concurrency and latency engine without changing the public request mix or report.

**Why:** A null viewer or 200 error response must not count as successful protected memory/load
acceptance. Initial missing-contract RED failed compilation; real HTTP harness tests now count
100 complete requests including 25 private reads and reject wrong/null roles/IDs/errors. Client
credentials remain caller-owned; no session value enters the request model or report.

**Verification:** Full implemented foundation/drift pass; after the final test correction, strict
load lint and five race repetitions pass (6.039s). Load package unit-only coverage is 59.0% because
process/runtime I/O remains integration-owned; this does not claim the final aggregate coverage
gate. One new timing assertion wrongly treated a 1.010s timer wakeup as throughput failure despite
all 100 responses completing inside the 1s window. It now checks achieved rate against actual
elapsed time with numerical tolerance only, retaining all 100 in-window successes and the target
rate. No production limit, requirement, existing assertion or quality exception was changed.

**Gate:** d4d1 workload contract only. d4d2 actual native provider/API-process memory and separate
report remain pending; P03.06/P14 and full product acceptance are unchanged.

## 2026-11-02 — Actual protected API-process resource measurement

**What:** Added the local-only ProtectedProbe, bounded/no-redirect caller-client copy and owned
production child wiring. Shared existing measurement/observation/pacing without changing P02.
Added resource-tagged native fixture, normal tagged lint and task test:load:auth; a separate
JSON/Markdown report preserves the actual result and failure-report path. Session values stay
in the external load client, never report/environment/configuration dumps.

**Why:** The 16 MiB goal needs a real API PID with actual Ory/SQL/private responses, rather than
unit contexts or public-only HTTP. RED covered missing probe contract and explicit default-port
mismatch; preflight now matches canonical local runtime origins and validates CMS UUID/role.
A review found corrupted Taskfile insertion before the first benchmark began. Literal replacement
repaired it; Task parses and executes the intended native test. No other actionable review issue.
The test runner has setup/cleanup headroom beyond the fixed 70s workload and owned stage deadlines.

**Verification:** task test:load:auth passes (70.881s). Warm 1000 plus measurement 6000 responses are
all correct; 1750 are protected viewer reads with exact UUID/EDITOR, maximum in-flight 20. Measured
rate 99.9925888793 req/s, p95=9.075383 ms, p99=12.944802 ms.
API VmHWM/RSS 16269312 B = 15.515625 MiB, 496 KiB under the unchanged 16 MiB limit. Actual runtime:
GOMAXPROCS 1/GOGC 25, no GOMEMLIMIT, 36 goroutines. Owned user/role/database counts return 0/0/0.
Full foundation, normal/resource-tagged strict lint, source/type/import checks, unit/race/build and
generation drift pass. Joint PostgreSQL/Ory integration race x5 passes (5.635s/19.965s; public
verifier 1.144s). Final local-origin/default-port/client/DB guard tests pass strict lint and five
load race runs 6.032s. No extra memory run was needed for those invalid-input guards. Cross-model
skipped in autonomous context; no Docker lifecycle, push or new quality exception.

**Gate:** P03.02d/d4 current read-subset runtime/resource verified locally. API feature headroom is
small; keep P03.06 after provisioning/import and full P14 workload mandatory. Next P03.03 durable
job primitives, then private provisioning and legacy password proof. Admin/content/media/search/
AI/import and full-product acceptance are still pending.

## 2026-11-02 — Durable job core values and lifecycle

**What:** Added dependency-free smallint Kind 1–11 and State 1–6 with strict parsing, terminal
classification and current-attempt dispatch-sensitive transitions. Zero/unknown/terminal states
cannot start a new lifecycle. Running work can cancel only before dispatch; an unknown external
outcome requires dispatch and never automatically re-enters the queue. Lease ownership remains
a separate fresh transactional requirement, rather than an inference from the state enum.

**Why:** Storage and worker behavior need one explicit approved numeric contract before queries
and effects are wired. Legacy cms commit 18913aa9e4e3896b601bbd287f23933fdebbae80 deliberately adds
per-document translation serialization to avoid races. Preserve that semantic protection under
the approved job/lease architecture; copying legacy retries=1 would violate paid dispatch policy.

**Verification:** Missing-package RED precedes implementation. Five core job race runs pass with
100% statement coverage. Complete state/dispatch matrix and signed smallint invalid boundaries
pass; default-all exhaustive switches, core import/source limits, full implemented foundation,
unit/race/build and sqlc/gqlgen/Atlas drift pass. No new dependency or quality exception. SQL,
provider and RSS tests were not used to claim persistence for these isolated core values.

**Gate:** P03.03a domain primitive verified locally. P03.03b real typed payload/schema, semantic
deduplication, persisted attempts and lease claim/heartbeat/completion races remain next; worker
lifecycle and full P03.03 acceptance remain pending. The CMS replacement goal remains unchanged.

## 2026-11-02 — Strict identity job and attempt persistence

**What:** Added forward-only Atlas jobs/attempt migrations through 20261102000300, startup version
guard and numeric FailureClass 1 LEASE_EXPIRED. Initial persisted kinds 9/10 have exact immutable
identity JSON schemas, canonical semantic keys, 16 KiB cap, actor FK and active semantic uniqueness.
Deferred head/owner/history constraints retain complete attempt numbering and closed old attempts.
Closed records cannot mutate; individual attempt deletion rejects while its parent exists. Explicit
administrative whole-job removal cascades the aggregate; no runtime deletion API is introduced.

**Why:** The generic queue must not accept arbitrary payloads or silently overwrite lease history.
Missing-table RED preceded schema. A real UPDATE demonstrated NULL lease expiry bypassing a CHECK;
the forward integrity migration uses IS TRUE rather than editing an applied checksum. Review then
found an older attempt could remain active behind a replacement head. Its real deferred-constraint
RED reproduced that defect; the next forward migration requires all replaced attempts to close.
Review of the fix found no new defect. PostgreSQL NULL/cross-row constraint semantics verified at
https://www.postgresql.org/docs/18/ddl-constraints.html; cross-row rules use FKs/deferred triggers.

**Verification:** Atlas apply and replay pass with no diagnostics; sqlc regeneration/drift and full
implemented foundation pass, including normal/resource-tagged default-all lint, source/import/
type gates, unit/race/build and gqlgen/Atlas drift. Five schema integration race runs pass 1.403s;
core jobs remain 100% covered. Joint real PostgreSQL/Ory race x5 passes 5.855s/19.223s, public
verifier 1.127s. Tests cover actual INSERT shape errors (not merely immutable UPDATE rejection),
dedup, NULL lease, open prior history, completed history mutation, direct delete, aggregate
cascade and valid deactivation. Owned jobs/attempts/users counts return 0/0/0, legacy gitlink
unchanged. No production access, container lifecycle, push or quality exception. Cross-model
skipped under autonomous execution.

**Gate:** P03.03b1 schema verified locally. Claim/heartbeat/completion queries, actual row-lock/
expiry races and worker lifecycle remain P03.03b2/c. No durable-worker execution or full phase/
product completion is claimed; decision/spec/runbook/task records preserve this exact boundary.

## 2026-11-02 — Atomic queued job claim

**What:** Added bounded lease duration/snapshot values, application JobClaimer port and generated
sqlc queued claim. One locked candidate, one grant instant and one atomic job+attempt statement
provide committed ownership through an exclusively owned idle connection. Caller transactions
are rejected. The adapter maps only validated core UUID/kind/ordinal/time values with safe errors.

**Why:** A worker cannot begin effects while its claim is still uncommitted. Initial core/port
RED failed before implementation; the first real max-duration claim then exposed independent
clock reads producing a fractional-ms lease. Capturing one instant after candidate locking keeps
grant/expiry coherent and within the strict storage bound. Acquisition/release stay caller-owned;
no external call or multi-operation transaction orchestration is added to the adapter.

**Verification:** 20 real connections yield one winner/one retained attempt; another connection
observes commit. Actual row lock skipping, priority, unique owners, kind/schedule filters,
cancellation/invalid arguments and caller-transaction refusal pass. Full implemented foundation,
normal/resource-tagged strict lint, type/source/import/unit/race/build and codegen/Atlas drift
pass. Joint real PG/Ory race x5 passes 11.789s/22.053s; verifier 1.211s. Core jobs remain 100% covered.
Fresh review found no actionable queued-claim issue. Cross-model skipped in autonomous context;
no new quality exception, Docker lifecycle or push.

**Gate:** P03.03b2a queued-claim subset verified. Expired reclaim, heartbeat/completion after row
locking, stale owners and worker/runtime effects remain b2b/b2c/c. Typed persistence and a queued
claim do not establish the full durable worker or complete CMS.


## 2026-11-02 — Atomic expired undispatched reclaim

**What:** Extended sqlc ClaimReadyJob to select expired undispatched RUNNING work as well as
ready QUEUED work. It closes the prior attempt as FAILED / LEASE_EXPIRED and commits a fresh
owner/attempt atomically. Shared twenty-connection fixtures verify both initial and replacement
claim contention. No applied migration was edited; no new migration is required.

**Why:** A crashed worker must not strand work it never dispatched, overwrite history or repeat
a possibly completed external effect. Missing-reclaim RED preceded implementation. Both candidate
selection and the closing UPDATE check dispatch; a concurrent committed marker therefore prevents
replacement even after the original snapshot selected the job. Future runtime attempt writers
must lock job before attempt. Fresh reclaim review found no actionable issue.

**Verification:** Five actual PostgreSQL claim/reclaim race runs pass (4.019s), including retained
failed history, dispatched exclusion, one replacement among twenty independent connections and
a marker committed while pg_stat_activity observes reclaim waiting on its row lock. Full
implemented foundation, strict lint/source/type/unit/race/build, sqlc/gqlgen/Atlas drift and joint
native integration race x5 pass (13.727s PG / 20.803s Ory; verifier 1.100s).
No quality exception, Docker lifecycle, production access or push. This is storage evidence;
the prior protected read resource report does not establish final CMS memory acceptance.

**Gate:** P03.03b2b verified locally. Next: b2c owner/attempt/expiry fences for heartbeat and
completion after actual row locking, then worker lifecycle. Full P03 and rewrite remain pending.


## 2026-11-02 — Fenced job heartbeat

**What:** Added JobHeartbeater and the sqlc-backed JobLeaseManager heartbeat. A materialized
locked job feeds the DB-clock instant, which gates renewal on fresh exact kind/owner/attempt.
Both job and current attempt receive the same committed expiry. Renewal never shortens expiry
or replaces ownership; a shorter request preserves the existing grant/expiry snapshot.

**Why:** Beginning a request while a lease is fresh does not grant authority after waiting for
a database lock. The copied lease is a fencing token, not current ownership proof. A missing
adapter RED preceded implementation. The actual lock-wait test fails under a temporary pre-lock
statement_timestamp negative control, demonstrating it detects late renewal. Production SQL and
generated output were restored before full verification. Official PostgreSQL WITH/READ COMMITTED
semantics are linked in the runbook; no schema migration or quality exception was needed.

**Verification:** Exact token, committed rows, 60s grant, no shortening, stale/reclaimed expiry,
caller transaction, invalid input, cancellation and blocked-across-expiry tests pass. Strict
foundation (including lint/type/source/import/unit/race/build), sqlc/gqlgen/Atlas drift and joint
real PostgreSQL/Ory integration race x5 pass (20.851s / 20.820s; verifier 1.187s). Fresh review found
no actionable defect; cross-model skipped in autonomous execution. Source formatting diagnostics
were fixed without suppressions or gate changes. No container lifecycle, production access or push.

**Gate:** P03.03b2c1 heartbeat verified locally. P03.03b2c2 successful completion and worker lifecycle
remain next; this is storage evidence, not completed external effects or full CMS acceptance.


## 2026-11-02 — Fenced successful job completion

**What:** Added the application JobCompleter storage port and sqlc CompleteJob through the
existing exclusively owned idle JobLeaseManager connection. Exact RUNNING kind/owner/attempt
locks precede a DB-clock expiry check. Job and retained head atomically become SUCCEEDED with one
finish instant; current lease fields clear and dispatch history remains intact.

**Why:** A returning worker must not overwrite a replacement owner or finish from an expired
claim, including a request that waited across expiry. Missing-method RED preceded implementation.
The application remains responsible for validating actual effect/result evidence. This primitive
records storage success; it is not a provider success stub or worker acceptance.

**Verification:** Twenty independent completion connections yield one true; duplicates and
terminal heartbeat deny. Separate-observer commit, matching retained outcome/time, dispatch
retention, expired/reclaimed/wrong tokens, invalid input, caller transaction and cancellation
pass. Actual lock-wait expiry rejects correctly; temporary statement_timestamp negative control
fails that assertion, then production SQL is restored/regenerated. Full strict foundation,
unit/race/build, source/type/import/lint, sqlc/gqlgen/Atlas drift and joint real native integration
race x5 pass (24.877s PG / 24.550s Ory; verifier 1.189s). Fresh review found no actionable issue;
cross-model skipped in autonomous execution. No new migration/exception, Docker lifecycle or push.

**Gate:** P03.03b identity storage claim/reclaim/heartbeat/success fences verified locally.
P03.03c worker lifecycle, dispatch/reconciliation and P03.04 private identity effects remain next.
Full P03, final mixed RAM acceptance and CMS replacement remain pending.


## 2026-11-02 — Commit dispatch permission before external work

**What:** Added JobDispatcher and sqlc MarkJobDispatched under exact kind/owner/attempt and an
after-job-lock DB clock. One marker commits before true returns; false/error forbids an effect.
Shared lease parameter validation and real completion/dispatch fixture bodies replace duplication
reported by default-all lint. Every named test and its assertions remain active.

**Why:** A worker cannot perform external work before durable dispatch permission. Review found
a subtle incorrect extra attempt-expiry predicate: after waiting for a concurrent heartbeat,
the locked job is renewed but the attempt scan can still see its expired statement snapshot.
A real held HeartbeatJob transaction reproduced the false denial. The locked job expiry, bound
to the attempt by deferred constraints, now owns the check. Review of that fix found no new issue.

**Verification:** Missing-method RED and renewed-heartbeat snapshot RED preceded their fixes.
Twenty independent connections grant exactly one marker; another sees it committed. Marked
expired work is not reclaimed. Exact token/expiry/reclaim, caller transaction/cancellation and
lock-across-expiry checks pass. Temporary statement_timestamp control fails the denial assertion,
then source/generated output are restored. Full strict foundation/unit/race/build, generation/
Atlas drift and joint real native integration race x5 pass (31.641s PG / 27.779s Ory; verifier
1.193s). No new migration or quality exception. Cross-model skipped in autonomous execution.

**Gate:** P03.03c1 dispatch storage fence verified locally. Typed identity inputs, actual worker/
provider execution, dispatched-expiry reconciliation and crash/restart remain c2/c3/P03.04/P09.
Full CMS and final mixed-memory acceptance remain pending. No Docker lifecycle or push.


## 2026-11-02 — Observe actual SQL cancellation before releasing fixture locks

**What:** Strengthened TestPublicLocalesGraphQLCancellation with an independent autocommit
pg_stat_activity observer. It requires the owned backend's actual active lock wait before client
cancel and its disappearance before rolling back the fixture table lock. Existing exact client/
driver context.Canceled assertions and five-second deadline remain unchanged.

**Why:** The joint checkpoint observed the existing raw tracer assertion receive a write i/o
timeout instead of context.Canceled. Pinned pgx v5.11.0 conn.go calls TraceQueryStart before I/O;
the old test canceled on that signal, so it did not establish actual blocked SQL arrival. Thirty
isolated old race runs did not reproduce the timing-dependent failure. The new barrier tests the
intended blocked-query path directly. Autocommit polling avoids statistics snapshot reuse in
the held transaction; see https://www.postgresql.org/docs/18/monitoring-stats.html.

**Verification:** Thirty restored-source race repetitions pass (1.940s). A temporary tracer
context.WithoutCancel negative control fails exactly at blocked-query cancellation release
(5.021s), then source is restored. Full strict foundation/build, generation/Atlas drift and
joint native integration race x5 pass on the current worktree (31.791s PG / 26.335s Ory;
verifier 1.119s). Review corrected the observer to autocommit and found no remaining issue.
No assertion/timeout/gate relaxation, production code change, new exception or Docker lifecycle.

**Gate:** Independent test-fixture correction committed separately from pending P03.03c2 typed
identity inputs. Current full replacement/worker acceptance remains pending; no push performed.


## 2026-11-02 — Typed immutable identity worker inputs

**What:** Added copied closed provision/deactivate core command variants, application IdentityJobReader
and sqlc scalar projections from the existing strict identity payloads. Provision uses UUID/Email/
numeric Role; deactivate accepts external UUIDv4 as well as other valid RFC UUIDs. Exact running
claim mapping gates reads, and the adapter rejects invalid stored input. No raw JSON/provider DTO
or credential crosses the application port.

**Why:** Worker handlers need typed immutable commands before any private network effect. Reading
input is deliberately separate from dispatch authorization: expired unreclaimed input remains
readable, while the fresh storage fence denies its dispatch. Missing core/reader RED preceded
implementation. Review then found extracted provision input could disclose traits despite wrapper
redaction; its real formatting RED reproduced that issue. Both value forms now redact diagnostics.
Pinned legacy Users/index.ts and its Git history were inspected read-only; Ory command IDs implement
the accepted replacement contract rather than assumed Payload queue behavior.

**Verification:** Core jobs remain 100% covered. Five typed-read race repetitions pass (1.384s).
Actual provision/deactivate data, Ory-shaped UUIDv4, copy semantics, invalid/zero variants, exact/
stale ownership, unsupported kinds, invalid stored mailbox, caller transaction/cancellation and
expired-read/no-dispatch composition pass. Full strict foundation, unit/race/build, source/type/
import/lint, sqlc/gqlgen/Atlas drift and joint native integration race x5 pass (31.791s PG /
26.335s Ory; verifier 1.119s) after separate cancellation-fixture correction. Redaction fix review
found no new issue. Cross-model skipped in autonomous execution. No migration or quality exception.

**Gate:** P03.03c2 typed identity inputs verified locally. Actual worker/private provider handlers,
crash/restart, provisioning/reconciliation and full P03/replacement acceptance remain pending.
No Docker lifecycle, production access or push. Prior RAM reports remain subset evidence only.

## 2026-11-02 — Preserve pinned private Ory wire names

**What:** Recorded Q-007 for tagliatelle exclusively in the new private Admin wire DTO file.
No lint configuration or production implementation is committed in this documentation gate.

**Why:** Actual default-all diagnostics request schemaId/externalId, but the pinned native
provider and official identity API use schema_id/external_id. Native create/resolve/conflict/
deactivate tests pass with these exact external names. CMS/application fields remain strict
camel-case where applicable; no credential/role trait is introduced. This is an applicability
decision under the owner's accepted harmful-linter policy, not a broader quality relaxation.

**Verification:** Native tests pass 1.874s. Four exact wire-name diagnostics establish the
narrow need. Remaining complexity/format/wrapping diagnostics stay red until corrected; no
full checkpoint or worker completion is claimed. Configuration scope is applied and verified
in the following implementation slice. No Docker lifecycle, production access or push.


## 2026-11-02 — Native private Ory identity directory

**What:** Added the private application IdentityDirectory port, worker/importer-only bounded
HTTP adapter and safe error classification. Native create/resolve/conflict uses canonical stable
external IDs and email-only traits. Deactivation verifies exact target/schema/state before PATCH.
No CMS role, credential or Admin origin enters public API wiring. Added native fixture support
for a second schema without changing production Ory configuration.

**Why:** Worker execution needs actual provider effects before composition can count as complete.
Missing-adapter RED preceded implementation. Review found wrong-schema identity could be changed
before response validation; native RED reproduced active becoming inactive. JSON Patch test then
failed even for CMS: pinned oryx/jsonx/patch.go allows only add/remove/replace. Supported GET
preflight fixes the observed wrong-schema case, under dedicated immutable-schema Admin ownership;
it does not protect against concurrent privileged schema changes. Review accepted that documented
boundary and requested one shared deadline. A real two-exchange RED exceeded it; GET/PATCH now
share the timeout. No unsupported atomicity or complete provisioning is claimed.

**Verification:** Native stable create/find, one identity after duplicate409, actual session
invalidation and foreign-schema preservation pass. Actual HTTP tests cover exact credential-free
wire input, strict identity facts, malformed/trailing/large bodies, large headers, redirect canary,
connection loss with no retry, busy admission and body cancellation. Three HTTP race runs pass at
92.5% statement coverage. Q007 was documented separately; configuration permits only the two
required wire names, and a live wrong_key probe fails before source is restored. Full strict
foundation/unit/race/build, source/type/import gates, sqlc/gqlgen/Atlas drift and joint native
integration race x5 pass (32.395s PG / 28.403s Ory; HTTP adapter 3.046s / session verifier 1.192s).
Jobs/attempts/users are 0/0/0; legacy pin unchanged. Cross-model skipped in autonomous execution.

**Gate:** P03.04a provider primitive verified locally. Next c3a atomic result/mapping application,
c3b worker execution and c3c actual process/restart acceptance. Owner mutation/bootstrap,
invitation/recovery, credential import, full P03 and complete CMS remain pending. No Docker
lifecycle, production access or push. Earlier RAM reports remain subset evidence only.


## 2026-11-02 — Atomic fenced identity mapping and retained job success

**What:** Added application IdentityResultWriter and sqlc-backed storage under forward Atlas migration 20261102000400.
Exact current kind9/owner/attempt and expected immutable command facts bind the result. New CMS
UUIDv7 mapping and job/head success commit together. INSERT ON CONFLICT never overwrites existing
role or active state. PUBLIC EXECUTE is revoked; actual API-role invocation denies 42501. API
readiness requires 20261102000400 and the production API binary was rebuilt.

**Why:** Successful provider creation cannot justify a partial local mapping or a stale worker
writing authority. Unique insert or attempt locking can wait beyond lease expiry after a valid
initial job lock. The function captures time after these waits and raises function-reserved
CM001 to roll back tentative writes in a local exception block. Missing-method RED preceded
implementation. A controlled normal RETURN instead leaked one mapping; the real zero-row
assertion caught it. Original function/ACL restored from immutable migration; no applied source
was edited. Provider validation stays outside this storage command and no network occurs in it.

**Verification:** Actual separate-observer commit, duplicate apply, twenty-connection result race,
exact lease/command, invalid/pre-canceled/caller transaction, existing email/identity with OWNER and
inactive-state preservation, and job/unique/attempt waits across expiry pass. Negative rollback
control fails with one mapping versus zero (0.513s), then source-backed restore succeeds. Atlas
apply/replay has no diagnostics; strict foundation/unit/race/build, codegen/Atlas drift, rebuilt
API and joint native integration race x5 pass (40.332s PG / 27.233s Ory; HTTP adapter 3.092s /
session verifier 1.132s). API function privilege denial is checked independently and by execution.
Jobs/attempts/users are 0/0/0 and legacy pin is unchanged. Fresh design/code review found no defect;
cross-model skipped in autonomous execution. No new quality exception.

**Gate:** P03.03c3a atomic provision-result storage verified locally. c3b actual application worker
and c3c process/kill/restart remain next, followed by owner/bootstrap/API and invitation/credential
acceptance. Complete P03, full mixed RAM and full CMS remain pending. No Docker lifecycle,
production access or push.

## 2026-11-02 — Claimed identity execution with native effect/result acceptance

**What:** Added application IdentityExecutor for already committed typed provision/deactivate
claims. Provision performs verified stable lookup, fresh dispatch before creation, explicit
conflict verification and atomic fenced CMS mapping/success. Deactivation dispatches before
native provider change and completes only after verified inactive state. Missing targets remain
explicit errors. Arbitrary port diagnostics are redacted while errors.Is preserves causes.
Caller owns bounded context, exclusive idle storage ports and lease maintenance; no worker loop
or goroutine is started. Five handwritten source/test files keep the slice reviewable.

**Why:** Storage and provider primitives alone cannot establish correct composed effects. A lookup
error must never become creation, lost dispatch cannot authorize I/O, and provider success plus
canceled SQL must not create a duplicate on reconciliation. Initial missing-executor compilation
RED preceded implementation. Native cleanup originally deleted the same mapping twice; the
deactivation fixture now leaves mapping ownership to its existing helper.

**Verification:** Real PostgreSQL plus pinned native Ory prove create/mapping+retained success,
existing-command completion without new dispatch, session invalidation preserving local inactive
authority, actual expired-lease no-create/no-marker, and cancellation after provider creation.
Cancellation observes its exact backend blocked on result SQL, then observes the wait disappear
before releasing the lock; mapping rolls back and the same still-valid claim resolves the original
Ory identity through a new connection and commits. This is not expired-claim or process recovery.
A deliberate dispatch-guard bypass creates an identity and fails the actual expiry no-identity
assertion (0.622s); source is restored in finally and the real guard passes (1.594s). Typed unit
fixtures complement native I/O for read/lookup/dispatch/conflict/provider/result/ownership errors,
redaction, pre-cancellation and invalid configuration/lease. Fresh adversarial review found no
actionable defect; cross-model skipped in autonomous execution.

Final task validate:foundation and task generate:check pass after consolidation, including
default-all lint, source/type/import gates, unit/race, builds and SQL/GraphQL/Atlas drift. Joint
native integration race x5 passes: PostgreSQL43.554s / Ory31.968s / private HTTP3.048s /
session1.147s. All five native executor scenarios also passed focused x5 (6.090s) before
consolidation. No quality exception was added. Q-003 already records the owner's exact ignored
gqlgen panic-argument exception; its scope is unchanged.

**Gate:** P03.03c3b1 claimed executor verified locally. P03.03c3b2 bounded lease maintenance and
durable permanent/ambiguous outcome policy, full scheduling, c3c actual kill/restart and private
worker-role composition remain next. Owner mutations/bootstrap, invitation/password import,
admin/content/media/search/AI/import and full mixed RAM acceptance remain pending. Historic RAM
reports remain subset evidence. No Docker lifecycle, production access, push or deployment.

## 2026-11-02 — Active-owner durable failure and late-success fence

**What:** Added strict numeric KnownFailure2 -> FAILED and UncertainEffect3 -> OUTCOME_UNKNOWN,
application JobFailureWriter and sqlc-backed Fail. Forward Atlas20261102000500 constrains exact
job/head state/class/time/dispatch pairs and adds private fail_owned_job. It locks exact job then
head, checks actual time after both waits and atomically closes both with one finish instant.
PUBLIC execution is revoked; existing API role has no privilege and actual call denies42501.
LeaseExpired1 remains expiry-only. API schema readiness is005 and bin/cms-api was rebuilt.

**Why:** A durable worker must record known rejection and uncertain external effects without
inventing success or replay. Core missing-class/method RED preceded implementation. Only the
caller can classify actual provider evidence; this storage primitive does not guess. Native
attempt-lock testing also exposed existing Succeed using time captured before that second wait
(RED0.530s). Its CTE now locks the exact head before clock capture. This is a required fence fix,
not a weakened expiry rule. A committed heartbeat remains authoritative despite older statement
snapshots; no predicate compares stale attempt expiry.

**Verification:** Core jobs100% coverage and race pass. Actual PostgreSQL verifies committed
matching terminal records, pre/post-dispatch known failure, dispatched unknown, no unknown without
dispatch, twenty-connection single completion, exact/expired/reclaimed ownership, job and attempt
waits across expiry, actual SQL cancellation observed before blocker release, committed renewal,
caller-transaction refusal, malformed/null class/state/dispatch/time checks and immutable unknown
quarantine without automatic claim. A DB-only early-clock negative control fails the actual
attempt-lock regression (0.537s); original function restored from immutable migration in finally.
Success/dispatch/failure all have actual committed-renewal proof. Fresh failure-function and
success-query reviews found no actionable defects; cross-model skipped in autonomous execution.

task migration:apply/replay, task build:api, task validate:foundation and task generate:check pass.
Final joint native integration race x5 passes: PostgreSQL57.994s / Ory31.322s / private HTTP3.089s /
session1.147s. Existing applied migrations are unchanged; no lint/constraint exception was added.
Specification and persistence runbook record the numeric registry and exact boundary.

**Gate:** P03.03c3b2a terminal storage verified locally. Provider-specific classification/retry
backoff, bounded lease runner, polling, dispatched-expiry reconciliation, worker-role grants and
actual process/kill/restart remain pending. Before runner composition, extend the second-lock
expiry regression to heartbeat/dispatch too; their existing queries still sample time before
attempt update. Complete P03/full CMS/full mixed RAM acceptance remains pending. No Docker
lifecycle, production access/deploy or push.

## 2026-11-02 — Dispatch and heartbeat after both lease locks

**What:** MarkJobDispatched and HeartbeatJob now materialize the exact locked job and its exact
open head attempt before reading clock_timestamp. Dispatch additionally requires no existing
marker. Regenerated sqlc output retains the locked job expiry as authority, without an older
attempt-expiry predicate. No migration or new grant is required.

**Why:** The active-failure/success audit identified the same possible second-lock wait in these
operations. New actual PostgreSQL attempt-lock tests reproduced both stale authorization and
late lease extension (joint RED1.032s). Query dependency order now rejects authority lost while
waiting on either lock. No expiry threshold or existing no-shortening/replay requirement changed.

**Verification:** Corrected dispatch/heartbeat native integration race x5 passes16.206s, including
existing committed-renewal, duplicate/concurrent/exact/expired/reclaimed ownership, job wait,
marker retention, no shortening and no dispatched reclaim. New actual attempt-lock regressions
are green. Fresh query review found no actionable defect; cross-model skipped in autonomous
execution. Full task validate:foundation and task generate:check pass. Final joint native
integration race x5: PostgreSQL63.410s / Ory31.939s / private HTTP3.080s / session1.145s.
No lint/constraint exception was added and applied Atlas005 migration source is unchanged.

**Gate:** P03.03c3b2b storage fence audit verified locally. Next c3b2c bounded claimed-job lease
runner with independent heartbeat/executor storage connections, deterministic scheduling tests
and actual SQL ownership/cancellation acceptance; provider-specific classification/retry and
polling remain separate work. Actual worker process/kill/restart/private grants, complete P03,
admin/content/media/search/AI/import and final mixed RAM acceptance remain pending. No Docker
lifecycle, production access/deploy or push.

## 2026-11-02 — Bounded claimed-job lease supervision and worker SQL cancellation

**What:** Added application JobExecutor/LeaseRunner, initial exact renewal, derived one-third
heartbeat schedule/call bound, immutable executor claim, renewed-fact validation, exclusive Run,
independent expiry watchdog and cancellation/join with redacted cause-preserving results. Only a
verified durable nil executor result wins a concurrent stop. Added separate OpenWorker pool:
2..20 chosen connections, no URL-inflated minimum/idle floor, 3s connect, 32-entry caches, UTC,
cms-worker service name, 5s SQL statement bound and immediate protocol CancelRequest with 1s
network fallback. Existing API pool and Atlas005 schema are unchanged.

**Why:** Storage fences alone do not maintain ownership during actual I/O or stop a local child.
Missing-runner RED preceded implementation. Race detector caught a captured mutable lease;
executor now receives a copy. Native default pgx cancellation returned before PgSleep stopped;
the worker-specific pool now verifies actual cancellation. Synctest RED exposed expiry delayed
by heartbeat cleanup; an independent watchdog cancels execution during that cleanup. Review
found a select branch dropping stop causes; shared result handling fixes it. Deterministic
pre-canceled RED reproduced cause loss, alongside concurrent stop tests. Final bounded review
found no remaining actionable issue; cross-model skipped in autonomous execution.

**Verification:** Internal scheduling race x20 passes1.067s without network/process I/O. Native
SQL execution finishes beyond its original grant, cannot be reclaimed while maintained, and
cancellation stops observed PgSleep without fabricated terminal success. Native Ory runs through
a delayed forwarding proxy and performs real create/mapping/job success after its original
grant. Live pool tests enforce URL override bounds, server timeout/name/timezone and invalid
capacity refusal. Focused native race x5 passes14.270s PostgreSQL /15.593s Ory. Strict owning lint,
task validate:foundation and task generate:check pass with no new exception.

The first combined package-parallel full checkpoint failed before job operations on the shared
fixture advisory-lock queue (PostgreSQL74.433s; Ory39.054s passed). No timeout or assertion was
relaxed. Woodpecker already sequences these suites. Matching that resource dependency with
go test -p=1 -tags=integration -race -count=5 passes: PostgreSQL58.226s / Ory24.755s /
private HTTP3.084s / session1.093s. Inner twenty-connection contention remains unchanged.
Shared-database suite order is now documented explicitly.

**Gate:** P03.03c3b2c claimed supervision and worker pool verified locally. Next typed provider
failure evidence, stable-command reconciliation, durable bounded retry/terminal policy, polling,
expired-dispatch quarantine, private worker-role/process composition and actual kill/restart.
Complete P03/full CMS/import/mixed RAM acceptance remain pending. Worker protocol-cancel proof
does not establish equivalent long-SQL behavior for the API pool; carry that proof and resource
measurement into P03.06. Historic API RAM reports remain subset evidence. No Docker lifecycle,
production access/deploy or push.

## 2026-11-02 — Typed private identity failure evidence

**What:** Added validated copied IdentityFailureEvidence and redacted IdentityFailureError.
Closed response kinds are rejected1, retryable2 and uncertain3, distinct from persisted job
error classes. Complete bounded ordinary4xx is rejected;429 carries minimum retry delay and
eligibility. GET/PATCH404 remains absence; POST404 is rejection. Complete409 retains the existing
conflict sentinel and stable-command executor behavior. Transport/protocol/partial/oversized
responses, redirects and5xx remain uncertain. No raw provider body/header enters evidence.

**Why:** Durable outcome policy cannot parse arbitrary error text or infer no effect from a
broken response. Initial missing-types RED preceded implementation. Retry-After delta/date
parsing follows RFC9110: absent permits backoff eligibility, valid delay is preserved, past date
means no remaining minimum. Invalid/duplicate/overflow/unrepresentable hints block automatic
retry instead of becoming an eligible zero delay. An actual HTTP negative control forcing that
fallback fails (0.009s), then source is restored in finally. Eligibility never authorizes dispatch
or substitutes for durable retry history/budgets.

**Verification:** Application constructor/zero/contradictory facts and redaction/cause tests pass.
Actual HTTP covers POST/GET/PATCH, explicit absence, ordinary/retryable/uncertain responses,
truncated4xx/429/409 bodies, future/past dates, numeric overflow/duplicates and one exchange per
call with no SDK retry. Native Ory duplicate409 yields rejected evidence while retaining one
identity. The miswired-public fixture initially assumed404; actual pinned Ory returns307 with
an empty body. Fixture now asserts that observed redirect, retains uncertain classification,
does not follow it, and verifies no identity through real Admin lookup. No production classifier
was weakened to fit the assumption. Fresh adversarial review found no defect; cross-model
skipped in autonomous execution.

Focused race x5 passes: application1.043s / private HTTP3.065s; native directory5.137s. Full
task validate:foundation and task generate:check pass with unchanged constraints. Final sequential
go test -p=1 -tags=integration -race -count=5 passes PostgreSQL58.060s / Ory24.318s /
private HTTP3.091s / session1.074s. Applied Atlas005 source and private/public dependency boundary
remain unchanged. No provider automatic retry was introduced.

**Gate:** P03.03c3b2d1 response evidence verified locally. Next d2 actual durable identity outcome/
reconciliation and bounded retry policy using fresh lease/dispatch facts, followed by polling,
expired marked-attempt quarantine, private worker role/process and actual kill/restart. Complete
P03, owner/bootstrap/invitation/password import, admin/content/media/search/AI/import and full mixed
RAM acceptance remain pending. API long-SQL cancellation and resource carry-forward stays P03.06.
No Docker lifecycle, production access/deploy or push.

## 2026-11-02 — Current-marker settlement and positive Create reconciliation

**What:** Added JobUnverifiedFailureWriter and sqlc SettleUnverifiedJob. It locks exact active
job/head, then invokes the existing private fail_owned_job fence with KnownFailure before a
marker or UncertainEffect after one. Inner DB time remains fresh after both locks; matching
terminal head/job commit atomically. Added one read-only stable-command resolution after
uncertain provision Create or conflict while caller context remains active. Positive verified
facts may apply; absence/error retains original uncertainty and cannot authorize another Create.

**Why:** Neither a client error nor a negative lookup proves no external effect. An old attempt
snapshot can also miss a marker committed while waiting on the job. The missing-method/storage
RED and positive-reconciliation behavior RED preceded implementation. Removing attempt locking
makes the actual marker-wait test persist FAILED/class2 instead of UNKNOWN/class3 (RED0.056s);
authored query and sqlc are restored in finally. No new migration or PUBLIC grant was needed.

**Verification:** Actual SQL covers both dispatch states, separately observed matching result/
class/finish/lease clear, duplicate, exact/expired/reclaimed owners, twenty-connection contention,
both locks across expiry, committed renewal, transaction refusal and cancellation. Marker
committed during a real job wait is observed after attempt locking. Native Ory forwarding tests
drop the actual accepted Create reply: one positive lookup produces mapping/success with one
POST; losing its reply too produces no mapping and explicit unknown settlement. Direct native
Admin lookup proves the identity actually exists; neither terminal result is automatically
claimed again. Unit policy proves ordinary rejection/rate-limit does not trigger resolution and
absent lookup preserves uncertainty. No provider request replay was introduced.

Fresh adversarial review found no actionable issue; cross-model skipped in autonomous execution.
Focused native race x5: PostgreSQL10.639s / Ory3.262s. Full task validate:foundation and
task generate:check pass. Final sequential integration race x5: PostgreSQL67.727s / Ory24.158s /
private HTTP3.068s / session1.083s. Applied Atlas005 source and strict quality constraints are
unchanged. The private current-marker primitive does not replace positive result/rejection proof.

**Gate:** P03.03c3b2d2a storage/reconciliation component verified locally. Next durable bounded
retry/backoff and complete identity outcome composition, then polling/expired-marker quarantine,
private worker role/process and actual kill/restart. Deactivation reconciliation, owner/bootstrap/
invitation/password import, admin/content/media/search/AI/import and final mixed RAM acceptance
remain pending. API long-SQL/resource carry-forward remains P03.06. No Docker lifecycle,
production access/deploy or push.


## 2026-11-02 — P03.03c3b2d2b1 retained retry core/schema

**What:** Added ADR-0009, bounded core RetryPlan and scheduler-only failure class4
RETRYABLE_NO_EFFECT. Atlas006 adds immutable coupled retry metadata, queued retained-head
consistency, actual due-time claims, safe queued cancellation and a five-total-claim budget.
Private reschedule_owned_job locks current job/head before time and atomically closes the failed
attempt and releases the job into QUEUED. ClaimReadyJob closes exhausted undispatched attempt5
without creating attempt6. API readiness requires006; restricted API execution is denied.

**Why:** Backoff must survive process exit, preserve previous outcome/dispatch facts and release
capacity. Generic Running-to-Queued transitions remain denied; a future application eligibility
gate must prove no effect. Default1/2/4/8s delays never shorten a provider minimum; upward
millisecond rounding and a24h supported horizon avoid hidden early replay. Unknown stays terminal.
Queued cancellation preserves actual failed history rather than manufacturing a canceled attempt.

Missing constructor/function RED preceded implementation. Fresh adversarial review identified
unbounded raw reclaim and raw short-backoff bypasses in the draft; both corrected before apply.
Revised review found no remaining actionable defect. Cross-model skipped in autonomous execution.
Applied migrations001..005 remain unchanged;006 was applied only to local development and is
now immutable. A DB-only negative control temporarily removed exact backoff equality: the real
attempt4 short-delay test failed because SQL wrongly succeeded (0.121s). Finally restored the
original CHECK from the unchanged migration. The harness then over-required SQLSTATE text in
the assertion output; no second mutation was needed. Restored focused suite passes2.347s.

**Verification:** Core race100% coverage; default-all focused/full lint zero findings; actual
PostgreSQL due/fresh-owner/history/cancel/budget/forged-time/ordinary-failure tests and API-role
permission denial pass. task validate:foundation, task generate:check and migration:replay pass;
Atlas006 has no diagnostics,16 schema changes. API rebuilt against006. Sequential native race x5:
PostgreSQL75.004s /Ory26.366s /private HTTP3.072s /session1.074s. No test thresholds/assertions or
quality rules were weakened. Legacy gitlink remains ee21e311dc38e5353cfb5ca1218b4613484cb687.

**Gate:** Core/schema component verified locally. Next b2: typed identity no-effect eligibility,
fenced sqlc scheduler and native Ory429-to-due-creation composition. Full concurrency/expiry
scheduler fences, outcome executor, polling/quarantine, private worker role/process and real
kill/restart remain pending. Owner/bootstrap/invitation/password import, admin/content/media/
search/AI/import and final mixed RAM acceptance remain pending. API long-SQL/resource work
continues under P03.06. No Docker lifecycle, production access/deploy or push.


## 2026-11-02 — P03.03c3b2d2b2 typed retry eligibility and fenced adapter

**What:** Added PlanIdentityRetry, JobRetryScheduler and an authored sqlc ScheduleJobRetry query.
The application gate accepts only validated identity-kind leases and explicit valid retryable
no-effect evidence, preserving core budget/horizon errors. The adapter validates matching plan
ordinal and uses the existing idle-connection/current job/head/time fence before committed queue
release. Real native Ory composition covers admission429, durable2s delay, fresh attempt and one
actual creation/mapping. No migration, PUBLIC privilege or API/private-provider wiring changed.

**Why:** Retry delay data alone cannot authorize an external replay; provider evidence and fresh
database ownership belong to different boundaries. Invalid hints, permanent rejections and
uncertainty must fail closed, and a renewed current lease must not be rejected using its old
snapshot expiry. Explicit primitive composition precedes unattended outcome/polling policy.
Application missing-symbol and storage missing-method RED were observed before implementation.

**Verification:** App race94.4% current statement coverage; actual SQL covers independently
visible queue/minimum/dispatch, exact/stale/reclaimed ownership,20 contenders, both locks across
expiry, committed renewal, invalid/mismatched plans, caller transaction and actual cancellation.
Native forwarding refuses the first POST before Ory, direct native lookup proves absence,
immediate claim is denied, actual DB due time enables a new owner, and one forwarded POST creates
the real identity. Persisted attempt1 is failed/class4 with exact2s minimum; attempt2 and job
succeed with CMS mapping. No canned provider object or automatic HTTP replay is used.

Local DB-only pre-lock-clock negative control makes both lock-expiry tests wrongly accept stale
owners (RED1.070s). Original function restored in finally from unchanged committed006; correct
fence suite passes2.885s. Focused current component checkpoint passes4.246s PostgreSQL /3.423s
native Ory. Strict lint zero findings; fresh read-only adversarial review found no actionable
boundary defect. Cross-model skipped in autonomous execution.

task validate:foundation and task generate:check pass. Full sequential native integration race
passes17.743s PostgreSQL /7.948s Ory /1.421s private HTTP /1.023s session. Source size/lint/race/
codegen constraints and applied migration sources remain unchanged. Native fixture cleanup
is checked after the suite.

**Gate:** Typed retry eligibility/fenced adapter/native composition verified locally. Next b3
composes complete durable outcomes around supervised identity execution; queued retry settlement
must never be presented as provider success. Polling/expired-marker quarantine/private role/
worker process/actual kill-restart remain pending, as do owner/bootstrap/invitation/password
import and P04+ admin/content/media/search/AI/import. P03.06 API long-SQL/resource and final P14
mixed RAM acceptance remain separate. Legacy gitlink stays pinned; no Docker lifecycle,
production access/deploy or push.


## 2026-11-02 — P03.03c3b2d2b3 supervised durable identity outcomes

**What:** Added IdentityOutcomeExecutor around one claimed IdentityExecutor. Verified inner
completion is preserved; explicit rejection/absent target/rejected mapping settles KnownFailure;
eligible no-effect evidence schedules retained retry; exhausted budget/invalid hint/unsupported
horizon settles known no-effect failure without shortened delay. Uncertain/unclassified or
multi-operation causes use the current locked dispatch settlement. Canceled parent/explicit lost
ownership performs no new settlement. Storage false/error stays an error. JobExecutor nil now
explicitly means verified durable CLAIM settlement, including queued retry or terminal failure/
unknown; it never asserts an errored provider effect succeeded.

**Why:** Polling cannot advance safely until the claim has one persisted result. Provider response
facts, current lease authority and actual dispatch history must remain distinct. Outermost
value/pointer response facts win; unary joins are transparent; multiple operation failures cannot
select a later lookup429 as proof a preceding Create had no effect. Decisive evidence uses a
sealed application method and independent validity check, not a public structural Evidence API.

**TDD/review:** Missing implementation RED preceded code. Actual native tests exposed incorrectly
rejecting unary joins (Ory uses errors.Join(nil,cause)); fixed without changing assertions.
Fresh review found value-first search overriding outer pointer uncertainty/rejection (RED0.004s)
and a foreign public carrier granting retry/known failure (RED0.006s). Single ordered sealed
carrier traversal fixes both; final third-cycle review found no substantive issue. Cross-model
skipped in autonomous execution. Application race coverage is95.2% of current statements.

**Native evidence:** Actual two-connection worker pool + LeaseRunner proves delayed success past
original900ms grant,400 refusal with no provider identity,429 durable2s wait then a fresh owner/
one real Create, accepted-create/lookup reply loss becoming unknown with a real provider identity
and no CMS mapping, and cancellation after actual POST admission leaving a marked unresolved
attempt with no invented settlement/reclaim. Provider success objects are real native Ory data.

The cancellation fixture initially waited for Request.Context without draining its POST body.
Actual stack showed the handler blocked there; shutdown stalled and blocked other fixture locks.
Exact owned test process743768 was terminated with SIGQUIT (509.416s failed run). Its native
children had already stopped under their own bounds. Recovered the exact synthetic job and five
owned databases/ten roles; no production/user CMS data. Draining the owned request body restores
disconnect observation and clean shutdown (isolated native pass1.489s).

The first full native regression then exhausted existing5s shared-fixture acquisition before
operations (SessionLocalMapping and API cancellation fixtures). Taskfile/Woodpecker now cap native
test-case scheduling at2, using standard -parallel=2; combined native packages remain -p=1.
This books shared test resources and preserves every operation timeout/assertion and internal
20-connection contention case. It does not change product concurrency or the API workload.
Three failed-acquisition fixture databases/six roles were recovered by exact generated names.

**Verification:** task validate:foundation and task generate:check pass with zero lint issues,
race/source-size/architecture checks and unchanged codegen/migration sources. Full PostgreSQL
integration race passes17.323s. Corrected exact task test:integration:ory -- -race -timeout=2m
passes20.482s; native binary digest/version and task ci:check pass. Private HTTP/session race
regressions pass1.433s/1.036s. Final synthetic data/role/database cleanup is checked separately.
No suppressions, quality thresholds or schema migration sources changed.

**Gate:** Supervised identity outcome component verified locally. Next b4: expired marked-attempt
quarantine without replay, then bounded polling/private role/process and actual kill/restart.
Deactivation reconciliation, owner/bootstrap/invitation/password import, P04+ admin/content/media/
search/AI/import and final full RAM acceptance remain pending. P03.06 API long-SQL/resource remains
a separate carry-forward. Legacy gitlink stays pinned; no Docker lifecycle, push or production.


## 2026-11-02 — P03.03c3b2d2b4 expired marked-attempt quarantine

**What:** Added JobExpiryReconciler, sqlc QuarantineExpiredJob and JobLeaseManager.QuarantineExpired.
One requested-kind expired RUNNING job with its exact open marked head is locked job-first/
head-second; authorizing DB time follows both locks. Matching job/head UNKNOWN6/LEASE_EXPIRED1
finish atomically, clearing job lease while retaining count/history/dispatch. No new attempt,
provider call, migration, SQL function or privilege grant. Adapter requires a valid kind and
exclusively owned idle connection and returns true only after storage commit.

**Why:** A stopped worker's dispatch permission cannot prove the provider did not accept an
effect. Expiry must quarantine uncertainty instead of creating duplicate effects. Fresh renewal,
unmarked/fresh/queued/terminal work and other kinds cannot be settled through this path.

**TDD/verification:** Missing-method RED preceded implementation. Real PostgreSQL proves
independently observed committed matching result/time/class, unchanged count/current owner in
history, no requeue/reclaim or stale completion,20-way single winner, retained earlier reclaimed
attempt, fresh/unmarked/other-kind exclusion, held-job SKIP LOCKED and committed renewal.
Actual head-lock waiting uses a database finish-time lower bound before release; pre-lock
statement_timestamp fails that assertion (RED0.151s). Authored SQL restored in finally and sqlc
regenerated, with no manual generated edits. Correct focused suite passes2.636s. Cancellation
stops the actual blocked backend before its head lock is released, leaving no partial outcome.

Actual native Ory test forwards one Create, loses both accepted and positive lookup replies,
then direct provider lookup proves the identity exists while CMS mapping is absent. Actual
expiry quarantine persists unknown and cannot claim/replay it. Actual restricted API role
receives SQL42501, including with an empty candidate set. Focused native race passes2.729s
PostgreSQL /2.377s Ory. Fresh read-only adversarial review found no issue; cross-model skipped
in autonomous execution. This is component recovery evidence, not process-kill acceptance.

Full task validate:foundation and task generate:check pass. Exact PostgreSQL CI race command
passes20.681s without changing scheduling or timeouts. Exact task test:integration:ory -- -race
-timeout=2m passes24.835s with the already committed two-case fixture scheduling cap. Native
binary digest/version checks pass; all default-all lint, source sizes, architecture and codegen
remain strict. No applied migration or quality-constraint changes. Final synthetic cleanup
is checked after the suite.

**Gate:** Expired marked-attempt quarantine verified locally. Next b5: fair bounded identity
polling, cancellable idle/error waits and no same-claim executor retry, then private worker role/
process wiring and actual kill/restart/shutdown. Deactivation reconciliation, owner/bootstrap/
invitation/password import, admin/content/media/search/AI/import and full mixed RAM acceptance
remain pending; P03.06 API long-SQL/resource remains explicit. Legacy stays pinned. No Docker
lifecycle, production access/deploy or push.


## 2026-11-02 — P03.03c3b2d2b5 bounded identity polling

**What:** Added IdentityPoller, explicit bounded options, JobClaimRunner and mandatory local
JobPollFailureReporter with closed numeric phases. The loop alternates provision9/deactivate10,
quarantines one expired marked head before each claim, then waits for one supervised claim to
join. Idle/error delays are cancellable; failures rotate kind after backoff and never directly
rerun the same lease. Each storage call and claim has an independent deadline. Run is exclusive
and restartable after join. Constructor starts no goroutines and has no implicit defaults.

**Why:** Durable accepted commands require a bounded scheduler that composes the proven claim/
lease/outcome/retry/quarantine primitives fairly. A creation backlog must not starve disablement,
and storage/provider errors must remain visible without busy-spinning or inventing completion.
Runner nil retains its durable CLAIM-settlement meaning; it never asserts provider success.
Private executable configuration, least-privilege role and real process recovery remain separate.

**TDD/internal concurrency:** Missing types/methods RED preceded implementation. Synctest proves
rotation, idle/error deadlines, per-storage/claim bounds, parent stop/cleanup join, malformed
claim refusal and exclusive Run/restart. Race detection exposed unsynchronized fixture reads;
synchronized copied snapshots and atomic cleanup flags fix observation without reducing runtime
concurrency or assertions. Application race coverage is95.9% of current statements. A disposable
compile overlay shortening40ms error wait to10ms idle wait causes4 runs instead of1
(RED0.004s); overlay removed in finally and repository source unchanged.

**Actual I/O:** Real PostgreSQL/Ory/two-connection supervision proves queued command arrival after
a real empty claim returns, durable429/Retry-After2 then one accepted Create, lost accepted/
lookup replies quarantined after actual expiry without replay, and real serial first-provision/
deactivation/second-provision attempt times. A real table lock produces storage timeout,
a local failure report, stopped idle backend while the lock remains and successful work after
backoff/unlock. Its first observer was inside the lock transaction and saw cached statistics;
an independent connection preserves the idle-before-unlock assertion and passes3.237s.
No provider success objects or SQL completion are mocked.

The idle-arrival proof was tightened from pg_stat_activity text/state (which might only observe
statement preparation) to a non-substituting decorator signaling only after actual JobClaimer
returns nil error/no work. It delegates every real lease/result unchanged. Final focused native
polling race passes6.313s; this is actual I/O, separate from synctest scheduling.

**Review/checkpoint:** Fresh read-only adversarial static/unit review found no defect, including
the tightened observation helper. The review's independent native attempt was safely rejected
for absent explicit local database URL; this session supplies the actual native I/O evidence.
Cross-model skipped in autonomous execution. Full task validate:foundation and task generate:check
pass; exact PostgreSQL CI race passes19.066s and full task test:integration:ory -- -race -timeout=2m
passes26.087s. Foundation passes again after the evidence-only tightening; all changed polling
cases pass6.313s. Default-all lint/source-size/architecture/race and codegen remain strict.
No dependency, migration, generated artifact, schema version, public API wiring or quality
threshold changed. Synthetic cleanup is checked after all suites.

**Gate:** Bounded in-process identity polling verified locally. Next b6a least-privilege worker
role, then private executable/config/reporting, actual kill/restart/shutdown and worker resource
report. Deactivation reconciliation, owner/bootstrap/invitation/password import, admin/content/
media/search/AI/import and full mixed RAM acceptance remain pending; P03.06 API long-SQL/resource
remains explicit. Legacy stays pinned. No Docker lifecycle, production access/deploy or push.


## 2026-11-02 — P03.03c3b2d2b6a private worker object grants

**What:** Added reviewed db/roles/identity-worker.sql and scoped instructions/operator runbook.
A fresh non-administrative login receives explicit job/attempt column DML, new-mapping INSERT
plus SELECT(id), four Atlas readiness columns and execution of the three exact private invoker
functions. No PUBLIC/default/schema-wide object grants, ownership changes or grant options.
Every native polling fixture now authenticates as its actual ephemeral restricted worker role.

**Why:** Private runtime work must not need the schema/migrator principal. Preserve existing
SECURITY INVOKER semantics: the worker is trusted to validate commands/provider proof and insert
new CMS mappings; required table-column authority remains explicit. Existing user changes,
envelope insertion/deletion, command mutation and unrelated PII/data reads remain unavailable.
The additive template targets a fresh dedicated role; credentials, database CONNECT policy and
production application are separate operator steps, never startup actions.

**Sources/trust:** Checked PostgreSQL18 INSERT/GRANT documentation for column privileges and
RETURNING SELECT requirements (linked in runbook). Reviewed operator identifier input, private
worker/API/credential-database separation and immutable-data abuse cases using the security
skill/checklist. Templates use quoted psql identifier substitution; owned local fixtures replace
only that identifier with pgx.Identifier.Sanitize under a rollback-safe grant transaction.
Passwords are generated in memory by existing owned role fixtures and never logged or committed.

**TDD/security evidence:** Initial actual worker without grants cannot claim (RED0.487s).
Correct grants prove native schema readiness, claim/read/heartbeat/dispatch/mapping; all polling
arrival/retry/quarantine/fairness/SQL recovery cases now use this role. Dedicated known and
uncertain native failures exercise the exact private failure function. Closed-attempt mutation
still fails23514 even though outcome UPDATE is an allowed capability. Nineteen actual probes
require42501 for unrelated DML/PII/catalog/persistent DDL/role elevation and owner assumption.
Role flags and no memberships are verified; actual Ory credential-database connection is denied.

WHERE false probes safely avoid row writes while testing real ACL planning. Temporarily adding
UPDATE(payload) only for newly owned fixture roles makes the immutable-command denial fail
with no error (RED0.050s). Exact template restored in finally; fixture grants/roles are removed.
Correct focused restricted-role/polling suite passes7.417s. Fresh read-only adversarial review
found no actionable gap within the fresh-role/invoker trust contract; cross-model skipped in
autonomous execution. No elevated or production role was changed.

**Checkpoint:** task validate:foundation and task generate:check pass. Full PostgreSQL CI race
passes19.471s; full native Ory Task passes27.526s with actual restricted polling. Native binary
digest/version, default-all lint, source sizes/architecture/race and generated drift pass.
No schema migration/source function, public API wiring, dependency or quality threshold changed.
Final synthetic records/databases/roles are checked separately.

**Gate:** Fresh-role grant definition and real least-required workflow/denial acceptance verified
locally. Next b6b1 private configuration/startup role validation, then executable/reporting and
actual kill/restart/shutdown plus worker resource report. Owner/bootstrap/invitation/password
import, deactivation reconciliation, admin/content/media/search/AI/import and full mixed RAM
acceptance remain pending; API long-SQL/resource remains P03.06. Legacy stays pinned. No Docker
lifecycle, production access/provisioning/deploy or push.


## 2026-11-03 — P03.03c3b2d2b6b1 private configuration and startup authority

**What:** Added LoadWorker with a disjoint strict CMS key set, explicit private URI/file credentials,
canonical private Ory origin and bounded whole-millisecond lease/wait/operation durations.
Extracted the existing env parser with an explicit allowed-key predicate; API keys stay unchanged.
Added sqlc-authored read-only schema006/effective capability validation and made native polling
fixtures pass it before any claim/provider work. Configuration/secret/provider diagnostics stay
redacted; no fallback to API/migrator variables, role creation, migration or grant repair.

**Why:** A private executable must refuse accidental administrative/API credentials and capability
drift before effects. Required columns/functions and no grant options match the existing invoker
trust model. Backend authenticated identity is checked in addition to effective/session identity:
actual SET ROLE/SESSION AUTHORIZATION regressions failed before that guard (RED0.120s).
Queries qualify catalog references; ordinary catalog and database CONNECT/TEMP policy are outside
this service capability check. Time defaults/bounds and sources are documented in the role runbook.
The owner's narrow ignored panic-argument approval is already recorded as Q-003; no expansion.

**TDD/review:** Config malformed/private key/source/duration/redaction tests pass with100% statement
coverage under race. Actual restricted-role success, owner/API/identity-switch refusal, extra
payload/email/grant-option access, missing mapping/function grants and owned schema refusal pass.
Independent adversarial review found executable SECURITY DEFINER authority bypass; real newly
owned fixture reproduces readiness returning nil (RED0.054s). Added rejection for executable
definer user routines; regression/startup suite passes1.317s. Fresh re-review finds no further
material violation. Cross-model skipped: autonomous context; no external CLI invoked.
Concurrent GRANT initially failed PostgreSQL catalog tuple update; existing catalog advisory lock
now serializes that fixture mutation. Assertions/operation timeouts are unchanged.

**Checkpoint:** task validate:foundation, task generate:check and task build:api pass.
Full actual PostgreSQL integration race passes19.358s; native Ory Task race passes25.792s.
No applied migration, private grant artifact, dependency, public GraphQL/API wiring or quality
threshold changed. Generated SQL is regenerated, never edited. Fixture residue checked separately.

**Gate:** Private config/read-only startup checks verified locally. Next b6b2 actual executable,
typed local reporting and signal/join composition; then actual kill/restart/shutdown/resource
acceptance. Owner/bootstrap/invitation/password import, deactivation reconciliation, admin/content/
media/search/AI/import, P03.06 long-SQL/resource and final mixed16MiB acceptance remain pending.
Legacy stays pinned. No production access/provisioning/deploy, Docker lifecycle or push.


## 2026-11-03 — P03.03c3b2d2b6b2 private identity executable

**What:** Added cmd/cms-worker and scoped worker composition instructions. Explicit private config
opens a two-connection worker pool and checks schema/effective authority on both acquired idle
connections under the shared startup deadline. Only then compose private Ory directory, typed
executor/outcome policy, lease supervision and fair polling. SIGTERM/interrupt cancels the parent;
the coordinator joins polling/claim work before connection/pool/provider cleanup. No public
listener, startup grants, migrations or provider/API coupling were introduced.

Added fixed atomic telemetry for six identity kind/phase combinations. ReportFailure ignores
private causes and performs no I/O, blocking lock or per-event allocation. The coordinator emits
numeric aggregates once per second and on join. Process output remains ordinary synchronous
stderr with an operator-drained sink; the polling reporter itself never waits for that sink.
Connection acquisition errors redact diagnostics while preserving wrapped classification.

**Why:** The verified in-process identity pipeline needs an executable private lifecycle before
actual process crash/restart acceptance. Keep domain decisions in existing application/core ports.
Bounded aggregate observations reveal persistent polling failures without retaining emails,
payloads, provider bodies or arbitrary error strings. Task and Woodpecker native suites build the
production-linked worker explicitly before execution. No new container/service/image is needed.

**TDD/runtime:** Undefined JobFailures and absent actual worker binary fail first. Counter tests
prove redaction, empty second flush, unsupported classifications and2000 concurrent increments.
The production worker performs actual native provision and deactivate under the restricted SQL
role. Owner/API/malformed DB/origin refuse with nonzero exit and no ready event; owner refusal
also proves zero provider requests. Normal SIGTERM exits0 and PostgreSQL observes zero remaining
role connections. Active blocked Create SIGTERM exits0, retains the running marked attempt with
no invented terminal result, and real Ory lookup proves no identity was created.

Compile-overlay negative control replaces only private authority checks with generic schema
readiness in the temporary binary. Owner refusal fails as intended (RED5.032s); original source
is untouched, correct production worker is rebuilt in finally, overlay deleted and focused actual
process race passes1.639s including deactivation. This proves the process test detects missing
authority wiring rather than accepting startup shape alone. Owned fixture cleanup remains exact.

**Review/sources:** Fresh read-only adversarial review finds no material defect, including active
signal ownership and reporter lifetime. Cross-model skipped: autonomous execution; no external
CLI invoked. Installed Go1.27.3 docs for signal.NotifyContext and atomic.Uint64.Swap confirm
signal-context cancellation/unregistration and atomic counter reset. No new dependency or
quality suppression/exception was required; remaining strict lint findings were fixed in code.

**Checkpoint:** Final task validate:foundation and task generate:check pass, including strict
default-all lint, source sizes, architecture/public-API adapter graph, TS/Biome, unit/race and
build. Full actual PostgreSQL race passes19.127s and native Ory race passes27.237s; final added
deactivation scenario passes in focused process1.639s and final foundation is rerun.
Telemetry package statement coverage is reported56.2%: new reporter paths are exercised; the
older CaptureMemory routine remains outside these unit tests. This is not a claim of completed
repository-wide coverage or final product acceptance. Automated coverage gates remain tracked
by CONSTRAINTS.md; actual process tests execute a separate compiled binary.
Woodpecker configuration parses locally; no remote CI result is inferred.

**Gate:** Private identity executable, startup refusal and idle/active-I/O SIGTERM verified locally.
Next c3c actual SIGKILL/restart before/after dispatch and separate worker resource report. Owner/
bootstrap/invitation/password import, deactivation reconciliation, P03.06 API long-SQL/resource,
admin/content/media/search/AI/import and complete mixed16MiB API acceptance remain pending.
No schema/grant change, Docker lifecycle, production access/deploy, push or legacy modification.


## 2026-11-03 — P03.03c3c1 actual worker SIGKILL/restart

**What:** Added real crash-boundary proxy and native production-worker restart tests. The fixture
accepts explicit duration settings; tests use900ms lease and actual database expiry. Unix process
Kill is followed by Wait completion and an asserted SIGKILL wait status, never a canceled function
as a substitute. Both restarted workers also complete ordinary SIGTERM cleanup.

**Why:** Durable identity behavior must survive losing the entire worker after committed claim
and before/after provider dispatch. Before dispatch a blocked initial lookup leaves an unmarked
attempt; after actual accepted Create a withheld201 response leaves persisted dispatch ambiguity.
Fresh processes must reclaim the former while quarantining the latter without replay or mapping.

**Runtime proof:** Unmarked expired attempt1 closes FAILED/LEASE_EXPIRED with no dispatch and
exact close/new-start time; new attempt2 owner differs. A second lookup gate keeps that reclaimed
attempt active while prior lease heartbeat/dispatch/success probes refuse and current ownership/
open head remain fresh before/after. Release performs one native Create, one CMS mapping and
verified success. After accepted Create SIGKILL, independent Ory lookup proves the effect exists;
restart commits OUTCOME_UNKNOWN/LEASE_EXPIRED on the same attempt with matching job/head time,
no second Create/claim and no invented CMS mapping. Stored history is retained, not overwritten.

**TDD/review:** Missing fixture helpers fail compilation first. Actual native crash suite initially
passes4.030s. Fresh adversarial review finds terminal-only stale probes insufficient: terminal
state could mask a broken ownership fence. Classified actionable, added active second-claim gate
and bracketing SQL assertions; correct race suite passes3.591s. Re-review finds no remaining
material issue. Cross-model skipped: autonomous execution; no external CLI invoked.
Installed Go1.27.3 Process.Kill documentation confirms Kill alone does not wait; tests explicitly
reap and inspect the Unix signal result.

Compile-overlay negative control disables only the quarantine adapter in a temporary binary.
Actual after-Create restart then fails to reach unknown (RED5.48s), proving the test requires real
recovery. Correct binary is restored in finally, overlay removed, repository production source
unchanged. Expected fatal test cancellation also closed its fixture admin connection and exposed
secondary cleanup failures; exact remaining owned Ory fixture database/two roles were inspected
and dropped explicitly. Correct positive suites clean normally; final residue is checked below.
No timeout/assertion was weakened and no shared/production role or data was touched.

**Checkpoint:** Final task validate:foundation and task generate:check pass. Full actual native
Ory race suite passes30.286s including new crashes. PostgreSQL production queries/schema are
unchanged; earlier full PostgreSQL19.127s evidence remains applicable, with fresh real SQL fences/
history exercised by crash tests. Default-all lint, source sizes, architecture, unit/race, TS and
generation gates stay intact. No migration, grant, dependency, runtime policy or quality exception
changed. Native worker binary was rebuilt from correct source before final verification.

**Gate:** Actual pre/post-dispatch SIGKILL/restart and shutdown verified locally. c3c remains in
progress: c3c2 separate worker VmHWM/heap/goroutine report is next. P03.06 long-SQL/resource,
deactivation reconciliation/bootstrap/invitation/password import, admin/content/media/search/
AI/import and complete mixed16MiB API acceptance remain pending. Legacy stays pinned; no Docker
lifecycle, production access/deploy or push. This is crash evidence, not full CMS completion.


## 2026-11-03 — P03.03c3c2 separate identity worker resources

**What:** Added private SIGUSR1 worker.memory observations using the existing aggregate runtime
snapshot. The bounded signal observer starts before readiness; shutdown unregisters/cancels/joins.
Added actual owned-PID Linux memory sampling, an explicit production-default process env factory,
resource-tagged60-job workload, Task reproduction and checked-in raw/narrative resource reports.
No HTTP profiling endpoint, runtime tuning or forced GC was added; API process code is untouched.

**Why:** The private worker needs separate measured resource evidence after real crash acceptance.
Provider/PostgreSQL/test-driver memory must not be attributed to its PID or hidden in API totals.
Twenty provision/deactivate/known-failure rounds prove actual mappings, independent Ory inactive
state and absent-target404, and matching SQL known job/head failure2 before counting outcomes.
Kernel VmHWM retains intervening peaks; five Go heap/goroutine samples are point observations.

**TDD/review:** Without a registered signal observer, actual memory acceptance fails (RED5.083s).
After implementation it passes1.088s. Resource Task initially fails YAML parse before execution;
exact insertion is repaired with literal callback replacement, preserving previous tasks.
Fresh review finds no material observer/measurement defect and suggests independently reading
Ory inactive state; added that verification plus exact known-failure persistence/absence checks.
Final read-only re-review finds no material gap. Cross-model skipped: autonomous execution.

Full suite initially exposes isolation failure: the new signal-only test starts a real polling
worker without the existing shared data fixture lock, allowing it to consume another case's job.
SQL recovery wait fails rather than reaching expected success. Corrected the new test to own the
same Ory/data-lock boundary as every other working process case; no timeout/assertion changed.
The actual interfering pair passes race x3 in7.687s; final complete native race passes30.356s.
Final foundation/codegen also pass. This addresses a genuine fixture defect, not a weakened gate.

**Measured result:** Final resource Task passes26.595s. Workload elapsed26.001s;20 provision,
20 deactivate,20 known failure; no unexpected polling error events. Owned worker baseline RSS/
VmHWM11395072 bytes; final16453632 bytes (15.69140625MiB). Final heap1579472/in-use2924544 bytes,
six baseline/final sampled goroutines, one GC/256001ns total pause. Default GOMAXPROCS15/GOGC100;
memory limit unset. SHA256 and all five samples are preserved in p03-worker-resource.json.
An earlier probe observed16297984 bytes; the kept final report includes stronger independent
provider checks and exact known-failure assertions. No repository RAM limit was changed.

**Checkpoint:** task test:load:worker, final task validate:foundation, task generate:check and
full native Ory race pass. Default-all lint includes integration/resource sources and all source
size/architecture/TS/unit/race/build gates remain strict. PostgreSQL schema/queries/grants and
public API graph are unchanged; native resource/regression suites exercise actual SQL/role state.
No manual generated-code edit, new dependency, quality exception or image/container operation.
Owned records/database/role residue is checked separately after all native processes stop.

**Gate:** c3c identity-process crash/shutdown and separate identity resource report verified locally.
This is neither long-run leak proof nor media/AI/social worker acceptance; future kinds extend
their own measurements. Full API16MiB complete workload remains mandatory. Next P03.04 approved
owner provisioning/immediate local disablement and durable private follow-up, retaining bootstrap/
invitation/deactivation reconciliation; then password migration proof and P03.06 API resource/
long-SQL gate. All admin/content/media/search/AI/import/final delivery requirements remain active.
Legacy stays pinned; no production access/provisioning/deploy, Docker lifecycle or push.


## 2026-11-03 — P03.04a1 canonical provision command body

**What:** Added identity.ProvisionRequest with supported nonzero client UUID, existing canonical
email normalization and closed role validation. Versioned SHA256 fingerprints cover normalized
mailbox/role, not the separate scoped command key. Zero values cannot fingerprint and both
normal/Go-syntax formatting redact the command body. Added atomic P03.04a/b/c/d execution tasks
and clarified actor/operation/client-key versus globally unique accepted provider job identity.

**Why:** Same normalized request must compare identically, while changed email/role conflicts.
Accepted specification keys idempotency by actor+operation+UUID, so directly reusing a client UUID
as a global Ory external ID would alias requests by different owners. Planned acceptance uses
the persisted globally unique job UUID as stable provider command identity, retaining retries.
No worker input or result fence changes are needed. Request normalization alone does not
implement command authorization, SQL persistence or GraphQL mutation.

**Sources/decisions:** Re-read accepted api-auth, data-model idempotency/audit and ADR-0003.
Read pinned legacy src/payload/collections/Users/index.ts and its Git history: authenticated users
hold old collection CRUD; a283fda only changes cookie-origin fallback, not that ACL. Owner-only
identity management comes from approved ADR/specs, not a guessed legacy role system.
Missing last-active-owner safety policy is asked through the owner question; no answer is inferred.
Independent provision work proceeds; dependent disable/role-change behavior remains unimplemented.

**TDD:** Missing NewProvisionRequest/value type first fails compilation. Node crypto independently
computes the fixed framing digest; Go tests prove exact vector, normalization equivalence,
role/mailbox distinction, scoped-key independence, invalid UUID/mailbox/roles, zero fingerprint
refusal and redaction. Identity core race statement coverage100%; strict lint initially reports
signed-role-to-byte overflow, corrected with explicit local closed-range guard rather than
suppression. No quality bar or existing test was weakened.

**Review/checkpoint:** Fresh read-only adversarial review finds no actionable defect in the
request/frame or documented identity boundary. Cross-model skipped: autonomous execution;
no external CLI invoked. task validate:foundation and task generate:check pass, including full
unit/race, actual core/API dependency graph, source sizes, default-all lint, TS/Biome and builds.
No schema/adapter/transport/runtime/dependency changes; existing provider/SQL native evidence is
not misrepresented as validation of the still-unimplemented acceptance transaction.

**Gate:** Canonical request component verified; P03.04a remains in progress. Next a2 application
authorization plus transaction-local fresh OWNER policy, then b actual atomic idempotency/job/
audit storage and c protected GraphQL/native workflow. Preserve last-owner question, immediate
disablement/reconciliation, bootstrap/invitation, password proof, API resources and every later
admin/content/media/search/AI/import/full-mix requirement. Legacy stays pinned; no Docker
lifecycle, production access/deploy or push.


## 2026-11-03 — P03.04a2 transaction-local provisioning authority policy

**What:** Added application Provisioning and narrow local transaction ports. Bounded context,
canonical input, ManageUsers and trusted principal/audit validation precede transaction work.
Inside the callback, the application requests the exact actor lock and independently requires
matching local ID, active state and current OWNER capability before accepting the command.
Job UUIDv7 validation occurs before callback success; no receipt escapes a failed transaction.
No private provider adapter, database library or GraphQL type enters the application boundary.

**Why:** Request-scope authentication may be stale after concurrent local disablement/demotion.
An accepted owner action must serialize against that actor's authority change through commit.
The application owns this decision; storage must supply the real row lock and atomic scoped
idempotency/job/audit acceptance in b. Ports explicitly forbid provider I/O inside the transaction.
Commit failures can be indeterminate after lost acknowledgment; only same-key replay recovers
durable state. No claim is made that a failed commit always rolled back.

**TDD:** Missing types/constructor first fail compilation. OWNER success and EDITOR/anonymous
refusal precede transaction work; missing/inactive/demoted/different current actor blocks writes.
Cancellation before transaction, after lock and after local writes prevents acceptance/commit
in the policy fixture. Invalid/zero inputs, nil/unbounded config, invalid receipt and storage
begin/lock/accept/commit failures fail closed. Business errors keep expected classes and unknown
diagnostics are redacted with internal cause chains retained. A conflict initially lost its
joined cause (RED0.007s); wrapper fixed. Refactoring initially classified malformed request as
an outage (RED0.005s); typed validation classification restored without weakening tests.

**Review/source:** Fresh read-only review finds requested lock ID was ignored by the fixture.
Record/assert the exact authenticated actor; compile-overlay zero-ID mutation now fails the
success test (RED0.005s). Production source remains unchanged by overlay and temp files are removed.
Re-review finds no remaining actionable issue. Cross-model skipped: autonomous context.
Installed pgx Tx.Commit docs were checked; callback/commit ownership is documented without an
unsupported rollback guarantee after network acknowledgment loss. Existing legacy/spec evidence
is retained from a1. Pending last-active-owner question affects disablement, not this provision path.

**Checkpoint:** task validate:foundation and task generate:check pass. Full application race
coverage95.4%, identity core100%; strict default-all lint/source limits/core/API graph, TS/Biome,
unit/race/build and codegen remain intact. Complexity diagnostics were fixed with named context/
principal/current-owner validation helpers, not exclusions. An inactive fixture constant is shared
with existing viewer tests; assertions and runtime behavior are unchanged. No schema, adapter,
provider, API wiring, dependency or quality threshold change occurred.

**Gate:** Application authority/transaction policy verified through ports only. P03.04 command
acceptance remains incomplete until b real PostgreSQL idempotency/audit/job and transaction races,
then c protected GraphQL/native worker workflow. Preserve disablement/reconciliation, last-owner
question, bootstrap/invitation/password import, API resources and all later CMS requirements.
Legacy stays pinned. No Docker lifecycle, production access/deploy or push.


## 2026-11-03 — owner decision: protect the last active OWNER

**What:** Owner explicitly answered "Так, захистити останнього OWNER". Recorded the prohibition
on disabling/demoting the last active CMS OWNER in ADR-0003 and the auth specification.

**Why:** Prevent lockout and concurrent commands each relying on the other owner. Require another
persisted active OWNER and atomic serialized count/change; a pending provisioning job is not one.

**Gate:** Documentation-only accepted requirement. P03.04d implementation/real concurrency proof
remains pending; current provision/schema work continues independently. No last-owner guard is
claimed implemented by this decision. Bootstrap/import and production gates are unchanged.


## 2026-11-03 — P03.04b1 strict acceptance ledger and audit schema

**What:** Added forward migrations20261103000100 and20261103000200, latest compiled schema
version and Atlas checksums. Typed idempotency keys use actor/operation/client UUID,32-byte hash,
closed transaction states and one unique job receipt. Strict append-only audit links the same
command/target, numeric requested role and bounded trusted request ID. Deferred completion checks
bind actor, private job/provider UUID, canonical body SHA256 and matching audit/time; incomplete
or mismatched bundles cannot commit. Completed/audit history rejects update/delete/truncate.

**Why:** An accepted local command needs a durable stable receipt, traceable actor and immutable
intent before private effects. Client UUID scope is separate from the global job/provider UUID.
IN_PROGRESS exists only inside the transaction; COMPLETED means local acceptance, not provider
success. Runtime authorization stays application-owned. Other operations/targets require forward
typed schema extensions, not unbounded result JSON or generic operation strings.

**TDD/actual SQL:** Missing table42P01 fails first (RED0.030s). Real PostgreSQL validates Go/SQL
fingerprint and job/audit linkage for both requested OWNER/EDITOR roles. Pending/missing audit/
wrong hash/provider ID/creator/audit-role cases reject. UUID/hash/state/request/time/JSON bounds,
string/decimal/extra PII metadata and immutable history probes pass. A newly created isolated CMS
database is migrated by actual Atlas, commits the complete bundle and a second connection sees it.
An incomplete real commit fails23514 and leaves no tentative job. Isolated DB deletion cleans
committed immutable history without disabling guards; fixture instructions preserve this workflow.

**Review/fix:** Fresh review finds legacy payload regex accepts a..b@example.test although the
core cannot construct it. Actual valid-shape/raw-SHA bundle wrongly succeeds (RED0.023s).
Applied migration20261103000100 is preserved; separate forward20261103000200 adds mailbox grammar
based on pinned Go1.27.3 consumeAtom/consumeAddrSpec/consumeDomainLiteral/isAtext. SQL/Go oracle
covers279 ASCII-insertion/Unicode/IP-literal cases within existing stored-job bounds. Both the
invalid bundle and corpus pass; re-review finds no actionable issue. Cross-model skipped:
autonomous execution; no external CLI invoked.

**Sources:** PostgreSQL18 built-in SHA256 and deferred/forced constraint triggers were verified
against official docs (linked in provision-acceptance runbook) and actual SQL. Installed Go parser
source was read for dot atoms, disallowed specials and IP-literal semantics; no guessed restrictive
ASCII-only email policy was introduced. This is schema consistency, not a replacement for core
input validation or an API-role authorization proof.

**Checkpoint:** Atlas CE replay/apply and pinned sqlc generation pass without diagnostics.
Foundation/drift and rebuilt API pass. Full PostgreSQL race19.715s and native Ory31.761s pass.
Final both-role/schema focus1.275s plus final foundation/drift pass after added role coverage.
No existing applied migration source, runtime grants, private worker/query policy, dependency or
quality threshold is changed. New schema is locally applied only. Remaining temporary rows/
databases/roles are checked separately before commit.

**Gate:** b1 strict persistence schema and actual complete/failed commits verified locally. b2
must implement real pgx/sqlc ProvisionStore/LockActor, runtime grants and service replay/conflict/
contention/cancellation/ack-loss acceptance. Then c GraphQL/native worker flow. Owner's last-active-
OWNER protection is now approved in ADR-0003 (70b036e); actual disable/demotion serialization
remains d. Preserve bootstrap/invitation/password import, API resources and all later full CMS
requirements. Legacy stays pinned; no Docker lifecycle, production access/deploy or push.

## 2026-11-03 — P03.04b2a application-generated UUIDv7

**What:** Add standard-library-only identifier.NewV7 with an explicit supplied clock instant,
48-bit Unix-millisecond bounds, RFC version/variant and 74 cryptographically random bits. There
is no mutable generator state, counter or provider/database dependency. Existing parsing stays
unchanged. Canonical storage ordering continues to use explicit timestamps and ID ties.

**Why:** Durable acceptance needs separate application-generated job and audit IDs; actor-scoped
client command IDs cannot supply global provider identity. Explicit time makes clock behavior
testable. Full instant validation precedes UnixMilli because distant instants can wrap into an
apparently valid integer. A same-millisecond monotonic guarantee is unnecessary for the approved
ordering contract; concurrent calls use independent OS-backed entropy.

**Sources:** [RFC9562 section5.7](https://www.rfc-editor.org/rfc/rfc9562.html#section-5.7) and its
appendixA.6 timestamp vector define the layout. Installed Go1.27.3 crypto/rand.Read documentation
confirms full OS-backed random fill and fatal entropy failure; the required returned error is
still handled. No third-party UUID dependency, fallback entropy or new lint exception.

**TDD/verification:** Missing NewV7 compilation is RED before implementation. RFC timestamp bytes,
epoch/maximum milliseconds, submillisecond truncation, timezone invariance, parse round trip,
negative/out-of-range/extreme instants and 512 concurrent same-millisecond IDs pass. Both positive
and negative UnixMilli wrap-to-zero instants reject. An isolated Go overlay removing the full
instant guard fails the actual assertion (RED0.001s); original source stays unchanged and owned
temporary files are removed. Focused race1.011s, identifier coverage95.0%, full foundation and
generation drift pass. Fresh read-only review reports no actionable issue. Cross-model skipped:
autonomous execution; no external CLI invoked.

**Gate:** This verifies the ID-generation dependency only. Real pgx/sqlc provisioning transactions,
restricted API grants, replay/conflict/rollback/contention and commit-acknowledgment handling remain
P03.04b2; GraphQL/worker acceptance remains c and last-owner-safe disable/demotion remains d.
No schema migration, container lifecycle, production action or push. All later CMS scope stays
required.

## 2026-11-03 — P03.04b2b real provisioning acceptance adapter

**What:** Implement application.ProvisionStore with the bounded API pgx pool and an explicit
READ COMMITTED read/write transaction. Authored sqlc queries lock/map the exact actor, read scoped
receipts, insert the canonical key/job/audit and complete the receipt. Production IDs use the
application UUIDv7 generator; payload.commandId equals the independent job ID, not the client key.
Callback/SQL/cancellation failures roll back with a fresh one-second cleanup context. Commit
errors never return success or assert rollback; network acknowledgment-loss proof remains b2d.

**Why:** Unit policy and schema integrity alone cannot prove real command atomicity or replay.
Holding the current actor row lock through commit makes cached request authority insufficient
after a concurrent disable/demotion. READ COMMITTED explicitly rechecks the row after waiting.
Same-key normalized-body replay returns the existing job without a second audit; changed body
conflicts. Only jobs_active_semantic23505 is mapped to the expected command conflict for another
active provision of that mailbox; unrelated SQL failures stay unavailable and redacted.

**Sources:** Installed pinned pgx Pool.BeginTx/Tx documentation confirms begin context does not
auto-rollback transactions, Commit may fail indeterminately, and Rollback after commit safely
returns ErrTxClosed. Explicit finalization and bounded independent cleanup follow that contract.
No provider/network call occurs in the transaction beyond local PostgreSQL; Ory Admin is absent
from the new storage dependency graph. No new dependency, schema migration or lint exception.

**TDD/actual SQL:** Missing ProvisionStore/NewProvisionStore fails compilation before production
implementation. Atlas migrates each new owned isolated CMS database. Real application authorization
uses the SQL user reader and a fixture supplying verified session facts; this is SQL acceptance,
not a native session-protocol claim. Requested OWNER/EDITOR bundles commit and a separate connection
verifies hash, actor, payload, job state, typed audit and receipt. Equivalent normalized replay is
stable; changed mailbox/role and a different command for the active mailbox conflict, retaining
one bundle. Two owners reuse one client UUID for distinct bodies and get independent stable jobs.
Callback failure, post-write cancellation and actual audit check23514 remove all tentative records;
private SQL causes stay errors.As-visible while formatted failures redact mailbox/key/request data.

**Concurrency/review:** Twenty simultaneous same-key service calls commit exactly one bundle.
pg_stat_activity proves actual FOR UPDATE waits behind a separate authority writer: after its
commit, inactive/demoted owners are forbidden despite cached OWNER authentication. Cancellation
while waiting returns no receipt; same-key retry after lock release succeeds. An isolated Go
overlay removes only the lock clause in a temporary generated-query copy: both lock-wait assertions
fail RED2.221s. Tracked authored/generated files remain unchanged by the probe and its directory is
removed. Fresh read-only review finds no actionable issue. Cross-model skipped: autonomous mode.

**Verification:** Focused store race1.293s, default-all lint, full foundation and generation drift
pass. Full PostgreSQL race19.906s and native Ory race31.634s pass. Existing migration/schema version
and legacy gitlink stay unchanged. Committed immutable fixtures are cleaned by dropping only their
owned databases; cleanup counts are checked before commit.

**Gate:** b2b local adapter acceptance verified. b2c must add/verify exact restricted API runtime
grants without worker/function privileges; b2d must prove real pre/post-commit acknowledgment-loss
and same-key recovery. Parent b2 remains open until those pass. Next c wires actual owner GraphQL
and native worker completion; d implements approved last-active-owner-safe disable/demotion.
Password import, bootstrap/invitation, API resources and all later CMS scope remain required.
No Docker lifecycle, production action or push.

## 2026-11-03 — P03.04b2c restricted API acceptance role

**What:** Add exact api.sql object-grant template, generated read-only effective-role query and
APIReadiness. Actual fresh LOGIN can execute the real application/pgx/sqlc provision acceptance/
replay and locale read. Only updated_at UPDATE permits actor FOR UPDATE; active/user_role stay
denied until their separately implemented last-owner-safe commands. Job/key/audit typed inserts
are allowed; worker transitions/functions, immutable-envelope/history changes and persistent
DDL remain denied. Startup wiring is explicitly P03.04c, not claimed by this standalone probe.

**Why/source:** PostgreSQL18 SELECT documentation requires UPDATE on at least one selected-table
column for row locking; actual generated query fails42501 after metadata grant removal. Applied
deferred invoker checks need linked full records and retained-attempt metadata. Real commit first
fails42501 for job_attempts; final template grants only job_id/attempt_number/finished_at/outcome.
Provider/dispatch/lease fields and all attempt writes remain denied. No applied migration or
invoker-security function is changed; no privilege escalation helper is introduced.

**TDD:** Missing NewAPIReadiness fails compilation before implementation. Restricted-login
commit catches missing invoker trigger reads, rather than stopping at catalog readiness.
Thirty-one actual SQL denial probes require42501; private STRICT function tests use non-null
arguments because NULL calls were optimized into harmless NULL without EXECUTE checks. Twenty
readiness drift cases cover missing/excess grants, flags, membership/ownership, grant options,
private/SECURITY DEFINER functions, sequences and unrelated table reads. Dropping required
updated_at initially yields nil readiness (RED in the0.632s run); explicit expected-column
existence now refuses. Administrative SET ROLE/SET SESSION AUTHORIZATION also refuse.

**Review/boundary:** Fresh read-only review has no actionable issue under the permanent-object
contract. Initial review wording said no DDL too broadly; clarified it to no persistent DDL.
Database PUBLIC CONNECT/TEMPORARY defaults remain separate operator policy, matching existing
worker role guidance. An actual owned TEMP table remains compatible with readiness, explicitly
testing that limit. No shared PUBLIC revoke or external deployment action is implied.
Cross-model skipped: autonomous execution; no external CLI invoked.

**Verification:** Focused role race1.677s, full foundation/drift, full PostgreSQL20.212s and
native Ory29.372s pass. After making fixture template application an explicitly owned transaction,
focused role race1.605s and final foundation/drift pass. Native regression covers existing native
flows; it does not claim new runtime-probe wiring or a new GraphQL/provider round trip.
Each role is created before its owned Atlas-migrated DB so cleanup drops the DB/grants before
the role; immutable rows need no deletion/trigger bypass. Cleanup is checked before commit.

**Gate:** b2c template/probe and actual restricted-login acceptance verified locally. b2d real
transport pre/post-commit acknowledgment-loss proof is next. Then c wires the owner mutation,
API startup probe and actual native worker completion. Last-active-OWNER-safe disable/demotion
remains d; bootstrap/invitation/password import, API memory and all later CMS scope stay required.
No production role/grant/migration/write enablement, Docker lifecycle or push.

## 2026-11-06 — P03.04b2d PostgreSQL commit transport loss

**What.** Add real TCP integration tests under the restricted API login. Cut before sending
COMMIT or after the server sends COMMIT and idle, then inspect the bundle independently and
retry the same key. The pass-through case confirms that the connection fixture can deliver
a successful receipt. The fault socket and plaintext connection belong to the owned local
test fixture.

**Why.** A failed client acknowledgment has two possible outcomes. The application must
withhold the receipt until it confirms commit. A retry with the original key recovers work
that the server accepted and creates one bundle if the original transaction rolled back.

**Evidence.** Both faults return unavailable and an empty receipt, and both backends exit.
Independent SQL sees zero bundles before COMMIT and one after COMMIT. Retry after a committed
fault returns the exact stored job ID. Ignoring commit errors in an isolated Go overlay
failed both assertions in 0.307s. Three focused races passed in 1.752s, PostgreSQL race
in 20.169s, native Ory race in 31.079s, foundation and drift passed on 2026-11-03.
The 2026-11-06 focused rerun passed in 1.489s. Read-only review found no actionable issue.

**Gate.** P03.04b local acceptance is verified. P03.04c covers executable authority and
GraphQL mutation wiring plus native worker completion.

## 2026-11-06 — P03.04c1 provision GraphQL transport

**What.** Add the typed provisionIdentity mutation and committed job receipt. Check the exact
Origin of the selected mutation before authentication. Browser mutations require an allowlisted
Origin. Native bearer requests can omit it. Any supplied Origin must match an allowlist member
exactly. Job acceptance remains in the application and the PostgreSQL transaction.

**Why.** A typed union lets clients handle invalid input, denial and conflict. The origin check
blocks cross-origin command attempts before session lookup. Operation selection preserves public
reads in documents that contain an unselected mutation.

**Evidence.** The first targeted test failed to compile before mutation options were added.
GraphQL origin tests verify duplicate, foreign, absent cookie Origin and exact matching behavior.
The restricted-role HTTP handler integration verifies commit, normalized replay, changed-body
conflict and invalid mailbox. Review reproduced malformed UUIDs returning INTERNAL_ERROR and generating an internal log.
Classifying the pinned gqlgen input coercion path returns redacted BAD_REQUEST before session
lookup. Foundation, focused PostgreSQL race (1.230s) and generation drift pass. Q-008 records the two interface signatures required by generated gqlgen code.

**Gate.** Working tree checkpoint. Executable provisioning, startup authority, job quota and
native Ory/worker completion are P03.04c2.

## 2026-11-06 — P03.04c2 executable provisioning and job quota

**What.** Connect the typed mutation to the pgx provisioning service. The API checks Atlas
revision and effective restricted privileges before listen. The readiness endpoint uses the
schema probe. Add an independent job bucket with a burst of three and six-second refill
interval, keyed by the actual socket peer. Authorization runs before the debit and the
transaction follows the debit. A replay or conflict consumes the same token as a new command.

**Why.** Enforce the API SQL boundary at startup and bound queued work without exhausting
the session quota. The native test uses separate API and worker roles and an owned migrated
CMS database so immutable receipts and audits can be verified and the database cleaned up.

**Evidence.** A real Kratos OWNER logs in, receives a durable job ID through cms-api,
replays it, gets a typed conflict for changed input and a rate-limit refusal on request
four. The independent SQL query sees one job and audit before cms-worker starts. The
worker commits one successful attempt and creates the Ory identity and active CMS mapping.
The process refuses the migration owner before bind. Foundation, drift, PostgreSQL race
(19.912s) and native Ory race (32.643s) pass. The public process probe passes 7,000 requests
at concurrency 20, 99.998 req/s during measurement and VmHWM 15,994,880 bytes. The native
protected read probe also passes 7,000 correct responses at concurrency 20 and VmHWM
16,052,224 bytes. Both retain their 16 MiB gate.

**Review.** The standalone load command now requires CMS_API_DATABASE_URL and writes a
current report. Setup failures preserve report history. Task checks the pinned Atlas binary
before native provisioning fixtures. The Woodpecker public probe runs with the existing
ephemeral restricted API fixture. The remote pipeline remains unverified.

**Gate.** P03.04c verified locally. Proceed with P03.04d synchronous local disablement,
role changes and atomic last-OWNER protection.

## 2026-11-06 — Local authority policy and acceptance schema

**What:** Added validated disable and role commands, fresh-owner application policy, and a
forward Atlas migration for typed receipts and audit. Recorded the last-OWNER rule in the
application contract. An exact retry requires current OWNER authority and returns the receipt
before inspecting the target. A new command for an inactive target or the same role is rejected.

**Why:** The user authorized protection of the last active OWNER. A request-scoped snapshot or
a queued provision cannot authorize the change. A successful disable requires the local effect
and private deactivation job in one transaction, with enough durable evidence for retry.

**Verification:** Domain and application race tests pass. The PostgreSQL acceptance test first
failed at the old operation-code constraint and then passed. It verifies disable and role
commits, rejection of missing effects or a wrong digest, and rejection of removing the only
active owner. Full PostgreSQL race passed in 20.281s and native Ory race passed in 34.454s.
Atlas replay and local apply, generation drift, and foundation checks pass. Atlas reports two
unique-index warnings. The receipt index extends the existing primary key, and no prior
operation can satisfy the new audit index predicate. Read-only adversarial review found no
provision regression. Forcing the deferred check early can bypass effect validation through
subsequent raw SQL. The adapter must keep the check deferred and own the serialization guard.

**Gate:** P03.04d1/d2 verified locally. P03.04d3 must prove serialized pgx transactions and
restricted grants before d4 exposes GraphQL and exercises native deactivation.

## 2026-11-06 — Guarded PostgreSQL authority writes

**What:** Implemented the pgx/sqlc authority transaction and shared provision commit/cleanup.
The transaction acquires advisory lock (763002, 3) before user rows at READ COMMITTED.
Expanded only the API columns needed for the local effect, user receipt and audit. Updated the
exact grant probe and the operator procedure for matching schema, grants and binaries.

**Why:** Concurrent disable and demotion must serialize before either counts active owners.
A fresh actor read under the guard prevents a waiting command from using stale authority.
Commit must include the target, audit, receipt and optional deactivation job.

**Verification:** The old grants rejected the restricted write with SQLSTATE 42501.
Through a restricted LOGIN, two transactions waited on the same advisory lock and exactly one
self-removal committed. The other returned last-owner refusal. Both command variants return
stable replay receipts, reject changed targets under the same key and take effect on the next
authorization. Demoting an actor while its command waits yields forbidden. Revoking the audit
target grant after startup causes a real SQL failure and rolls back the local effect, job and
receipt. Focused PostgreSQL race passed in 1.226s, full PostgreSQL race in 20.363s, native Ory
regression race in 31.999s. Foundation and generation drift pass. A read-only review found no
lock cycle with provision or worker paths. The API credential can issue standalone authority SQL,
so the protected invariant applies to application transactions.

**Gate:** P03.04d3 verified. The next slice exposes GraphQL and checks native deactivation and
API resources. No production data, deployment or grant changes were made.

## 2026-11-06 — GraphQL authority and native reconciliation

**What:** Wired typed disable and role-change mutations to the guarded authority store.
Both use exact Origin and session authorization. Only disablement submits a job and uses the
job quota. Malformed input is redacted. The exact gqlgen-required interface signatures have
a documented lint allowance.

**Why:** Owners need to manage CMS access without reaching Ory Admin from the API.
CMS authority must take effect immediately while the private worker mirrors disablement to Ory.

**Verification:** The transport test first failed because authority options were absent.
The native process test returned INTERNAL_ERROR before the service was composed. It now
proves last-owner refusal, role visibility on the next request, stable disable replay, and
immediate CMS denial while the same session still works in Ory. The restricted worker commits
job success and Ory then refuses the session. Focused native race passed in 2.507s. Full
PostgreSQL race passed in 20.658s and native Ory race in 32.945s. Foundation and generated drift
passed. Both 7,000-request read profiles met 16 MiB. See
[resource evidence](reports/p03-api-authority-resource.md). Adversarial review confirmed the
interface lint scope and found no Origin, auth or quota bypass.

**Gate:** P03.04d4 verified locally. Legacy password conversion/login/rehash, first-owner import,
invitation and full product acceptance remain open.

## 2026-11-06 — Payload credential conversion

**What:** Added a bounded private importer value and a committed synthetic Node crypto vector.
Validate 64 ASCII hex salt characters and 1,024 hex hash characters. Preserve the exact ASCII
salt in the fixed PHC envelope and decode the hash bytes before encoding them. Redact formatting
and reject malformed input without credential data in errors.

**Why:** Payload hashes with the hex salt text itself. Decoding that salt before framing the
PHC value would silently break legacy login. Fixed parameters also prevent arbitrary credential
formats from reaching the private Ory import boundary.

**Verification:** The new test initially failed because the converter did not exist. Go race
tests pass for the independent synthetic vector, redaction and malformed inputs.
Foundation checks pass. The source parameters were verified against
[Payload 3.82.1](https://github.com/payloadcms/payload/blob/v3.82.1/packages/payload/src/auth/strategies/local/generatePasswordSaltHash.ts)
and the [Ory PHC documentation](https://www.ory.com/docs/kratos/manage-identities/import-user-accounts-identities#hashed-passwords).

**Gate:** P03.05a verified. Native import, login and persisted rehash remain P03.05b.

## 2026-11-06 — Native Ory credential import and rehash

**What:** Added a private create-only importer for validated Payload hashes and shared the
bounded HTTP client configuration with the credential-free worker adapter. Import requires
HTTPS outside literal loopback, uses stable external IDs and preserves redacted cancellation
or conflict classifications. The imported hash and provider response never enter diagnostics.

**Why:** Migration needs to preserve sign-in without exposing credentials to the API or
worker. A duplicate or unconfirmed POST cannot authorize changing an existing identity.
A successful login must replace the legacy hash with the configured stronger algorithm.

**Verification:** The native test initially failed because the private importer did not exist.
With pinned Kratos v26.2.0 and an owned PostgreSQL database, the exact imported PHC survives a
wrong password. A correct password starts a native session and replaces the stored hash with
bcrypt cost 12. Another wrong password fails, and duplicate creation returns conflict without
reverting the rehash. HTTP tests prove refusal/redirect redaction, no redirected POST, and a
bounded response-body timeout that preserves the timeout cause. Review identified inconsistent
cancellation after headers, now fixed and covered. Full native Ory race passed in 32.419s and
PostgreSQL race in 20.018s. Foundation and generation drift pass.

**Gate:** P03.05b verified with synthetic data. Import checkpoints, first-owner selection, and
invitation remain open. No production credential import was performed.

## 2026-11-06 — Active SQL cancellation and protected resource rerun

**What:** Exercised disconnect and GraphQL deadline on the real restricted API executable.
An invoker policy in an owned fixture database makes the actual user lookup execute
`pg_sleep(30)`. The observer checks PgSleep before cancellation and checks that the whole
lookup is no longer active before removing the delay. A new authenticated read then succeeds.

**Why:** A successful HTTP timeout alone cannot prove the PostgreSQL backend stopped
executing. The protected-load rerun measures the current API without the injected fixture
delay and establishes the identity milestone's memory margin.

**Verification:** Focused real-process race tests passed in 2.999s before tightening the
postcondition to cover the whole active lookup. Full native Ory race passed in 33.759s with
the tightened assertion. Foundation, generation drift and fresh review pass. The read
profile completed 7,000 correct responses at concurrency 20, achieved 99.996 req/s and
peaked at 16,531,456 bytes VmHWM. See the [protected report](reports/p03-protected-resource.md).

**Gate:** P03.06 verified locally. P03.07a native recovery, invitation delivery, first-owner
import, browser UI and final P14 mixed acceptance remain open.

## 2026-11-06 — Native recovery for provisioned accounts

**What:** Added a pinned real-process recovery test. Provision the EDITOR via GraphQL and the
worker, verify no password hash exists and password login initially fails, and generate a synthetic Admin recovery code.
Wrong code and replay issue no token or cookie and create no additional session. Use the
valid continuation to set the initial password, sign in and read the mapped principal.
Keep the native continuation flag confined to this fixture.

**Why:** Provisioning an identity without credentials is incomplete unless the recipient can
set a password. Testing the private code and persisted sessions proves the one-time recovery
behavior without introducing a recovery secret into the CMS API or worker.

**Verification:** The pinned Admin endpoint returned 201. With the default transition flag the
native JSON challenge returned 422. Enabling the documented native continuation for this
fixture produced the settings flow and session token. Focused native race passed, full Ory
race passed in 37.294s, and foundation and codegen drift passed. The strict lint exceptions
are scoped to the external wire names and synthetic password field.

**Gate:** P03.07a verified. P04 same-origin browser recovery and invitation delivery, first-owner
import, and final product acceptance remain open.

## 2026-11-06 — Go delivery boundary for static administration

**What:** Added `CMS_ADMIN_EXPORT_PATH` and mounted the validated export through the exact-path
API router. Verify the manifest and all declared files before listen. Serve HTML with an exact
script CSP and content ETag. Serve digest-fingerprinted asset URLs with immutable caching.
Other assets revalidate by ETag. Keep the filesystem root scoped and reject unlisted routes.

**Why:** Production admin delivery needs no Node server and must share the API origin without
weakening the GraphQL or Ory routing boundary. An old timestamp or missing script should not
silently serve an incompatible deployment. The build-time and runtime sides are independently
verifiable while the Next dependency gate is pending.

**Verification:** TDD initially failed at the missing static entrypoint. Transport race tests
prove GET/HEAD, exact route handling, 404/405, no manifest exposure, ETag revalidation, CSP
and invalid bundle refusal. The real API process serves an owned fixture and refuses an
incomplete configured bundle before listening. Review exposed timestamp-only 304, heuristic
fingerprints and metadata-only asset validation. The implementation now uses verified content
digests and checks regularity before opening. Foundation, full Ory race (34.921s) and
generation drift passed. The fixture is not a Next build or a browser CSP measurement.

**Gate:** P04.01b1 verified. The real export, manifest generation, Next client navigation/404,
browser flow and mounted-bundle memory measurements remain pending. See
[static delivery](runbooks/static-admin.md).

## 2026-11-06 — Same-origin recovery protocol and browser URL boundary

**What:** Exercised worker provisioning, browser recovery, settings and fresh login through
the real API and Kratos. Added strict TypeScript validation for provider form actions and
redirects. Accept the exact action for the flow and return only relative destinations on the
approved admin routes. Normalize a known admin page to its exported trailing-slash URL.

**Why:** The browser must keep password and code submissions on the same origin and refuse
encoded aliases, duplicate or malformed flow parameters, and unknown destinations. The CSRF
failure must not enqueue a recovery message. The checked HTTP contract can proceed while
the Next package age gate is pending.

**Verification:** The real API rejects a missing CSRF cookie and queues zero messages.
A valid request queues exactly one synthetic message, then the code leads to same-origin
settings, password enrollment and the expected GraphQL EDITOR. Review tightened the queue,
URL parsing and captured log assertions. TypeScript tests first failed at the missing module
and now pass 21 target cases. Strict Biome and source limits pass.

**Gate:** P04.02a protocol and P04.02b URL validation verified. Browser transport/forms,
actual SMTP delivery, cache clearing and real browser UI verification remain open.

## 2026-11-06 — Typed browser flow client

**What:** Added a TypeScript client for starting, reading and submitting browser login,
recovery, settings and verification forms. It restricts requests to the exact same-origin
gateway routes and projects provider JSON into a closed form/redirect/completion/error
result. It binds form replies to the requested ID, disallows automatic redirects, and
drops unneeded provider values and raw messages. The client relies on the Go gateway's
bounded upstream response reads.

**Why:** Static forms need a credential-safe transport that cannot accidentally post to
another origin or switch to an unrelated flow. Provider failures need to remain distinct
from unauthenticated responses so the UI can preserve the correct session state.

**Verification:** The new test initially failed on the missing client. Seven tests verify
the request shape, forged actions, alternate IDs, wrong media types, resend control and
redacted errors. A fresh read-only review found an unbound read response ID and missing
media-type validation. Both are fixed and tested. Observed input types from the actual
worker/API/Kratos recovery fixture, including the email submit control for resending and
the successful settings state. All 38 TypeScript tests, strict lint/typecheck, foundation
and generation drift pass.

**Gate:** P04.02b2 verified at the transport boundary. Static forms, logout/cache behavior,
real browser acceptance and invitation delivery are still required.

## 2026-11-06 — Browser logout and viewer cache boundaries

**What:** Added a typed viewer and logout client and an in-memory session controller with a
cache reset callback. Validate the Ory nonce against the exact same-origin action. Reuse
the browser request policy. Reset cached data on confirmed absence, revoked session, or
principal ID/role change. Guard refresh ordering and fence outstanding reads when logout starts.

**Why:** A forged redirect or lost provider response must not lead to a false logout claim.
An older response cannot restore a prior viewer after logout, and a failed refresh cannot
hide an authoritative absence that would clear a previous user's cache.

**Verification:** The standalone API/Kratos recovery fixture returns 204 on logout and the
old cookie yields a null GraphQL viewer. The existing gateway fixture verifies deletion of
the session cookie. TypeScript tests cover validated nonce routing, unavailable vs anonymous,
role/identity changes, stale refreshes and the concurrent ordering regression. Review found
that a newer failed refresh could discard an earlier authoritative response. The regression
failed before the conclusive-observation change and now passes. Full Ory race passed in
35.809s. Strict lint/typecheck, foundation and codegen drift passed.

**Gate:** P04.02b3 verified. Static forms, TanStack Query wiring, cross-flow UI coordination,
real browser acceptance and SMTP delivery are still open.

## 2026-11-06 — Deliver the recovery code over local SMTP

**What:** Enable the pinned Kratos background courier only for the standalone API recovery
fixture. Keep the queue and CSRF assertions. Accept the synthetic message over loopback SMTP,
check the envelope, and redeem the code from its bounded, decoded plain-text MIME part.

**Why:** Reading the courier row proves enqueueing. Receiving and redeeming the message proves
the provider's delivery path and password enrollment together without external mail.

**Verification:** Before enabling the courier the test timed out waiting for the SMTP connection.
Three targeted runs passed in 5.182s. Strict Go lint reported zero findings and the full Ory
integration suite with `-race` passed in 37.125s. The old session cookie still yields a null
viewer after logout.

**Gate:** P04.02a1 verified inside the existing Dev Container. Real browser cookie enforcement,
rendered admin forms and production SMTP configuration remain open.

## 2026-11-06 — Produce the static admin integrity and CSP manifest

**What:** Add a build-time TypeScript producer for explicit routes and assets. Hash original
file bytes and hash only executable inline HTML script text as parsed by parse5. Validate listed
script sources, deterministic ordering, and the current Go manifest limits before returning data.

**Why:** The Go static server needs both file integrity and precise CSP hashes. Browser HTML
parsing normalizes script text independently of the bytes used to identify a release file.
parse5 8.0.1 is pinned as an age-eligible development dependency with no API runtime import.

**Verification:** Strict Biome, TypeScript and physical source checks passed. All 70 TypeScript
tests passed, including 21 manifest cases covering malformed inputs, HTML parser behavior,
external scripts, deterministic output, and runtime bounds. The frozen install and high-severity
pnpm audit passed. Go transport admin tests passed separately against the existing fixture.

**Gate:** P04.01b2a verified with synthetic export fixtures. Filesystem build binding, exported
404, Next navigation payloads, and actual browser/CSP acceptance remain P04.01b2b and P04.01c.

[parse5 HTML parser](https://parse5.js.org/)

## 2026-11-06 — Define author profile and translation values

**What:** Add separate Go values for shared author fields and an exact locale's name and
optional biography. Normalize explicit slugs using the pinned legacy formatter. Validate local
UUIDv7 references, PostgreSQL-safe UTF-8, and the 32-scalar name limit. Preserve absent versus
explicitly empty biography and copy the input value.

**Why:** The legacy history deliberately made slug, avatar and user global. Separate validated
values give current rows and immutable snapshots the same field policy without coupling either
to gqlgen, sqlc, or the admin build.

**Verification:** Targeted tests failed before the constructors existed. The content package
passed with `-race` and 100% statement coverage. Default-all Go lint and the architecture gate
passed. Legacy source and commit `4797e0c` were inspected at the pinned gitlink.

**Gate:** P04.03a verified. Storage uniqueness and foreign keys, transactional revisions,
restore, search projection, API and browser acceptance remain open.

## 2026-11-06 — Add the append-only metadata change ledger

**What:** Add typed metadata command rows with actor and command identity, closed subject/action
codes, human or initial-import origin, and a prior restore source. Scope duplicate commands by
actor, subject and action. Require a same-kind predecessor and reject update, delete and truncate.
Advance the binary's exact Atlas readiness version.

**Why:** ADR-0008 requires a stable command anchor shared by typed snapshots. A foreign key alone
allows two new rows in one insert to form a restore cycle. A before-insert check requires the
source to exist first, while the composite foreign key protects its retained ownership.

**Verification:** The pre-migration acceptance case failed with SQLSTATE 42P01. Atlas lint/replay
and upgrade from 20261106000100 passed. A separate owned empty database replayed all Atlas files
and committed an import plus restore. The first full database run exposed the unchanged readiness
version. With the version aligned, full PostgreSQL and Ory integration suites with `-race`
passed in 20.613s and 38.149s. Go lint and sqlc/gqlgen/Atlas drift checks passed.

**Gate:** P04.03b1 verified locally. Exact entity and locale restore ownership, typed author
snapshots, idempotency/audit/search transaction wiring, and AI call provenance remain open.

[PostgreSQL trigger behavior](https://www.postgresql.org/docs/18/trigger-definition.html)

## 2026-11-06 — Add media and content-addressed blob identities

**What:** Add Atlas tables for verified blob facts and separate stable media records. Generate
the final object key from the digest and length. Constrain the digest, byte count, MIME shape,
dimensions, basename, timestamps and references. Advance the exact compiled Atlas version.

**Why:** Author avatar columns need a real foreign-key target. Blob deduplication must not
collapse distinct editorial media identities or captions. A generated key prevents stored key
drift and leaves worker signature/decoder checks outside the API process.

**Verification:** The first real PostgreSQL test failed because the tables did not exist. Atlas
lint/replay and upgrade from 20261106000200 passed. A fresh owned database replayed all
migrations and accepted two distinct media records on the same blob. Constraint cases verify
the 20 MiB boundary, distinct length-based keys, duplicate digest/length rejection, dangling
references, forbidden path names and deletion protection. The full PostgreSQL suite with
`-race` passed in 21.150s. Default-all Go lint and sqlc/gqlgen/Atlas drift checks passed.

**Gate:** P07.03a verified as a dependency for P04 author avatars. No S3 byte transfer,
validation worker, localization, or retention behavior is evidenced by this schema slice.

[PostgreSQL generated columns](https://www.postgresql.org/docs/18/ddl-generated-columns.html)
[Legacy move to R2](https://github.com/RevoTale/cms/commit/47e6da5aff217c4bcddfdce52514d18ac193c90c)

## 2026-11-06 — Persist immutable author history

**What:** Add author and author-locale heads with typed append-only snapshots. Use deferred
composite references and commit-time value checks for each head write. Require a one-step version
advance, a matching applied head for each snapshot and a same-scope source for restoration.
Retain foreign keys to avatar media from both current rows and history.

**Why:** Shared and localized edits must be immediately visible with a matching snapshot in
the same transaction. Checking each head write also prevents a transaction from skipping a
snapshot by advancing the same head twice before commit.

**Verification:** The initial test failed with missing tables. Atlas replay and local upgrade
from 20261106000300 passed. An owned empty database replayed all migrations and committed two
authors sharing one CMS user with independent locale heads. Real PostgreSQL tests verify
localized restore, foreign locale/author rejection, version order, snapshot immutability and
historical avatar row retention. Existing truncate tests now use CASCADE to exercise their
triggers after foreign keys were introduced. Full PostgreSQL `-race` passed in 20.556s.
Default-all Go lint and sqlc/gqlgen/Atlas drift checks passed.

**Gate:** P04.03b2 verified. Author use cases, command receipts, search, GraphQL/admin and
S3 cleanup rechecks remain open.

[PostgreSQL deferred constraints](https://www.postgresql.org/docs/18/sql-set-constraints.html)

## 2026-11-06 — Write author creation and locale history through sqlc

**What:** Add generated pgx statements for creating an author with one initial locale, editing
an existing locale at an expected version, and restoring that locale from a recorded change.
Restore copies name and nullable biography directly from the matching historical snapshot.
Each statement attaches the head and its snapshot to one metadata change.

**Why:** A failed locale insert must roll back the whole author creation. A competing locale
writer must recheck the expected version after obtaining the row lock. Copying source data
in the restore statement prevents supplied edit values from overriding the historical text.

**Verification:** Targeted integration tests failed before the generated methods existed.
Real PostgreSQL verified creation, rollback for unknown locale, command uniqueness, nullable
biography, exact-locale restoration and no history for a stale write. A two-connection test
observed the competing writer blocked in PostgreSQL before the winner committed, then verified
rejection of the stale update. Full PostgreSQL race suite passed in 21.085s. Default-all Go lint
and sqlc/gqlgen/Atlas drift checks passed.

**Gate:** P04.03b3 verified. Author authorization, no-op policy, durable response replay, audit,
search projection, global updates and GraphQL/admin wiring remain open.

## 2026-11-06 — Guard author creation and receipt replay

**What:** Add a normalized author-create command with a versioned SHA-256 fingerprint and
a Go use case for authorization, transaction-local actor validation, receipt comparison
and commit-aware return. Reuse the existing local-command deadline and error redaction.

**Why:** A cached authenticated principal can outlive local account disablement. A
replayed command needs the same actor check as a new write. A canonical fingerprint lets
the caller retry equivalent input while detecting changed content or biography presence.

**Verification:** The tests failed before the command and use case existed. Application port
tests verify OWNER/EDITOR acceptance, denial before receipt access, identical replay,
conflicting input and receipt suppression after a simulated commit acknowledgement failure.
The fingerprint matches an independently calculated test vector. Core and application
tests passed with `-race`. Default-all Go lint and the architecture check passed.

**Gate:** P04.03c1 verified at the Go application boundary. The PostgreSQL adapter still
needs durable receipts, audit and search projection, followed by GraphQL integration.

## 2026-11-06 — Persist author creation receipts and audit

**What:** Extend the shared command and audit ledgers with typed author creation results.
Add sqlc claim, lookup, completion and audit writes. Require the same actor and command
on the two initial snapshots and their metadata change. Require one redacted audit event
and update the API's exact Atlas readiness version.

**Why:** An author creation retry must return the original accepted identifiers even if a
later edit has advanced a head. A receipt or audit row cannot be committed independently
of the initial snapshots it describes.

**Verification:** The pre-migration test rejected operation 4. Atlas replay and upgrade from
20261106000400 succeeded. Atlas warned about two unique indexes. The receipt index extends
the existing primary key, and the audit partial index only indexes the previously disallowed
operation 4. Fresh databases exercised the generated writes and stable receipt replay after
a locale edit. Missing audit, wrong source scope or command, an inactive actor and an unfinished
claim rolled back. Full PostgreSQL race tests passed in 21.372s, native Ory provision and
authority race tests in 2.875s. Default-all Go lint and codegen drift checks passed.

**Gate:** P04.03c2 verified. The concrete author-create adapter still needs transactional search
projection and restricted-role grants before GraphQL exposure.

## 2026-11-06 — Project current author locales into search

**What:** Add the author subject to the typed search document table, with exact global and
localized revision references, a foreign key to the locale dictionary, and a weighted
stored vector with a GIN index. The sqlc refresh upserts a current locale or removes an
ineligible document. An enabled initial locale's projection is required at create commit.

**Why:** Author names and biographies need their own language-aware results. A receipt,
audit event and author record must not commit when the initial public search document
is missing. The priority of 20 follows the pinned legacy search plugin.

**Verification:** The targeted tests failed before the sqlc method existed. Atlas replay
and upgrade from 20261106000500 passed. Atlas warned about the new locale/config unique
index. The existing primary key on locale code already precludes duplicate pairs.
PostgreSQL verifies stemming, exact source IDs, wrong locale/dictionary rejection,
disabled-locale cleanup and rollback on missing projection. Full PostgreSQL race suite
passed in 20.609s. Default-all Go lint and codegen drift checks passed.

**Gate:** P08.01a verified for authors. The restricted author-create adapter, search
reads, post/tag projection and rebuild workflow remain open.

## 2026-11-06 — Connect author creation to the restricted PostgreSQL role

**What:** Implement the pgx transaction adapter for author creation and receipt replay.
Reuse actor locking and transaction cleanup, insert the canonical initial search document,
and commit it with the author, snapshots, receipt and audit. Extend the exact role
probe and grants only for reads and inserts needed by creation and its integrity checks.
Add availability-aware avatar foreign keys on current and historical author rows.

**Why:** The application must use the same restricted authority in local tests and at
runtime. Author creation requires every effect to commit together. An availability-aware
foreign key also protects retained avatars from concurrent soft deletion without
granting the author command direct access to the media table.

**Verification:** The adapter tests initially failed to compile and the soft-delete
regression failed before the composite keys. The real restricted editor now creates,
replays and rejects conflicting requests, a disabled actor cannot replay a cached session,
and direct author UPDATE/search DELETE return SQLSTATE 42501. PostgreSQL blocks both hard
and soft deletion of historical avatar media. Atlas replay and a populated disposable
upgrade passed. Atlas reported generic generated-column, unique-index and replaced-FK
warnings, with the populated upgrade and preflight documented in the database runbook.
Full PostgreSQL race tests passed in 23.016s and native Ory provision/authority race tests
in 2.673s. Default-all Go lint and codegen drift passed.

**Gate:** P04.03c3 verified. Author GraphQL mounting, complete editing and the public
search endpoint remain open.

## 2026-11-06 — Mount author creation in GraphQL

**What:** Add the typed `createAuthor` mutation, bind it to the restricted author store,
and map validated fields and expected application failures into the schema result union.
The operation uses the common origin policy, session budget and local write deadline.
Document the narrow gqlgen union signature exception to `ireturn`.

**Why:** The author transaction needs an actual client entrypoint with stable, typed
results while preserving the application and PostgreSQL authority boundaries.

**Verification:** The executable integration test failed before the schema existed.
The native test exercises exact-origin cookie creation, native bearer replay, anonymous
and foreign-origin denial, changed-command conflict, occupied slug, unavailable avatar,
invalid localized name, log redaction and the committed search document. Full PostgreSQL
and Ory race tests passed in 21.107s and 36.818s. Default-all Go lint and codegen drift
passed. The production-linked binary with the mutation mounted passed the existing
protected-read mix at 16,609,280 bytes VmHWM, 7,000 correct requests, concurrency 20
and 99.999 measured requests/s. The margin was 164 KiB. The probe exercises health,
locale and viewer reads. See the [raw report](reports/p04-author-create-protected-resource.json).

**Gate:** P04.03c4 covers author creation. Author reads, updates, restore and rendered
admin flows remain open.

## 2026-11-06 — Public author lookup

**What:** Add `publicAuthorBySlug` with a canonical slug and one exact enabled locale.
Return the localized name and optional bio and avatar media ID. The restricted API
role reads the projection in one statement.

**Why:** The legacy author page resolves a slug within the requested locale. The public
contract preserves locale isolation, omits the linked CMS account, and hides retired
profiles and unavailable translations.

**Verification:** The native test first failed because the schema lacked the field.
It then passed against the standalone API, native Ory and restricted PostgreSQL role.
It checks canonical slugs, avatar and bio projection, denial of the private user field,
missing and disabled locales, and retirement. The application tests cover invalid
selectors and read failures. Full PostgreSQL and native Ory race suites passed in
20.412s and 37.078s. Default-all Go lint, architecture checks, codegen drift and Atlas
migration validation passed.

**Gate:** P04.03d1 verifies public reading. Admin reading, updates, restore, and final
mixed-load acceptance remain open.

## 2026-11-06 — Protected author edit detail

**What:** Add the editorial `adminAuthor` lookup by author UUID and exact locale.
It returns shared fields, retirement state and the current revision ID and version
for each present scope. The PostgreSQL query uses one statement and the existing
restricted column grants.

**Why:** The admin editor needs coherent optimistic write preconditions and must
distinguish an absent translation from an absent author. Retained and disabled
data remains inspectable by editors. Versions use decimal strings at the wire
boundary to preserve PostgreSQL bigint precision in the static admin.

**Verification:** The real API rejected the query before it existed. The focused
native test then exercised both roles, anonymous denial, exact-locale absence,
disabled-locale inspection, and the retired head through Ory and the restricted
PostgreSQL role. Full PostgreSQL and Ory race suites passed in 23.665s and 43.103s.
Application and transport race tests, default-all Go lint, architecture checks,
codegen drift and Atlas validation passed.

**Gate:** P04.03d2 covers edit detail. Paginated browsing and history, mutations,
the rendered editor and full mixed-load acceptance remain open.

## 2026-11-06 — Protected author history pagination

**What:** Add `adminAuthorHistory` for the shared profile or one exact locale. Return
immutable summaries with typed actions and a newest-first, scope-bound continuation.
The SQL queries load only summary columns with a bounded lookahead.

**Why:** Editors need to locate a revision before comparing or restoring it. Exact
scope avoids presenting a different locale's history, and bounded summaries avoid
loading full biography snapshots during navigation.

**Verification:** The native request first failed on the missing GraphQL field.
The native test verified both history scopes, two-page ordering, empty history,
anonymous denial, and invalid and cross-scope cursor rejection. The transport test
verifies page-weighted complexity. The native suite caught an oversized page being
classified as a complexity failure. Invalid sizes now reach input validation without
charging list work. Full PostgreSQL and native Ory race suites passed in 21.752s and
42.684s. Application and transport race tests, default-all Go lint, architecture,
codegen drift and Atlas validation passed.

**Gate:** P04.03d3 covers history summaries. Exact snapshot comparison, author listing,
writes, the rendered admin and final mixed-load acceptance remain open.

## 2026-11-06 — Exact author revision reads

**What:** Add `adminAuthorRevision` for one immutable snapshot by author, scope
and revision UUID. Return the shared fields or exact localized text and the
source head of any restore. Reuse the existing protected read policy and SQL
column grants.

**Why:** The admin needs to compare actual historical values before restoring.
The source head comes from the same author and locale as the requested snapshot,
so a shared change ID cannot accidentally join another scope's snapshot.

**Verification:** The real GraphQL test failed before the field existed.
The native test verifies the original shared profile, an edited translation
retained after restore, and the restored text and source head. It also checks
cross-scope absence and anonymous denial. Full PostgreSQL and native Ory race
suites passed in 21.001s and 37.963s. The final focused race run passed in
2.054s. Application and transport race tests, default-all Go lint, architecture,
codegen drift and Atlas validation passed.

**Gate:** P04.03d4 covers comparison reads. The author index, editorial commands,
rendered admin and final mixed-load acceptance remain open.

## 2026-11-06 — Protected author index

**What:** Add `adminAuthors` with stable UUID ordering, an exact-locale display name
and a locale-bound cursor. Use one bounded PostgreSQL query under existing grants.
The index includes retirement state so editors can locate retained authors.

**Why:** The admin list must navigate directly to the edit and history screens.
A missing translation must remain distinguishable from a different locale's name.
UUID ordering keeps the continuation independent of edits to slug or name.

**Verification:** The native request failed before the field existed, then passed
with the real API, restricted PostgreSQL role and native Ory. It verified two pages,
retired entries, English and Ukrainian display names, missing translations, and denial
of a cross-locale cursor, oversized page and anonymous request. PostgreSQL and Ory
race suites passed in 21.120s and 38.983s. Application and transport race tests,
page-weighted complexity, default-all lint, architecture, codegen drift and Atlas
validation passed.

**Gate:** P04.03d5 covers the author index. P04.03e1/e2 specify the next localized
edit and restore slices. Editorial write acceptance, rendered admin and final
mixed-load acceptance remain open.

## 2026-11-06 — Author translation edit and restore commands

**What:** Add closed edit and restore commands for an existing translation. Bind
the expected head UUID and version, exact locale and validated text or source
revision in a versioned fingerprint. Reuse author text encoding while keeping
the existing author creation digest unchanged.

**Why:** A replay must distinguish changes to the optimistic precondition or
content. Missing and explicitly empty biography values have different meanings.

**Verification:** The focused test first failed on the absent command types.
The core race suite passed, including independently calculated SHA-256 fixtures
and the original creation fingerprint. Application race tests, default-all Go lint
and architecture checks also passed.

**Gate:** P04.03e1 verifies command values only. Application authorization,
PostgreSQL acceptance and the GraphQL mutation are subsequent slices.

## 2026-11-06 — Author translation write policy

**What:** Add the application service for existing translation edits and restores.
Check the locked editor before receipt lookup, compare both expected head fields
on a new command, and return the accepted scope and new head only after commit.
Reuse the fresh editorial authority checks from author creation.

**Why:** Replaying accepted commands must survive subsequent edits without
granting access after the editor is disabled. Conflicts need the safe current
head so the admin can reload before choosing to retry.

**Verification:** Application race tests verify fresh OWNER/EDITOR authority,
head conflict, matching and conflicting retries, and receipt withholding on
commit failure. Core and application race tests, default-all lint and architecture
checks passed. The native Ory create-author regression passed in 2.342s.

**Gate:** P04.03e2a verifies application policy against a transaction port. Real
PostgreSQL acceptance, projection refresh, GraphQL mounting and admin flows
remain open.

## 2026-11-06 — PostgreSQL author translation acceptance

**What:** Add a forward migration and typed sqlc receipt and audit queries. Operation 5
accepts one localized edit or restore with its matching audit, current immutable snapshot
and coherent search projection. Disabled locales require removal of their search document.

**Why:** Editorial success must commit its durable receipt, history, audit and public search
state together. Existing create receipts must remain replayable after upgrading.

**Verification:** The new acceptance test first failed at the old operation-code check.
Real PostgreSQL cases then verified edit, restore, incomplete bundle rejection, projection
removal and a populated upgrade. Atlas replay and local apply passed with the documented
partial-index warning. PostgreSQL and native Ory race suites passed in 23.271s and
39.258s. The focused final race run passed in 1.427s. Default-all lint and codegen drift passed.

**Gate:** P04.03e2b covers the database contract. The restricted transaction adapter,
GraphQL mutation, browser editor and final mixed-load acceptance remain open.

## 2026-11-06 — Restricted author translation transactions

**What:** Wire the application translation service to pgx and sqlc. Lock the actor and
author root, read the exact locale head, resolve a restore source in that scope and
commit the receipt, snapshot, audit and search refresh together. Update the exact
readiness matrix for the necessary writes and derived projection deletion.

**Why:** A PostgreSQL transaction must enforce the same preconditions as the application
while preserving search coherence and stable replay under the real API role. An
author-root lock serializes localized work with future shared edits and rebuilds.

**Verification:** The test first failed on the absent adapter and then on the prior
API grants. Restricted cases verified edit, restore, exact replay, stale heads,
wrong-scope sources and disabled projection removal. A separate backend observed the
writer blocked on the author root before release. The observer uses its own connection
and synchronous polling, avoiding a stale activity snapshot and a race with fixture cleanup.
The restricted role still cannot change an existing author ID (SQLSTATE 23001) or delete
retained snapshots. Full PostgreSQL and Ory race suites passed in 21.658s and 41.880s.
Default-all Go lint, architecture and codegen drift passed.

**Gate:** P04.03e2c covers the restricted persistence path. GraphQL mutation, browser
editor and final mixed-load acceptance remain open.

## 2026-11-06 — GraphQL author translation edits and restores

**What:** Mount `editAuthorTranslation` and `restoreAuthorTranslation` on the API
using the restricted pgx store. Map stable receipts, exact current-head conflicts,
typed rejections and redacted scalar errors. Both operations share the existing
origin gate and write deadline.

**Why:** The editor needs a usable write path with safe optimistic retries and
lossless row versions across JavaScript and PostgreSQL.

**Verification:** The native request failed before the mutations existed. The
focused Ory test verifies same-origin cookie edits, bearer restore and replay,
foreign-origin and anonymous denial, wrong-scope source, malformed versions
and UUIDs, stored search projection and redacted session diagnostics. Full PostgreSQL and Ory
race suites passed in 20.367s and 40.355s. Default-all lint, architecture and codegen drift passed.

**Gate:** The existing protected-read probe fails with the translation mutations mounted.
All four runs completed 7,000 correct requests at concurrency 20 and about 100 requests/s.
The mix is live/ready/publicLocales/viewer. It does not execute the new mutations.

| Candidate | Observed peak VmHWM | Measurement p99 | Evidence |
| --- | ---: | ---: | --- |
| Current defaults | 17,170,432 B | 8.43 ms | [GC 25](reports/p04-author-translation-protected-gc25.json) |
| GC 10 | 17,068,032 B | 11.53 ms | [GC 10](reports/p04-author-translation-protected-gc10.json) |
| 8 MiB Go soft limit | 17,039,360 B | 25.15 ms | [Soft limit](reports/p04-author-translation-protected-limit8.json) |
| Two PostgreSQL connections | 17,100,800 B | 7.63 ms | [Pool 2](reports/p04-author-translation-protected-pool2.json) |

The soft limit caused 4,073 GC cycles and did not meet the unchanged 16,777,216-byte
gate. All three tuning candidates were reverted. The slice remains in the working
tree pending memory attribution and a passing run. Locale creation, shared writes,
rendered admin and the final mixed-load gate remain open.

## 2026-11-06 — Protected-read RSS attribution

**What:** Compare static API binaries with and without the translation mutations on the same
native protected-read mix. Attribute sampled RSS to the executable mappings, other file
mappings and anonymous memory. Check all three recorded kernel observations in the load gate.

**Why:** `VmHWM` reads on this host decreased between observations. A later reading must not
overwrite evidence of an earlier overshoot. A comparable baseline is needed before assigning
the increase to the translation changes.

**Verification:** The exact static `b4991e4` binary exceeded 16 MiB before these mutations.
The static working build's peak observation had 10,792 KiB file-backed and 6,608 KiB anonymous
RSS in `/proc/status`. The comparison sampler read the owned child every 100 ms and recorded
new observed peaks. Four short read documents in a bounded cache cut total Go allocation from
172.05 MB to 126.66 MB. A static build with the standard-library HTTP/2 implementation omitted
was 655,360 bytes smaller. Its combination with the cache still exceeded the limit. All
comparable runs completed 7,000 correct responses. Dynamic controls were excluded because
they mapped libc. See the [attribution report](reports/p04-author-translation-memory-attribution.json).

**Gate:** The earlier-peak regression is covered by a unit test. The translation slice remains
uncommitted and the unchanged 16 MiB resource check remains red. Neither experimental cache
nor build option was retained.

## 2026-11-06 — Accept translation mutations with a lean API build

**What:** Build the API with `nopgxregisterdefaulttypes,nethttpomithttp2` in Taskfile
and Woodpecker. Reject pgx `exec` and `simple_protocol` in the API pool because
they depend on client type inference. Keep server-described modes, the worker
build and the existing runtime defaults.

**Why:** Static mapping evidence pointed to executable pages. The API already
uses described PostgreSQL parameters and HTTP/1.1 behind its ingress. Pruning
unused code reduced this binary from 12,976,288 to 10,944,672 bytes.

**Verification:** The pool test first accepted both incompatible modes, then
rejected them before dialing. Strict lint, Woodpecker lint, architecture, codegen
drift and core/application/transport/load race tests passed. PostgreSQL race tests
with both build tags passed in 23.710s. The native Ory race suite against the
tagged API passed in 45.758s. The two unchanged protected-read runs each completed
7,000 correct requests at concurrency 20 and approximately 100 requests/s.
The gate peaks were 16,293,888 and 16,089,088 bytes. The separate 100 ms sampler
observed peaks of 16,384,000 and 16,408,576 bytes. The measured p99 values were
22.08 and 10.62 ms. A pgx-only diagnostic passed the three snapshots but reached
16,818,176 bytes in the separate sampler, so it was not accepted.
[First run](reports/p04-author-translation-lean-resource.json) ·
[Repeat](reports/p04-author-translation-lean-repeat-resource.json) ·
[Independent samples](reports/p04-author-translation-lean-samples.json)

**Gate:** P04.03e3 is accepted for the protected-read checkpoint. The new mutations
are covered by native functional tests. The final CMS-wide mixed workload and
rendered admin remain pending.

## 2026-11-06 — P04.03f1a add an author locale

**What:** Added a typed command for an absent author locale. The restricted PostgreSQL
transaction starts revision 1 and commits its human metadata change, action-7 audit, receipt,
and exact-locale search projection together. A new command sees the current head if the locale
exists. An exact retry returns revision 1 even after an edit.

**Why:** Editors need to localize an existing author without treating an absent translation as
an edit or overwriting a translation another writer already created.

**Verification:** All Go tests and the full PostgreSQL integration suite (21.921 s) passed
with the race detector. Atlas replay and local apply, SQL and GraphQL drift checks,
architecture, source limits, and strict Go lint passed. The PostgreSQL race between two
OWNER removals was also rerun successfully after the owner reconfirmed the existing rule.

**Gate:** P04.03f1b still needs the GraphQL mutation, native Ory verification and a memory
probe of the resulting API build.

## 2026-11-06 — P04.03f1b add an author locale through GraphQL

**What:** Mounted `addAuthorTranslation` with an explicit locale and no expected head input.
Reused the translation outcome union, authorization, exact-origin policy and redacted scalar
errors. Split the remaining author writes into no-op, shared core, PostgreSQL and API tasks.

**Why:** The static admin needs a first-save operation distinct from editing an existing
revision. An occupied locale returns its current head, and a client can retry an accepted
command after a later edit without overwriting that edit.

**Verification:** The new native test first failed on the absent GraphQL field. The full Ory
race suite then passed (42.261 s). The final focused rerun passed (2.382 s) with real Ory cookie
and native sessions, origin rejection, public readback, stale and command conflicts, redacted
malformed input, and replay after editing. Strict lint, architecture, source limits, codegen
drift and Go race tests passed. The protected-read probe passed (70.969 s) with 7,000 correct
responses at target 100 req/s and concurrency 20. Maximum independent VmHWM was 16,150,528
bytes (15.40 MiB), including the warm-up observation. Raw data is in
`docs/reports/p04-author-translation-add-protected-resource.json`.

**Gate:** P04.03f1b is verified. Next is P04.03f2 to close the existing no-op edit requirement.
The final P14 mixed workload remains open.

## 2026-11-06 — P04.03f2 keep the head on an unchanged locale edit

**What:** PostgreSQL compares the requested name and nullable biography while the author is
locked. An identical edit completes its immutable receipt against the current head without
writing history, audit or search. The API returns that same receipt on exact retry. The Atlas
migration preserves previous write receipts, and the restricted role may update only the new
receipt flag within the existing exact grant matrix.

**Why:** An unchanged form save should preserve the editor's revision and optimistic version.
Keeping the receipt reserves the command ID and makes a delayed retry independent of later edits.

**Verification:** The regression first reproduced a new revision and audit for identical fields.
The full PostgreSQL race suite then passed (21.937 s), and the focused test also verified that a
new snapshot cannot be passed off as unchanged. The full Ory race suite passed (41.728 s),
including the same GraphQL response before and after a later restore. Atlas replay and local
apply, codegen drift, strict Go lint, architecture, source limits and Go race tests passed.
The final focused native rerun passed (2.150 s). The protected-read subset passed (70.767 s)
with 7,000 successes, target 100 req/s, concurrency 20 and a maximum independent VmHWM of
15,949,824 bytes (15.21 MiB). See `docs/reports/p04-author-translation-noop-protected-resource.json`.

**Gate:** P04.03g shared author writes are next. P14 full mixed load is still open.

## 2026-11-06 — P04.03g1 define and guard shared author commands

**What:** Added typed shared edit, restore and retirement commands and their versioned
fingerprints. The application rechecks persisted editorial authority, looks up an exact replay
before reading the current head, and checks the locked shared head before writing. It accepts
restore against a retired head and returns a receipt only after commit. Existing author
creation and translation writes use the same command admission checks.

**Why:** Legacy commit `4797e0cacdbce78f7d5f06f4c0807c153aa1748b` explicitly made slug, avatar
and linked user locale-independent. A separate shared head preserves that distinction and allows
retirement or shared restore without creating or replacing locale revisions.

**Verification:** Red tests showed the shared commands and application service were absent.
Golden fingerprints cover all three actions and preserve the existing author-create digest.
Application tests cover fresh authority, exact replay, changed-command conflict, optimistic
conflict, retired-head restore and failed-commit redaction. Strict lint, source and architecture
checks, and all Go race tests passed. The native Ory regression run for existing author creation
and locale add/edit/restore passed (3.371 s).

**Gate:** P04.03g2 still needs the restricted PostgreSQL adapter and atomic search and audit
acceptance. P04.03g3 will mount and verify the shared GraphQL mutations.

## 2026-11-06 — P04.03g2a enforce shared author acceptance

**What:** Added operation 6 receipts, shared metadata scope 2 and redacted audit actions 8–10.
Deferred PostgreSQL checks require the active actor, resulting shared snapshot, audit and every
eligible locale's current search row. Unchanged receipts retain the live shared head without
a new change or audit. The API readiness contract grants read access to the metadata scope for
these invoker checks.

**Why:** The shared and localized commands are independent. Their actor and client UUID can be
identical, so the append-only ledger needs distinct scopes. The commit check keeps all derived
search rows aligned with a global change or retirement.

**Verification:** The initial PostgreSQL test failed because operation 6 was unknown. Acceptance
now rejects missing audit and stale projection, accepts an unchanged receipt, and upgrades a
populated database from 01000 to 01100 before reusing an existing localized command UUID. The
full PostgreSQL race suite passed (21.452 s), the final focused suite passed (1.297 s), and the
native author Ory regressions passed (3.613 s). Codegen drift, strict lint, source limits and
architecture passed. Atlas replay and local apply passed. Atlas emitted two uniqueness warnings
for new partial indexes. At index creation, metadata scope 2 has no rows because the new column
defaults to scope 1, and audit operation 6 is still prohibited by the old constraint.

**Gate:** P04.03g2b must connect the restricted PostgreSQL writer. P04.03g3 API mutations and
their runtime probe remain open.

## 2026-11-06 — P04.03g2b write shared authors through the restricted role

**What:** Added the pgx/sqlc adapter for shared edit, restore and retirement. It locks the same
author row as locale writes. The versioned head, immutable snapshot, command receipt, redacted
audit and every eligible locale's search row commit together. An unchanged edit writes only
its receipt. The role can update shared fields but cannot update the author ID or delete history.

**Why:** Shared writes affect every public locale while localized snapshots remain independent.
One set-based search refresh removes ineligible rows and rebuilds eligible projections from
canonical state. The same row lock serializes changes in both scopes.

**Verification:** The initial test failed because the restricted writer was absent. The focused
suite then verified stable replay, no-op edit, retirement, restoration of two projections,
wrong-scope restores, slug and avatar conflicts, and optimistic conflicts without receipts.
The full PostgreSQL race suite (20.954 s) also covered disabled-locale removal and exact role
readiness. The full Ory race suite (44.727 s), Go race tests, codegen drift, strict lint,
architecture and source limits passed.

**Gate:** P04.03g3 still needs the GraphQL mutations and the API memory probe. The P06 post
relationship schema must enforce and verify retirement conflicts on canonical references,
including restores that retire the author.

## 2026-11-06 — P04.03g3 expose shared author mutations

**What:** Mounted `editAuthorShared`, `restoreAuthorShared` and `retireAuthor` with typed receipts,
field validation and stale shared heads. Reused the existing editorial deadline, session and
origin checks. The exact gqlgen union interface exception is documented in Q-015.

**Why:** The admin needs versioned operations on the shared profile that preserve locale history.
Stable receipts allow retries after retirement, restoration or a subsequent edit.

**Verification:** The native test first failed on the absent mutations. The full Ory race suite
then passed (41.296 s), including same-origin cookies, bearer authentication, scope and replay
conflicts, redacted UUID errors and public visibility after retirement and restore. Codegen drift,
strict lint, architecture, source limits and Go race tests passed. The protected-read probe
passed (70.876 s) with 7,000 successes at target 100 req/s and concurrency 20. The maximum
independent VmHWM was 16,523,264 bytes (15.76 MiB). The raw report is
`docs/reports/p04-author-shared-protected-resource.json`.

**Gate:** P04.03 still needs the browser editor and P06 needs its canonical-reference guard.
The full mixed load remains open in P14. P04.04a tag values can proceed independently while
the static shell dependency gate remains in effect.

## 2026-11-06 — P04.04a/b validate tags and keep scoped history

**What:** Added case-preserving Go tag identifiers and exact-locale titles. PostgreSQL now has
shared and localized tag heads, typed immutable revisions and deferred head checks. A restore
must copy fields from the same tag and the exact shared or localized scope. The version guard
is shared with author tables without changing its rules.

**Why:** Legacy commits `eea514d` and `e76418c` establish ASCII word identifiers and global
uniqueness. The history contract also requires localized title edits and restores without
rewinding another locale or rewriting an earlier snapshot.

**Verification:** Red tests failed on missing Go values and tables. Go and focused PostgreSQL
race tests then passed. SQL coverage includes case variants, duplicate keys, blank titles,
unknown locales, skipped versions, immutable snapshots and wrong-scope or altered restore
fields. The full PostgreSQL race suite passed (23.848 s), the final tag suite passed (1.296 s),
and the native Ory author regression passed on the new schema (2.633 s). Atlas replay and
local apply, codegen drift, strict lint, source limits and architecture passed.

**Gate:** P04.04c1 tag search projection is next. Restricted tag writes, GraphQL and the
browser editor remain open.

## 2026-11-06 — P04.04c1 project tags into public search

**What:** Extended the typed search table with mutually exclusive TAG and AUTHOR revision
references. The tag refresh uses the exact localized title and shared identifier, the locale
dictionary and legacy priority 15. It removes ineligible projections and can refresh all
locales for a tag in one SQL statement.

**Why:** The legacy search excerpt indexes both tag title and name. Each new row needs the
exact shared and localized revisions so stale or cross-tag snapshots cannot be indexed as
the current tag.

**Verification:** Red tests failed on the absent tag query. The focused search suite then
passed (1.766 s), covering ranking, title and identifier matching, wrong-tag and mixed-subject
references, disabled/retired removal and migration of a populated author projection. Full
PostgreSQL race tests passed (22.224 s), and the native Ory author regression passed on the
new schema (2.412 s). Atlas replay and local apply, codegen drift, strict lint, architecture
and source limits passed.

**Gate:** P04.04c2 must connect tag creation to this projection through the restricted writer.
Public search queries and the full mixed runtime probe remain open.

## 2026-11-07 — P04.04c2 create tags atomically

**What:** Added a typed tag-create command and fingerprint, application authorization and
replay, and a restricted pgx/sqlc writer. Operation 7 commits the tag, one initial locale,
both immutable snapshots, action-11 audit, receipt and eligible search projection. Existing
author creation shares the same editorial authority and transaction orchestration.

**Why:** The first tag save needs a stable result under retries and concurrent uniqueness
checks. The command preserves identifier case and binds its exact locale and title.
Incomplete effects must never be reported as accepted.

**Verification:** The new store test first failed on the absent service and adapter. Strict
lint, source limits, architecture, codegen drift and Go race tests passed. The full PostgreSQL
race suite passed (21.132 s) and the full native Ory race suite passed (43.732 s). Focused
restricted-role tests verify OWNER/EDITOR acceptance, exact replay, changed-payload conflict,
identifier uniqueness and refusal after actor disablement. SQL tests reject missing audit
or search and accept a disabled locale without a projection. The populated-ledger upgrade
from 01300 to 01400 preserves author receipts before accepting a tag creation.

Atlas replay and local apply passed. Atlas reported two uniqueness warnings. The new
idempotency index extends an existing unique primary key, and audit operation 7 has no rows
while its partial index is created because the previous command shape forbids that operation.

**Gate:** Tag GraphQL creation and tag edit/restore/retirement remain open. The current API
has no tag mutation mounted. The full mixed resource gate remains open in P14.

## 2026-11-07 — P04.04c3 expose tag creation in GraphQL

**What:** Mounted `createTag` with typed field errors, identifier conflicts and stable
revision receipts. The resolver maps input to the validated command and uses the existing
session, origin and local write budgets. Q-016 records the exact generated union signature
required by gqlgen.

**Why:** Tag creation needs a usable API entry point so the static editor can save one
explicit locale and safely retry the command.

**Verification:** The native test first failed on the absent GraphQL field. The full Ory
race suite then passed (41.465 s), with cookie creation, bearer replay, anonymous and foreign
origin rejection, typed identifier conflict, field validation and redacted malformed UUIDs.
Codegen drift, strict lint, architecture, source limits and Go race tests passed. The
protected-read subset passed (70.938 s) with 7,000 successes at target 100 req/s and
concurrency 20. The maximum independent VmHWM was 16,166,912 bytes (15.42 MiB). Raw evidence
is in `docs/reports/p04-tag-creation-protected-resource.json`.

**Gate:** Tag writes, public/admin reads and browser acceptance remain open. The full mixed
load remains in P14.

## 2026-11-07 — P04.04d1 define scoped tag writes

**What:** Added typed commands for shared identifier edits, localized title edits, locale
addition, scoped restore and retirement. One target selects the shared scope or an exact
locale. The application reuses the editorial transaction flow and validates each receipt
against its command before commit. MetadataHead is shared by tag and existing author
interfaces, with the existing author name retained as an alias.

**Why:** Both tag scopes need the same authority, replay and commit rules while preserving
independent versions and immutable restore sources. A shared model avoids separate policies
for every tag field. Localized writes cannot reactivate a retired tag.

**Verification:** Red tests failed on the absent commands and service. Golden fingerprints
now cover every payload form. Transaction-port fixtures exercise replay before newer-head
lookup, changed-command conflict, current-authority refusal, failed-commit redaction, stale
heads, shared restore against retirement, absent-locale addition and no-op receipt checks.
Strict lint, source limits, architecture and all Go race tests passed. Real PostgreSQL tag
creation regressions passed (1.464 s), and native author/tag GraphQL creation passed (2.278 s).

**Gate:** P04.04d2 still needs PostgreSQL acceptance and the restricted write adapter. The
new tag-write service is not mounted in the API. Public/admin reads, tag write mutations,
browser acceptance and the full P14 mixed workload remain open.

## 2026-11-07 — P04.04d2a enforce tag-write commit acceptance

**What:** Added operation 8, metadata scope 3 and closed audit actions 12–17 for scoped
tag writes. Deferred commit checks bind the current revision, active actor, matching change,
redacted audit and exact affected search projections. Unchanged receipts retain a live head
without a matching change or audit. The local readiness version follows the new migration.

**Why:** A partial save must not leave tag history, receipts and search describing different
states. Separate shared/locale result pointers preserve independent versions and stable replay.

**Verification:** Initial acceptance tests rejected the absent operation. Fifteen real
PostgreSQL cases now cover shared/localized edits and restores, locale addition, retirement,
missing audit, stale/retired projections, invalid unchanged audit, valid unchanged heads,
disabled locale and a populated upgrade preserving prior author/tag creation receipts.
Focused race tests passed (1.685 s); the full PostgreSQL race suite passed (22.639 s).
Atlas replay/local apply, sqlc/gqlgen drift, strict lint, source limits, architecture and all
Go race tests passed. Native author/tag creation through GraphQL/Ory passed (2.476 s).
An initial native test filter matched no tests; the corrected exact names above executed both.

Atlas reports two uniqueness warnings. Existing metadata scope constraints prohibit scope 3,
and the previous audit shape prohibits operation 8, so both partial indexes start empty.
The disabled-locale fixture initially tried disabling the default locale, correctly rejected
by the existing constraint; it now uses nondefault Ukrainian without relaxing that rule.

**Gate:** P04.04d2b still needs the restricted tag-write adapter and transaction acceptance.
No new tag write mutation is mounted. Browser/admin and full P14 workload remain open.

## 2026-11-07 — P04.04d2b1 persist scoped tag snapshots through sqlc

**What:** Added generated shared and localized write queries with exact expected UUID/version
checks. Shared queries edit identifiers, retire and restore retirement state. Localized queries
edit titles, add absent locales and restore exact scoped snapshots. Unchanged edits keep the
existing head without inserting a metadata change.

**Why:** The transaction adapter needs typed writes that cannot copy a foreign tag or locale,
overwrite a newer head, or reactivate a retired tag through a localized save.

**Verification:** The initial test failed on the missing generated shared query.
Real PostgreSQL tests cover changed and unchanged heads, foreign-owner/shared/localized
restore refusal, exact title/identifier restore, duplicate locale addition and retirement
followed by shared reactivation. Deferred snapshot constraints are forced inside the fixtures
before rollback. Focused race tests passed (1.277 s), and the full PostgreSQL race suite
passed (21.754 s). Generated drift, strict lint, source limits and architecture passed.

**Gate:** These queries are not API wiring or a complete command transaction. P04.04d2b2
still needs actor/tag locks, receipt replay, restricted grants and committed audit/search
acceptance. Canonical reverse-link retirement conflicts remain dependent on P06.

## 2026-11-07 — P04.04d2b2 commit scoped tag commands on the restricted role

**What:** Added the pgx/sqlc transaction adapter for shared and localized tag commands.
It locks the current actor, replays the scoped immutable receipt before reading newer heads,
locks the tag root across both scopes, resolves exact restore sources and commits the
snapshot, affected search rows, redacted audit and receipt together. Unchanged edits only
persist their stable receipt. Creation and writes share the identifier-conflict mapper.

Expanded exact column grants and the read-only authority probe for tag head updates,
retirement snapshots and the unchanged flag. The role runbook records upgrade ordering.
AGENTS.md now requires generation to finish before lint/build/test.

**Why:** Every editor command needs a confirmed commit with matching history and search.
Current authority must apply to retries as well. Limited column grants preserve append-only
history and prevent unrelated writes; startup refuses stale or excess privileges.

**Verification:** The initial test failed on the absent store; after wiring, the restricted
write failed until its exact column grants were added. Real PostgreSQL cases verify
EDITOR and OWNER writes, shared/localized no-op receipts, exact replay after later edits,
changed-payload conflict, stale heads, missing scopes, foreign restore-source refusal,
identifier collision, locale addition, retirement/reactivation and current-authority refusal.
A live pg_stat_activity/pg_blocking_pids observation verifies waiting on the owning tag lock.
A disabled-locale edit removes its prior projection. An injected deferred commit failure
returns a redacted error and no receipt, and leaves heads, search, changes and audit intact.

Focused race tests passed (1.431 s); the full PostgreSQL race suite passed (22.080 s).
The full native Ory race suite passed (42.081 s). Codegen drift, strict lint, source limits,
architecture and all Go race tests passed. One lint invocation overlapped gqlgen replacement
and observed its temporarily absent package; the sequential rerun passed. Fixture refactoring
and SQL dollar quoting errors were corrected before the final checks; no gate was weakened.

**Gate:** Tag-write mutations, tag reads/history, browser/editor acceptance and the full P14
mixed resource workload remain open. Reverse-link retirement conflicts require P06 canonical
post relations. No production role/schema change, deploy, data access or push was performed.

## 2026-11-07 — P04.04e1 expose scoped tag writes in GraphQL

**What:** Mounted editTagIdentifier, editTagTitle, addTagLocale, restoreTagShared,
restoreTagTranslation and retireTag. Shared and localized targets are distinct schema types.
The closed result union reports an accepted scope/head, invalid field, typed rejection,
stale current head or command conflict. The resolver maps to the existing application service.

Added exact input-coercion paths so malformed UUIDs return redacted BAD_REQUEST.
Handler configuration now requires authentication for every editorial service, including
previously omitted shared-author and tag-creation options. Q-017 records the seven framework
union-return diagnostics with exact paths and method names.

**Why:** The static tag editor needs explicit scope selection and stable retry/conflict
results. GraphQL must preserve the transaction policy and reject incomplete auth composition
before serving requests.

**Verification:** The native test first failed on the absent mutation. Additional red tests
caught malformed tag scalar errors classified as INTERNAL_ERROR and partial editorial
configuration accepted without auth. The corrected implementation passes real cookie/bearer
creation and writes through native Ory, the standalone API and restricted PostgreSQL.
Cases cover all six mutations, both restore scopes, locale addition, shared no-op receipts,
replay after later writes, changed-command conflict across actions, stale heads, invalid
identifier/title/version, foreign Origin, anonymous calls, wrong-scope restore and retired
write refusal. SQL assertions verify both exact localized search projections after restore.

The full native Ory race suite passed (44.589 s). Codegen drift, strict lint, source limits,
architecture and all Go race tests passed. The production API protected-read probe passed
(70.796 s): 1,000 warmup plus 6,000 measured correct responses, target 100 req/s, concurrency
20, zero failures, maximum independent VmHWM 16,404,480 bytes (15.64 MiB). The original
historical report was restored; current raw evidence is in
docs/reports/p04-tag-writes-protected-resource.json.

**Gate:** Public/admin tag reads/history, static tag editor/browser journeys and canonical
post-reference retirement conflicts remain open. The resource result covers the existing
protected-read subset with these mutations mounted; full P14 mixed acceptance remains open.
No production access/write/deploy or push was performed.

## 2026-11-07 — P04.04e2a/b read public and editorial tag detail

**What:** Added sqlc reads, application ports and GraphQL publicTagByIdentifier/adminTag.
Public selection preserves identifier case and requires one enabled exact locale and a live
tag. It returns only ID, identifier, locale and title. Editorial detail requires ReadDrafts,
retains retired tags and disabled locales, and returns separate current shared/localized
heads with a nullable exact translation. Neither path falls back to another locale.

Both scopes come from one SQL statement. Read composition requires auth for the protected
service. The shared coercion classifier now checks the root/path before applying separate
mutation and tag-selector allowlists; malformed admin UUIDs remain redacted client errors.

**Why:** Public consumers need the localized tag label, while editors need exact optimistic
heads to avoid overwriting another scope. Inspection must still support restore and missing
locale creation. The legacy Tags source and e76418c uniqueness decision confirm the shared
case-sensitive identifier and public localized title. The 926127e inverse post relation
remains a P06 requirement.

**Verification:** Public/admin native tests first failed on their absent schema fields.
Application RED failed on the missing public lookup service. Real API/Ory/restricted-SQL
cases now verify exact case and locale, absent/invalid selectors, no public revision fields,
disabled locale visibility rules, retired tag visibility, OWNER/EDITOR reads and immediate
public title changes after a committed locale edit. Anonymous/inactive local mappings fail
authentication. The initial inactive test expected FORBIDDEN; Auth.Authenticate explicitly
returns UNAUTHENTICATED for inactive mappings, and the assertion now follows that contract.
A further red test reproduced malformed selector UUIDs as INTERNAL_ERROR before correction.

The full native Ory race suite passed (44.926 s); the additional immediate-title-visibility
public read test passed separately (2.093 s). Codegen drift, strict lint, source limits,
architecture and all Go race tests passed. The production API protected-read probe passed
(70.869 s): 7,000 correct requests, no failures, target 100 req/s and concurrency 20, maximum
independent VmHWM 16,601,088 bytes (15.83 MiB). The original historical report was restored;
current raw evidence is docs/reports/p04-tag-reads-protected-resource.json.

**Gate:** Tag index/history, immutable snapshot inspection, editor/browser integration and
canonical reverse links remain open. The resource probe covers the existing mounted-schema
health/locales/viewer subset; it does not prove the final P14 content/write/media/AI mix.
No migration, grant expansion, production access/write/deploy or push was performed.

## 2026-11-07 — Share canonical metadata index cursor handling

**What:** Extracted the author index's bounded canonical cursor codec into a private
metadata-index component with a closed numeric namespace. The author wire prefix remains
authors:1: plus the exact locale and UUID. Domain-specific page errors remain unchanged.

**Why:** The tag index needs the same strict base64, UUIDv7 and locale binding without
copying a second decoder or accepting an author continuation in another resource.

**Verification:** The native author index race test passes (2.117 s), including a new
exact assertion for the existing wire format, two pages and wrong-locale refusal.
Strict lint, source limits and all Go race tests pass.

**Gate:** This refactor adds no tag endpoint. The tag index and history remain open.

## 2026-11-07 — P04.04e2c1 expose the bounded editorial tag index

**What:** Added adminTags with a default page of 20 and a maximum of 100. The single sqlc
statement uses stable UUID keyset ordering and at most first + 1 rows. Entries include shared
identifiers, retirement state and nullable exact-locale titles, including retained titles in
disabled locales. A canonical tags:1 cursor binds the continuation to its resource and locale.

Authors and tags now reuse a private typed metadata-index flow for editorial authorization,
bounds, continuation validation and page construction. Each retains its concrete DTO, SQL
port and invalid-page error. ReadDrafts checks are shared by metadata read operations.
The SQL limit conversion explicitly reserves the overscan row within int32 range.

**Why:** The static tag editor needs a bounded list that can inspect retired/incomplete tags
without locale fallback. Shared pagination keeps the same authority and continuation rules
across indexes while preserving existing author wire bytes.

**Verification:** The native test first failed on the absent field. Real API/Ory/restricted
SQL tests now verify two ordered pages, no repeated IDs, an exact final page and empty
continuation, exact cursor bytes, retired entries and absent/disabled locale titles.
Wrong resource/locale cursors, noncanonical padding, invalid page bounds and anonymous reads
are rejected. Strict duplicate detection identified repeated page orchestration; it is now
implemented once without exclusions. The overflow check guards the typed SQL overscan limit.

The full native Ory race suite passed (42.792 s), including existing author list/history/detail
regressions after shared read orchestration changed. Codegen drift, strict lint, source limits,
architecture and all Go race tests passed. The production API protected-read probe passed
(70.779 s): 7,000 correct requests, zero failures, target 100 req/s and concurrency 20,
maximum independent VmHWM 16,666,624 bytes (15.89 MiB). The historical report was restored;
current evidence is docs/reports/p04-tag-index-protected-resource.json.

**Gate:** Tag history, exact immutable snapshot reads, editor/browser integration and P06
reverse links remain open. The resource probe covers health/locales/viewer with this index
mounted; it does not establish the final P14 content/write/media/AI mix. No schema/grant
change, production action or push was performed.

## 2026-11-07 — Bound API runtime memory with measured headroom

**What:** Added an API-only 9.5 MiB Go runtime memory target when GOMEMLIMIT is unset,
retaining one processor, GOGC 25 and explicit standard environment overrides. ADR-0010
records the policy, collector cost, rollback and separation from the unchanged kernel gate.
The experiment record retains every failed and passing raw resource report.

**Why:** The pending tag-history build passed functional checks but exceeded the 16 MiB
kernel VmHWM ceiling at 17,010,688 bytes. GOGC 20 and 10 still failed, with nearly unchanged
GC counts. Go pacing source and runtime counters identified the memory-limit regime as
a separate control. A 9 MiB target passed with excessive collector work relative to 9.5 MiB.

**Verification:** Two fresh-process runs with the retained policy completed 7,000 correct
requests each at target 100 req/s, concurrency 20, 10 s warmup plus 60 s measurement.
Maximum independent VmHWM was 16,375,808 / 16,404,480 bytes (15.62 / 15.64 MiB),
p99 was 18.534 / 24.982 ms and GC counts were 1,663 / 2,263. Baseline p99 was
13.953 ms with 189 cycles; the increased collector cost is explicit. Full strict lint,
source limits, architecture, Go race, PostgreSQL integration race and native Ory race
regressions passed with this policy and pending history changes; native Ory took 47.459 s.
Generation and Atlas checksum drift checks passed.

**Gate:** These measurements include the pending tag-history schema and use the existing
health/readiness/publicLocales/viewer subset. They do not prove the final P14 content,
write, media and AI mix. No threshold, request mix, concurrency or duration was reduced.
Production deployment and full-product resource acceptance remain open. No push occurred.

## 2026-11-07 — P04.04e2c2a expose exact-scope tag history

**What:** Added protected adminTagHistory with independent shared and locale scopes,
default 20 / maximum 100 summaries, timestamp/action/head fields and descending
(version, revision ID) keyset continuation. Each SQL union branch limits work before
the final bounded union. Tag cursors bind subject, entity and locale; author cursors
retain their exact prior bytes. Authors and tags share typed pagination/summary
mechanics without sharing concrete storage ports or domain validation errors.

The restricted API role adds SELECT only for the existing tag_revisions.created_at.
The role runbook records matching role/binary upgrade and rollback; no schema migration
or additional write grant is required.

**Why:** The static metadata editor needs retained revision history for exact-scope
restore, including retired tags and disabled locales, without locale fallback or
unbounded snapshot loading. Shared mechanics prevent author/tag continuation drift.

**Verification:** The initial native test failed on the missing field; a separate RED
test reproduced malformed scope UUIDs as INTERNAL_ERROR before the coercion fix.
Real standalone API/Ory/restricted PostgreSQL tests now prove two-page history, exact
cursor bytes, independent scopes, CREATE/UPDATE/RESTORE/DELETE actions, retained
disabled/retired history, empty missing locale history, canonical timestamps, page
bounds and cross-resource/entity/locale refusal. Anonymous reads are refused.
Existing author history verifies its original cursor bytes.

Generation/Atlas checksum drift, strict lint, source limits, architecture, all Go race
tests, PostgreSQL integration race and native Ory race suite passed (Ory 47.459 s).
The resource evidence and measured API runtime policy are recorded separately in
ADR-0010 and docs/reports/p04-tag-history-resource.md; final two runs stayed within
16 MiB for the existing protected-read subset with this schema mounted.

**Gate:** Exact immutable tag snapshot inspection is P04.04e2c2b and remains open,
alongside editor/browser integration, reverse links and full P14 workload acceptance.
No production role application, data access, write enablement, deployment or push occurred.

## 2026-11-07 — Share metadata restore-header decoding

**What:** Extracted immutable summary and restore-source validation from the author
snapshot adapter into a private metadata revision header. Author fields and wire output
remain unchanged; a restore still requires a valid earlier same-scope source head.

**Why:** Tag snapshot reads require the same typed provenance validation without
coupling their result to the author DTO or copying the decoder.

**Verification:** Existing native author snapshot regression and strict Go lint pass.
**Gate:** No tag snapshot endpoint is added by this refactor; P04.04e2c2b remains open.

## 2026-11-07 — P04.04e2c2b expose immutable tag snapshots

**What:** Added protected adminTagRevision with an exact tag/shared-or-locale selector,
immutable summary and fields, and a same-scope restore source head. Shared snapshots
preserve identifier/retirement; translations preserve exact locale/title. Existing
revision tables and restricted SELECT grants suffice; schema and role scripts are unchanged.

**Why:** Editors need to compare old values and identify what a restore copied without
reading a mutable current head. The existing metadata decoder validates the restored
head as an earlier revision. Separate sqlc statements retain nonnullable identifier/title
types; a union candidate inferred incorrect nullability and was discarded before acceptance.

**Verification:** The native test first failed on the missing GraphQL field. A further
RED test reproduced malformed scope/revision UUIDs as INTERNAL_ERROR before the exact
coercion-path fix. Real API/Ory/restricted PostgreSQL tests verify initial/shared/localized
snapshots, title and identifier edits, retained DELETE snapshots, shared and locale
restore provenance, foreign entity/scope/revision absence, disabled locale access,
OWNER/EDITOR access and anonymous/inactive refusal. Old snapshots remain unchanged
after later edits, retirement and restore. The initial disabled-locale fixture attempted
to disable the default locale and was correctly rejected by the database; the test now
uses nondefault uk-UA, preserving the locale invariant.

Generation and Atlas checksum drift, strict lint, source limits, architecture, all Go race
tests, PostgreSQL integration race (24.644 s) and the full native Ory race suite (50.309 s)
pass. The production protected-read probe passed (71.099 s): 7,000 correct responses,
zero failures, target 100 req/s, concurrency 20 and maximum independent VmHWM
16,510,976 bytes (15.75 MiB). Evidence is docs/reports/p04-tag-revision-protected-resource.json.
The historical P03 report was restored unchanged.

**Gate:** Metadata editor/browser integration, canonical reverse links, external links
and full P14 mixed-workload acceptance remain open. This resource probe covers only
health/readiness/publicLocales/viewer with snapshots mounted. No production access,
role application, write enablement, deploy, container lifecycle action or push occurred.

## 2026-11-07 — P04.05a1 model normalized HTTPS targets and localized titles

**What:** Added standard-library-only ExternalLinkTarget and ExternalLinkTranslation core
values. URI normalization provides deterministic HTTPS scheme/host/port/path/escaping
identity while retaining query ordering/duplicates, path case, encoded slash, explicit
empty query and fragment identity. Invalid userinfo, raw whitespace/control/backslash,
hosts, ports, escapes and UTF-8 yield a stable target error without the input.

The specification records exact normalization semantics, import collision reconciliation
and the pending IDNA boundary. P04.05 now has explicit core/IRI/persistence/API/defaults/UI
slices. The legacy default-author hook is verified as latest updated post authors, then
latest updated author; its SQL query waits for actual P05 post persistence.

**Why:** CMS-META-003 requires normalized unique HTTPS targets, whereas legacy only checks
HTTPS and exact text uniqueness. Core identity must be explicit before database constraints,
history and import mappings encode it. Query reordering, fragment loss and slash collapsing
would merge meaningful targets. IDNA conversion belongs outside the standard-library core;
its absence here must not become an ASCII-only editor restriction.

**Verification:** RED: the focused test failed on missing constructors. GREEN: normal-form
and rejection tables, exact localized title tests, meaningful-distinction assertions and
fuzz seeds pass. Strict Go lint, source limits, architecture and all Go race tests pass.
A two-worker five-second fuzz budget completed 48,381 cases with no failures (6.012 s
including shutdown). Content-package statement coverage is 96.0%. The focused Task command
also ran all existing 70 TypeScript tests successfully. No dependency, schema, SQL grant
or GraphQL generated artifact changed.

**Gate:** This is core-value acceptance only. P04.05a2 Unicode DNS/IDNA normalization,
PostgreSQL uniqueness/history/restore, application/API, real defaults and editor/browser
acceptance remain open. No API resource claim, production action, container lifecycle
change or push is made by this slice.

## 2026-11-07 — P04.05a2 normalize international external-link hosts

**What:** Added an application URI-normalization function with a typed host-mapper port
and an IDNA adapter using nontransitional UTS 46 lookup, strict label/context checks,
Bidi validation and DNS-length verification. It replaces only the raw authority before
the core constructor; raw invalid suffixes and empty fragment/query semantics are retained.
The adapter discards partially processed SDK output on error and exposes no diagnostics.

Pinned golang.org/x/net v0.62.0, released 2026-10-27; go.mod adds only that direct dependency
and go.sum its two checksum entries. The existing x/text version is unchanged. Depguard
allows the SDK exclusively inside idnahost, with its own narrower allowlist. Application
and core import policy are unchanged.

**Why:** Unicode and ASCII A-label hosts must identify the same target without an
ASCII-only editor. Importing the SDK directly into application was correctly rejected
by depguard; the typed port keeps external dependencies at the existing adapter boundary.
Serializing the whole parsed URL would hide rejected raw spaces and drop an empty fragment.

**Verification:** RED: tests failed on the absent normalization function. Actual IDNA
SDK tests now verify case/NFC/width mapping, Unicode/punycode identity, ß versus ss,
nondefault/default ports, IPv4/IPv6, query/fragment preservation, invalid punycode,
joiners, Bidi, malformed input, missing mapper and stable input-free errors.
Strict lint, source limits, architecture and full Go race suite pass. The actual
application production dependency graph contains only the application and core packages.
Cross-package coverage through application acceptance is 100% for the IDNA adapter.
go mod verify passes; go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./... reports
"No vulnerabilities found." Official pinned SDK documentation and source were inspected.

**Gate:** P04.05b persistence, restricted transactions/API, defaults and editor/browser
acceptance remain open. This boundary is not yet mounted in API composition and adds
no new resource-acceptance claim. No production or container lifecycle action or push occurred.

## 2026-11-07 — Preserve the explicit DNS root through IDNA mapping

**What:** Keep SDK Unicode/label/context/Bidi validation and apply DNS wire-length
bounds in the existing core validator after mapping. The adapter no longer enables
the SDK VerifyDNSLength flag, whose Unicode 17 behavior rejects a terminal root dot.

**Why:** The PostgreSQL domain parity test exposed that the IDNA boundary rejected
example.com. despite the explicit target contract preserving trailing DNS dots.
Removing the dot would merge a distinct URI; weakening actual DNS bounds would be wrong.

**Verification:** New application RED tests reproduced ASCII and ideographic terminal
root-dot rejection. Both now map to the retained ASCII root dot. Additional 64-byte-label
and over-253-byte-domain cases still fail through the complete application/core path.
Strict lint, source limits, architecture and the full Go race suite pass. Dependency
versions and application/core import policy remain unchanged.

**Gate:** PostgreSQL domain implementation is still in progress separately. No API route,
resource acceptance, production action or push is added by this correction.

## 2026-11-07 — P04.05b1 enforce canonical HTTPS targets in PostgreSQL

**What:** Added the C-collated https_target text domain and pure immutable syntax
predicates in Atlas migration 20261107000200. Direct SQL must use canonical HTTPS
authority, ports, escaped components and dot-free path segments. The domain admits null;
owning target columns must declare NOT NULL. It adds no URL length cap or truncated key.

SchemaVersion advances to the exact new Atlas version for API/worker readiness.
The migration creates only a domain/functions: existing content and role grants are
unchanged. Earlier migration checksums are untouched.

**Why:** Application-only normalization would let direct SQL store alternate URI forms
before URL uniqueness and immutable snapshots are added. A reusable scalar contract
keeps current/history values consistent without placing IDNA libraries in PostgreSQL.
Column NOT NULL follows PostgreSQL domain guidance and prevents null assignment bypasses.
Component validation uses bounded regex passes rather than repeatedly copying suffixes
for every percent escape.

**Verification:** RED: native tests failed because the domain did not exist.
Actual Go/IDNA normal forms now round-trip through PostgreSQL; raw noncanonical/malformed
forms fail with 23514. Tests cover stored INSERT/UPDATE and column-null refusal, all 256
percent octets in path/query/fragment, delimiters, DNS/IP/port rules and a 96,020-byte
target. Upgrade from the previous schema preserves an existing accepted author row.
The same parity test exposed the separately committed IDNA root-dot regression.

Atlas replay reports no diagnostics; local apply and generation/checksum drift pass.
The initial full regression correctly rejected the old compiled schema version; the
exact readiness requirement is preserved with SchemaVersion updated. Strict lint,
source limits, architecture, all Go race tests, PostgreSQL integration race (23.190 s)
and full native Ory race (58.489 s) pass. Existing migration helpers were reused for
the upgrade fixture; the attempted unnecessary helper/mode refactor was discarded.

**Gate:** This verifies the scalar only. Exact long-target uniqueness/concurrency,
typed current/shared/localized snapshots, restricted transactions/API, defaults and
editor/browser acceptance remain open. Old binaries fail readiness against the new
schema; rollback/forward-fix must match the exact Atlas version, never edit revision
rows to force health. No production apply, grant expansion, API write enablement,
new resource-acceptance claim, container lifecycle action or push occurred.

## 2026-11-07 — P04.05b2 persist shared links with exact long-target uniqueness

**What:** Added external_links and typed append-only shared snapshots using https_target,
deferred composite heads and monotonic versions. A native nonunique HASH index supplies
long-text equality lookup. A fixed 256-row registry serializes URL changes; old/new buckets
are locked in order with real no-op tuple updates before a full C-collated target check.
The hash selects contention only and never defines target identity. ADR-0012 records why.

**Why:** URL identity cannot silently inherit a B-tree entry-size cap or reject different
targets because their digests collide. Shared heads need immutable fields from their first
persisted use. Volatile checks refresh Read Committed visibility after a wait; fixed
snapshots encounter the changed bucket tuple and require a complete serialization retry.

**Verification:** RED: native tests failed on the missing external_links table. Basic
native acceptance now covers 96,020-byte targets, exact duplicate refusal, retained retired
reservations, same-statement duplicates, immutable/matching heads and the fixed registry.
Observed backend lock waits cover duplicate/distinct same-bucket inserts and competing
updates under Read Committed, Repeatable Read and Serializable. Twenty concurrent inserts
leave exactly one head, snapshot and metadata change. Prior-schema upgrade preserves
existing accepted metadata.

Atlas replay/local apply/drift, strict lint/format, source/architecture, Go race and full
PostgreSQL integration race pass (latest working-tree suite 22.875 s). Full native Ory
passes on repeat (50.182 s). The first native Ory run failed two password-settings cases
with timeout/EOF (95.769 s); their focused repeat passed (2.936 s). No auth policy,
concurrency cap, request deadline or assertion was changed. The cause remains unproven
and stays open for the P14 audit rather than being hidden by the later green result.

**Gate:** Base schema/uniqueness acceptance is committed here. P04.05b2a separately records
adversarial restore and released-URL snapshot tests before closing b2. Localized title
history is b3. Restricted API grants/commands, defaults, editor/browser and full resource
mix remain open. No production apply, grant expansion, write enablement or push occurred.

## 2026-11-07 — P04.05b2a prove restore and released-target boundaries

**What:** Added adversarial shared restore and released-URL tests. A foreign source with
identical historical target/state is refused, so field comparison cannot mask an ownership
bug. Future-version sources fail deferred constraints and roll back; active/retired source
state must match. Released-target waits deliberately use different old/new lock buckets.

**Why:** Successful restore alone does not establish source ownership, prior-version
ordering or retirement semantics. Concurrent insert/update conflicts do not by themselves
prove that a released old target receives the right fresh-snapshot behavior.

**Verification:** Actual backend lock waits verify old-key release under Read Committed,
Repeatable Read and Serializable, with fixed snapshots retrying the whole transaction.
All new adversarial tests, final strict lint/format/source limits and the full PostgreSQL
integration race suite pass (22.875 s). Production source is unchanged from the base schema
commit. The Go race/architecture checks and native Ory repeat remain valid for that same
production source. Initial recovery timeout/EOF failures and the later passing repeats
are retained explicitly in docs/reports/p04-external-link-shared-verification.md and P14.

**Gate:** P04.05b2 shared/uniqueness acceptance is now verified. P04.05b3 localized history,
restricted application/API, defaults, editor/browser and final resource acceptance remain
open. No auth limits, security policy, grants, production state or push changed.


## 2026-11-07 — P04.05b3 persist localized external-link history

**What:** Added registered-locale title heads, immutable snapshots, explicit origin,
sequential versions and deferred exact snapshot checks. Restore copies a prior snapshot
from the same entity/locale into a new revision. Added native refusal, retained Unicode/
whitespace, disabled-locale retention, independent-head, future-source and populated
upgrade tests. Atlas head and API SchemaVersion are 20261107000400.

**Why:** Shared URI history cannot represent independent localized titles. Ownership and
field checks must survive direct SQL; a correct new version/pointer must still fail when
title or origin disagrees. Initial CREATE changes can group several scopes, so later
application restore must resolve the selected revision in its exact scope before using
its change provenance. A shared-only change cannot restore a locale.

**Verification:** Initial RED failed with missing external_link_translations (42P01).
Focused native acceptance passes, including exact rollback of mismatched fields with
valid new version/revision IDs. Atlas replay reports no diagnostics; local apply and
sqlc/gqlgen/checksum drift pass. Strict Go lint, gofmt/goimports drift, physical source
limits, architecture and Go race pass. Final full PostgreSQL integration race passes
(23.072 s); full native Ory race passes (54.625 s). The earlier password-settings timeout/
EOF remains documented in the shared-link verification report and P14, with no claimed
root cause or changed security policy/budget.

**Gate:** P04.05b3 SQL localized storage is verified; P04.05c restricted commands, receipts,
API, defaults and editor/browser remain open. The previous binary's exact schema check
will reject this version; rollback requires a matching forward-fixed build, not deleting
history or editing Atlas revisions. No production access/apply, API grant expansion,
container lifecycle action, resource acceptance claim or push occurred.


## 2026-11-08 — return stable GraphQL errors before canceled dispatch

**What:** Fixed nil GraphQL responses when context cancellation reaches gqlgen before
dispatch. Return the existing redacted timeout/cancellation code and trusted request ID.
Keep non-nil completed responses intact. Replaced the timing-sensitive waiting-store
unit clock with synctest without changing its one-millisecond deadline or assertions.

**Why:** The P04.05c1a race run exposed zero store calls and no error envelope. The
unchanged focused case passed 100 repetitions; deterministic pre-expired/canceled
requests then reproduced the missing envelope. Pinned executor source returns nil
at that boundary. A finished response must survive later cancellation, avoiding a
false ambiguous result for work that has already completed.

**Verification:** Both deterministic cases failed RED before the fix. Waiting-store,
pre-dispatch and completed-data boundaries pass 100 race-enabled repeats. Strict lint/
format/source limits, architecture, Go race and codegen drift pass. Full PostgreSQL/Ory
race regressions pass at 23.404/47.769 s. The current verified working tree also passes
the fixed protected-read load: 7,000 correct responses, maximum recorded VmHWM
16,121,856 bytes, target 100 req/s and concurrency 20. See the cancellation report and
retained raw JSON for binary fingerprint, percentiles and exact scope.

**Gate:** Cancellation behavior is verified. The shared typed tag/link command component
is committed separately. External-link restricted commands/API, browser acceptance and
full P14 load remain open. The older native password-settings timeout/EOF remains
unresolved; no security policy, resource limit, request budget or production state changed.


## 2026-11-08 — P04.05c1a bind external-link create input and fingerprint

**What:** Added the immutable ExternalLinkCreation value from a command UUID, canonical
HTTPS target and required exact-locale title. Added golden SHA-256 and canonical retry/
exact-value/zero-component tests. Shared only tag/link validation and length-framed
fingerprint mechanics in an unexported generic component; concrete getters and command
types remain separate. Tag fingerprint bytes remain unchanged.

**Why:** The pinned legacy collection and de4c375 history require a global unique target
plus localized required title. Stable idempotency must bind accepted normalized content
without conflating command IDs or rewriting exact display text. Default-all lint found
duplicated typed command mechanics; common validation/framing removes that duplication
without suppressions or arbitrary changes to the lint threshold. Invalid core create
values now use one private metadata-title error; application/GraphQL error contracts
remain unchanged.

**Verification:** RED: focused compilation failed on the absent create type/constructor.
GREEN: golden digest, command-ID independence, canonical target equivalence, exact locale/
title/query/fragment distinctions and all zero-component refusals pass. Existing tag
golden digest and real accepted create/replay behavior pass. Strict lint/format/source/
architecture, full Go race and codegen/checksum drift pass. Core content coverage is
96.3%. Full native PostgreSQL/Ory race regressions pass at 23.404/47.769 s. The same
verified working tree's protected-read resource probe passes with 7,000 correct responses
and maximum recorded VmHWM 16,121,856 bytes; raw evidence and scope are retained in the
GraphQL cancellation report. That independent regression fix is a separate commit.

**Gate:** P04.05c1a core command is verified. Fresh application authority/replay/commit
policy is c1b; strict receipts, audit, restricted SQL transactions and GraphQL remain
pending. No new runtime API field/grant, schema change, production write or push occurred.


## 2026-11-08 — P04.05c1b authorize external-link creation and stable replay

**What:** Added a narrow transaction-owning external-link create port, typed initial-head
receipt and application service. Reused the editorial flow, wired once at construction.
Added explicit URI-taken/invalid/unavailable errors and policy fixtures for OWNER/EDITOR,
anonymous/inactive/missing/wrong actors before replay, fingerprint conflict, each storage
failure, failed commit, malformed receipt, canceled/unbounded context and invalid service/
command values. Completed receipts are withheld whenever acceptance fails.

**Why:** A session observation cannot replace locked current authority, and a previously
accepted command cannot bypass later disablement. Identical retries must return the
original receipt; new URI conflicts remain typed while private infrastructure details
never enter printable application errors. Port fixtures isolate these application
decisions; they cannot establish PostgreSQL rollback or runtime database privileges.

**Verification:** RED: the focused suite failed to compile on absent service/receipt/port
types. Focused race fixtures now pass. Strict default-all lint, format/source limits,
architecture, full Go race and sqlc/gqlgen/Atlas checksum drift pass. All four new service
functions have 100% statement coverage. The whole application package reports 75.4%;
the final repository coverage gate remains open. No native integration or memory result
is claimed for the unmounted link service. The existing API composition is unchanged.

**Gate:** P04.05c1b application policy is verified. c2a adds operation 9 CREATE_EXTERNAL_LINK,
audit action 18 and target type 5 with typed receipt fields/deferred acceptance while
preserving operation 1–8 rows on upgrade. c2b generates native query paths and c2c proves
restricted transaction/replay/concurrency/rollback. GraphQL, editor/browser, defaults,
full P14 mix and the prior native password-settings issue remain open. No production
state, grants, container lifecycle, push or approved quality constraint changed.


## 2026-11-08 — P04.05c2a enforce native external-link create receipts

**What:** Added Atlas 20261108000100 with operation 9, typed initial root/shared/locale
receipt fields and audit action 18 / target type 5. Deferred checks bind active editorial
actor, same-entity initial current snapshots, human CREATE provenance and exact actor/
command ID to a completed receipt and one empty-metadata audit. Existing operation/action
codes retain their meanings. Added native bundle/shape/rollback and four populated
upgrade groups covering all old operation codes 1–8 and retained link heads/history.

**Why:** A typed application receipt must not become durable without every related
effect. Cross-entity revisions and arbitrary audit payloads must fail even under direct
schema-owner SQL. Extending a shared ledger must preserve accepted identities, authority,
author and tag commands rather than merely replaying an empty database.

**Verification:** RED: operation 9 failed idempotency_known_operation before migration.
GREEN: complete/disabled-registered-locale bundles commit. Pending, missing audit, foreign
locale snapshot, wrong command and inactive actor bundles fail deferred acceptance and
leave zero content/history/receipt/audit rows. Unknown operation, partial or unrelated
results and extra audit payload/subject fields fail CHECK; duplicate audit fails 23505.
Populated before/after JSON and actual operation-code arrays prove retention of all
eight prior operations, audit records and link heads/title/snapshots, then new creation.

Atlas Community replay/local apply/checksum and sqlc/gqlgen drift pass. Replay retains two
MF101 advisories: the new receipt unique key contains an already unique primary key,
and the audit partial index selects operation 9 while the old audit shape still prohibits
that operation. Existing data therefore cannot violate either added index; populated
upgrade corroborates this. No diagnostic suppression or lint configuration changed.
Strict Go lint/format, physical source limits, architecture and full Go race pass.
Full PostgreSQL/Ory integration race suites pass at 23.053/48.552 s.

**Gate:** c2a schema-owner acceptance is verified. The local database and SchemaVersion
are now 20261108000100; older binaries expecting 20261107000400 refuse readiness.
Use a matching forward-fixed build rather than deleting history or editing Atlas rows/
checksums. c2b native sqlc query binding, c2c restricted transactions/grants, c3 GraphQL,
editor/defaults and full P14 resource/recovery acceptance remain open. The earlier
native recovery timeout/EOF remains unresolved. No production apply/access, API write
grant expansion, container lifecycle action, new memory claim or push occurred.


## 2026-11-08 — P04.05c2b generate and verify external-link creation queries

**What:** Added sqlc-authored operation-9 claim/receipt/create/audit/completion queries and
regenerated their pgx types. One creation CTE writes a shared head/snapshot and one
required locale head/snapshot under a single human CREATE change. Added real SQL tests
for core fingerprint binding, a 96,020-byte URI, exact Unicode/whitespace title, pending
receipt exclusion, actor/command isolation, one-time completion and failure rollback.

**Why:** Application ports need a parameterized typed persistence path before restricted
store composition. A claim must not appear completed early or escape an invalid creation.
Long-target uniqueness must survive the actual generated insert rather than only a raw
schema fixture. Invalid SQL fixtures deliberately bypass core construction to verify
PostgreSQL rejects an unregistered locale, non-HTTPS/noncanonical target and blank title.

**Verification:** RED: focused native tests failed compilation on absent sqlc methods/
parameter types. Generated queries now commit/read exact IDs and core fingerprint bytes.
Completion returns one row then zero. Duplicate claim and target fail 23505; the target
error identifies external_links_target_url_key. Invalid locale fails 23503; invalid
URI/title and missing-audit commit fail 23514. Failed transactions leave no new root,
snapshot, metadata change, receipt or audit; an existing accepted bundle remains intact.
Strict default-all lint, format/source limits, architecture, full Go race and sqlc/gqlgen/
Atlas checksum drift pass. Full PostgreSQL/Ory integration race passes at 25.615/50.858 s.

**Gate:** c2b schema-owner query binding is verified. c2c must wire the application store
and explicitly prove restricted write privileges, actor locking, stable replay/conflict,
contention and failed-commit behavior. GraphQL, editor/defaults, new mutation resources
and final P14 remain open. The older native recovery timeout/EOF is still unresolved.
No migration, API grant expansion, production state, container lifecycle or push changed.

## 2026-11-13 — Draft the restricted link creation store

**What**

Bound link creation to the existing PostgreSQL transaction and actor-lock helpers. Added
column grants and a matching readiness allowlist for creation and the URL bucket update.
Added native tests for replay, fresh actor authority, observed lock contention, deferred
commit failure and denied history and registry operations.

**Why**

The restricted database session needs explicit privileges for the invoker triggers. The
store returns receipts after commit and uses the actor row to serialize command retries.

**Verification**

Both configured Docker sockets were unavailable. Codegen, lint and native tests
are pending in the cms-go devcontainer. The worktree is awaiting these checks before commit.

The contention test now observes the blocking backend from a separate connection.
Each poll gets a fresh pg_stat_activity snapshot while the owner transaction keeps the
actor lock. The readiness matrix also covers a missing bucket UPDATE grant and an
extra UPDATE grant on the link target. Both Docker endpoints still fail to connect.

After resuming, OrbStack answered but the existing cms-go app and PostgreSQL containers
were stopped. The restricted store test now reads back the committed fingerprint and
all three revision/identity IDs through the restricted connection. Runtime verification
awaits the owner opening cms-go in its devcontainer.

The concurrent replay test now waits for both restricted commands to reach the actor
lock before releasing it. This excludes a sequential replay from satisfying the test.

**Verification after startup**

The owner authorized the global devcontainer startup rule for this goal. The installed
CLI started the existing app and PostgreSQL containers. Regenerated sqlc and verified
drift. Reused receipt decoding and UUID allocation across link and tag creation to
resolve strict lint findings. Formatting, lint, source and architecture checks, and
the Go race suite passed. The first full PostgreSQL run found an empty local schema.
Atlas applied all 29 migrations and the rerun passed in 26.393 seconds. Native Ory
passed in 48.293 seconds.

**Gate**

The restricted PostgreSQL creation store is verified. GraphQL mutation wiring and
resource measurements follow in c3.

## 2026-11-13 — Expose external link creation through GraphQL

**What** — The standalone API exposes createExternalLink through the restricted
PostgreSQL creation store. The API injects the IDNA host mapper at composition.
The generated union distinguishes a receipt, invalid input, rejection and command
conflict. The public adapter check explicitly requires the existing IDNA adapter.

**Why** — Editors need one entry point for HTTPS normalization, exact localized titles,
and durable retries. The application service owns authorization and returns a receipt
after the store commits.

**Verification** — The native Ory test first failed with BAD_REQUEST before the
mutation was wired. Both native link creation tests then passed. They cover cookie and
bearer sessions, IDNA replay, target and command conflicts, invalid input, and a
deferred commit failure followed by a successful retry. The protected read probe
passed with 7,000 successful responses and peak VmHWM 16,457,728 bytes. The measured
workload exercises live, ready, publicLocales and viewer with the mutation mounted.
See docs/reports/p04-link-creation-protected-resource.json.

The focused native Ory race suite also verified that a valid bearer session cannot
create a link without an active CMS mapping. The same command succeeds after the
mapping is reactivated. Formatting, source limits and Ory integration lint passed.
The full native Ory race suite passed in 50.015 seconds.

**Gate** — Full lint requires an owner decision on the exact ireturn diagnostic for
CreateExternalLink. The generated gqlgen MutationResolver requires its union return
type. Automatic approval review rejected the attempted lint policy change. The
configuration and constraints retain their committed settings.

## 2026-11-13 — Query the public external link in one exact locale

**What** — Add the typed FindPublicExternalLink query and verify it under the
restricted API role using a committed link with its initial translation.

**Why** — A public reader needs the stable link ID, canonical target and exact title.
Filtering the enabled locale and live head in SQL keeps unavailable links out of
public results. The query uses existing grants.

**Verification** — Exact title, missing translation, disabled locale and retired link
passed in the PostgreSQL race suite (26.583 s). Formatting, source limits, sqlc drift
and strict PostgreSQL integration lint passed. Application and GraphQL wiring follow.

## 2026-11-13 — Expose the public external link query

**What** — Connect publicExternalLink to the bounded PostgreSQL pool through a
read port. The GraphQL selector pairs a UUID with the required locale. The response
contains only the link ID, canonical target, locale and exact title.

**Why** — Public consumers need the same normalized target accepted at creation
and an exact localized title. The selector follows the existing metadata contract.

**Verification** — The native test failed with BAD_REQUEST before wiring. The full
native Ory race suite passed after wiring in 51.536 s. It exercises real Ory creation
and anonymous exact-locale reads through the restricted PostgreSQL role. Go race,
format, source and architecture checks, Ory integration lint and generation drift passed.
Full Go lint reports only the pending createExternalLink ireturn decision.

## 2026-11-13 — Expose editorial external link detail

**What** — Add adminExternalLink through the existing editorial authorization policy
and restricted PostgreSQL role. One statement returns shared fields and the optional
exact-locale title with its own revision head. Reuse nullable title-head validation
for link and tag projections.

**Why** — Editors need optimistic edit tokens for each scope and must be able to
inspect retired links and stored titles in disabled locales.

**Verification** — The native GraphQL test first failed with BAD_REQUEST before
wiring. It now verifies anonymous denial, exact titles, absent translation and
link, disabled locale, and independent heads after retirement. Full native Ory
race passed in 51.683 s after sharing title-head validation. Go race, codegen drift,
format, architecture, source limits and adapter lint passed.

## 2026-11-13 — Read external link revision history in PostgreSQL

**What** — Add a typed history query and adapter for one exact shared or localized
scope. Page by descending version, which is unique within each scope. Use the
existing metadata action decoder and grant SELECT on both revision timestamps.

**Why** — Editors need immutable revision summaries to select a snapshot for
comparison or restore. Retired links and disabled locales retain their history.
Column grants keep snapshot writes unavailable to the API role.

**Verification** — The integration test initially failed because the query did
not exist. Full PostgreSQL race passed in 25.305 s after SQL and grant changes.
The final focused adapter test passed in 1.265 s. It verifies scope isolation,
pagination, action and time decoding. Formatting, source limits, sqlc drift and
PostgreSQL lint passed. GraphQL history and snapshot detail are still pending.

## 2026-11-13 — Expose editorial external link history

**What** — Add adminExternalLinkHistory through the existing editorial authorization
and metadata history policy. The cursor binds the link ID and shared or locale scope.

**Why** — Editors need paginated immutable revision summaries before selecting a
snapshot to compare or restore. The existing authorization and request budgets
apply to the new query.

**Verification** — The native test returned BAD_REQUEST before wiring. It now
verifies anonymous refusal, two shared pages, exact disabled-locale history and
cross-scope cursor rejection. Full native Ory race passed in 49.449 s. Go race,
codegen drift, format, source limits, architecture and Ory adapter lint passed.
The full lint gate still reports the pending createExternalLink ireturn diagnostic.

## 2026-11-13 — Expose immutable external link snapshots

**What** — Add adminExternalLinkRevision with one typed PostgreSQL query for the
selected shared or localized scope. Decode revision metadata and the restore source
with the existing metadata rules.

**Why** — Editors can compare historical targets, retirement state and exact localized
titles before restoring. Link and locale predicates bind both the snapshot and its source.

**Verification** — Native GraphQL initially returned BAD_REQUEST before wiring. It now
checks historical fields, disabled locales, wrong scopes and anonymous refusal.
The restricted PostgreSQL test proves same-scope restore source identity and version.
Full PostgreSQL and native Ory race suites passed in 25.979 s and 53.216 s. Go race,
format, source limits, architecture, codegen drift and both integration linters passed.
Full Go lint still reports the pending createExternalLink ireturn diagnostic.

## 2026-11-13 — Type the external link restore command

**What** — Validate shared or exact-locale restore commands in Go core. The command
binds the link UUIDv7, expected revision UUIDv7 and positive version, and source
revision UUIDv7. Its versioned fingerprint excludes the separate retry key.

**Why** — A retry can replay the same request, and changes to the scope, expected
head or source must conflict under the same retry key.

**Verification** — The focused tests failed before the command existed. Full Go race,
format, source and architecture checks passed after implementation. The final focused
race tests verify validation and fingerprint changes. Full Go lint still reports only
the pending createExternalLink ireturn diagnostic. Restore writes and API remain open.

## 2026-11-13 — Guard transactional external link restores

**What** — Reuse the editorial command flow for external link restores. Recheck the
locked actor before replay, and compare both revision ID and version of the locked
scope on new requests. Only shared restores may proceed on a retired link.

**Why** — A retry must preserve the original receipt, while an outdated edit must
return the current head. An accepted restore always appends a new revision. Return
the receipt only after commit and redact infrastructure errors.

**Verification** — Focused tests failed before the service existed. Full Go race,
format, source limits and architecture checks passed. Port tests cover stale and
retired scopes, fresh authority before replay, fingerprint conflict, invalid receipts
and failed-commit redaction. Full Go lint reports only the pending createExternalLink
ireturn diagnostic. PostgreSQL acceptance and GraphQL wiring remain open.

## 2026-11-13 — Apply external link restore snapshots in SQL

**What** — Add sqlc statements that copy an exact historical source into the shared
or localized head and append its revision and metadata change atomically. Both
statements require the expected revision ID and version.

**Why** — Restore must preserve historical values and scope while rechecking the
current head and canonical URL uniqueness. The existing uniqueness trigger governs
shared target changes, including restore.

**Verification** — The native tests failed before SQL generation. They now prove
wrong-scope rejection, stale-head rejection, exact title restoration, independent
locale heads and duplicate-target refusal followed by success after release.
Full PostgreSQL race passed in 23.367 s. Formatting, source limits, sqlc drift and
PostgreSQL lint passed. Tests use the schema owner. Restricted grants, durable
receipt and audit, and GraphQL write wiring remain open.

## 2026-11-13 — Enforce committed external link restore receipts

**What** — Atlas 20261113000100 adds restore operation 10, audit action 19 and a
deferred check that validates the active actor, exact current restored snapshot
and matching audit before commit. The typed result contains a link and one revision.

**Why** — A retry needs durable evidence of the accepted restore. The database
must roll back the head and history when the receipt or audit is inconsistent.

**Verification** — The new test failed before operation 10 was enabled. It now
proves commit success and rollback for missing audit or an unrelated revision.
Populated upgrade preserved receipts and audit for operations 1–9. Atlas replay,
local apply, source/format checks, sqlc drift and strict PostgreSQL lint passed.
Full PostgreSQL race passed in 23.554 s. Atlas MF101 remains unsuppressed. The
partial index is built while the old audit shape still prohibits operation 10.
Restricted store, writer grants and GraphQL acceptance remain open.

## 2026-11-13 — Commit external link restores under the API role

**What** — Add the restricted restore adapter and sqlc queries. Lock the actor and
owning link, append the selected snapshot, insert the audit, and complete the receipt
in one transaction. Read replay state from the immutable result revision.

**Why** — Exact retries must return the original result after the current head changes.
Column grants allow the intended head updates and preserve immutable history and keys.

**Verification** — The focused test first failed because the adapter was absent. Full
PostgreSQL race passed in 24.614 s. It covers both scopes, replay and command conflict,
deferred commit rollback followed by retry, audit count, and readiness rejection for
missing or extra grants. sqlc drift, format, source limits, architecture and PostgreSQL
lint passed. GraphQL restore wiring remains open.

## 2026-11-13 — Expose external link restore in GraphQL

**What** — Mount restoreExternalLink with one typed target for shared or exact-locale
restore. Map committed receipts, stale heads, invalid fields and rejections to the
closed GraphQL result union. Use the existing Origin and authorization gates.

**Why** — Editors can restore a selected snapshot against the observed head and
retry safely after an interrupted response.

**Verification** — The native test failed before mounting. It now covers both
scopes, exact replay, stale head, changed-command conflict and Origin/session
refusals. Full native Ory race passed in 52.494 s. Go race, codegen drift, source
limits, formatting and Ory integration lint passed. Full Go lint reports two
ireturn diagnostics required by the createExternalLink and restoreExternalLink
gqlgen signatures. The lint rules and constraints are unchanged.

## 2026-11-13 — Measure the API with external link restore mounted

**What** — Run the existing protected Linux probe with the restore-enabled binary.
Store the raw result in `docs/reports/p04-link-restore-protected-resource.json`.
Record the remaining external link writes in P04.05c4 against the pinned legacy code.

**Why** — The API must stay within the memory limit as GraphQL operations are added.
The protected subset tracks regression risk before full mixed-workload acceptance.

**Verification** — `task test:load:auth` passed in 70.853 s. The API handled 1,000 warm-up
and 6,000 measured requests without failures, with concurrency 20 and 99.995 measured req/s.
The maximum sampled VmHWM was 16,457,728 bytes at warm-up. The final observation
was 16,248,832 bytes. The mix was live, ready, publicLocales
and viewer. The probe did not execute link mutations. P14 remains open.

## 2026-11-13 — Type external link editing commands

**What** — Add target edit, title edit, locale addition and retirement commands.
Reuse the observed-head type and validation from restore. A locale addition carries
an absent head. Fingerprints bind action, link ID, scope, expected head and exact payload.

**Why** — Equivalent HTTPS targets should retry identically. Changes to title bytes,
scope, action or expected head must conflict under the same retry key.

**Verification** — Core tests failed before the constructors existed and passed after
implementation. Full Go race passed, followed by final content race, strict core lint,
format, source and architecture checks. The application and persistence paths for
these commands remain open.

## 2026-11-13 — Guard scoped external link writes

**What** — Use the existing editorial transaction flow for target/title edits,
locale addition and retirement. Check the locked scope and enabled locale on a
new write. Check actor authority before replaying an immutable receipt.

**Why** — An obsolete head, a present locale on add, or a disabled locale must
prevent a new write. A committed result must remain replayable after locale changes.

**Verification** — The policy test failed before implementation and now covers
existing-locale conflict, disabled locale, withheld failed-commit receipt and replay.
Full Go race, application lint, format, source and architecture passed. PostgreSQL
write acceptance and the GraphQL transport remain open.

## 2026-11-13 — Save external link edits as scoped PostgreSQL revisions

**What** — Add sqlc statements for target edits, exact title edits and missing locale
addition. Each statement updates only its scope and appends the matching immutable
snapshot and metadata change in one statement.

**Why** — Shared target changes must recheck canonical uniqueness. A title edit must
use the observed revision, and locale addition must refuse disabled or existing scopes.

**Verification** — The new integration tests failed before code generation and passed
after SQL was added. They verify stale writes, duplicate targets, exact title bytes,
independent heads, disabled locale refusal and duplicate addition. Full PostgreSQL
race passed in 38.904 s. Formatting, source limits, sqlc drift and strict PostgreSQL
lint passed. These tests use the schema owner. Restricted receipt/audit wiring and
commit-stable locale eligibility remain open.

## 2026-11-13 — Enforce receipts for external link editing

**What** — Add operation 11 and typed audit actions 20–23 in Atlas 20261113000200.
At commit PostgreSQL checks the active actor, selected current revision, matching
change and audit. Localized commands also require an enabled locale and live link.

**Why** — A receipt must identify the exact accepted write. An audit for another
action or a disabled locale must roll back the revision and receipt together.

**Verification** — The new test failed before operation 11 existed. The accepted
title edit, missing or wrong audit, and disabled-locale rollback pass. The populated
upgrade fixture preserves the existing receipt and audit ledger. Full PostgreSQL
race passed in 24.456 s. Local Atlas apply/replay, sqlc drift and integration lint passed.
MF101 remains visible. The old audit constraint excludes operation 11 while its
partial unique index is built. Restricted adapter and GraphQL wiring remain open.

## 2026-11-13 — Commit scoped external link writes under the API role

**What** — Add the restricted writer, immutable replay, audit and retirement SQL.
Atlas 20261113000300 pairs a shared transaction advisory lock on localized writes
with an exclusive lock before registry changes. Readiness includes the exact
SELECT grant on translation origin required by the deferred receipt check.

**Why** — Locale eligibility must stay stable through commit without granting
the API any write permission on the registry. Retirement must preserve history.

**Verification** — The locale lock test failed before SQL generation. A concurrent
registry update now times out on the lock and succeeds after release. Real API-role
target edit, locale add, retirement and replay passed. Full PostgreSQL race passed
in 23.930 s. Atlas replay and local apply, sqlc drift, format, source limits and
strict PostgreSQL lint passed. GraphQL and P06 reference guards remain open.

## 2026-11-13 — Expose scoped external link edits through GraphQL

**What** — Wire shared target edit, exact-locale title edit and locale addition
to the scoped writer. Return typed receipts, stale heads, input errors and rejections.

**Why** — The editor needs the committed revision for its next write. Reusing
the same authorization, optimistic checks and immutable receipts preserves that
contract across a retry. Retirement still depends on the P06 published-reference guard.

**Verification** — Go race, formatting, source limits, sqlc and gqlgen drift, and
Atlas validation passed. The full native Ory race suite passed in 51.971 s and covers
IDNA readback, exact title, replay, disabled locale and unauthenticated refusal.
Full Go lint reports six `ireturn` diagnostics across creation, restore and edit
resolvers. The lint gate and mixed resource acceptance remain open.

## 2026-11-13 — Measure protected reads with link edit mutations mounted

**What** — Run `task test:load:auth` in the matching Dev Container and save the
observed metrics in `docs/reports/p04-link-write-protected-resource.json`.

**Why** — The larger API binary and resolver wiring share the same process budget
as authenticated reads. This probe checks the previous read workload with the
current build before mixed acceptance.

**Verification** — All 7,000 requests succeeded over 10 s warm-up plus 60 s
measurement, at target 100 req/s and concurrency 20. The API peaked at 16,896,000
bytes VmHWM, exceeding the 16 MiB limit by 118,784 bytes. The previous report
was preserved. The read workload does not exercise the new mutations. The cause
of the peak remains unverified, and full mixed resource acceptance remains open.

## 2026-11-13 — Verify scoped external link conflicts through native Ory

**What** — Extend the API integration case for altered retries, stale shared
heads and zero expected versions. Verify the accepted address via public readback.

**Why** — The editor must distinguish a retry conflict from a stale edit so
it can display the current head and retain the user's pending changes.

**Verification** — The full native Ory race suite passed in 52.095 s. The tagged
strict Ory lint reported zero issues. Formatting and source limits passed. The
existing full Go lint and protected resource gates remain open.

## 2026-11-13 — Reproduce the link-write API memory miss

**What** — Repeat the protected read workload in a fresh process with the
default 9.5 MiB runtime target, then test a 9 MiB environment override.

**Why** — Reproduce the kernel peak before tuning. Compare the candidate
against the same 7,000 requests, concurrency 20 and target 100 req/s.

**Verification** — The default repeat peaked at 16,941,056 bytes and failed the
16 MiB gate. The first 9 MiB run peaked at 16,752,640 bytes, leaving 24,576 bytes
of headroom. All requests passed in both runs. Final GC counts were 3,207 and
4,934 and measurement p99 was 23.250 ms and 44.474 ms, respectively. The
candidate failed on a fresh-process repeat at 16,846,848 bytes, with 5,277 GC
cycles and 49.098 ms p99. All 7,000 responses were correct. Keep the existing
runtime default and profile allocation or resident-memory sources before further
tuning. Raw reports are `p04-link-write-protected-repeat.json`,
`p04-link-write-protected-limit9.json` and
`p04-link-write-protected-limit9-repeat.json`.

## 2026-11-13 — Sample resident memory during protected reads

**What** — Run the same protected read probe with the default runtime policy.
Sample the owned API child's `/proc/<pid>/status` every second and
`smaps_rollup` every fifth sample. Retain the aggregate counters in
`docs/reports/p04-link-write-protected-rss*.{json,txt}`.

**Why** — Go counters describe runtime-managed memory. Resident file mappings
also contribute to the kernel budget. Use their breakdown to direct profiling.

**Verification** — All 7,000 requests succeeded. VmHWM reached 17,526,784 bytes
and the resource check failed. At the first sample with that high-water mark,
current RSS was 16,676 KiB. The status counters recorded 10,764 KiB file-backed,
5,912 KiB anonymous and zero shared memory. The corresponding smaps rollup
recorded 10,748 KiB file PSS and 5,912 KiB anonymous PSS. These are snapshots
near the peak. Attribution of the transient peak still requires evidence.
Correct the earlier restore report summary to use the maximum across its
observations. Preserve both raw reports and the unchanged kernel ceiling.

## 2026-11-13 — Compare API binary size with inlining disabled

**What** — Build Linux arm64 candidates with Go 1.27.3 and the production build
tags. Change only the scope of compiler inlining. Compare sizes with the
12,452,000-byte production baseline.

**Why** — File-backed mappings accounted for most sampled RSS near the peak.
A smaller binary is a candidate for more headroom under the kernel limit.

**Verification** — The generated GraphQL package alone yielded 12,386,464 bytes.
All first-party packages yielded 12,255,392 bytes. Disabling inlining for the
API and all its dependencies yielded 11,337,888 bytes. That candidate passed
the first protected read run at 16,068,608 bytes VmHWM, with 7,000 correct
responses, 4,002 GC cycles and 28.583 ms measurement p99. The experiment used
the same runtime settings and request mix. See
`docs/reports/p04-link-write-protected-noinline.json`.

**Decision** — Keep the explicit `-gcflags=all=-l` flag for API builds in Taskfile
and Woodpecker. The experiment repeat passed at 15,953,920 bytes with p99
26.647 ms. The default Taskfile build without environment overrides passed at
15,982,592 bytes with p99 50.945 ms. All runs completed 7,000 correct responses.
The p99 measurements varied and do not establish a latency improvement.
`task ci:check` passed locally. Remote CI and P14 mixed acceptance remain open.
See the raw `p04-link-write-protected-noinline-repeat.json` and
`p04-link-write-protected-build-default.json` reports.

## 2026-11-13 — Verify the API build and lock static admin dependencies

**What** — Verify the API build after the inlining change and lock Next 16.4.5,
React and React DOM 19.3.1, and their 19.3.0 type packages for the admin workspace.

**Why** — The patched Next version has cleared the seven-day workspace rule.
The latest bug-fix release, 16.4.6, reaches seven days on November 16. This
unblocks the static export with an eligible version. See the
[security release](https://github.com/vercel/next.js/releases/tag/v16.4.5) and
[follow-up release](https://github.com/vercel/next.js/releases/tag/v16.4.6).

**Verification** — Frozen pnpm installation passed. Full `pnpm audit` reported
no known vulnerabilities. The Next CLI reported 16.4.5. TypeScript and all 70
existing frontend tests passed. Codegen and Atlas validation passed. Full
PostgreSQL integration race passed in 24.880 s. Full native Ory integration race
passed in 55.757 s against the default API build with `-gcflags=all=-l`.
The real Next export and browser checks remain open.

## 2026-11-13 — Build the first static administration route

**What** — Configure a Next.js export at `/admin/` with trailing-slash routes.
Add a shadcn Card, a keyboard skip link, legacy neutral light/dark tokens and a
session status that uses the existing same-origin GraphQL viewer query.
Add `task build:admin` and typecheck handwritten TSX with the strict base config.

**Why** — Verify a real export with browser JavaScript before wiring Go delivery.
The system color scheme selects the palette on first paint without a theme script.

**Verification** — Next emitted the root page, CSS, JS and a static 404. The
existing manifest producer accepted the root HTML, six inline script hashes
and 11 assets. Strict TypeScript, physical source limits and 70 frontend tests
passed. Biome reports only the four framework-required default exports.
A narrow applicability decision, Go bundle mount, client navigation, 404
delivery, browser/CSP checks and mounted resource measurement remain open.

## 2026-11-13 — Mount the real Next export in the API integration test

**What** — Generate the manifest after `next build`, list the emitted static
assets and hash them with the existing producer. Add an integration task that
mounts the bundle in the standalone API with native Ory and PostgreSQL.

**Why** — The deployable export needs the integrity and CSP metadata from the
same build. The runtime test exercises the exact files the build produced.

**Verification** — The test first failed because the build did not create
`cms-admin.json`. After wiring, it passed under the race detector and verified
the exact HTML, one referenced JavaScript asset and refusal to serve the
manifest. Strict TypeScript and source limits passed. The build-only tool
passes Biome's warning gate. Biome emits an informational diagnostic for its
bounded sequential file read. Full admin lint still awaits the Next default
export decision. Browser/CSP, 404 and navigation delivery remain open.

## 2026-11-13 — Serve the exported Next 404 with the correct HTTP status

**What** — Hash the exported 404 in the build manifest. Go serves it for
unknown page paths with HTTP 404, no-store and the page's CSP hashes.
Unlisted assets and malformed paths use the plain response.

**Why** — A direct link to an unknown admin page should show the built error
page while preserving its HTTP status and the asset allowlist.

**Verification** — The executable integration test first received the plain
404 instead of the built HTML. It now verifies exact 404 bytes and a plain
404 for the private manifest. The real-export race test passed in 1.400 s.
Focused transport race, strict lint for both changed Go packages, format,
strict TypeScript and source limits passed. Browser execution of the page
and client navigation remain open.

## 2026-11-13 — Measure protected reads with the actual Next export mounted

**What** — Add `task test:load:admin-export`. Build the export and pass its
absolute path to the owned API process. Save the mounted probe's report
separately from the existing API-only baseline.

**Why** — Startup validation and the mounted bundle affect the process memory
budget. Run the same protected read profile to measure that configuration.

**Verification** — Fresh-process runs peaked at 16,117,760 and 16,060,416 bytes
VmHWM against the 16 MiB gate. Each completed 1,000 warm-up and 6,000 measured
requests at target 100 req/s and concurrency 20 with no failures. The final
Taskfile run measured 99.993 req/s. Strict lint for the load and tagged Ory
packages, focused validation race test, format and source limits passed.
See `p04-admin-export-protected-first.json` and
`p04-admin-export-protected-resource.json`. The load issues live, ready,
publicLocales and viewer requests. Browser delivery and P14 mixed acceptance
require their own verification.

## 2026-11-13 — Verify the static admin in Chromium

**What** — Pin Playwright 1.65.0 for development and add `task test:browser`.
It builds and mounts the real export, starts the standalone API and opens
the root page with headless Chromium at a 390-pixel viewport and dark preference.

**Why** — HTTP checks prove delivery. Chromium verifies that the page scripts
run under Go's CSP and complete the same-origin GraphQL viewer request.

**Verification** — Chromium observed the viewer response and the Signed out
state. The root response had script hashes without unsafe-inline. The keyboard
skip link focused the main content, and the missing page rendered at HTTP 404.
The browser task passed. Strict TypeScript, tagged Go lint, format and source
limits passed. Client navigation, signed-in browser flows, accessibility audit
and broader visual acceptance remain open.

## 2026-11-13 — Verify responsive admin themes and axe accessibility

**What** — Add desktop light and mobile dark profiles to the browser test.
Check the rendered body palette and horizontal bounds. Pin the development-only
axe Playwright integration at 4.14.0 and run it on the root page in both profiles.

**Why** — The shell must follow the system theme and fit narrow screens. The axe
gate catches serious and critical accessibility issues in the rendered DOM.

**Verification** — Both profiles passed, with zero serious or critical axe
findings, correct background pixels and no horizontal overflow. Chromium
serialized the optimized CSS in LAB, so the test compares RGBA pixels. Existing
hydration, keyboard, CSP and 404 assertions passed in both profiles. Strict
TypeScript, scoped Biome and source limits passed. The dependency audit
reported no known vulnerabilities. Signed-in flows and client navigation
remain open.

## 2026-11-13 — Verify password sign-in through the static admin

**What** — Add the exported login route and render the allowlisted password
fields from the existing Ory browser client. Use the same-origin gateway and
return to the admin after a successful session response.

**Why** — Chromium exposed a receiver error when native fetch was called as a
method of the flow client context. Calling fetch as a function allows the
validated browser exchange to reach the gateway.

**Verification** — Chromium displayed the rejected-password message, accepted
the corrected credentials, returned to the admin, and showed the EDITOR state
from GraphQL. The test uses real Kratos with a matching loopback public origin
and an owned PostgreSQL mapping. Build, strict TypeScript, 70 frontend tests,
source limits, scoped Biome and tagged Go lint passed. Browser recovery, logout,
client-side navigation payloads and the full admin lint gate remain open.

## 2026-11-13 — Revoke an admin browser session from the shell

**What** — Use the existing session controller for the shell viewer and
the Sign out action. Keep the authenticated state visible with a retry
message when revocation fails. Show the Sign in link for anonymous sessions.

**Why** — The UI should change to Signed out only after Ory confirms
revocation or reports an absent session.

**Verification** — The browser test first failed at the absent action.
Chromium now verifies HTTP 204 from the real same-origin Ory logout
endpoint and the anonymous viewer state both immediately and after
reload. Build, strict TypeScript, 70 frontend tests, scoped Biome and
source limits passed. Recovery and client navigation remain open.

## 2026-11-13 — Request a password recovery code from the static admin

**What** — Export `/admin/recovery/` and link it from the login page.
Render the allowlisted recovery email field and use the existing
same-origin Ory client to request a code.

**Why** — The recovery form must use Kratos's validated action and CSRF
data. Show the email instruction only when Kratos returns the code stage.

**Verification** — Chromium followed the login link, submitted the recovery
email and reached the code stage. The owned Kratos PostgreSQL queue changed
from zero to one message for the synthetic recipient. The browser regression
initially failed at the missing recovery link. Strict TypeScript, scoped
Biome, tagged Go lint, formatting and source limits passed. Code redemption
and setting the new password in Chromium remain open.

## 2026-11-13 — Complete password recovery in Chromium

**What** — Render code entry and the password settings form on the exported
recovery and account routes. Validate Kratos action and redirect targets through
the existing same-origin flow client.

**Why** — A delivered email must lead to a usable password reset while the
browser keeps the recovery session and CSRF data scoped to the gateway.

**Verification** — The browser requested the code, Kratos delivered it to the
loopback SMTP fixture, and Chromium used it to reach the password form. Saving
the password returned the mapped editor to the admin. A fresh browser session
then signed in with the new password and signed out. Exactly one recovery
message was recorded. Strict TypeScript, scoped Biome, tagged Go lint, format,
source limits and 70 frontend tests passed. Production SMTP and other browser
flows remain outside this verification.

## 2026-11-13 — Serve static Next navigation payloads

**What** — Hash route payloads in the export manifest and serve them through
the Go allowlist as `text/x-component` with ETag revalidation. Use Next Link
from login to recovery.

**Why** — The exported client router requests payloads for each page. Serving
them preserves the current document on navigation and keeps the static export
self-contained.

**Verification** — Chromium verified that the recovery heading appeared in
the original document and completed password recovery. The first run without
payload support did not reach the recovery SMTP request. The manifest tests
reject arbitrary text names, undeclared routes and 404 payloads. All 73 frontend
tests, strict TypeScript, Go transport lint, focused race tests, formatting and
source limits passed.

## 2026-11-13 — Confirm an email address through the static admin

**What** — Export the verification route and use the existing typed Ory form
to request and redeem a verification code.

**Why** — The same-origin flow needs to handle Kratos's successful verification
state and return the browser to the admin after confirmation.

**Verification** — Chromium requested a second email from the real Kratos
courier, submitted the code from the loopback SMTP fixture and returned to
the admin. PostgreSQL recorded the address as verified. The combined recovery
and verification test reached the shared account quota on its first run.
The final test lets that quota refill without changing API settings.
The browser test, 73 frontend tests, strict TypeScript, scoped Biome,
tagged Go lint, format and source limits passed.

## 2026-11-13 — Handle public authentication errors in the static admin

**What** — Export `/admin/auth-error/`. Validate the single error ID before
requesting the same-origin Kratos error endpoint. Show fixed messages and a
link back to login.

**Why** — Provider redirects need a recovery path that does not render raw
provider content or forward malformed identifiers.

**Verification** — Chromium confirmed that a malformed ID made no gateway
request, an unknown valid ID made exactly one GET and received HTTP 404,
and the return link opened the sign-in page. The static build, strict
TypeScript, source limits and scoped Biome passed. The live lookup is verified
in the later persisted-error browser entry.

## 2026-11-13 — Recheck P04.05c3 external-link creation

**What** — Ran the three native GraphQL creation tests with `-race`, verified
sqlc/gqlgen drift and the Atlas checksum, ran tagged Ory lint, and measured the
current API with the protected-read workload.

**Why** — Confirm the restricted-role path and rollback on the current worktree
before closing the creation gate. Preserve the earlier P03 result by storing
this run under its own report path.

**Verification** — `task test:integration:ory -- -race -v -run TestExternalLinkCreationNativeGraphQL`,
`task generate:check`, tagged Ory lint and `task test:load:auth` passed. The
[report](reports/p04-link-current-protected-recheck.json) records 7,000 successful
requests, zero failures and 15,917,056 bytes maximum observed VmHWM.
`task lint:go` still reports six `ireturn` findings for the generated link
union contracts and their write helper. P04.05c3 strict lint and the full P14
mixed workload remain open.

## 2026-11-13 — Verify the static admin with a persisted Kratos error

**What** — Exercise the real Kratos error redirect in Chromium. Use the
checked-in Kratos browser URLs with the fixture's loopback origin. Align the
configured URLs for login, settings, logout, recovery, verification and error
with the static export's trailing slash convention.

**Why** — A slashless error redirect misses the exported route and prevents
users from getting back to sign-in. The browser must show a fixed message
while keeping the provider's error reason out of the page. The browser suite
uses an isolated CMS database so its multi-step flow does not hold the shared
mapping lock while other integration tests run.

**Verification** — The slashless error URL caused the test to time out before
an error lookup. After the fix, the same-origin redirect and error lookup
succeeded, the browser showed the fixed message and the provider reason stayed
out of the UI. The return link reached login. Malformed and missing IDs still
follow their existing paths. The full native Ory race suite with `adminbrowser`
passed in 60.271 s after isolating the CMS database. Tagged Go lint, scoped
Biome, strict TypeScript and source limits also passed.

## 2026-11-13 — Connect the in-memory admin cache to session changes

**What** — Mount one TanStack Query client in the static admin layout. Pass
its cache reset to the session controller. Pin React Query 5.106.1 and keep
the workspace's seven-day release-age policy.

**Why** — Metadata queries need a cache that is cleared when the authenticated
principal changes or signs out. Keep the viewer observation outside that
cache so the authority check always reaches GraphQL.

**Verification** — The test first failed at the missing cache binding. With
an actual QueryClient it then preserved data for an unchanged viewer and
removed data on role change and confirmed logout. All 74 frontend tests,
strict TypeScript, source limits, scoped Biome, dependency audit and
`task test:browser` passed. Cookie-changing flow coordination follows in P04.02c2.

## 2026-11-13 — Serialize admin cookie changes across tabs

**What** — Use one origin-scoped Web Lock for browser flow starts and submissions
and hold it over both requests in the logout exchange. Leave read-only flow
requests independent. Preserve early Chromium diagnostics in the Go fixture.

**Why** — The tabs share Kratos cookies. Overlapping operations can replace the
cookies or invalidate a flow while another operation uses them.

**Verification** — `task test:browser` passed with the real Kratos and a second
Chromium tab holding the lock. Logout waited for release and returned HTTP 204.
The same run verified login, recovery, settings and verification. Strict
TypeScript, source limits and scoped Biome passed.

## 2026-11-13 — Refresh the admin session when its tab regains focus

**What** — Recheck GraphQL viewer on window focus through the existing session
controller and ignore superseded observations.

**Why** — An open tab can retain the old viewer and query cache when another tab
revokes the shared Kratos session. A fresh viewer observation confirms the change
and runs the existing cache reset.

**Verification** — Before the change, Chromium timed out waiting for the second
admin tab to show signed out. After the change, `task test:browser` passed
against native Kratos and PostgreSQL in 11.738 s. Both tabs showed signed out,
and the second tab stayed on the existing document. The static build's strict
TypeScript check, scoped Biome and source limits passed.

## 2026-11-13 — Generate the external-link editor GraphQL contract

**What** — Add the `CreateExternalLink` operation and generate immutable input
and result types from the gqlgen SDL. Pin Codegen CLI 7.4.6, operations 6.2.0
and GraphQL 16.15.0 as development dependencies. Run the same drift check
through Taskfile and Woodpecker.

**Why** — The static editor needs the API's current input and discriminated
result types. The operation generator validates the query and emits type-only
output without a browser GraphQL runtime dependency. Declarative JSON avoids
a TypeScript default-export exception for the CLI config.

**Verification** — `task generate:check`, strict TypeScript, source limits and
scoped Biome passed. The generated file is 1,478 bytes with no explicit `any`.
`pnpm audit --audit-level high` passed with one moderate advisory for the
Codegen CLI's development-only `minimatch`. Its input in this workflow is the
checked-in schema/document glob. Woodpecker execution and the editor UI remain
open. See [Codegen configuration](https://the-guild.dev/graphql/codegen/docs/config-reference/codegen-config)
and [the dependency advisory](https://github.com/advisories/GHSA-g3hv-75wg-m249).

## 2026-11-13 — Validate external-link creation replies in the admin client

**What** — Move the operation into the TypeScript client and let GraphQL Code
Generator extract that exact document. Send typed variables to the same-origin
API. Validate known result variants and all three UUIDv7 receipt identifiers.
Keep transport and malformed-reply failures as unknown outcomes.

**Why** — The static form needs a committed receipt or a typed rejection before
it can discard its pending command. Unknown outcomes must stay retryable with
the same command ID and input.

**Verification** — `task generate:admin:check`, `task test:admin`, strict TypeScript,
source limits and scoped Biome. The frontend suite includes five new contract
tests. Form retry and live Chromium acceptance follow in P04.05e3.

## 2026-11-13 — Create external links in the static admin

**What** — Mount a creation form for a confirmed CMS viewer. While the result
is unknown, keep the original command ID, URL, title and locale in memory and
lock the form fields until retry completes. Remount the form when the viewer
ID or role changes.

**Why** — Losing a response after commit must not turn retry into a second
command. Native validation and stable receipts remain owned by the API.

**Verification** — The Chromium test first failed because the form was absent.
After wiring, it created a link through native Kratos and PostgreSQL, discarded
the first successful response, and replayed the identical request and receipt.
The create form currently uses the schema's fixed locale choices. Registry-backed
choices and the index, editing, history and restore UI were open after P04.05e3.

## 2026-11-13 — Use the locale registry in external-link creation

**What** — Read enabled locales, display names and the default from
`publicLocales`. Validate the response and cache it in memory through TanStack
Query. Only offer creation once the registry is available.

**Why** — The GraphQL enum defines known locale codes. PostgreSQL determines
which of those locales editors can use and which one the form selects first.
A retry continues to use the original command and locale.

**Verification** — Chromium first failed on the old fixed default. The test
then passed with the isolated PostgreSQL registry defaulting to German,
renaming its label, and disabling French. Ukrainian creation and exact receipt
replay still passed. TypeScript, source limits, admin codegen drift and tagged
Go lint passed.

## 2026-11-13 — Add the protected external-link index

**What** — Add `adminExternalLinks` using the existing metadata keyset reader,
the restricted PostgreSQL role and exact-locale titles. Bind its cursor to the
index and locale. Keep retired rows visible to editors.

**Why** — Editors need to find links by browsing a bounded list before opening
their current fields or history. Stable UUID order and scope-bound cursors prevent
overlap between pages and accidental continuation under another locale.

**Verification** — The native Ory race suite for link, author and tag reads
passed. It covers anonymous refusal, ordered pages, cross-locale rejection,
oversized pages, missing titles and retired links with disabled-locale titles.
Go race and codegen checks passed. Strict lint reports the six existing
mutation `ireturn` findings. The protected-read probe recorded 7,000 successes,
zero failures and maximum observed VmHWM 15,851,520 bytes. It mounts the index
without exercising list requests. See [the probe](reports/p04-link-index-protected-read.json).
The browser index and full mixed workload remain open.

## 2026-11-13 — Browse external links in the static admin

**What** — Show the protected link index with a registry-backed locale selector,
canonical URL, exact title, retirement state and bounded cursor navigation.
Invalidate cached index pages after a confirmed creation receipt.

**Why** — Editors need to find saved links and see missing translations. The
selected locale is part of the query key and changing it starts at page one.

**Verification** — Chromium first failed waiting for the missing list. With the
list mounted, the real API and PostgreSQL returned the newly created canonical
URL, a missing title in German and the stored Ukrainian title after switching
the selector. TypeScript, source limits, scoped Biome and codegen drift passed.
The native API integration test covers multiple pages. Browser pagination,
editing, history and restore acceptance remain open.

## 2026-11-13 — Open current external-link details in the static admin

**What** — Add a detail action to each index row. Load the selected link and
locale from the protected API and validate the response against the selector.
Show the canonical URL, retirement state, and independent shared and locale
revision versions. Close the detail when changing page or locale.

**Why** — The index shows summary text. Editing and restore need the authoritative
revision ID and version for the exact scope to enforce optimistic concurrency.

**Verification** — The Chromium test reproduced the missing detail action.
It opens the created Ukrainian link through the real API and checks the exact
title, canonical URL and both revision versions. The write and history panels
remain open.

## 2026-11-13 — Edit localized external-link titles

**What** — Save existing translations with the expected localized revision ID
and version. Refresh the detail and index after a validated receipt. Preserve
the draft on conflict and require the editor to accept the current version
before another save. Keep the exact command in memory on unknown outcomes.

**Why** — The editor must be able to review newer text without losing their
draft or silently overwriting a concurrent translation change. Shared metadata
and the localized title have independent revision heads.

**Verification** — `task test:browser` passed in 12.666 s against native Kratos
and PostgreSQL. Two tabs edited the same title. The stale write preserved its
draft, the editor explicitly accepted the latest head, and the next save
advanced only the translation to version 3. Strict TypeScript, source limits,
scoped Biome and client codegen drift passed.

## 2026-11-13 — Edit shared URLs and add exact-locale titles

**What** — Use the same static edit form for the shared URL, an existing title,
and the initial title of an absent locale. Existing fields use the observed
revision. Adding a locale relies on the API's absent-head precondition.
Keep pending commands intact on an unknown outcome.

**Why** — Editors need to correct a destination without changing translations,
and add a translation without moving the shared head. The editor keeps the
existing conflict review and refreshes affected detail and index queries.

**Verification** — The Chromium scenario reproduced the missing URL control
before implementation. With native Kratos and PostgreSQL it changes the URL
to shared version 2 while Ukrainian stays at version 3, then creates German
version 1 while the shared head stays at version 2.

## 2026-11-13 — Browse shared and localized link history

**What** — Add a paginated history panel for the shared URL or the selected
translation. Load immutable snapshots on selection and show restore provenance.
Reset pagination when changing scope and refresh history after accepted edits.

**Why** — Editors need to see the exact past value and scope before they can
choose a restore source. The API owns revision ordering and cursor validation.

**Verification** — The Chromium scenario first failed on the absent history
action. It exercises the original shared URL and exact German title after
editing and adding translations. Strict TypeScript, codegen drift and scoped
Biome passed.

## 2026-11-13 — Restore external links from an immutable snapshot

**What** — Add explicit confirmation for the selected historical revision.
Bind the command to the displayed current revision in the selected scope.
Keep the same command for unknown outcomes and refresh detail, history and
index after a validated receipt.

**Why** — A restore must create a new revision with provenance and must
reject a current head that changed after confirmation was opened.

**Verification** — `task test:browser` passed against native Kratos and
PostgreSQL. It restored the initial URL and the first German title in separate
commands. Each advanced only its own scope to version 3. Both new snapshots
showed version 1 as the restore source. TypeScript, source limits, scoped Biome
and client codegen drift passed.

## 2026-11-13 — Verify external-link restore conflicts and lost replies

**What** — Exercise a shared restore confirmed after another tab edits the
link. Drop the first committed response to a localized restore and retry
through the same browser UI.

**Why** — Restores must honor the head observed at confirmation and recover
from lost responses without creating an additional revision.

**Verification** — `task test:browser` passed in 14.616 s against real Kratos
and PostgreSQL. The stale restore left the second tab's URL intact. A fresh
confirmation restored the original URL as shared version 4. The localized
retry sent the identical request and received the identical receipt. It
advanced the translation once to version 3 and left the shared head at 4.
Strict TypeScript, source limits and scoped Biome passed.

## 2026-11-13 — Validate localized post text in the core

**What** — Construct an exact-locale post translation with validated Markdown,
an optional short-post title, and a derived numeric kind. Preserve valid
text bytes and reject NUL or malformed UTF-8. Return a stable error per field.

**Why** — Draft commands, the importer and future AI output need the same
bounds. Keep the limits from the pinned legacy collection and use Unicode
scalar counts as required by CMS-CONT-002–004.

**Verification** — The focused test first failed because the constructor was
absent. Tests cover 2/10,000 Markdown scalars, the 254/255 kind boundary, a
100-scalar title, Unicode whitespace in long titles, invalid encoding and
unknown locale. Strict core lint and `task test:race` passed. Canonical Markdown
references and persistence remain open.

## 2026-11-13 — Extract canonical Markdown references

**What** — Parse CommonMark link nodes through the pinned Goldmark adapter.
Validate reserved destinations in the dependency-free core and return
occurrences in source order, including repeated destinations. Return the
zero-based link index on invalid reserved syntax without exposing the URL.

**Why** — Link nodes distinguish actual destinations from code examples,
images, and unused definitions. Future revision writes can persist relations
from the same Markdown without rewriting its bytes.

**Verification** — Tests cover inline and reference-style links, repeated
destinations, code, images, unused definitions, malformed UUIDs and
noncanonical spellings. Strict scoped lint, Go race and module integrity
checks passed. The adapter is not mounted in the API yet. SQL persistence and
the API resource check follow when revision writes use it.
See [Goldmark v1.8.7](https://github.com/yuin/goldmark/tree/v1.8.7).

## 2026-11-13 — Persist exact-locale post revision heads

**What** — Add stable posts, a change ledger, exact-locale draft and published
heads, and immutable localized snapshots in Atlas `20261113000400`. Derive
numeric post kind from the Unicode content length. Advance API readiness to
this schema version.

**Why** — PostgreSQL must keep each head within its owning post and locale,
reject draft sequence jumps, and preserve historical values before draft writes
are exposed. The readiness check ties the running API to the migrated schema.

**Verification** — `task migration:replay` passed without Atlas diagnostics.
Focused PostgreSQL race tests and integration lint passed. The first native
GraphQL rerun caught the stale readiness version. After updating it, all three
`TestExternalLinkCreationNativeGraphQL` cases passed under race detection,
including OWNER rollback/retry and EDITOR creation. The protected read probe
passed after local migration with 7,000 successes and 15,826,944 bytes VmHWM.
Repository Go lint still reports six link union `ireturn` diagnostics.
Global revision snapshots, ordered relations and restricted draft writes follow.

## 2026-11-13 — Persist shared post revisions and ordered relations

**What** — Add global draft and published pointers, immutable shared snapshots,
attachment provenance, and ordered author/tag snapshots in Atlas `20261113000500`.
Enforce scoped heads, one-step draft advancement, unique positions and members,
complete relation sets at commit, and immutable membership while a revision survives.

**Why** — One shared history lets locales publish independently while preserving
exact attachment, author and tag data. Counts and bounded positions make ordering
and completeness database invariants. Whole-revision retention can remove its own
relations together.

**Verification** — The first PostgreSQL run failed because the global revision
relation was absent. Atlas replay and local apply passed. The full PostgreSQL
race suite passed in 30.866 s. After test-only lint corrections, focused revision
race tests and integration lint passed with zero diagnostics. All three native
GraphQL link creation race cases passed on the new schema in 3.912 s. Localized
Markdown relations, restricted writes and publication remain open.

## 2026-11-13 — Store localized Markdown link occurrences

**What** — Add `translation_revision_links` in Atlas `20261113000600` with
one position key across internal and external links, typed target foreign keys,
and a deferred check for complete occurrence sets. Generate typed sqlc insert
and ordered read queries.

**Why** — Repeated destinations are distinct occurrences. One position key
preserves Markdown order across target kinds, and a complete immutable set is
needed for history and publication guards.

**Verification** — The initial PostgreSQL test failed on the missing relation.
Atlas replay and local apply passed. MF101 on the composite revision key is
explained in the data model. The full PostgreSQL race suite passed in 26.527 s.
Focused race tests verified the generated query round-trip, duplicate positions,
invalid targets and incomplete commits. Draft command wiring remains open.

## 2026-11-13 — Append a localized draft with its Markdown links

**What** — Generate `AppendPostTranslationDraft` from sqlc. Lock the live post,
compare the expected locale revision, then append the change, localized snapshot
and all link occurrences in one statement. Advance the head and timestamp together.

**Why** — The adapter needs an atomic primitive for localized saves. A stale head
must leave the previous revision intact. A rejected link must roll back the entire
statement. The generated array parameters preserve the original occurrence order.

**Verification** — RED failed on the missing query. PostgreSQL race tests verified
ordered mixed/repeated links, stale rejection, and unchanged head and ledger after
a foreign-key failure. The full PostgreSQL race suite passed in 27.167 s.
Integration lint reported zero issues and sqlc drift passed. Slug reservations,
restricted role, authorization, idempotency receipts and GraphQL remain open.

## 2026-11-13 — Reserve localized draft slugs at commit

**What** — Add the post slug registry and a deferred draft-head trigger in
Atlas `20261113000700`. The migration backfills current draft and published
reservations. The trigger reserves the new draft slug and releases the previous
one when it is draft-only.

**Why** — Two posts in the same locale cannot claim the same route. Checking in
the same transaction keeps the head, revision, links and reservation atomic.
A shared draft/published slug uses one row, and a draft move preserves the
published route.

**Verification** — RED failed on the missing registry. Atlas replay passed
without diagnostics and local apply succeeded. Targeted PostgreSQL race tests
verified locale isolation, release of the previous draft slug and collision
rollback. The full PostgreSQL race suite passed in 26.857 s. Integration lint
reported zero issues and sqlc drift passed. Publication and redirect transitions
remain open.

## 2026-11-13 — Bind localized saves to typed command fingerprints

**What** — Add a core command for manual saves and autosaves of an existing
locale. Validate exact translation, post/revision IDs, explicit normalized slug,
SEO text and optional media ID. Hash framed payload fields with a versioned
prefix and keep the command ID as a separate retry key.

**Why** — A future receipt must distinguish changes in optimistic preconditions
and exact content while accepting equivalent slug spellings. The pinned legacy
MicroPosts formatter and author slug formatter use the same ASCII character
mapping. The caller supplies the explicit slug at this command boundary.

**Verification** — RED failed on the missing command. Focused race tests cover
canonical slug equivalence, a separate retry key, changed locale/Markdown/SEO,
changed expected revision and invalid slug. Receipt persistence follows below.

## 2026-11-13 — Persist localized draft command receipts

**What** — Add `post_draft_receipts` at Atlas `20261113000800` and generate
sqlc insert and lookup methods. A deferred check binds the result to the exact
human save, post, locale, revision and sequence. Receipt rows are immutable.

**Why** — The database must reject mismatched results and preserve a committed
retry result after autosave pruning. Store the revision ID and sequence as
values and validate them against the snapshot when accepting the receipt.
The actor/command key matches the post change ledger.

**Verification** — RED failed on the missing sqlc methods. Atlas replay had
zero diagnostics and local apply passed. Focused PostgreSQL race tests verified
commit, wrong sequence, slug rollback, and receipt readback after an old
snapshot was removed. Full PostgreSQL race passed in 32.982 s. Integration lint
reported zero issues and sqlc drift passed. Application replay follows below.

## 2026-11-13 — Authorize and replay localized draft saves

**What** — Reuse the editorial command flow for localized draft saves. Check
fresh actor authority before receipt lookup, compare the stored fingerprint,
parse Markdown only for new saves, and expose a receipt only after commit.

**Why** — A disabled actor must lose access to replay immediately. An identical
retry returns its original revision without parsing or writing again. A failed
commit must hide storage details and withhold the receipt.

**Verification** — RED failed on the missing service. Application tests verify
fresh authority before receipt lookup, replay, changed fingerprint conflict,
and redacted commit failure. Strict application lint and `task test:race`
passed. The restricted PostgreSQL adapter follows below.

## 2026-11-13 — Wire restricted PostgreSQL draft saves

**What** — Wire actor locking, locale eligibility, optimistic append, ordered
Markdown links and receipt persistence on the restricted API pool. Store the
request ID with the receipt. Grant exact columns and add them to API readiness.
The deferred slug trigger updates reservations as the migration owner. The API
role cannot execute the trigger directly or delete reservations.

**Why** — All draft effects must commit under the API role, with the immutable
receipt available for a retry. Keeping slug maintenance inside the trigger avoids
opening arbitrary writes to draft, published or redirected routes.

**Verification** — RED failed on the missing store. Atlas replay and local apply
passed. Restricted PostgreSQL tests cover commit, replay, stale head, persisted
link and request ID, and refusal of direct slug deletion. Full PostgreSQL race
passed in 32.290 s. Integration lint and sqlc drift passed. The general audit
stream follows below. GraphQL remains open.

## 2026-11-13 — Add localized draft saves to the audit stream

**What** — Atlas `20261113001000` records one redacted event when a draft receipt
is inserted and validates its receipt at commit. Align the API column grants and
readiness schema.

**Why** — The draft, receipt and audit must succeed or roll back together. A
replayed receipt must produce no additional audit event.

**Verification** — RED exposed the missing audit target column. Atlas replay
and local apply passed. MF101 is explained in the data model. PostgreSQL tests
verify one event after replay, rejection of orphan events, and rollback of the
event on failed commit. Full PostgreSQL race passed in 29.051 s, integration
lint reported zero issues, and sqlc drift passed. GraphQL follows below.

## 2026-11-13 — Expose localized draft save through GraphQL

**What** — Mount `savePostTranslationDraft` on the existing editorial auth flow.
Map the typed command and result to gqlgen, including the exact locale, decimal
revision sequence, stale head, command conflict and malformed reference index.
The API dependency allowlist includes the canonical Markdown adapter.

**Why** — The editor needs a typed optimistic save with the same receipt and
authorization guarantees as the application and PostgreSQL adapter.

**Verification** — RED returned a GraphQL validation error for the missing
mutation. Native Ory race passed for draft saves and external-link creation.
Go race, API lint, Ory integration lint, repeatable gqlgen output and admin
codegen passed. The protected-read probe served 7,000 requests without failures
and peaked at 16,613,376 bytes VmHWM. It did not execute draft mutations. The
new generated union signature adds one `ireturn` diagnostic alongside the six
external-link diagnostics. The GraphQL working output remains ahead of the Git
index. Initial post creation, shared saves and editor wiring remain open.

## 2026-11-13 — Create both initial post drafts in one SQL statement

**What** — Generate `CreatePostInitial` with an initial shared revision, exact-locale
revision, ordered author/tag memberships and Markdown links, all tied to one change.
The existing deferred slug trigger reserves the draft route at commit.

**Why** — Post creation must expose neither partial history nor a draft without its
slug reservation. The statement requires an enabled locale and at least one author.

**Verification** — RED failed on the missing query. Focused PostgreSQL race tests
passed for first revision heads and rollback on slug collision. Full PostgreSQL
race passed in 39.847 s, including ordered authors and repeated link readback.
Integration lint and sqlc drift passed. Restricted creation role, receipt/audit
and GraphQL remain open.

## 2026-11-13 — Bind post creation to a typed retry fingerprint

**What** — Add a typed initial post command, normalize its slug and validate
explicit author IDs, ordered tags, attachment and SEO media. Clone relation slices
on ingress and access. Hash the exact initial content and ordered relations.

**Why** — The creation receipt must compare the full payload independently of
its retry key. Relation order affects presentation and cannot change after validation.
The localized framing is shared with draft saves without changing their byte order.

**Verification** — RED failed on the absent command. Tests cover equivalent slug
spellings, independent retry keys, ordered authors and tags, duplicate/missing authors,
and immutability of the validated input. Restricted creation and GraphQL remain open.

## 2026-11-13 — Bind creation receipts to both initial post revisions

**What** — Add actor/command creation receipts, generated insert/read queries,
and one redacted `POST_CREATED` audit event at Atlas `20261113001100`.

**Why** — A retry must return the original initial revision IDs after later
edits. At acceptance both IDs must point to the initial drafts of the same
post and change, with the matching actor and command. The audit shares that
transaction and contains no body or other editorial payload.

**Verification** — RED failed on the missing sqlc methods. Atlas replay and
local apply passed. MF101 is documented in the data model. Focused PostgreSQL
race tests verified creation, exact receipt readback, wrong-command rejection,
and rollback of receipt and audit on slug collision. Full PostgreSQL race
passed in 29.706 s. Integration lint and sqlc drift passed. Restricted wiring
follows below.

## 2026-11-13 — Execute post creation under the restricted API role

**What** — Connect the creation command to the editorial authorization and
receipt flow. Under one API transaction, fence locale changes, create the
initial drafts with ordered relations and links, and persist the audited receipt.
Extend the role and readiness checks with exact required column permissions.

**Why** — Editor authority must remain fresh for creation and replay. The API
must return the original revisions on an identical retry and hide all partial
results when a slug conflict rejects commit.

**Verification** — RED failed on the missing service and store. Restricted
PostgreSQL verifies creation, stable replay, changed-input conflict, slug
collision, and denial of replay after deactivation. Scoped strict lint and
sqlc drift passed. Full PostgreSQL race passed in 36.185 s. GraphQL creation
follows below.

## 2026-11-13 — Expose initial post creation through GraphQL

**What** — Mount `createPost` on the existing editorial authorization flow.
Accept an exact-locale initial draft and explicit ordered relations. Return
both committed revision IDs and map retries, slug conflicts and rejections.

**Why** — Admin post creation needs one durable result for the shared and
localized drafts. Editorial authority is required for both creation and replay.

**Verification** — RED rejected the missing GraphQL operation. Native Ory
race passed for create, stable replay, changed command, slug collision and
anonymous refusal. Draft and external-link regressions, Go race, Ory lint,
repeatable gqlgen generation and admin codegen passed. Strict GraphQL lint
still reports eight union `ireturn` diagnostics. The protected-read probe served
7,000 requests without failures at 16,752,640 bytes VmHWM, 24,576 bytes below the
16 MiB ceiling. It did not exercise mutation traffic. Shared saves, admin wiring
and full P14 remain open.

## 2026-11-13 — Append shared post drafts independently of locale heads

**What** — Generate `AppendPostSharedDraft` with an expected revision check.
Advance the shared head, append the change and snapshot, and write ordered
authors and tags in the same statement.

**Why** — Editing authors, tags or attachment must preserve the localized drafts.
An older observed shared head must leave all state intact.

**Verification** — RED failed on the absent query. PostgreSQL verified the next
sequence, changed author membership, stale rejection and the unchanged locale
head. Full PostgreSQL race passed in 34.153 s. Strict integration lint and sqlc
drift passed. Shared save receipts and restricted wiring follow.

## 2026-11-13 — Validate and authorize shared post draft saves

**What** — Add a typed command that binds the post, expected shared revision,
attachment and ordered author/tag IDs. Reuse editorial authorization and replay
before new writes, and validate the receipt before returning it after commit.

**Why** — An identical retry must retain its result without rewriting history.
Changing the expected head or relation order must change the fingerprint. A
stale or disabled principal must lose access to replay.

**Verification** — RED failed on the missing command. Tests cover independent
retry keys, relation order and ownership, absent and duplicate authors, replay,
fresh actor authority and withheld receipts after commit failure. Strict core
and application lint and full Go race passed. PostgreSQL receipts follow below.

## 2026-11-13 — Persist and audit shared draft save results

**What** — Atlas `20261113001200` adds immutable actor/command receipts for
shared draft saves. Generated sqlc queries insert and read the exact revision
and sequence. Receipt insertion records a redacted `POST_SHARED_DRAFT_SAVED` event.

**Why** — The first successful result must be replayable after later edits. Commit
checks bind the result to the same actor, command and shared draft change. A failed
acceptance must roll back the head, receipt and audit together.

**Verification** — RED failed on the missing sqlc methods. Atlas replay and
local apply passed. MF101 is explained in the data model. Focused race tests
verified successful receipt readback and rollback on a wrong revision sequence
or command. Full PostgreSQL race passed in 31.743 s. Strict integration lint
and sqlc drift passed. Restricted adapter wiring follows below.

## 2026-11-13 — Save shared drafts under the restricted API role

**What** — Connect shared save transactions to actor locking, sqlc writes and
receipt replay. Grant exact draft-head and receipt columns and update API readiness.

**Why** — Shared saves must commit one auditable result while preserving the
publication boundary. A stale expected head must fail without moving the draft.

**Verification** — RED failed on the missing store. Restricted PostgreSQL tests
verify commit, stable replay, stale rejection, one audit and denial of direct
publication updates. Full PostgreSQL race passed in 34.496 s. Strict integration
lint and sqlc drift passed. GraphQL follows below.

## 2026-11-13 — Expose shared post draft saves through GraphQL

**What** — Mount `savePostSharedDraft` through editorial authorization and the
restricted PostgreSQL pool. Return the committed shared revision and sequence.

**Why** — Editors need an independent optimistic save for ordered relations and
attachment. An identical retry returns the original shared revision.

**Verification** — RED rejected the missing mutation. Native Ory race passed for
shared save, replay, stale rejection and the existing create/localized/link flows.
Go race, repeatable gqlgen output, admin codegen and native Ory lint passed.
GraphQL lint reports nine union `ireturn` diagnostics. Editor and P14 remain open.

## 2026-11-13 — Import canonical Markdown into Lexical

**What** — Pin `lexical` and `@lexical/markdown` to 0.43.0, matching the legacy
lockfile. Register the node types from the Markdown transformers. Return the
original Markdown when conversion changes it or when the source contains HTML
or a table divider.

**Why** — Switching into rich editing must preserve the source. The adapter
leaves unsupported syntax available verbatim and never renders raw HTML.

**Verification** — RED failed on the absent adapter. The tests verify links,
inline formatting, the reimported Lexical tree and original HTML/table source.
Frozen install, strict TypeScript, scoped Biome and all 82 frontend tests passed.
`pnpm audit` reports one moderate finding in `graphql-config > minimatch`.
React editor wiring follows below. Further Markdown fixtures remain open.

## 2026-11-13 — Create drafts through the Lexical admin field

**What** — Add a React field that switches between Lexical and source Markdown.
Mount it in an authenticated post creation form with an explicit author ID,
enabled locale and slug. Keep the exact pending command for retry on transport failure.

**Why** — Verify that a static export can turn a browser edit into canonical Markdown
and submit it through the existing GraphQL creation command. Preserve the source when
switching modes and avoid duplicate drafts after an ambiguous response.

**Verification** — Strict TypeScript, 82 frontend tests, scoped Biome and static
export passed. Chromium exercises the real Ory session and PostgreSQL-backed API.
Existing-post editing, author selection and autosave remain open.

## 2026-11-13 — Recheck GraphQL external link creation

**What** — Extend the browser scenario to require exactly one identical replay
of a lost creation response and retain the entered fields after a duplicate URL.

**Why** — Both outcomes must preserve the editor's intent. A lost response can
hide a successful commit. A rejected command must leave the form editable.

**Verification** — All three native Ory race cases, Chromium, TypeScript and
scoped Biome passed. SQLc diff, repeated gqlgen file hashes, admin codegen and
Atlas validation passed. The staged generated Go baseline still differs and
`task generate:check` stops at that diff. Strict Go lint reports nine `ireturn`
diagnostics. `task test:load:auth` recorded 7,000 successful requests and a peak
of 17,121,280 bytes VmHWM. The memory and full P14 gates remain open.

## 2026-11-13 — Limit the API's Markdown dependency to parsing

**What** — Build the Goldmark parser with its default block, inline and paragraph
rules directly. The API dependency graph now excludes Goldmark's HTML renderer.

**Why** — The API extracts links from canonical Markdown. The top-level Goldmark
package also initialized an unused renderer. Removing that import shrank the
Linux arm64 executable from 12,058,784 to 11,993,248 bytes.

**Verification** — Markdown race and scoped lint/format passed. Full Go race and
native Ory race tests for post create, both draft saves and external link create passed.
Two unchanged protected-read probes passed at 16,596,992 and 16,691,200 bytes VmHWM,
compared with 17,121,280 and 16,891,904 before the change. Each served all 7,000
requests. Full mixed P14 remains open.

## 2026-11-13 — Read the current post draft for the editor

**What** — Add a sqlc query for the current exact-locale Markdown/SEO snapshot
and both draft/published pointers. Add column-level SELECT grants and include
them in the exact API readiness check.

**Why** — The editor needs an atomic starting point for optimistic saves. An
unavailable locale or deleted post must not yield another locale's draft.

**Verification** — RED failed on the missing query. Full PostgreSQL race passed
in 31.572 s. Focused race, strict integration lint, sqlc drift and diff check
passed. The restricted role can read the draft and cannot write its published
pointer. Application authorization and GraphQL follow below.

## 2026-11-13 — Expose the localized draft through protected GraphQL

**What** — Add `adminPostDraft` and check `ReadDrafts` before looking up the
post. Return exact-locale Markdown and SEO with both draft and published pointers.

**Why** — The editor needs the expected revision for its first save and the
current server text after a conflict. Missing locales return null without fallback.

**Verification** — Native Ory RED rejected the unknown field. The native race
suite passed exact-locale readback, anonymous refusal, post creation and draft
save. Scoped strict lint and Go race passed. Browser autosave follows below.

## 2026-11-13 — Autosave localized Markdown in static admin

**What** — Open one draft by post ID and locale. Debounce Markdown edits for
three seconds and serialize writes against the last confirmed revision. Retry an
ambiguous result with the original command. Pause on stale revisions and offer
server comparison, reload or an explicit new revision from local Markdown.

**Why** — A late response or a competing editor must not overwrite newer work.

**Verification** — Strict TypeScript, scoped Biome, admin codegen and all 84
frontend tests passed. Chromium passed in 29.390 s against Ory and PostgreSQL.
Earlier runs hit the SMTP deadline because the editor ran before mail workflows.
The browser scenario now runs the editor after those workflows.

## 2026-11-13 — Read the editorial post index through PostgreSQL

**What** — Query the exact-locale draft title and kind, filter on title/Markdown,
published heads and shared draft relations, and page by updated timestamp and ID.
Grant SELECT on the three additional filter columns and update API readiness.

**Why** — Editors need to find posts without knowing their IDs. The legacy list
searches title and content and shows the last update time. A timestamp/ID pair
gives a total order even when rows have the same timestamp.

**Verification** — RED failed on the missing sqlc query. The restricted-role
integration test verified search, cursor continuation, locale isolation and
the publication, kind, author and tag filters. Full PostgreSQL race passed in
28.337 s. Strict integration lint and sqlc drift passed. GraphQL and UI follow.

## 2026-11-13 — Expose the protected editorial post list

**What** — Add `adminPosts` with typed filters, a 50-entry page limit and a
versioned cursor containing the update time, ID and filter fingerprint.

**Why** — Editors need consistent continuation with the same search and
filters. Authorize before reading drafts and charge pages against the
GraphQL complexity budget.

**Verification** — Native Ory RED rejected the missing field. The native race
test passed continuation, changed-search rejection and anonymous refusal.
The admin list and the full mixed P14 workload remain open.

## 2026-11-13 — Open post drafts from the static admin list

**What** — Add a protected post table with URL-backed search, locale, kind,
publication, author and tag filters, and cursor navigation. Open the selected
row in the existing exact-locale editor.

**Why** — Editors can find a draft without knowing its ID. Filter and page
state survive reload and browser history.

**Verification** — Strict TypeScript, scoped Biome, admin codegen and all 85
frontend tests passed. Chromium passed in 27.239 s against native Ory and
PostgreSQL, including restored search, opening a row and autosave conflict.
Browser pagination and author/tag selectors remain open.

## 2026-11-13 — Refresh the post list and verify browser pagination

**What** — Invalidate the post index after a confirmed create receipt. The
Chromium scenario creates 21 additional drafts through GraphQL and verifies the
next page, browser Back and clearing the cursor when the filter changes.

**Why** — The previously cached list kept showing old results after creation.
Navigation must restore the appropriate cursor and filter from the URL.

**Verification** — Chromium RED reproduced a committed draft missing from the
list. After invalidating the cache, the browser suite passed in 27.483 s
against native Ory and PostgreSQL. Scoped strict Biome, TypeScript, admin codegen
and all 85 frontend tests passed. Author/tag selectors remain open.

## 2026-11-13 — Save localized draft fields together

**What** — Include title, slug and text SEO in the same serial autosave payload as
Markdown. Compare server and local fields on a stale revision. Explicit replay
uses the latest displayed server revision and the retained local fields.

**Why** — Independent save paths could race against the same localized revision.
The editor needs to review the full change before replacing a newer server draft.

**Verification** — Chromium RED reached the draft and failed on the missing
title field. The updated suite passed in 28.277 s against Ory and PostgreSQL.
The browser compared the competing draft, saved the local revision and reopened
it to verify title, slug and SEO title. Strict TypeScript, scoped Biome, admin
codegen and 85 frontend tests passed. Shared relations and media remain open.

## 2026-11-13 — Read shared relations from the current draft

**What** — Extend `adminPostDraft` with ordered author/tag IDs and nullable
attachment. Read both revisions in one SQL statement. Add column-level SELECT
grants and update the API readiness manifest.

**Why** — Shared editing must load ordered relations and the revision they belong
to together. A save based on an older revision then receives a conflict.

**Verification** — Native Ory RED rejected the missing fields. Native Ory race
passed the updated read and shared save. PostgreSQL verified tag order, attachment,
the unchanged localized pointer, and the restricted role. Full PostgreSQL race
passed in 28.218 s. Scoped lint, sqlc drift and admin codegen passed. Shared-field
editing in the browser follows.

## 2026-11-13 — Save shared post fields from the static admin

**What** — Edit ordered author/tag IDs and the optional attachment ID through
`savePostSharedDraft`. Keep the original command for ambiguous retries. On a stale
revision, show the current server relations and require an explicit new save.

**Why** — Shared relations and localized text have different revision heads.
The editor must retain local relation choices through concurrent writes.

**Verification** — Chromium passed in 27.718 s with real GraphQL, native Ory and
PostgreSQL. Two tabs exercised tag save, stale refusal, comparison, retained local
values and explicit resubmission. The same run verified localized autosave.
Strict TypeScript, scoped Biome, admin codegen and all 85 frontend tests passed.
Attachment selection by ID is wired. Browser attachment readback and media
pickers remain open.

## 2026-11-13 — Choose authors and tags by name in shared drafts

**What** — Reuse protected author and tag indexes for paginated choices. Show
the exact localized label or the stable slug/identifier when absent. Exclude
retired options and append selections without duplicating existing IDs.

**Why** — Editors can add relations without looking up IDs. Keep selected IDs
and their order when changing choice pages or comparing a stale revision.

**Verification** — Chromium passed in 29.857 s against native Ory and PostgreSQL.
It selected an existing author without duplicating it and saved a tag by name
before the shared revision conflict checks. Strict TypeScript, scoped Biome,
admin codegen and all 85 frontend tests passed. Post-list filter pickers and
media selection/upload remain open.

## 2026-11-13 — Select post-list filters from the editorial indexes

**What** — Reuse the paginated author/tag controls in single-selection mode.
Applying the selected ID uses the existing URL filter and resets the page cursor.

**Why** — Editors can filter posts without copying UUIDs. Deep links retain
stable IDs and the server validates their scope.

**Verification** — Chromium passed in 28.304 s. It selected an author from page
two, applied the filter and checked that the URL lost the previous cursor.
The same suite verifies the shared tag picker. Strict TypeScript, scoped Biome,
admin codegen and all 85 frontend tests passed.

## 2026-11-18 — Advance published post pointers atomically

**What** — Add a sqlc statement that locks the live post, checks both draft
revisions and updates the published locale pointer. The caller may also advance
the shared pointer. First publication requires a shared revision and sets the
first publication timestamp only once.

**Why** — The legacy post collection assigns its publication timestamp on
publish. The replacement must preserve the first timestamp while ensuring
concurrent edits cannot silently change the snapshots being published.

**Verification** — The RED test failed on the missing sqlc statement. The
PostgreSQL test exercises stale heads, an absent locale, locale-only refusal
before first publication, timestamp stability, and rollback. Publication is
still an internal primitive. Route, receipt, audit and API acceptance follow.

Scoped strict PostgreSQL lint and sqlc drift passed. The full race suite
initially found the restarted Dev Container's tmpfs database empty.
After applying all 41 migrations to that local database, the full
PostgreSQL race suite passed in 35.173 s.

## 2026-11-18 — Activate published post routes atomically

**What** — Require the selected revision's existing locale-specific draft slug
reservation. Activate it in the same statement as publication and retarget old
published slugs directly to the new route.

**Why** — A published revision and its canonical route must become visible
together. Two or more renames should preserve existing URLs without redirect
chains.

**Verification** — RED found the first published slug still marked draft-only.
The PostgreSQL test now checks first activation, a private draft reservation
before each rename, and two former slugs pointing directly at the latest route.
Public route lookup and the restricted publication command remain open.
Full PostgreSQL race passed in 36.267 s. Scoped strict lint and sqlc drift
also passed.

## 2026-11-18 — Resolve published post routes in PostgreSQL

**What** — Add the exact-locale query for an active slug or redirect. Join
only through the active route and the published shared and localized pointers.
Grant column-level read access to the route and publication timestamp.

**Why** — Serving the current draft or falling back to another locale would
expose editorial content. A redirect must resolve to a live published route
for the same post and locale.

**Verification** — RED failed on the missing sqlc query. The restricted-role
test verifies canonical lookup, redirect, missing locale, private draft routes,
published content during draft edits, and deleted-post refusal. Full PostgreSQL
race passed in 31.180 s. Scoped strict lint and sqlc drift passed. The public
GraphQL result and authenticated publication command remain open.

## 2026-11-18 — Expose published post routes through GraphQL

**What** — Add `publicPostBySlug` with a published post or a redirect to the
canonical slug in the requested locale. Map the published projection through a
public application port and the restricted PostgreSQL reader.

**Why** — Public clients need one exact-locale lookup for canonical and older
URLs. An old URL should return redirect metadata only. Draft routes and
unavailable translations remain private.

**Verification** — Native Ory RED rejected the missing field. The standalone
API with the restricted database role returned a published post anonymously,
returned a redirect without content, and returned null for a draft and a
missing locale. Admin codegen drift and repeat gqlgen hashes passed. GraphQL
package lint reports only the nine previously recorded mutation `ireturn`
diagnostics. Public reference resolution and authenticated publication follow.

## 2026-11-18 — Bind publication commands to the observed revisions

**What** — Define the typed locale and shared publication modes and bind both
expected draft revisions to the retry fingerprint. Reuse the editorial
command flow to check current authority and return the immutable result
after the transaction commits.

**Why** — A retry must refer to the publication the editor originally
requested. Advancing shared fields changes all published locales, so
selecting that mode after an earlier attempt is a different request.

**Verification** — Focused tests initially failed to compile on the missing
command. Focused and full Go race tests, format check, and strict content
and application lint passed in the cms-go Dev Container. This closes
P06.01b. P06.01c still needs the real PostgreSQL transaction and acceptance.
A separate GraphQL lint run reproduced nine existing union return findings.

## 2026-11-18 — Close external-link GraphQL lint and recheck creation

**What** — Record the owner's Q-018 approval and add six exact lint rules for
the nine named generated-union signatures. Verify creation against the
standalone API, native Ory and restricted PostgreSQL. Recheck generation and
the protected-read workload in the existing Dev Container.

**Why** — gqlgen requires the resolver methods to return generated union
interfaces. The exact diagnostic rules preserve the GraphQL contract and
keep default-all lint in force for other code.

**Verification** — `task lint:go` passed with zero findings in the default,
PostgreSQL integration and Ory resource runs. All three native Ory
`ExternalLinkCreation` race cases and the real PostgreSQL pointer publication
race test passed. `task generate:check` passed using a temporary Git index
seeded with the current Go outputs before generation. Existing staged files
were preserved. The protected-read probe passed with 1,000 warm-up responses,
6,000 measured responses and zero failures. The largest sampled VmHWM was
16,564,224 bytes. `task test:browser` passed on the freshly built export,
including the lost-response retry, exact locale and duplicate field retention.
Full P14 remains open.

## 2026-11-18 — Persist immutable publication acceptance and audit

**What** — Add the actor-scoped, typed publication receipt and a redacted audit
entry. A deferred check compares the recorded outcome to the post and exact
locale heads at commit. The audit has its own operation code and requires a
matching receipt.

**Why** — An idempotent publish must return the original accepted revisions
and publication time even if the heads move later. A failure at commit must
roll back the route, pointers, receipt and audit together.

**Verification** — RED failed on the missing receipt table. Atlas replay and
local apply succeeded. All four focused PostgreSQL race cases passed,
including a populated upgrade from `20261113001200`. The full PostgreSQL race
suite passed in 30.352 s. Strict PostgreSQL integration lint passed with zero
findings, and sqlc reported no drift. Atlas reports unsuppressed MF101
on the partial unique audit index. The previous audit constraint rejected
operation 15, so the index predicate cannot match existing rows.
P06.01c1 verifies the schema as migration owner. P08.01c and P06.01c2 still
need to prove search fan-out and the restricted-role write/replay path.

## 2026-11-18 — Add typed POST search storage

**What** — Extend the existing PostgreSQL search projection with exclusive
POST keys for the shared and localized revisions, legacy priority 10 and a
post-only SEO field. Keep the generated weighted vector and exact dictionary
reference.

**Why** — Post search needs the same typed source guarantees as authors and
tags. The compound foreign keys reject revisions from a different post or
locale and retain the exact source snapshots while a document references them.

**Verification** — RED failed on the missing POST column. Real PostgreSQL
verified title/body/SEO weights and rejected mismatched revision keys, rank,
locale and mixed ownership. A populated Atlas upgrade preserved an author and
a tag projection including their generated vectors. Atlas replay reported no
diagnostics. Local apply, strict PostgreSQL integration lint, sqlc drift and
the full PostgreSQL race suite (30.367 s) passed. The writer and restricted
publication transaction remain open.

## 2026-11-18 — Refresh search from published post revisions

**What** — Add typed SQL to load current published sources, upsert documents
only for matching published revisions, and prune documents that are no longer
eligible. The query scope is one exact locale or all locales of one locked
post. Title and SEO are read from the matched revision.

**Why** — Publication and rebuild need the same exact-revision checks. A draft,
stale projection input, or disabled locale must never supply a public
document. Rollback has to discard both the publication pointers and the
search changes.

**Verification** — RED failed on missing generated queries. PostgreSQL race
tests passed for draft exclusion, two locales, disabled-locale pruning, and
rolling back a publication plus its search document. The full PostgreSQL
race suite passed in 29.275 s. Strict integration lint reported zero findings
and sqlc reported no drift. The queries are verified using the migration-owner
fixture. The shared writer, restricted role grants and call from publication
remain open.

## 2026-11-18 — Refresh post search under the locale fence and owning post lock

**What** — Extract display text from the shared default Markdown AST. Preserve
formatting-adjacent words, labels, code and entities while omitting raw HTML
blocks, reference definitions and undisplayed link targets. Connect extraction
to the SQL writer under the locale fence and owning post lock. Add the
projection's exact grants to the API role template and readiness matrix.

**Why** — Publication and rebuild need one writer that derives search text
from the exact public revision. Lock ordering keeps locale eligibility and
post heads consistent until commit. Fan-out must roll back with the command.

**Verification** — RED failed on the missing Markdown extraction and writer.
Markdown race and focused PostgreSQL race passed. The real API role wrote the
two locale documents, and a migration-owner transaction verified the new
shared revision reached both before rollback restored the old state.
The protected application command and rebuild scheduling remain open.

Full strict Go lint, the Go race suite and the PostgreSQL race suite
(29.521 s) passed. sqlc reported no drift. Native Ory acceptance for
`TestExternalLinkCreationNativeGraphQL` passed against the rebuilt API and
the revised role template, confirming startup through the exact grant probe.

## 2026-11-18 — Commit protected post publication through the API role

**What** — Connect the publication command to the restricted SQL transaction.
Under the locale fence and post lock, validate both expected drafts, move
published pointers and the route, update the scoped search projection and
write the immutable receipt that emits redacted audit. Check the exact
publication grants in the existing startup probe.

**Why** — A reader must see a published route and its search documents
together. The editor can safely retry a failed or lost response and receive
the originally accepted revisions and first publication time.

**Verification** — RED failed on the missing adapter. Focused PostgreSQL race
verified the first publication rule, replay, changed-request conflict, stale
rejection, a forced deferred commit failure and successful retry. It also
verified scope over two locales: locale-only retains the published shared
revision, while shared publication refreshes both documents. GraphQL
publication exposure and the two-editor API race remain open.

Full strict Go lint, Go race, PostgreSQL race (27.585 s) and sqlc drift
passed. `TestPostEditorNativeGraphQL` passed against the rebuilt standalone
API with the exact updated grants. That native test verifies existing editor
readback and API startup; the publication mutation is tracked separately.

## 2026-11-18 — Expose protected post publication through gqlgen

**What** — Add the exact-locale GraphQL mutation, two explicit publication
modes, and a typed receipt/rejection/conflict union. Reuse existing Ory
operation authentication, origin rules, write timeout and application store.

**Why** — Editors need to choose whether to advance shared fields without
publishing a stale local or shared draft. An identical retry must return the
same accepted publication and first timestamp.

**Verification** — RED rejected the absent mutation in the standalone API.
Native Ory verified anonymous denial, first-publish rules, replay,
changed-input conflict, and anonymous readback of the published post.
The two-editor test observed both requests blocked on the owning post,
committed an in-flight draft, and verified stale refusal and the accepted new
revision. `task generate:check` passed with a temporary Git index seeded
before regeneration. The default-all lint check reported the exact generated
`PublishPostResult` return, which requires its own approved exception.

The Go race suite and integration/resource lint for Ory passed. Both native
publication cases passed three consecutive runs. Normal GraphQL lint reports
only the single `PublishPost returns interface` diagnostic.

The production-default API served 7,000 protected-read requests without
failures at concurrency 20 and target 100 req/s. Peak VmHWM was 17,276,928
bytes, 499,712 over the limit. Measurement p99 was 35.858 ms. The result is
[recorded separately](reports/p06-publication-protected-read-2026-11-18.json).
The resource gate remains open.

An independent run with explicit `GOMEMLIMIT=9MiB` also served all 7,000
responses, but peaked at 16,867,328 bytes, 90,112 over the limit. Measurement
p99 rose to 50.449 ms and the final GC count reached 4,838. The candidate did
not replace the defaults. See [the diagnostic report](reports/p06-publication-protected-read-limit9.json).

## 2026-11-18 — Read exact post revision history through the API role

**What** — Add sqlc pages for shared and localized history, plus exact
snapshot queries for comparing revision content. Pages sort by descending
sequence and use an exclusive continuation boundary. Add only the three history
column reads to the runtime grants and readiness matrix.

**Why** — An editor must compare retained snapshots without widening locale
scope or treating the current draft as the active public revision. The
history remains available after a locale is disabled. A continuation can
remain valid across pruned sequence gaps.

**Verification** — RED failed on the missing generated queries. The focused
PostgreSQL race test passed against the restricted role for exact locale,
draft/published markers, page boundaries, exact snapshot selection and retained
history for a disabled locale. The full PostgreSQL race suite passed in
30.113 s. Strict PostgreSQL integration lint had zero findings and sqlc had
no drift. The application authorization, scope-bound cursors, restore and retention
follow in separate slices.

## 2026-11-18 — Authorize scoped post revision history reads

**What** — Add protected post history page and snapshot use cases. Reuse the
existing canonical cursor codec with a separate post format identifier.
Bind each cursor to the post and exact locale or shared scope. Convert the
restricted PostgreSQL rows to typed application summaries and snapshots.

**Why** — Only users with `ReadDrafts` can inspect retained editorial
snapshots. A cursor from another post or locale cannot move the continuation
boundary. Descending sequence pagination remains usable across a pruned gap.

**Verification** — RED failed on the absent application port and PostgreSQL
reader. Focused Go and PostgreSQL race tests passed for the new read path.
The API transport, restore and retention remain separate acceptance steps.

The full Go and PostgreSQL race suites passed (PostgreSQL 30.545 s). Scoped
strict application and PostgreSQL lint had zero findings, and sqlc reported
no drift. The application integration test read both snapshot scopes through
the restricted database role.

## 2026-11-18 — Expose protected post history through GraphQL

**What** — Add `adminPostHistory` and `adminPostRevision` with a bounded page,
typed origin/save kind, draft/published markers, and scope-specific snapshots.
Wire both queries to the existing authenticated PostgreSQL reader and price
history lists by requested page size.

**Why** — The admin editor needs exact retained content for comparison before
restore. A cursor or snapshot selector must remain within the post and locale
for which it was issued.

**Verification** — RED failed with the history query absent from the real API.
The native Ory history and publication tests passed three runs. History tests
cover anonymous denial, continuation, exact shared and localized snapshots,
and cursor rejection across shared and localized scopes. The Go race suite,
Ory/PostgreSQL integration lint and complete codegen check passed. Codegen used
a temporary index. Scoped transport lint reported only the previously open
`PublishPost` signature. No new resource acceptance is claimed by these tests.

## 2026-11-18 — Restore retained post revisions as new drafts

**What** — Add stored-source restore queries for the shared and localized
draft heads. The localized restore copies Markdown, SEO media and ordered
internal/external occurrences. Shared restore copies attachment and relation
positions. Both record the source change. Localized revisions also record
their exact source revision and sequence.

**Why** — Restore must preserve the selected snapshot and historical context
without changing the live post. The caller supplies the observed draft head;
a stale head or a source from the wrong scope produces no new revision.

**Verification** — RED failed on the missing generated restore statements.
Both focused PostgreSQL race cases passed for exact copied data, new
sequences, source provenance, optimistic refusal and stable published
heads. The queries were tested as the migration owner. Restricted command
acceptance, receipt/audit and GraphQL are still pending.

Full PostgreSQL race passed in 29.959 s. Strict integration lint reported
zero findings and sqlc reported no drift.

## 2026-11-18 — Protect restore commands with scoped idempotency

**What** — Add a typed restore target for shared or localized revisions.
Bind the post, exact scope, observed draft and retained source to a
domain-separated fingerprint. Use the existing editorial transaction flow
for fresh authority, replay and committed receipt validation.

**Why** — A retry must restore the same snapshot into the same scope under
the same precondition. Returning a receipt requires a successful commit and
a new draft linked to the requested snapshot.

**Verification** — RED failed on the missing command and service. Go tests
verify the fingerprint, changed-input conflict, fresh actor checks, commit
failure withholding the receipt and rejection of a mismatched source.
These tests exercise the application port. PostgreSQL receipt/audit and
the real restricted transaction remain open.

The full `task test:race` suite passed. Strict lint for the content and
application packages reported zero findings.

## 2026-11-18 — Persist scoped post restore receipts and audit

**What** — Add immutable actor/command receipts with mutually exclusive
shared and localized revision keys. A deferred check binds the exact source,
new draft and restore change. Receipt insertion records redacted audit, and
the audit requires the matching receipt. Add the generated insert and read
queries for replay.

**Why** — Replay must return the accepted historical source and new draft.
A false source or orphan audit must fail the transaction, leaving the
previous draft and audit history intact.

**Verification** — RED failed on the missing receipt table. Real PostgreSQL
rejected an incorrect source at commit, rolled back the draft and audit, and
accepted retry with the correct source. Shared receipt, immutability,
orphan-audit refusal, and a populated upgrade were tested. Atlas replay and
local apply passed. Atlas MF101 remains visible on the partial unique index;
the previous constraint forbids operation 16 when the index is built.
The restricted runtime adapter remains open.

Strict PostgreSQL integration lint had zero findings. The full PostgreSQL
race suite passed in 32.470 s, including generated receipt write/read
acceptance and the populated upgrade. sqlc reported no drift.

## 2026-11-18 — Accept post restore through the restricted database role

**What** — Bind the post restore application service to the restricted
PostgreSQL pool. Lock the locale registry and owning post before checking
the exact draft head. Write the new draft and immutable receipt in the same
transaction. Extend the API role and exact readiness probe with the
column grants required to copy retained snapshots and record accepted commands.

**Why** — A retained revision can be restored only against the observed
head. The transaction must reject an occupied historical slug, withhold
the result on a failed commit, and return the original receipt on replay.

**Verification** — Focused PostgreSQL race tests passed under the restricted
role for both scopes, deferred commit failure and retry, identical replay,
changed input, stale draft, unavailable source and an occupied historical slug.

The full PostgreSQL race suite passed in 104.508 s. Strict integration lint
reported zero findings. sqlc reported no generated SQL drift.

## 2026-11-18 — Restore post drafts through GraphQL

**What** — Add `restorePost` to the gqlgen mutation root and compose the
restricted PostgreSQL service. The result carries the source revision and
the newly committed draft head. Shared and exact-locale restores use the
same command service. Map a reused post change key to `CommandConflict`.

**Why** — Editors need to restore a retained snapshot against the observed
draft head while preserving the live version. The caller receives the
same receipt on retry and receives no receipt if commit fails.

**Verification** — RED received BAD_REQUEST because the schema lacked the
mutation. Native Ory tests with an isolated restricted database passed
with the race detector in 3.771 s, covering shared and English restore,
anonymous refusal, a stale head, replay, key conflicts, and redacted deferred
commit failure followed by retry. The publication and history cases also
passed in that run. The Go race suite and full SQL/gqlgen/admin/Atlas drift
check passed. An isolated Git index preserved the existing staged files.
Strict tagged lint reports only the two outstanding generated-union
signatures for `PublishPost` and `RestorePost`.

The protected-read subset served all 7,000 requests at concurrency 20 and
the 100 req/s target. VmHWM reached 17,297,408 bytes against 16,777,216 bytes.
The p99 in the 60 s measurement window was 54.442 ms. The resource gate
remains open. This probe exercised live, ready, publicLocales and viewer
on the new binary. It did not send restore mutations.

## 2026-11-18 — Scope the two remaining gqlgen lint exceptions

**What** — Record Q-019 for the exact `PublishPost` and `RestorePost`
signatures. Match each resolver file, method and generated result type.
Commit `97e487f` preserves the existing staged GraphQL files.

**Why** — gqlgen requires the typed union interface for both mutations.
The owner approved these two diagnostics. Q-018 retains its original scope.

**Verification** — All three `task lint:go` passes reported zero issues. The
Go race suite passed.

## 2026-11-18 — Prune old autosaves in a single post scope

**What** — Atlas `20261113001600` adds the owner-only
`prune_post_autosaves` function and indexed provenance checks. The sqlc
call deletes up to 100 eligible revisions per batch for shared history
or one exact locale. It locks the post before reading candidate heads.

**Why** — Legacy MicroPosts uses `maxPerDoc: 50`. The rewrite retains
the latest 50 snapshots independently per scope, and permanently keeps
manual and published revisions. Source snapshots and current pointers
prevent deletion. A pruned autosave's immutable receipt remains replayable.

**Verification** — RED failed on the absent PostgreSQL function. Focused
race tests passed for both scopes, retry of a pruned autosave, preserved
history and media references, refusal by the API role, post lock
contention and populated upgrade. Atlas lint/replay and local apply
passed. sqlc reported no drift. Worker scheduling is the next task.

The full PostgreSQL race suite passed in 33.711 s against the final schema.
The retention migration remains in the working tree with its unpublished
prerequisite migrations.

## 2026-11-18 — Fence retention batches with durable leases

**What** — Atlas `20261113001700` adds job kind 12,
`PRUNE_POST_AUTOSAVES`, a canonical UUIDv7 and exact-locale payload, and a
semantic key scoped to the post and locale or shared history. A private
SQL function resolves scope from the stored payload. It takes the same
post lock as the editor, rechecks the matching job and retained attempt,
and rolls back the batch if the lease expires while the batch runs.
The dedicated worker grant has EXECUTE on this action.

**Why** — The worker must resume committed progress after interruption
and stale ownership must never authorize deletion. Using the post lock
before the job lock lets the future scheduler coalesce new work without
reversing editorial lock order.

**Verification** — RED rejected job kind 12. Focused PostgreSQL race tests
passed for the typed payload, duplicate active scope, restricted execution,
direct DELETE and API denial, and reclaim after a committed batch.
Atlas replay and local apply passed. sqlc reported no drift.

The upgrade fixture preserved a queued identity job at the old Atlas
version and claimed it on the new version. The full PostgreSQL race suite
passed in 38.829 s. All tagged Go lint passes and the full Go race suite
passed. The native Ory provisioning and identity worker startup process
tests passed with the race detector in 2.365 s.

## 2026-11-18 — Schedule and settle autosave pruning with the post transaction

**What** — Atlas `20261113001800` queues kind 12 after a new shared or
localized revision crosses sequence 50. The trigger runs in the editorial
transaction and coalesces active jobs by scope. The migration backfills
existing scopes above the threshold. A leased empty batch closes the job
and retained attempt atomically under the post lock.

**Why** — An edit rolled back by the caller must leave no cleanup work.
A committed edit behind a draining worker must join the active scope or
create a successor after settlement. Only an empty batch proves that
no additional revisions became eligible when references were removed.

**Verification** — RED proved the editor could commit a revision without
scheduling cleanup. Focused PostgreSQL race tests passed for rollback,
coalescing, shared and localized scope, and a restricted API-role write
blocked by live worker settlement. The waiting write committed a distinct
queued job after the original attempt closed. Atlas replay and local
apply passed, and sqlc reported no drift.

The populated upgrade test verified backfill of an existing localized
scope. The full PostgreSQL race suite passed in 37.768 s. All tagged
Go lint passes reported zero issues, and Go race plus the native Ory
provisioning, history and restore tests passed. The migration remains in
the worktree with its prerequisite migrations.

## 2026-11-18 — Bind retention execution to a dedicated PostgreSQL login

**What** — Atlas `20261113001900` adds fixed-kind claim and heartbeat
routines. Add typed sqlc ports, the Go batch executor and read-only
startup readiness for the dedicated retention LOGIN. The role can claim
and renew kind 12 and call the fenced batch action. Its only direct table
access reads the Atlas readiness columns.

**Why** — Reusing the identity role would give a retention process
unrelated queue and identity access. The private retention role needs
only three bounded actions. The executor keeps running until a committed
empty batch closes the job, including when a partial batch removes a
provenance reference and makes another revision eligible.

**Verification** — RED failed on missing scoped claim. The restricted LOGIN
and Go adapter acceptance passed with separate claim and renewal
connections. Missing EXECUTE, a grant on the jobs table and database-owner
credentials were rejected. Atlas replay, local apply, and sqlc drift
checks passed.

The full PostgreSQL race suite passed in 35.542 s. The final restricted
LOGIN cases passed after cleanup of their fixture. All tagged Go lint
checks and the Go race suite passed. The migration remains in the working
tree with its prerequisite migrations.

## 2026-11-18 — Run post retention in the private worker process

**What** — Add `cms-worker retention` to bind the dedicated role, bounded
poller, typed executor and separate lease heartbeat. Use the same
readiness-before-polling and joined signal shutdown path as the identity
worker. Add aggregate failure counters for retention kind 12.

**Why** — Retention needs independent credentials without an Ory provider.
The previous process could only claim identity work. A crashed retention
attempt must remain reclaimable without keeping a post lock or claiming
a successful result before PostgreSQL commits.

**Verification** — RED timed out waiting for the binary to claim retention.
GREEN observed the first process waiting on a real post lock, killed it,
then verified lease expiry and a second successful attempt. Exactly the
50 newest locale revisions plus the manual baseline remained. The restarted
process stopped on SIGTERM. Owner and Ory configuration rejection and the
previous identity/provisioning process cases also passed.

All three strict Go lint passes and the Go race suite passed. The full
PostgreSQL race suite passed in 35.372 s and sqlc reported no drift.
Final retention process tests passed in 3.064 s after fixture cleanup.
The worker changes remain in the worktree with the prerequisite queue
migrations and adapter.

## 2026-11-18 — Publish saved revisions from the static editor

**What** — Add the publication panel and generated operation. It displays
the current locale state, offers the two publication scopes, and uses two
locally confirmed draft IDs. Localized autosave exposes a head only when
its current content is committed. Shared-field edits also block a fresh
publish until saved. Retries retain the original command and scope.

**Why** — Fetching a new draft head at click time could publish someone
else's unseen edits. Keeping the expected heads local leaves concurrent
changes to the server's optimistic checks. A short autosave queue must
never expose its previous head as ready to publish.

**Verification** — RED failed on the missing publication module. The
static Chromium scenario covered first publication, scope selection,
dirty-state blocking and locale-only publication after autosave. All 88
admin unit tests, TypeScript and generated operation drift passed.
Q-020 limits the approved Biome rule exception to nine required Next.js
default exports. Commit `da88aee` contains that exception. Existing
editor components were split at the same behaviors to pass source limits.

Final Chromium passed in 31.458 s and verified the public route returned
the locale-only revision after publication. Full `lint:admin` passed
with the physical source checker and Q-020. The editor changes remain
in the working tree with the preceding static admin implementation.

## 2026-11-18 — Compare and restore post revisions in the static editor

**What** — Add independent shared and exact-locale history, cursor
continuation, and side-by-side current and historical snapshots. Restore
submits the compared head and source revision, retains the command for
ambiguous retries and locks editing until the committed revision is read
back. The restored editor reports completion and receives keyboard focus
at the status message.

**Why** — Editors need to see the actual historical fields before
replacing a draft. Binding the visible comparison to the command keeps
an unseen later edit from being silently overwritten. Checking the
receipt and fetching the committed head also preserves the distinction
between restored draft and currently published content.

**Verification** — RED failed on the missing history module. Typed tests
verify scope isolation, the compared head and exact restore receipts.
Chromium restored a historical localized slug and an earlier shared tag
snapshot against the native API, Ory and PostgreSQL. The published locale
still returned the title from its earlier publication.

Final Chromium passed in 31.883 s, including status focus, both restore
scopes and the public readback. Strict Biome, physical source checks,
TypeScript, GraphQL operation drift and all 90 admin tests passed. The
editor changes remain in the worktree with the static admin prerequisites.

## 2026-11-18 — Withdraw an exact locale while retaining route ownership

**What** — Add Atlas `20261113002000` and a scoped unpublish statement.
Clear one locale’s public revision and search row in the same transaction.
Keep the last public slug reserved and aliases dormant while unpublished.
Republishing activates the chosen draft slug and retargets those aliases.
Bind the Go command fingerprint to the exact locale and both observed
published heads.

**Why** — Withdrawal should hide the requested translation without
losing history, changing another language, or letting another post take
over the last public URL. Matching the public heads protects against an
editor withdrawing a publication that changed after they observed it.

**Verification** — RED failed on the absent SQL or Go command. Atlas replay
and local apply passed. The populated upgrade preserved a published post
and its prior audit. PostgreSQL checked stale refusal, rollback, public and
search removal, reserved URL ownership, history and unaffected other locale.
Strict Go lint and Go race passed. The current SQL and readiness grants
are generated without drift. Protected API and receipt work stays open.

The full PostgreSQL race suite passed in 51.019 s. The focused final
suite observed unpublish waiting for a publishing transaction, then
rejecting the old observed head after publication committed. Native
publication, restore and retention process regression tests passed
in 5.683 s. The route migration remains in the worktree with its
prerequisite migrations.

## 2026-11-18 — Commit and expose exact-locale withdrawal

**What** — Persist a scoped withdrawal receipt and audit in Atlas
`20261113002100`. Connect the restricted store to `unpublishPost` with
typed acceptance, rejection and conflict results. Preserve snapshots
referenced by those receipts during autosave retention.

**Why** — The client needs a stable result when the response is lost.
Returning the original receipt after republication avoids withdrawing
the newly published content. A deferred database check binds the
receipt to the exact withdrawal before the result can leave the API.

**Verification** — RED returned HTTP 400 before the schema supported
`unpublishPost`. The native Ory race tests passed in 4.165 s, covering
authentication, stale published IDs, removal of the public route,
republication, exact replay and a changed-command conflict. The focused
PostgreSQL race tests passed in 2.053 s, including rollback, audit and
preservation of a receipt's historical autosave. The Go race suite passed.

All three strict Go lint passes returned zero findings after Q-021 was
applied. Commit `5412447` records the exact gqlgen exception and the
owner's delegation for future justified lint exceptions. sqlc, gqlgen,
admin operation generation and Atlas validation passed with a temporary
Git index for the codegen baseline. The protected-read probe served 7,000
requests with no failures but reached 17,387,520 bytes VmHWM.

## 2026-11-18 — Withdraw the selected language from the static editor

**What** — Add confirmation for the visible locale, submit the two
published revision IDs, preserve the exact command on ambiguous response
and refresh the current published pointers after the committed receipt.

**Why** — The editor should be able to withdraw the observed publication
without exposing its draft or withdrawing a later publication. A replay
can return a historical receipt, so the UI refreshes current state before
displaying whether the locale is public.

**Verification** — RED failed on the missing withdrawal module. All
92 admin unit tests, strict TypeScript and physical source checks passed.
The Chromium test passed in 37.556 s. It cancelled the first confirmation,
discarded a committed reply, compared the retry payload and checked that
the public locale resolved to null. The source remains in the working
tree with the static editor and publication prerequisites.

Final static admin lint and operation drift passed. The first full
PostgreSQL race run overlapped the native resource probe and timed out
on advisory lock `(763002, 1)` shared by their fixtures. The isolated
full run passed in 53.468 s.

## 2026-11-18 — Enforce the enabled locale on withdrawal

**What** — Check the current locale registry in the scoped head read and
the SQL transition while holding the shared locale fence.

**Why** — A locale can be disabled with a publication pointer still
retained. Exact-locale editorial commands require an enabled locale.
The new check rejects the command without a receipt, audit, or projection
mutation.

**Verification** — The restricted PostgreSQL regression first accepted
a disabled locale. After the guard it passed with the entire focused
withdrawal race suite in 2.609 s. sqlc diff passed.

The unchanged Go lint and full PostgreSQL race suite passed after the
scope guard. PostgreSQL took 52.888 s and the native Ory withdrawal
test took 2.802 s. Final Chromium passed in 38.857 s on that API.

## 2026-11-18 — Match and withdraw a complete post publication

**What** — Add a Go command with an immutable, canonical set of observed
locale heads, and a typed sqlc transition that locks through the existing
locale fence and post lock. The query checks the complete observed set
before clearing locale publication heads, public routes and search rows.
It keeps the last public slugs reserved, the shared snapshot and the
original first publication timestamp.

**Why** — A whole-post command must reject an unseen publication or a
new language. It includes disabled-but-still-published locales so
enabling one later cannot expose a withdrawal that was only partial.

**Verification** — The initial tests failed on the missing core type and
SQL query. The Go core race test verifies canonical order, stable replay
fingerprints, independent snapshots, duplicates and scope validation.
Focused PostgreSQL race tests passed in 2.275 s and sqlc reported no drift.
They cover a missing locale, rollback, a disabled locale, and an actual
post lock held by a competing publisher. The SQL remains internal until
receipt, audit and application wiring land in P06.05b2.

The final suite also checked both retained routes, absence of all public
locale heads, and preservation of the shared snapshot and timestamp.
All three Go lint passes and the Go race suite passed. The full
PostgreSQL race suite passed in 38.747 s with no sqlc drift.

## 2026-11-18 — Commit a complete whole-post withdrawal receipt

**What** — Atlas `20261113002200` adds one immutable receipt and one
immutable row per withdrawn locale. One batch marker links the affected
translation heads to the receipt. Deferred checks compare the entire
batch, reserved slugs, and the public and search projections. The
matching API grants and retention exclusions preserve that history.

**Why** — Retry must recover the exact accepted set even after a later
publication. The database must reject a partial or missing receipt and
roll back routes, projections and audit together.

**Verification** — RED failed on the absent receipt table. Atlas replay
and localhost apply passed. Atlas emitted MF101 for the audit partial
unique index. Its predicate uses new operation 18, which the preceding
schema's check excludes. The populated upgrade preserved publication and
prior audit. Native PostgreSQL verified that missing or incomplete
receipts fail their expected constraints and leave both locales intact.

## 2026-11-18 — Expose protected whole-post withdrawal

**What** — Connect the restricted PostgreSQL store and editorial command
flow to `unpublishAllPostLocales`. Resolve the complete observed set
under the locale fence and post lock, and return the committed receipt.

**Why** — An old or partial selection must not hide a newer translation.
Exact replay returns historical facts and preserves any later publication.

**Verification** — RED failed on the missing Go service and, separately,
the missing gqlgen mutation. Focused PostgreSQL race checks passed,
including canonical replay, changed-command conflict and disabled actor
rejection. The native Ory race check for both withdrawal mutations
passed in 2.291 s. The protected publication read and browser action
remain in the next slice.

The protected publication read returns the complete set from one SQL
snapshot. A restricted-role test verified that disabled locales are
included with their registry flag. Native Ory verified the read before
withdrawal, its absence afterwards, and anonymous refusal. The final
native pair passed in 2.434 s. Go race, strict Go lint and all codegen
drift checks passed, and the full PostgreSQL race suite passed in
31.939 s. Q-022 is in commit `8cf2fa9`. The feature remains in the
working tree with its prerequisite migrations and generated API.

The current protected-read process served 7,000 requests with zero
failures and achieved 99.997 req/s in the measurement window with
concurrency 20. VmHWM was 17,686,528 bytes, above the 16,777,216-byte
limit. The full mixed-workload gate remains open. See the
[whole-post withdrawal report](reports/p06-whole-post-unpublish-protected-read-2026-11-18.json).

## 2026-11-18 — Confirm all published languages in the static admin

**What** — Add whole-post withdrawal to the publication panel. Read one
complete publication snapshot and display its languages before confirmation.
Keep the original command in memory through an ambiguous response and
refresh the current public pointers after acceptance.

**Why** — Editors should see every affected language, including disabled
languages with a published head. Retrying must preserve the confirmed
revisions and command UUID. Publication commands pause until the pending
withdrawal resolves.

**Verification** — RED failed on the missing client module and browser
action. The first browser implementation committed and retried the
withdrawal but failed to refresh because the draft selector included
extra fields. Sending only the post ID and locale fixed the request.
All 95 admin tests, strict TypeScript, Biome, source limits and admin
operation drift passed. Chromium passed in 32.641 s against real Go, Ory
and PostgreSQL. It verified cancel, confirmation, a dropped reply after
commit, byte-identical retry, and the public route before and after
withdrawal. Disabled-locale payloads are covered by the client tests
and restricted PostgreSQL test. The admin changes remain with their
uncommitted editor and API prerequisites.

## 2026-11-18 — Protect live post targets from concurrent deletion

**What** — Atlas `20261113002300` derives the live target key from
`posts.deleted_at` and makes every retained internal link reference it.
The restricted API uses the same queries and column grants as before.
The FK's name identifies a reference conflict for the deletion adapter.

**Why** — An application precheck can miss a reference inserted after
its snapshot. One PostgreSQL referential constraint arbitrates both
commit orders. The same rule preserves references held in retained
history and also covers self-links.

**Verification** — RED observed neither competing backend waiting.
The fixed schema observed both waits using PostgreSQL activity.
When the reference committed first, deletion failed with `23001`.
When deletion committed first, the new reference failed with `23503`
and its draft revision rolled back. Both identify
`translation_revision_links_live_post_target_fk`.
A populated upgrade preserved an existing link and marked an already
retired, unreferenced post as non-referenceable. Atlas replay and
local apply passed. MF103 flags the stored non-null column, which
always computes a Boolean on existing rows. MF101 flags the key that
includes the already-unique post ID. CD101 records replacement of the
old FK after the stronger key has been validated.
Full PostgreSQL race passed in 35.491 s. Native Ory create, autosave,
restore and whole-post withdrawal passed in 5.313 s.

## 2026-11-18 — Bind deletion confirmation to all editorial heads

**What** — Add a core deletion token covering the post UUID, the two
shared heads and both heads of every translation. The command
fingerprint binds the token and target separately from the retry key.

**Why** — Concurrent draft changes and publication changes must both
invalidate an old deletion confirmation. Sorting the exact locales
lets the same state replay consistently regardless of read order.

**Verification** — RED failed on the missing core type. The core tests
check canonical ordering, all head changes, duplicate locale refusal
and stable fingerprint across retry keys. The restricted deletion
transaction and GraphQL/editor paths are pending.

Final strict Go lint returned zero findings. The PostgreSQL reference
race and populated-upgrade tests passed in 1.992 s, the Go deletion
token race tests passed in 1.009 s, and sqlc showed no drift.
The slice remains with its prerequisite migrations in the worktree.

## 2026-11-18 — Commit post deletion and remove its projections

**What** — Atlas `20261113002400` adds a typed immutable receipt. The
restricted API inserts the receipt and a scoped trigger soft-deletes
the post, clears published heads and removes slugs and search rows.
The same transaction writes redacted audit operation 19/action 31.

**Why** — A failed commit must leave the post and every public
projection intact. The receipt gives an exact retry a stable result.
Scoping cleanup to the receipt keeps general slug deletion and direct
updates to the retirement timestamp outside the API role's grants.

**Verification** — RED failed on the missing receipt table. A forced
deferred failure rolled back both locale publications, routes and
search. The successful path preserved revision rows and the first
publication timestamp. The restricted role cannot issue either direct
slug deletion or retirement timestamp updates. Atlas replay and local
apply passed. The partial unique audit index has MF101 because Atlas
does not infer that the preceding check excludes operation 19.
The populated upgrade preserved an existing canonical link. Full
PostgreSQL race passed in 38.461 s.

## 2026-11-18 — Expose protected optimistic post deletion

**What** — Add the exact editorial state read, the restricted Go store
and `adminPostDeletion`/`deletePost` on GraphQL. The store locks the post
before comparing every draft/public head, including disabled locales.

**Why** — A confirmation must expire when the post changes after it is
viewed. A reference conflict needs a typed result. A transport retry
must return the original committed UTC timestamp.

**Verification** — Store RED reported missing service methods. Native
RED returned HTTP 400 before the schema was extended. Restricted
PostgreSQL verified the complete token, stale partial set, retained
reference conflict, exact replay and changed-command conflict.
Native Ory verified anonymous refusal, stale rejection after
publication, exact replay and public route removal. Both native
withdrawal/deletion cases passed in 2.367 s.

Final strict Go lint had zero findings. Go race and gqlgen, sqlc, admin
codegen and Atlas validation passed. The final native pair passed in
2.759 s. The exact gqlgen union rule is in Q-023, commit `5f22630`.
The feature stays with its prerequisite migrations in the worktree.

The protected-read process served 7,000 requests without failures at
approximately 100 req/s and concurrency 20. Its highest recorded VmHWM
was 17,084,416 bytes during warm-up. The final sample was 16,633,856.
The higher sample fails the 16,777,216-byte ceiling. The full mixed
workload remains pending. See the
[post deletion report](reports/p06-post-delete-protected-read-2026-11-18.json).

## 2026-11-18 — Confirm post deletion in the static editor

**What** — Add the post deletion confirmation, exact command retry,
typed stale/reference feedback and return to the refreshed post list.
Focus moves to Cancel on confirmation and to the success message when
the editor closes. Conflicting draft, publication and restore controls
pause while deletion is pending.

**Why** — A post-wide action affects every language and draft. Editors
need an explicit confirmation and a stable retry when a committed
response is lost.

**Verification** — Unit RED failed on the missing client module. The
Chromium RED could not find the action. Strict TypeScript, Biome and
physical source checks passed with 97 unit tests and clean admin
operation generation. Chromium passed in 32.684 s using the static
export, real Go API, PostgreSQL and native Ory. It cancelled the first
confirmation, dropped the original committed response, compared the
retried body and verified focused feedback after returning to the list.
The slice stays with the uncommitted editor and API prerequisites.

## 2026-11-18 — Protect authors referenced by retained posts

**What** — Atlas version `20261113002500` adds a restrictive live-author
key to canonical post-author memberships. Retirement and a shared
restore to a retired snapshot return the typed `REFERENCED` rejection
when a retained post revision uses the author.

**Why** — Retirement must keep retained drafts and revision history
consistent. PostgreSQL enforces both transition directions under
concurrent writes and rolls back the failed author command and receipt.

**Verification** — The RED test showed retirement succeeding with a
retained membership. PostgreSQL race tests then verified rejection,
rollback, concurrent canonical membership and an upgrade retaining
existing membership. Native Ory and GraphQL verified `REFERENCED`.
Strict Go lint, Go race and codegen drift checks passed in the Dev Container. Atlas
replay and local apply passed with MF103, MF101 and CD101 advisories.
The generated boolean is populated from the existing row, the unique
key includes the existing primary key, and the new foreign key is
validated before the previous key is removed. A pre-existing reference
to a retired author would block migration and needs a data decision.
The slice stays in the worktree with its prerequisite migrations and
API changes.

## 2026-11-18 — Protect external links used by current publications

**What** — Atlas `20261113002600` derives one active external-link
membership per post and published locale. A restrictive live-link
foreign key guards publication and retirement, including restoration
to a retired snapshot. Withdrawal releases the membership. Drafts
and revision history keep their immutable link references.

**Why** — A current publication must resolve its external links across
concurrent publish and retire commands. A foreign key coordinates both
writes in PostgreSQL. The publication trigger owns membership rows
without giving the API role a direct write grant. Publications in
disabled locales keep their guard because the locale can be re-enabled.

**Verification** — The initial integration test failed because retirement
succeeded after publication. The final targeted race run verified both
transaction orders, a populated upgrade, withdrawal, retirement,
refusal to republish a retired link and refusal to restore the link to
its retired version once republished. The restricted role published
successfully and direct deletion of the membership returned SQLSTATE
`42501`. The full PostgreSQL integration suite passed with the race
detector in 50.785 s. Go race, strict Go lint and sqlc drift passed.
Atlas replay and local apply passed with MF103 and MF101 advisories.
The live flag is generated from the stored retirement state. The
composite key includes the existing primary key. If current publications point to retired links, backfill
fails and rolls back for an explicit data decision.

The migration stays in the worktree with its prerequisite migrations.
P06.05d2b still needs typed publication, retirement and restore results,
protected GraphQL retirement and static admin acceptance.

## 2026-11-18 — Return typed publication and retirement conflicts

**What** — Add the protected `retireExternalLink` mutation using the
observed shared head. Its successful receipt includes the retirement
state. An in-use link returns `REFERENCED` on retirement or restore to
a retired snapshot. Publication with a retired link returns
`EXTERNAL_LINK_UNAVAILABLE`.

**Why** — The editor needs to distinguish a blocked editorial change
from an infrastructure failure. A failed transition rolls back the
command claim, so the same command can succeed once the blocking
publication is withdrawn or the link is live again. A committed
retirement replays its original receipt.

**Verification** — The first native test failed because retirement
was absent from the schema. The final four native Ory cases passed in
4.559 s under the restricted PostgreSQL role. The lifecycle test
verified unauthenticated refusal, the two typed conflicts, successful
same-command retry after unpublication, exact receipt replay, and
publication after restoring a live link. Go race, strict Go lint,
TypeScript, gqlgen/sqlc/admin drift and Atlas validation passed. Q-024
records the exact gqlgen union diagnostic in commit `d20f4e8`.
The GraphQL slice remains with its prerequisite migrations in the
worktree. The static editor action and Chromium remain P06.05d2b2.

## 2026-11-18 — Confirm external link retirement in the static admin

**What** — Add an inline shadcn confirmation card in external link
details. Retirement binds to the shared head observed on confirmation.
The client preserves the original request for an unknown outcome and
validates the link, scope, next head and retirement flag in the receipt.
It displays separate stale and published-reference feedback, refreshes
details, history and list, and focuses the result.

**Why** — The link can still appear in editorial history after retirement.
Editors need to distinguish a publication that blocks retirement from a
lost response to a committed command. The matching replay receipt resolves
that uncertainty without adding another revision.

**Verification** — Unit RED failed on the missing client. Chromium RED
reached the link detail and could not find retirement. The final static
export passed Chromium against Go, PostgreSQL and native Ory in 36.888 s.
It cancelled the first confirmation, verified Cancel focus, dropped the
committed response and compared the retry body and receipt byte for
byte. The link details refreshed and focused the confirmation message.
TypeScript, strict Biome, source limits, admin codegen drift and 99 unit
tests passed. The P06 native regression selection passed with the race
detector in 15.410 s. This slice stays in the worktree with its UI, API
and migration prerequisites. VmHWM was not measured again for this slice.

## 2026-11-18 — Define the direct image upload declaration

**What** — Add a Go core value for the original display basename,
declared image MIME, exact byte count through 20 MiB and optional
SHA-256. Copy the checksum, preserve display bytes and derive the
temporary object key from the upload UUIDv7. Produce a versioned
fingerprint for replay comparison within the future scoped command.

**Why** — An object key must stay independent of the display name.
A command UUID must distinguish changed bytes or metadata from a safe
retry. The legacy Payload collection accepted `image/*`. The rewrite
keeps the image-family declaration, excludes SVG and leaves byte
identification and decoder support to the verification worker.

**Verification** — RED failed on the absent core package. Core race
tests then passed with 96.6% statement coverage. Strict Go lint and the
full Go race suite passed in the Dev Container. The core also passed
against an isolated archive of Git HEAD with only this patch applied.
Commit `6ca3064` preserves the earlier staged GraphQL files. P07.01b
owns durable intent and expiry. Real S3 verification remains pending.

## 2026-11-18 — Persist actor-scoped media upload intents

**What** — Add Atlas version `20261113002700`, sqlc operations and a
Go application service for immutable upload declarations. PostgreSQL
generates the UUIDv7 and object key and fixes expiry at creation plus
15 minutes. An exact retry replays the committed receipt without extending
expiry. A changed declaration under the same actor and command conflicts.

**Why** — The future signer needs a committed temporary key and an
absolute expiry. Separate actors may use the same command UUID. Locking
the local actor before receipt lookup stops a revoked session from
obtaining an existing intent. The role manifest grants only column-level
insertion and receipt reads.

**Verification** — RED failed on the missing table. The restricted role
verified unchanged replay, conflict, access revocation and SQLSTATE
`42501` for mutation of an existing declaration. A deferred failure at
COMMIT returned no receipt, and retry succeeded after removing the test
trigger. Schema tests checked actor scoping, validation in PostgreSQL and
upgrade preserving existing media. Targeted PostgreSQL tests ran under
`-race` in 3.881 s. Full PostgreSQL race regression passed in 36.229 s.
The native Ory publication smoke passed in 2.503 s.
Strict Go lint, Go race, sqlc drift, Atlas replay and
local apply passed. The schema depends on earlier uncommitted migrations,
so the slice stays in the worktree. The S3 signer and native transfer
acceptance remain P07.01c.

## 2026-11-18 — Sign direct media PUTs and verify on RustFS

**What** — Add an AWS Go SDK v2 SigV4 upload signer and compose it after
the committed intent in the application. Sign the path-style object
key, exact length, MIME and optional SHA-256. Clamp the grant deadline
to the earlier of the durable intent and temporary credentials. The
grant redacts the URL in Go diagnostic formatting.

**Why** — The upload should go directly from browser to storage. A
known-length File carries the signed length, the returned Content-Type
and any checksum header. PostgreSQL releases its transaction before
credential retrieval. A signing failure can be retried within the
same original window. See [AWS SigV4](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-query-string-auth.html)
and the [Fetch header rules](https://fetch.spec.whatwg.org/#forbidden-request-header).

**Verification** — RED failed on the absent adapter and application
composition. The post-commit application test verified a failed commit
never calls the signer. `task test:integration:s3` passed in 1.163 s
against the checksum-pinned [RustFS 1.0.5 release](https://github.com/rustfs/rustfs/releases/tag/1.0.5)
on Linux arm64. The real service accepted the signed upload and HEAD
metadata and rejected changed length, MIME, checksum and expired
signatures. The allowed preflight got the configured origin; the
unlisted origin received no CORS grant. Strict Go lint, including the
S3 integration tag, and Go race passed. The native process uses loopback
and a temporary directory. No Dev Container lifecycle change was needed.

The slice stays in the worktree with the preceding upload-intent
changes. The API exposure, browser transfer and atomic verification
queue remain pending.

## 2026-11-18 — Atomically queue verification for an observed upload

**What** — Atlas `20261113002800` adds an immutable storage-observation
receipt and permits kind 11 `VERIFY_MEDIA_UPLOAD`. Inserting a correctly
scoped receipt validates the active actor, expiry and declared metadata,
then advances the upload to `UPLOADED` and queues a single job. The
observation retains ETag and optional version for the worker. The job
payload consists of the upload UUID alone.

**Why** — The queue must never see an upload without a committed
observation. PostgreSQL links the upload, receipt and job in one
transaction and rejects orphan jobs through deferred validation. The
API grant supplies a receipt insert and scoped receipt fields. Trigger
functions and direct updates to the upload stay outside the API role.

**Verification** — RED failed because the finalization table was absent.
Targeted real PostgreSQL verified a successful transition, duplicate
replay, a second connection blocked on the uncommitted first receipt,
rollback, orphan job rejection, rejected mismatch and expiry, and a
populated upgrade. The declared-checksum test rejected absent and mismatched
SHA-256 and accepted the same verified digest. The full PostgreSQL race
suite passed in 45.365 s. Strict Go lint, sqlc drift, Go race and the
native Ory API/worker smoke passed. Live RustFS returned the stored
SHA-256 on a signed HEAD with checksum mode enabled. Atlas replay and
local apply passed with the MF101
advisory for the composite unique key, which includes the existing
primary key. The old identity and post-retention kinds remain unchanged.

This migration stays in the worktree with its prerequisite migrations.
The application still needs the real S3 HEAD-to-receipt path and replay
read. GraphQL, browser transfer and the verification worker remain open.

## 2026-11-18 — Connect S3 HEAD to the verification receipt

**What** — Add a bounded signed HEAD adapter and apply its metadata to
the scoped PostgreSQL finalization path. The first transaction returns
an existing job, checks expiry or supplies the declaration for HEAD.
The second transaction rechecks actor, replay and expiry before
inserting the immutable observation. The HTTP adapter keeps provider
responses out of diagnostics and reads metadata only.

**Why** — A retried finalization must still report its queued job when
S3 is unavailable. The external request must not hold the actor lock
or allow an actor revoked during HEAD to enqueue work. The worker
receives ETag or the available S3 version for a conditional read.

**Verification** — RED failed on the absent service/store and HEAD
adapter. Restricted PostgreSQL verified a mismatched HEAD leaves the
declaration untouched, valid observations create a job, and replay
returns it without a second storage call. A test revoked the editor
through a distinct PostgreSQL connection during HEAD and verified the
subsequent refusal and rollback. The live RustFS test verified length,
MIME, SHA-256, ETag and a missing key in 1.243 s. The full PostgreSQL race
suite passed in 44.266 s. Strict Go lint, Go race, sqlc drift and the
native Ory API/worker smoke passed. No new Atlas migration was needed.
The implementation stays in the worktree with prerequisite migrations.
GraphQL and browser acceptance remain open.

## 2026-11-18 — Expose direct uploads through GraphQL

**What** — Compose the S3 PUT signer and HEAD reader into the API behind
explicit media configuration. Expose typed upload and finalization results
through gqlgen and add a GraphQL test with native Ory, restricted PostgreSQL
and the checksum-pinned RustFS process. The architecture check explicitly
requires the S3 adapter for the API's signed metadata path. Q-025 records
the two exact generated union return types.

**Why** — The static admin needs a protected grant for direct PUT and a
stable receipt for a queued verification. The upload's bytes belong in S3,
and a committed finalization must survive deletion of the temporary object.

**Verification** — RED returned HTTP 400 against the absent mutation.
The integration test passed in 2.465 s. It exercised anonymous rejection,
exact create replay, changed-input conflict, missing object, direct PUT,
and finalization replay after deleting the object. RustFS integration
passed in 1.135 s. Strict Go lint, Go race, sqlc/gqlgen/admin drift and Atlas
validation passed. The protected-read probe with storage disabled served
7,000 requests without request failures, but peaked at 17,346,560 bytes
against the 16 MiB VmHWM limit. Browser transfer, worker validation and the
full mixed resource gate remain open.

## 2026-11-18 — Bind verification reads to the accepted S3 object

**What** — Add signed conditional GET for the temporary upload key. Send
the observed ETag as If-Match and select the persisted version when present.
Validate identity, length, MIME and any observed checksum before giving the
caller the bounded stream. Reuse request signing with the metadata-only HEAD.

**Why** — A presigned PUT can be replayed until it expires. Verification
needs the specific accepted generation or an explicit mismatch. Bucket
versioning allows an accepted generation to be read after a replacement.

**Verification** — RED failed on the missing reader. The focused
HTTP race tests passed for signing, version selection, metadata mismatch,
missing object and refusal to redirect. The pinned RustFS race suite
passed in 1.297 s with actual unversioned replacement/deletion and
versioned read-after-replacement. The Ory/PostgreSQL/RustFS GraphQL
regression passed in 3.488 s. Full Go race and strict lint passed.
Code and documentation remain with their existing prerequisites in the
worktree. P07.02 still needs the private worker path and byte validation.

## 2026-11-18 — Stage and hash bounded media payloads

**What** — Stream exactly the expected byte count to a staging sink and
return SHA-256 over those bytes. Require EOF after the accepted length and
match the expected digest when present. A failed transfer may leave partial
staging, which its owner discards. I/O failures remain distinct from proved
length or digest mismatches.

**Why** — The decoder and final copy need the exact bytes read from the
accepted generation. A bounded stream also lets a worker keep staging on
disk and avoid retaining the encoded payload in memory.

**Verification** — RED reported the missing operation. Race tests cover
exact length, the 20 MiB cap, short and extra bytes, checksum mismatch and
interrupted reads or writes including at the length boundary. Full Go race
and strict lint passed. The live RustFS test on the working tree staged both
current and pinned-version bytes and matched their expected digests in
the 1.390 s suite. Decoder and worker publication gates remain open.

## 2026-11-18 — Verify raster format and dimensions before publication

**What** — Add a worker-side PNG/JPEG/WebP adapter for staged bytes. Bound
configuration scans to 1 MiB, each side to 8192 pixels and decoded images
to 16,777,216 pixels. Fully decode and recheck the dimensions. Pin the
Go WebP decoder at v0.48.0 and update its x/text and x/sync requirements.
The depguard rule permits that decoder only in this adapter.

**Why** — The legacy generator supports these three formats. A plausible
header or declared MIME does not establish valid image data. Early bounds
prevent the worker from allocating pixels based only on an untrusted header.

**Verification** — RED failed on the absent adapter. Tests decode valid
PNG/JPEG/WebP and reject wrong MIME, truncated PNG, an oversized JPEG
header and dimensions above both limits. Live RustFS exercised signed PUT,
HEAD, conditional GET, SHA-256 and PNG decode in the 1.380 s raster suite.
Strict lint, full Go race and Go module verification passed. The tagged
integration test stays with its uncommitted S3 prerequisites. The worker
claim/publication path and additional legacy formats remain open.

## 2026-11-18 — Preserve verified bytes at the final S3 key

**What** — Define the digest/length blob identity and match the generated
PostgreSQL key. The working-tree worker operation reads the accepted S3
generation, owns a temporary staging file, checks SHA-256 and raster
dimensions, and streams exactly the staged bytes to the final bucket.
Conditional PUT and a checksum-enabled HEAD allow reuse only when
persisted length, SHA-256 and MIME match.

**Why** — A replaced temporary key cannot change verified bytes. An
interrupted worker can reuse a previously stored blob without rewriting
its object version. PostgreSQL registration still needs a separate
lease-fenced transaction.

**Verification** — RED failed on the absent key/PUT and worker operation.
RustFS verified final object bytes, unchanged version on retry, and no
final key for malformed PNG in the 1.251 s raster test suite. The S3
suite passed in 1.448 s. Strict Go lint, full Go race and the native
media GraphQL regression passed. Only the independent core identity
is in this commit. The S3 and worker operation stay with their
prerequisites in the worktree.

## 2026-11-18 — Settle verified media under a PostgreSQL lease

**What** — Register verified blobs and media through one kind-11 completion
function. Write an immutable upload-to-media receipt, advance the upload
to finalized and close the attempt and job with one settlement time.
Add the generated sqlc call and grant only function execution to the
dedicated media role.

**Why** — S3 reuse after interruption must produce independent media
records only for distinct uploads. If a worker loses its lease while
waiting on a shared blob, its transaction must roll back before any
media record becomes visible.

**Verification** — RED reached PostgreSQL and failed with the missing
function. Targeted PostgreSQL race tests passed in 4.478 s. They verified
direct role denials, stale replay, shared blob reuse, incompatible blob
metadata, rollback when the lease expires during a database lock wait
and upgrade of an accepted upload from Atlas 20261113002800.
Atlas replay found no diagnostics and local apply succeeded. The full
PostgreSQL race suite passed in 54.006 s. Strict Go lint, sqlc drift
and the full Go race suite also passed. Migration,
adapter and generated code remain in the worktree with their existing
prerequisites. The compiled worker has yet to claim and settle the job.

## 2026-11-18 — Fence the private media worker lease and observation

**What** — Add kind-11 claim, heartbeat, accepted-observation read and
known-failure settlement. Media and retention claim/heartbeat use one
ungranted implementation with fixed-kind wrappers. The typed sqlc store
returns a committed lease or maps an absent current observation to lost
ownership. The media role grants only named actions and schema readiness.

**Why** — A lost or expired worker must not act on new observation data
or finish another job. The existing local lease policy already supports
crash recovery before durable settlement and caps attempts. Sharing it
preserves one implementation while keeping role authority separate.

**Verification** — RED reported the missing claim function. Focused
PostgreSQL race tests passed in 4.466 s, including SKIP LOCKED, expiry,
five-attempt exhaustion, renewal, accepted receipt read, terminal
failure, restricted role and retention compatibility. Atlas replay and
local apply succeeded without diagnostics. The full PostgreSQL race
suite passed in 38.194 s. Strict Go lint, Go race and sqlc drift checks
passed. Migration, role, store and
sqlc output remain with their existing prerequisites in the worktree.
The compiled media worker and restart acceptance remain open.

## 2026-11-18 — Run the private media worker and verify crash recovery

**What** — Add the media process mode, a restricted startup grant
probe and supervised execution for verification jobs. Reuse the local
worker polling loop and record bounded numerical failure counts. The
media process uses private S3 credentials, stores verified bytes and
settles through the existing lease-fenced SQL command.

**Why** — The background lifecycle needs to survive losing the process
between the S3 and PostgreSQL commits. It also needs to settle known
invalid content without publishing a final object.

**Verification** — The compiled worker passed live PostgreSQL and
RustFS tests for restart after SIGKILL with an unchanged S3 version and
one registered media ID, malformed PNG rejection, and missing/excess
database grants in 5.458 s. The retention and media lease regression
passed in 2.645 s. Strict Go lint, Go race and sqlc drift passed.
SIGKILL does not by itself cancel a PostgreSQL statement
that is already executing, so the recovery test holds the actual blob
lock until the killed process has lost its lease. Code and tests remain
with their existing prerequisites in the worktree.

## 2026-11-18 — Add localized media text and revision history

**What** — Define required alt text and optional description/caption as
exact UTF-8 values with byte limits. Add a PostgreSQL current head and
immutable text snapshots per media/locale. The database requires matched
head fields and versions and checks exact source text on restore.

**Why** — A media variant needs localized editorial history independent
of blob deduplication. Restoring an old caption must neither rewrite
other locales nor change which bytes back the media.

**Verification** — RED failed on the absent Go text type and PostgreSQL
tables. Strict lint, Go race and sqlc drift passed. PostgreSQL history,
blob and schema tests passed in 1.833 s. They exercised exact text restore,
cross-locale rejection, altered restore text, version skips, immutable
history and an Atlas upgrade with registered media and an unchanged blob
key. Atlas CE replay had no diagnostics and local apply succeeded.
The schema stays with its dependent migrations in the worktree. Upload
metadata capture and editor API commands remain open.

## 2026-11-18 — Carry initial media text through worker registration

**What** — Bind initial locale, alt, description and caption to the upload
fingerprint and require them through the initialText shape (description
and caption are optional). Persist the accepted fields under the restricted
API role and publish revision one inside the worker registration transaction.

**Why** — The initial text is editorial data. Reusing a command with changed
text or locale must conflict, and a retry must preserve the accepted text
even if the locale is disabled while verification runs.

**Verification** — RED failed on the missing Go method and GraphQL field.
Native Ory + GraphQL + RustFS passed in 7.986 s, including exact replay,
changed text/locale conflict and disabled locale refusal. The compiled
worker recovery suite passed in 7.140 s with an unchanged S3 version
and one matching revision after restart. PostgreSQL completion, media
history and a populated upgrade of a pre-text upload passed in 4.620 s.
Strict Go lint, Go race, local Atlas apply/replay and SQL/GraphQL/admin
codegen drift passed. The independent core fingerprint is committed.
Migration and runtime wiring stay with pending prerequisite changes.

## 2026-11-18 — Read public media in one exact locale

**What** — Add the public media read use case, SQL projection, narrow API
grants and gqlgen query. Return current localized text and verified media
dimensions, type and length. An absent locale or deleted media returns null.

**Why** — Public pages need current localized presentation details without
editorial history, creator data or object storage coordinates.

**Verification** — RED rejected the missing GraphQL field. The standalone API
with native Ory and PostgreSQL passed in 3.327 s. The anonymous fixture checked
a current revision change, optional null/empty text, missing and disabled
locales with a default translation present, and soft deletion. Restricted
PostgreSQL projection/history/readiness passed in 1.837 s, including denied
object-key, creator, current-revision, history and write access. Strict Go
lint, Go race and SQL/GraphQL/admin codegen drift passed. The independent
application contract is committed. SQL, API grants and GraphQL wiring stay
with pending prerequisites in the worktree. Binary delivery and editor
metadata/history remain open.

## 2026-11-18 — Define localized media write commands

**What.** Add typed media add-locale, edit and restore commands. Edit
and restore bind the exact media, locale, expected revision ID and row
version. Restore also binds an immutable source revision.

**Why.** The API mutation contract and ADR-0008 require an exact optimistic
precondition. Under the legacy CMS, alt, description and caption share the
same locale. The new commands preserve those fields and their exact values.

**Verification.** Core media tests cover valid and invalid command shapes,
nullable text, exact scopes and head/source identity. The core race suite
passed with 98.3% statement coverage across the media package.

## 2026-11-18 — Read exact editorial media revisions

**What** — Add protected current text and its optimistic head, cursor-paged
history and single-revision lookup with restore provenance. The application
checks ManageMedia and the API grants the named head and snapshot columns.
The history cursor binds to one media ID and locale.

**Why** — The editor needs a current revision token and an exact historical
snapshot before it can submit an edit or restore. Public media responses
remain limited to the current presentation text and image properties.

**Verification** — RED rejected the absent GraphQL fields. The native Ory and
PostgreSQL editor/read suite passed in 2.702 s, including denied anonymous
reads, current head, two history pages and cross-locale cursor/revision
isolation. Restricted PostgreSQL tests passed in 1.668 s and checked exact
restoredFrom, hidden current text after soft deletion and retained history.
Strict Go lint, Go race and SQL/GraphQL/admin drift passed. Native admin
tag detail/history/revision regression passed in 3.993 s. Runtime and
generated code stay with prerequisite changes in the worktree. Editor
writes and browser integration remain open.

### P07.04b4 — Transactional media translation commands

**What.** Atlas migration `20261113003300` adds insert-only command
submission and immutable receipts for add-locale, edit and restore.
The SQL boundary locks the live media, checks the actor, enabled locale,
expected head and exact source scope, and inserts an editorial audit for
each changed head. The typed sqlc replay query compares the complete
request, preserving NULL versus empty text and the original request ID.

**Why.** Competing writers need a single version decision, including the
first write to an absent locale. A no-op edit retains the current snapshot
and has a durable response without adding editorial history. A restore
copies immutable source text and records its provenance even when the
current text matches. Editorial commands use a separate metadata change
scope so an upload command ID cannot collide with an add-locale command ID.

**Verification.** The initial PostgreSQL test failed with SQLSTATE 42P01.
Restricted-role integration under the race detector passed, including
rollback visibility from a second connection, historical replay, invalid
restore scope, stale writes and populated upgrade. The full Go race
suite, strict Go lint, sqlc drift and native media API tests passed.
The migration applied in the local Dev Container database. Atlas replay completed with MF101
on the new partial unique audit index. Its predicate matches only
operation 20, which the preceding audit constraint forbids.

**Gate.** Database command boundary implemented. The Go service, adapter
transaction, GraphQL mutations and browser editorial workflow are pending.

### P07.04b5 — Go media translation service and exact expected head

**What.** Add the commit-fenced application service and pgx/sqlc adapter.
Each attempt requires ManageMedia and checks the active CMS actor under
lock, including exact replays. The adapter maps database rejections by
constraint and exposes the original result only after commit. Atlas
`20261113003400` adds the expected revision ID to edit and restore command
identity and enforces that it belongs to the exact version and locale.

**Why.** An expected version alone cannot identify the editor's observed
revision. The scoped foreign key and locked version check enforce
the mutation contract together. The upgrade derives earlier accepted
receipts' expected IDs from existing immutable history.

**Verification.** Under the restricted API role, Go integration covers
add/edit/restore, original replay, changed request, stale version, wrong
ID with the correct version, actor deactivation and a deferred commit
failure followed by safe retry. Atlas replay found no diagnostics for
`20261113003400`, populated receipt backfill passed, and the migration
applied in the local Dev Container database. Strict Go lint, Go race,
sqlc drift and the existing native media API scenarios passed.

**Gate.** Core and Go write path verified. GraphQL mutations and browser
acceptance are pending.

### P07.04b6 — GraphQL media translation writes

**What.** Expose `addMediaLocale`, `editMediaTranslation` and
`restoreMediaTranslation` as a typed GraphQL union. Bind the Go service
to the restricted API pool independently of the S3 upload endpoints.
The API passes exact scope, nullable text, expected revision and version
to the command boundary.

**Why.** Editors need a stable committed head for immediate metadata
editing and safe restore. The version and ID prevent stale writes.
The same command can be retried after a lost response while changing
null to an empty string remains a distinct request.

**Verification.** Before implementation, the native test failed GraphQL
validation. The compiled API then passed the native Ory/PostgreSQL media
tests in 2.733 s, including upload with RustFS, unauthenticated denial,
localized write and restore, noncanonical version, stale revision,
wrong-scope source, original replay and changed-input conflict.
Public reads returned the restored alt and empty caption. Strict Go lint,
Go race and sqlc, gqlgen, admin GraphQL and Atlas drift checks passed.
Q-026 limits the gqlgen union exception to four exact signatures.

**Resource evidence.** `task test:load:auth` completed 1,000 warm-up and
6,000 measured requests without errors at 20 concurrent and 100 req/s.
Peak VmHWM was 18,051,072 bytes (17.21 MiB), above 16 MiB. This is the
protected read probe. Its logs do not isolate the cause of the peak.
See `docs/reports/p07-media-translation-protected-resource.json`.
The complete mixed workload gate remains open.

**Gate.** GraphQL write acceptance passed. Browser media editing,
reference-safe delete, binary delivery, and the resource gate remain open.

### P07.04c — Protect media used by retained post revisions

**What.** Atlas `20261113003500` points post attachment and localized SEO
references at the existing `media(id, available)` key. Partial indexes
support the restrictive checks on both retained revision tables.

**Why.** An ID-only foreign key allowed both the reference and a concurrent
soft deletion to commit. The shared live key serializes those operations
and preserves the bytes needed to read or restore retained revisions.
A new constraint is validated before its predecessor is dropped.

**Verification.** On the previous schema all four real PostgreSQL race
cases admitted both writes. On the new schema, attachment and SEO races
block the second transaction. The loser receives the expected named
restriction or foreign-key violation. A populated upgrade retained both
references, and a separate media record with only text history could
still be soft-deleted. Existing historical and current author avatar
protection, API readiness, Go race, strict Go lint, and sqlc drift passed.
Atlas applied locally. Full replay reported two CD101 warnings for the
old foreign keys, which were replaced by stricter validated keys.

**Gate.** Retained references are protected at the database boundary.
Media delete commands and delayed blob cleanup are pending.

### P07 resource follow-up — Linux process memory breakdown

**What.** Repeat the unchanged protected read probe and sample the owned
API child's Linux `/proc/<pid>/status` every 250 ms. The temporary observer
selects the exact executable and confirms its ancestry under the current
test process. The previous resource report is preserved.

**Why.** Attribute the 16 MiB miss before changing runtime or the workload.

**Verification.** Again 6,000 measured requests passed. The sampled peak
RSS was 18,096,128 bytes: 6,160,384 anonymous bytes and 11,935,744
file-backed bytes. At the final sample RSS was 14,888,960 bytes. The
probe itself failed with warm/final VmHWM of 17,874,944/17,661,952 bytes.
See `docs/reports/p07-protected-resource-memory-breakdown.json`.
The file-backed share at the sampled peak is about 66%. These process
counters identify the memory category. They do not locate a specific
mapped segment or allocation site. The probe and 16 MiB limit remain
unchanged. Runtime/code footprint and the final mixed workload need
further investigation.

The Dev Container stopped during the follow-up verification (exit 143,
OOMKilled=false). The authorized devcontainer up reused the same container.
PostgreSQL tmpfs was empty after restart, so the native fixture initially
failed on the missing Atlas schema. Applying the complete 64-migration
chain restored local prerequisites. Native media API acceptance then
passed in 2.555 s. No lifecycle configuration was changed.

### P07.04d — Committed media deletion receipts and Go service

**What.** Atlas `20261113003600` accepts a media deletion request under
the restricted API role and atomically retires the media record, writes
the immutable original receipt and records audit operation 21/action 35.
The Go service rechecks ManageMedia and locks the actor. pgx/sqlc maps
the exact media result to application types. A reused command targeting
different media returns a conflict.

**Why.** Retiring a media identity must preserve its localized history,
serialize against retained references and publish its result after
commit. Other active media records can share the blob. Deletion of
object bytes needs the later cleanup worker's reference checks.

**Verification.** RED first failed on the absent receipt table, then
the Go test failed on the absent service. Restricted-role PostgreSQL
tests cover original replay, one retirement per media, denied direct
canonical writes and receipt deletion, retained references, actor
deactivation, observer visibility, rollback, immutable accepted results
and a populated Atlas upgrade. The Go path also verifies deferred commit
failure and safe retry with the same command ID. Strict Go lint, Go
race, sqlc drift, migration replay and local apply were run. Replay
reported MF101 for the partial unique index on operation 21. The prior
audit constraint rejects all rows matching that predicate.

**Gate.** Database and Go deletion boundary implemented. The GraphQL
mutation, durable blob-deletion scheduling and S3 cleanup remain pending.

Final P07.04d checks passed: strict Go lint in all configured build-tag
sets, Go race suite, sqlc drift, restricted-role media deletion acceptance
(2.945 s), and the existing native media API scenarios (2.950 s).
The migration applied locally. This slice remains in the worktree with
its uncommitted migration and media-command prerequisites.

### P07.04e — GraphQL media deletion

**What.** Add the `deleteMedia` mutation, generated result union and
composition of the Go deletion service into the existing API.
`MediaDeleted` returns media ID and original deletion timestamp.
The rejection union distinguishes invalid input, absent authentication,
forbidden authority, missing media and retained references.

**Why.** Editors need to retire an unused media identity through the same
authenticated API as uploads and metadata changes, while history
preserves the referenced binary.

**Verification.** RED failed GraphQL validation before the field existed.
Native Ory and the compiled API under the restricted PostgreSQL role
passed the media scenarios in 2.848 s. The test creates a retained post
attachment, verifies its refusal, deletes an unreferenced media record,
replays the original result and rejects a changed target. Anonymous
public reads return null after deletion; protected history still returns
revision three. Go race, strict lint and sqlc/gqlgen/admin GraphQL/Atlas
drift checks passed. Q-027 scopes the generated union return exception
to `DeleteMedia` in its exact resolver file.

**Gate.** GraphQL retirement is verified. Durable blob deletion and
temporary-upload reconciliation remain open. The observed API RAM
budget miss still requires optimization and final mixed-workload proof.

### P07.05a1 — Durable blob cleanup scheduling

**What.** Atlas `20261113003700` enables typed job kind 7 with one
`blobId` payload and a blob-scoped semantic key. Last-reference retirement
and job submission commit together. Registration takes the same blob lock,
cancels queued cleanup, and refuses an actively leased cleanup. Verification
completion uses that same blob lock mode before registering new media.
The migration schedules eligible previously retired blobs.

**Why.** Media records can share an object. Removing the first record
must preserve it while another record is active. The durable job retains
the cleanup request through process restarts. A later registration
invalidates queued cleanup before the new media can commit.

**Decision.** Use an initial 24-hour recovery delay from submission.
This is a routine implementation default chosen here. The worker must
recheck eligibility immediately before the external operation.

**Verification.** RED found zero jobs after the last retirement. PostgreSQL
tests cover shared references, cancellation and rescheduling, rollback,
both actual blocking/commit orders and populated upgrade. Atlas replay
reported no diagnostics. Local apply and sqlc drift passed. Go race and
strict lint were run.

**Gate.** Scheduling implemented. The full P07.05a execution fence and
P07.05b worker remain open. There is no kind-7 executor in the runtime yet.
The next step must fence S3 publication and deletion across process
interruption, including an upload already copied before cleanup begins.

Final scheduling checks passed: strict Go lint, Go race, sqlc drift,
real PostgreSQL registration/deletion ordering and populated upgrade.
The compiled media worker kill/restart acceptance passed in 5.223 s.
Migration replay had no diagnostics. The change remains in the worktree
with its pending media prerequisites.

### P07.05a2 — Carry the confirmed final object observation

**What.** The blob writer returns the verified final HEAD observation
after either initial PUT or conditional reuse. The media pipeline carries
that observation alongside the digest and dimensions, including ETag,
checksum and optional version ID.

**Why.** Cleanup needs an exact stored object identity. The writer already
verified the final HEAD and previously discarded its metadata. Returning
the same observation avoids another metadata request. The pending
execution protocol can use the stored identity after registration.

**Verification.** RED rejected the old error-only signature. The native
RustFS pipeline verified that returned version ID equals the final object
version, checksum matches the verified bytes, and conditional replay
preserves the same version. Go race and the compiled media worker
kill/restart acceptance passed (5.060 s). Strict Go lint passed.

**Decision pending.** The owner was asked whether the final blob bucket
must use versioning or storage keys should include generations. This
changes the storage contract. Version-specific DELETE addresses an
immutable stored version. The decision is pending, and the delete executor
and persistence of the observation await it. S3 semantics are documented
at https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteObject.html.

### P07.06a — Protected upload progress query

**What.** Add `mediaUploadStatus(uploadId)` with the closed states
WAITING_FOR_UPLOAD, VERIFYING, READY, FAILED and EXPIRED. The application
requires ManageMedia and reads the local actor's declaration, associated
job and immutable completion in one PostgreSQL snapshot. It returns the
upload ID, expiry and optional job/media IDs. The role template adds
only upload state and completion ID reads.

**Why.** The administration needs to resume observing asynchronous
verification after reload. Scope the progress query to the original
uploader, matching actor-scoped creation and finalization. Verified
media remains available to the shared editorial media APIs.

**Verification.** RED rejected the absent service and then the missing
GraphQL query. Real restricted-role PostgreSQL tests cover waiting,
running verification, successful completion, failure, expiry, unknown
upload and another actor's declaration. Native Ory/API/RustFS acceptance
passed in 2.899 s and verified unauthenticated refusal plus waiting and
verifying through GraphQL. SQL/gqlgen/admin codegen drift and Atlas
validation passed. Go race and strict lint were run. Q-028 limits the
generated UUID import exception to the exact resolver diagnostic.

**Gate.** Progress reads implemented. Media list and browser upload/editor
integration remain open. Final-bucket versioning versus generation-scoped
keys remains pending owner input for physical cleanup.

Final P07.06a checks passed: strict Go lint in all configured tag sets,
Go race suite, SQL/GraphQL/admin codegen drift, PostgreSQL progress
acceptance (2.066 s) and native media API (2.899 s). Runtime API grants
remain provisioned through the explicit role template. This feature is
in the worktree with its pending media prerequisites.

### P07.06b — Bounded editorial media library

**What.** Add `adminMedia(locale, first, after)` over live finalized
media. Return stable media IDs, original filenames, exact-locale alt
text and verified MIME, length and dimensions. Bound pages to 100 and
bind the cursor to media kind and locale. Reuse metadata pagination
after the explicit ManageMedia check. Add only original filename to
the API's named media read grant.

**Why.** The media library and attachment/avatar/SEO pickers need stable
IDs and labels even when a translation is absent. A missing exact-locale
alt remains null. Deleted media cannot be selected from this list.
Authorization is checked before cursor parsing and database reads.

**Verification.** RED rejected the absent Go List method and the missing
GraphQL field. Restricted-role PostgreSQL tests cover two keyset pages,
exact locale and cross-locale cursor rejection, absent translations,
page limit and exclusion after soft deletion. Native Ory/compiled API
passed in 2.953 s and checked anonymous denial and exact locale output.
SQL, gqlgen, admin GraphQL and Atlas drift passed. Strict Go lint,
Go race and neighboring index checks were run.

**Gate.** Read API implemented. Static media-library page, upload UI,
binary presentation and media pickers remain pending.

Final P07.06b checks passed: strict Go lint in every configured build-tag
set, Go race, SQL/GraphQL/admin codegen drift, PostgreSQL index/readiness
acceptance (11.440 s) and native media API (2.953 s). The change remains
in the worktree with the earlier media prerequisites.

### P07.06c — Static editorial media library

**What.** Add /admin/media/, shared navigation, strict media response decoding,
exact-locale text and 20-item cursor pagination. Locale selection remounts
the page to reset the cursor. Reuse the authenticated query boundary and
Card primitive. Extract existing browser appearance checks to keep the
main scenario below 250 lines. Extend the real browser fixture to 21 media
records and make its shared media seed helpers available to adminbrowser.
Q-029 limits the Next.js default-export exception to the one new route;
the delegated lint authority and Q-020 scope remain unchanged.

**Why.** Editors need a usable inventory of committed files before upload
controls and attachment/avatar/SEO pickers. Filenames remain available
when a localized alternative text is missing. A fixed-layout table keeps
long labels inside the narrow viewport. No image preview is fabricated
before binary delivery exists.

**Verification.** RED failed on the absent Media library navigation.
The completed native Ory/compiled API/PostgreSQL browser test passed
in 34.977 s: default locale, twenty first-page records, one next-page
record, cursor reset on locale change and twenty missing translations.
The 390px dark viewport fits and axe reports no serious/critical findings.
Static export and manifest validation passed in the same task.
Strict admin lint, both TypeScript projects, 99 frontend unit tests,
admin GraphQL codegen drift and strict Go lint passed.

**Gate.** Library browsing is implemented in the worktree with its media
prerequisites. Upload/editor controls, binary delivery and media pickers
remain pending. Cleanup awaits the final-object storage decision.
The previously measured API VmHWM still exceeds 16 MiB; this UI check
does not constitute resource acceptance or completion of P07.

### P07.01e2a — Permit the exact direct-upload origin in CSP

**What.** Static administration derives connect-src from self and the
configured temporary-upload endpoint. Validate canonical HTTPS origins
or loopback HTTP origins before opening the listener. Reject wildcard,
credentials, path, query, fragment, unsafe characters and directive
injection. Keep script hashes and the other CSP directives intact.
The API composition passes the existing media endpoint into the static
export constructor. No additional environment setting is introduced.

**Why.** The existing default-src self policy blocks a direct browser PUT
to S3. The server must permit the configured object origin explicitly;
the browser must not need wildcard connection access or proxy file bytes
through the API. Bucket CORS remains an independent requirement.

**Verification.** RED rejected the new constructor contract. Transport
race tests passed (1.522 s), including valid origins and unsafe-source
rejections. The compiled API with native Ory/PostgreSQL propagated the
configured origin in its actual HTTP response and still served the
manifest-verified bundle (1.527 s). Strict Go lint caught a test-formatting
issue, corrected before the final lint run.

**Gate.** CSP prerequisite implemented. The browser File PUT, upload
form, finalize action and progress display still require their native
S3/browser acceptance. Cleanup and resource acceptance remain open.

Final P07.01e2a Go checks passed: strict lint in every configured build-tag
set and the full Go race suite. The native process assertion confirms
configuration reaches the served HTTP policy. The changes remain in
the worktree with the earlier static-admin and upload prerequisites.

Static export, manifest validation and the full native Chromium administration
regression passed after the explicit connection policy (34.914 s). This
checks existing protected workflows; it does not yet prove a browser PUT.

### P07.01e2b — Direct browser upload and verified progress

**What.** Add the media upload form with enabled locale, required alt and
optional description/caption. Send the selected File directly to the
S3 grant with omitted credentials, no referrer and refused redirects.
Retain one command UUID and completed declaration/transfer stages for
retry. Finalize then observe the actor-scoped status with bounded polling.
Persist only the opaque finalized upload ID in the URL for reload.
Clear the attempt through New upload and refresh library queries at READY.
The form exposes the currently supported PNG/JPEG/WebP decoder set and
the 20 MiB limit. It reports phase progress, failure and unknown outcomes.

**Why.** Editors need the actual upload-to-verified-media path without
proxying object bodies through the API. A lost finalize response must
not create another declaration, object transfer or verification job.
Opaque-ID observation avoids storing file data or signed URLs. Reload
restores finalized observation; a transfer in progress is not persisted.

**Source.** Read-only cms/src/payload/collections/Media.ts preserves required
localized alt and optional localized description/caption. Its history
includes a1e0790 (localization) and 47e6da5 (R2 storage). Legacy accepts
image/*; the narrower current decoder set remains an explicit parity gap
from the existing media validation specification.

**Verification.** RED explicitly failed on the absent Upload media form.
The real Chromium/Ory/compiled API/PostgreSQL/RustFS/compiled media worker
scenario passed in 36.973 s. It discards a real committed finalize response,
then verifies exact request replay with only one cookie-free PUT. READY
survives reload; public metadata has exact Ukrainian alt and decoder-checked
3x2 dimensions. A second upload containing invalid PNG bytes becomes FAILED.
Static export/manifest validation passed in the same task. Strict admin
lint, both TypeScript projects, 99 frontend tests, admin codegen drift and
the full Go race suite passed. Strict Go lint includes the exact browser
fixture tags, in addition to all previous tag sets. No new lint exception
was needed.

**Fixtures.** RustFS accepts the exact isolated browser origin. A dedicated
role receives only media-worker.sql grants. Extract browser process setup
to keep the scenario within the statement limit. The browser fixture
retires its valid media through the real API before the next login pass.
The test fault drops a real response; it does not replace persistence or
object storage with a mock.

**Gate.** The initial browser upload/progress path is implemented in the
worktree with earlier media and static-admin prerequisites. Full media
acceptance still requires editor/picker controls, binary delivery, other
legacy formats and physical cleanup. The final-bucket storage decision
is pending; the previously failing 16 MiB API gate remains open.

### P07.06d — Exact-locale media metadata editing

**What.** Open media text editing from the filename row button. Read
current exact-locale text, save with the captured revision ID/version,
and add a missing locale through its explicit mutation. Include toggles
preserve the distinction between absent and empty description/caption.
Keep the editing snapshot stable across query refreshes. Unknown results
lock fields and retain the exact command for retry. Stale writes keep
the draft and require an explicit reload; successful writes invalidate
current text and library reads. Isolate each selected media ID with a
component key. Restore row focus after close and heading focus after
loading or explicit reload. Extract the shared media GraphQL transport
from upload protocol without changing its request policy.

**Why.** Required localized alt and optional localized text come from the
legacy Media collection and the approved strict metadata model. Editors
need optimistic writes that never silently overwrite another edit. A
retry after a missing response must replay the original snapshot and
command, even when the database has already accepted it. Incoming data
must not silently replace an unsaved local editing snapshot.

**Visual verification.** Inspected a real 390px dark screenshot. The
initial native form labels ran together and five table columns split
filenames excessively. Add scoped media styles using existing tokens,
stack labelled fields and group MIME/dimensions/bytes into File details.
Move media-only rules out of the shared shell. The corrected screenshot
has readable rows and separate controls, with no document overflow.

**Verification.** RED failed explicitly on the missing media editor.
The completed native Chromium/Ory/compiled API/PostgreSQL/RustFS/media
worker suite passed in 39.188 s. It edits uploaded Ukrainian text,
discards the real edit response after commit and retries an identical
command. Version stays 2; empty description and null caption remain
distinct. A separate real API write creates version 3; the stale UI
write is rejected, retains its draft and cannot save again until explicit
reload. Adding German text creates its independent version 1. Closing
restores row focus. The 390px dark view fits and axe reports no serious
or critical findings. Strict admin lint/source limits, both TypeScript
projects, 99 frontend tests and admin codegen drift passed. Static
export/manifest verification passed in the browser task. No Go, database
schema or lint exceptions were changed by this slice.

**Gate.** Current text editing and locale creation are implemented in
the worktree with their existing media prerequisites. Media history,
compare/restore, deletion controls and attachment/avatar/SEO pickers
remain pending. Binary delivery, other image formats, physical cleanup
and the API memory gate remain open.

### P07.06e — Media text history, comparison and restore

**What.** Add actor-authorized media history and immutable revision
queries to the static admin, in 20-item cursor pages. Compare all three
localized fields with a freshly read current head, explicitly preserving
null versus empty text. Display the selected version/action, creation
time and restore source. Capture the source, expected head and command
at confirmation. Retry an unknown response with that same input. A
stale target remains blocked until an explicit successful reload.

History review locks the editing fields and media/locale selection.
Closing history preserves the draft and restores heading focus. An
accepted restore reloads the committed text, refreshing library/history
reads. Restore result or retry focus follows the actual outcome. Keep
already loaded editor state mounted on transient list-read errors.

**Why.** History must distinguish viewing an immutable snapshot, issuing
a new restore and retrying a previously committed restore. The existing
contract (api-auth.md and migration 20261113003300) treats unchanged edit
as a no-op, but always records provenance for a new restore command.
The browser follows that contract without changing SQL or Go behavior.
A command replay returns the original receipt, so response loss cannot
append another restore. Fresh read failures cannot silently advance the
expected head. Review also avoids competing form saves during restore.

**Verification.** RED failed on the absent media history control. The
real Chromium/Ory/compiled API/PostgreSQL/RustFS/media-worker suite passed
in 39.280 s. It compares original and edited text (including null/empty),
rejects a restore after a separate real API write, then drops a real
committed restore response and retries the exact request. The replayed
head stays version 5 with source version 1; a separately confirmed new
restore becomes version 6. An unchanged edit retained version 2.
Fifteen more real edits produce 21 revisions: first/next/first pagination
returns 20/1/20 entries. Reopening history reads current version 21 for
comparison, while the captured editing draft remains intact.

The 390px dark view has no document overflow and no serious/critical axe
findings; its actual screenshot was inspected. Static export/manifest
checks, strict admin lint/source limits, both TypeScript projects,
99 frontend tests and admin codegen drift passed. No new lint exceptions
or Go/database changes were introduced.

**Test sequencing.** Run the expanding media editorial path once, after
identity/courier checks, alongside the final post-editor path. Retain
the original SMTP/request timeouts and real boundaries. The suite still
checks library reads in the earlier login/recovery passes.

**Gate.** Media text history/compare/restore is implemented in the worktree
with its prior media/UI dependencies. Deletion controls, binary delivery,
media pickers, remaining formats and physical cleanup are pending. The
final-bucket storage decision and failing 16 MiB resource gate remain open.

### Q-029 — Static admin Biome boundary

**What.** Exclude generated Next.js output and next-env.d.ts from source
lint, and allow only noDefaultExport for admin/src/app/media/page.tsx.
Record the framework requirement and delegated approval in CONSTRAINTS.md.

**Why.** Keep application sources under strict Biome checks while treating
Next.js generated output as build artifacts and its default page export
as a required framework contract. Q-020 and all other rules keep their scope.

**Verification.** task lint:admin, both TypeScript projects and native
static-admin browser acceptance passed with this configuration.

**Gate.** Configuration-only checkpoint. Media application code and its
existing uncommitted prerequisites remain in the worktree.

### P07.06f — Confirmed media removal and retained history

**What.** Add removal confirmation with the selected filename and media
ID. Capture one immutable command for retry. Decode typed refusal or
accepted receipts, checking the returned ID and timestamp. Lock competing
metadata/history/selection controls while confirmation or an unknown
result is active. A retained-reference refusal has a specific message.
Successful removal invalidates live media and current-text reads, hides
write/restore controls and keeps retained history accessible. Move focus
to results if the removed row cannot receive it after editor close.

Split the editor controller and view to retain the function-size limit.
Use a native fieldset/legend for confirmation. Its cancellation ref is
explicitly Boolean. Wrap long display filenames within the editor.

**Why.** Removal is a global media command, distinct from editing one
localized text head. The existing API atomically rechecks authority and
retained references. Unknown delivery must replay the same command and
original committed receipt. Retained text history is evidence; it must
not offer to recreate a retired file. The UI reports removal from the
library without claiming that delayed S3 cleanup has already run.

**Verification.** RED failed explicitly on the absent removal control.
The real Chromium/Ory/compiled API/PostgreSQL/RustFS/media-worker suite
passed in 39.299 s. The fixture retains protected.png through an actual
post revision. Its removal is refused. The uploaded media can be removed;
the test drops the first real committed response, retries an identical
request and receives the identical receipt body. Its live row disappears
and publicMedia returns null. Retained revision 21 remains readable with
no restore action; closing the retired editor focuses library results.

The native 390px dark confirmation has no document overflow and no
serious/critical axe findings. Its screenshot was inspected. Static
export/manifest checks, strict admin source/lint, every strict Go lint
tag set (including adminbrowser), both TypeScript projects, 99 frontend
regression tests and admin codegen drift passed. No Go runtime or SQL
behavior, schema, resource threshold or lint exception was changed.

**Gate.** Removal UI is implemented in the worktree with its prior media
prerequisites. The browser now retires its valid uploaded fixture through
the UI. Binary delivery, selection controls, other formats and physical
cleanup remain pending. The unresolved final-bucket storage decision and
previously failing 16 MiB API gate remain open.

## P07.06g1/g2: selected media lookup and post references

**What.** Added authenticated adminMediaFile with the same live filename,
exact-locale alt and verified blob metadata as the bounded library. Added
attachment and SEO media choice pages and selected-reference summaries.
The shared form no longer requires a media UUID. Localized autosave now
retains and compares seoMediaId; it previously discarded the field and
reinserted the original ID at save time. Server comparisons show current
media metadata. Selected-file caches refresh after text writes/restores and
removal. Choice state resets by locale and closes after selection/clear;
choosing the same ID makes no edit. Missing live references are explicit.

**Why.** Reload must resolve the actual referenced file independently of
the first library page. Attachment belongs to the shared snapshot; SEO
image belongs to the localized snapshot, matching the accepted data model.
The pinned legacy MicroPosts/index.tsx attachment remains an optional
media upload relation. Read-only history (b74f635, 36cb7b8, 0d67367) and the
existing specification informed the boundary; Payload GraphQL is not copied.
The new read adds no migration, grant or production operation. Transactional
post services still reject references that become unavailable after browsing.
No signed object URL is exposed and binary thumbnails remain pending.

**Verification.** Two pure tests first failed on dropped/ignored SEO media;
all 101 frontend tests now pass. The native browser first failed on absent
controls, then exposed a label containing option text. An explicit React
htmlFor/useId association fixed that accessible name without weakening the
selector assertion. Native Chromium/Ory/API/PostgreSQL/RustFS/worker passed
in 52.096 s: real PNG upload, second-page choice, shared attachment save,
localized SEO autosave, null clear command, reselection and reload summaries
with no German fallback. The 390px dark layout and serious/critical axe gate
passed. Native API race passed in 2.848 s, including anonymous/malformed
requests, nullable missing/retired records and exact-locale alt. PostgreSQL
lookup/list race passed in 1.710 s, including selected IDs outside page one.
Strict Go lint, admin lint/source limits, both TypeScript projects, full Go
race, SQL/gqlgen/admin codegen drift and Atlas migration validation passed.
The real index still contains only its two pre-existing generated Go files.

**Gate.** Implemented and verified in the worktree with prior media/editor
prerequisites. This does not complete P07 or the goal. Avatar selection,
binary delivery, format parity and physical deletion remain open; the
final-bucket decision is still unanswered. No resource rerun or improvement
of the previously failing 16 MiB API gate is claimed. No push/deploy.

## Q-030 checkpoint: exact React label contract

**What.** Permit noReactSpecificProps only in the media choice component.
**Why.** React's typed htmlFor/useId association separates the choice label
from option text. Biome's framework-agnostic rule recommends native for,
which conflicts with React's label contract. Q-021 delegates this necessary
narrow exception. No other rule, source limit or threshold changes.

**Verification.** Strict admin lint/source limits, both TypeScript projects,
101 frontend tests and native browser selection/390px dark/axe passed.
SQL/gqlgen/admin codegen drift and Atlas validation passed. The committed
scope is quality configuration and documentation only. The new component,
API and prior media/editor prerequisites remain verified in the worktree;
this commit does not assert their availability in HEAD or phase completion.
The two existing staged generated Go files are preserved. No push.

## P07.06g3: author creation with an avatar

**What.** Added a static New author form using existing typed createAuthor
and locale registry. Required linked CMS user, slug, localized name and
optional biography are submitted with one command; avatar uses live bounded
media choices and selected-file lookup. Success returns the stable author
ID, resets fields and refreshes author choices. A lost response preserves
and locks the exact original command until a definite replay outcome.

**Why.** The avatar picker needs a real author write path. Legacy Authors
has the optional media relation; commits 36cb7b8, c7ee3bd and e01840b retain
the shared avatar/localized text boundary. The accepted backend already
provides authority, reference checks and receipts. The frontend preserves
those contracts instead of duplicating write policy. Biography remains
plain text; no rich-text conversion is introduced. Linked user UUID input
is explicit until the directory picker is implemented. Author editing,
history and retirement controls are not claimed complete.

**Verification.** RED failed on missing New author controls. Native browser
acceptance passed in 57.945 s against compiled API, native Ory, PostgreSQL,
RustFS and worker: real uploaded avatar selected on page two, lost committed
create response, identical command and receipt on retry, locked input and
public avatar/name readback. The 390px dark viewport fits and axe reports
no serious/critical violations. Strict admin lint/source limits, both TS
projects, all 101 frontend tests and admin codegen drift passed. No new
lint exception, database migration, API grant or Go runtime change.

## P07.07a: private blob GET signing

**What.** Recorded the owner's private-bucket / 60-second decision. Added
an application signer port and bearer-safe grant, then a SigV4 GET adapter
bound to one configured final bucket and canonical verified blob key. It
does no object I/O or API proxying. Deadlines round down and expire no later
than credentials. The signed cache-control override is private/no-store.
fmt, JSON and structured diagnostics cannot reveal the private grant.

**Why.** Signing enables direct private-bucket delivery without granting
anonymous bucket access or buffering bodies in the memory-constrained API.
[AWS presigned URL guidance](https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html)
binds the operation and object, limits temporary-credential lifetime and
checks expiry at request start. A transfer begun before expiry can finish
afterwards; this is not immediate revocation. Signed response overrides
follow [GetObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html).
Read-only final-bucket credentials and live-media eligibility are required
when composing the API. This adapter alone cannot authorize a media ID.

**Verification.** The new signer tests initially failed to compile before
implementation. Scope, 60-second maximum, earlier credential expiry, token,
invalid/cancelled input and redacted diagnostics pass under race. The real
private RustFS fixture returns exact stored bytes only for the signed GET;
anonymous and expired requests, HEAD substitution, altered cache-control
and another key return 403. S3/raster integration race passed in 1.214 and
1.349 s. Full Go race and every strict Go lint tag set passed without a new
exception. New grant JSON has an explicit expiry field and excludes its URL.

**Gate.** API storage configuration/eligibility, SQL and wire delivery are
next; binary presentation is still absent. No API memory rerun/improvement
is claimed. Physical deletion still awaits its separate version/key
contract. The approved delivery decision does not resolve that question.

## P07.07a1 checkpoint: private download grant contract

**What.** Commit the application GET signer port, 60-second maximum and
bearer-safe grant with diagnostic tests, plus the approved private-bucket
delivery decision. This is a typed application contract with no new I/O.
**Why.** Direct S3 delivery must stay within the approved expiry and avoid
leaking bearer URLs through fmt, JSON or structured logs. Core blob values
remain independent of storage; API authorization belongs in later wiring.
**Verification.** Clean HEAD plus only the two new application files passed
all application tests under race in an isolated Dev Container checkout
(1.026 s). Current worktree full Go race and every strict Go lint tag set
also passed. The actual S3 adapter and real RustFS acceptance are verified
in the worktree but are not part of this commit; no API endpoint, byte
presentation, production policy or phase completion is claimed. Existing
two staged generated Go files are preserved. No push.

## P07.07b1/b2/c: live media grant through the public API

**What.** Added one sqlc lookup of a live file's SHA-256/length into the
existing typed core blob identity. The API role gains only the named digest
SELECT; readiness detects both missing digest and excess object-key access.
Added a live eligibility service, separate optional five-key download S3
configuration and mediaDownload(selector:{id}) {url expiresAt}. It preserves
legacy Media.ts read:anyone for shared file bytes. Localized metadata keeps
its exact-locale behavior. Missing/retired IDs return null; absent download
configuration reports MEDIA_UNAVAILABLE with no upload/worker fallback.

**Why.** The signer must never accept client-supplied object keys. The
application first reads live file identity, then signs without object I/O.
Its clock starts before eligibility lookup, so an overlapping retirement
cannot extend expiry by delaying signing. Existing grants can remain valid
until the owner's accepted deadline. Production uses a dedicated GetObject
identity; local fixtures use isolated synthetic credentials. Read-service
composition now performs the same existing startup readiness check before
binding any query service, preserving strict Run size/complexity. No limit
or lint exception was added. No schema/data migration is needed; changing
the exact role manifest requires coordinated apply/rollback with the binary.
The role/configuration runbooks record those operational boundaries.

**Verification.** PostgreSQL TDD first failed on the absent reader; the
native HTTP test then failed BAD_REQUEST on the absent query. Final PG race
passed in 4.445 s: no-translation live blob, derived key, retirement, missing
ID, forbidden object key/creator/write/delete, and missing/excess readiness.
Config race passed in 1.007 s: independent settings, partial rejection,
unsafe production HTTP rejection and formatted-secret redaction.

The native compiled API/Ory/PostgreSQL/RustFS download/upload/translation
race subset passed in 4.028 s. The fixture stores real PNG bytes through
the final blob writer, obtains an anonymous API grant and reads matching
bytes directly from S3. Retirement blocks a later lookup, while its original
grant still reads bytes. Missing/malformed selectors and unconfigured
storage are safe; no metadata locale is needed for shared file bytes.
Full Go race, every strict Go lint tag set, sqlc/gqlgen/admin drift and Atlas
validation passed. Native browser regression of the existing static editor
passed in 52.607 s. New image presentation is not part of that browser proof.

**Resource failure.** task test:load:auth failed the unchanged 16 MiB gate:
VmHWM 17,928,192 bytes (17.09765625 MiB). All 7000 requests succeeded; the
6000-request measurement achieved 99.998 req/s, concurrency cap 20. The
preserved report is docs/reports/p07-media-download-protected-read-2026-11-19.json.
It is the health/locales/viewer read subset; no full media/mutation load or
new memory attribution is claimed. The gate stays failed.

**Gate.** The end-to-end grant works in the worktree. API/runtime integration
remains outside its acceptance gate until memory and the full media workload
are satisfied. Browser image delivery/CSP, production credential-policy
validation and physical deletion remain open. No production role or storage
policy was changed; no deploy or push was performed. The original two staged
generated GraphQL entries remain preserved.

## P07.07b0 checkpoint: application live-file eligibility

**What.** Commit the download store contract and application service that
resolves one live typed blob before signing its grant. The request clock
is captured before lookup, and a missing identity returns no grant.
**Why.** Client-supplied object keys must never authorize storage reads;
live identity and expiry belong in the application boundary, independently
of gqlgen, PostgreSQL or S3 types.
**Verification.** Clean HEAD plus only the two new application files passed
all application race tests in an isolated Dev Container checkout (1.028 s).
The broader worktree's PG/native API/browser checks, strict Go lint, full
race and generation drift pass as recorded above. No adapter, API wiring,
DB privilege or storage configuration is included in this commit. That
worktree integration still fails the 16 MiB read probe (17.09765625 MiB),
and full mixed-media resource acceptance remains open. Existing staged Go
GraphQL files are preserved. No push or production action.

## P07.07d: direct private image preview and recovery

**What.** Runtime CSP now validates separate upload and image origins;
connect-src and img-src each include only self and their configured origin.
The pure origin validator lives in internal/transport/admin_media_policy.go;
admin_static.go and internal/api/admin.go/run.go carry the separate download
origin. Native process/header fixtures prove distinct providers cannot
silently merge capabilities. Public-boundary tests retain complete rejection
of wildcard, userinfo, unsafe scheme, directive, whitespace and path injection.

Selected references and the media editor use media-preview.tsx with a static,
unoptimized Next Image, verified dimensions, anonymous CORS and no-referrer.
media-preview-grant.ts validates unknown input, safe URLs and fresh deadlines;
read-media-preview.ts owns the typed GraphQL operation separately. Refresh
and every retry request new live eligibility, with component-only grants and
abort-on-unmount. A failed grant/image read cannot reset or submit metadata.
The bitmap may remain displayed after grant expiry; a later fetch needs a
fresh capability. Exact alt is used when present, otherwise its filename
labels this preview without inventing another language's text.

**Why.** API bytes must stay out of the process memory budget. Public S3
access and a Next optimizer proxy would change the approved delivery contract.
An explicit preview avoids speculative image transfers from paginated lists.
Distinct CSP directives prevent granting upload-fetch authority to a separate
image host. Retry must recheck live identity instead of recycling a failed
bearer URL. Pure validation is independent of fetching and framework state,
so its security boundary can be tested and committed without the UI runtime.

**Verification.** CSP and browser tests first failed on missing image-origin
support and Preview image controls. Parser tests first failed on its missing
module. The final native Chromium/Ory/API/PostgreSQL/RustFS/media-worker test
passed in 53.864 s. It drops the first actual grant response, aborts the first
actual image attempt and succeeds with a fresh grant/read. Each helper
observes three grant requests and two object requests. No image request
contains CMS cookies or Referer. Natural dimensions are 3x2 from real PNG
bytes; the unsaved media alt survives both failure/retry paths. The 390px
dark preview/choices fit and axe finds no serious/critical violations. The
native screenshot /tmp/cms-go-media-preview.png was inspected.

Configured standalone CSP acceptance passed in 1.460 s. Real S3/CORS race
passed in 1.452 s (raster neighbor 1.222 s), including an approved GET origin
and no CORS permission for an outside origin. Full Go race, every strict Go
lint tag set, strict admin lint/source limits, both TypeScript projects,
all 105 frontend tests and admin generation drift passed. No suppression,
exception, schema/grant change or threshold change was added in this slice.

**Gate.** Functional image delivery is verified in the worktree. The pure
grant validator also passes four tests and strict TypeScript in clean HEAD
plus only its two new files, inside the Dev Container using the same pinned
Vitest 5.0.5 / TypeScript 6.0.3. Runtime/UI prerequisites remain in the worktree.
Production storage policy/CORS has not been touched or validated; remaining
format parity and physical deletion are open. No new memory measurement or
resource improvement is claimed: the last 17.09765625 MiB read probe remains
failed and the full mixed workload remains unverified. No push/deploy.

## P07.07d0 checkpoint: expiring preview grant validation

**What.** Commit only pure preview grant validation and its four tests.
The parser accepts fresh HTTPS/numeric-loopback capabilities, recognizes
missing media and rejects stale/invalid deadlines, unsafe schemes, userinfo
and fragments. It does no fetch, DOM work, cache or persistent storage.
**Why.** A framework-independent validation boundary can be reviewed and
verified without prematurely landing the broader image/API runtime.
**Verification.** Clean HEAD plus only these two files passed four Vitest
tests and strict project TypeScript in an isolated Dev Container checkout,
using the unchanged pinned Vitest 5.0.5 and TypeScript 6.0.3. Current full
admin lint, both TS projects, 105 frontend tests, Go lint/race and generation
drift pass. The broader native preview/recovery works in the worktree but
is outside this commit. Its API resource gate remains failed at the last
17.09765625 MiB measurement; no new memory claim. Two staged generated Go
GraphQL files are preserved. No push, deploy or production operation.

## P07.02b3: complete bounded GIF validation and upload

**What.** Added GIF preflight and complete-frame decoding in the raster
adapter. It validates framing and all descriptors before DecodeAll retains
frames. Limits are the owner's approved 1024 frames and 16,777,216 cumulative
logical-canvas pixels, retaining the 8192 side cap. Full decoding catches
corrupt later frames; return dimensions are the logical canvas even when the
first image is a partial rectangle. Original bytes/animation are copied
unchanged through the shared final-blob pipeline. The file picker and attempt
validation now accept GIF and describe these limits accessibly.

**Why.** Legacy Media.ts declares image/*; commit 50875af added that policy
while changing storage, not a three-format image restriction. Current source
and history retain it. gif.Decode would validate only an initial frame.
[Go GIF documentation](https://pkg.go.dev/image/gif#DecodeAll) explains that
DecodeAll retains frames; the [decoder source](https://go.dev/src/image/gif/reader.go)
allocates from per-frame descriptors and can copy palettes. Preflight bounds
both canvas/frame work and retained frames before decoding. This intentionally
bounded compatibility difference was explicitly approved on 2026-11-19. No
GIF codec dependency, API image decoding or format flattening was introduced.

**Verification.** TDD first failed with unsupported raster MIME. Tests now
accept static/animated GIF, partial first frames and exact 64x512x512 /
1024x1x1 budget boundaries. They reject a broken later LZW stream, missing
later data/trailer, out-of-canvas descriptors, 1025 frames and excessive total
canvas pixels. Budget tests deliberately corrupt an earlier stream and still
receive the preflight budget rejection, proving allocation/decode ordering.

Real S3 raster integration passed in 1.182 s (S3 neighbor 1.255 s): stage,
verify and conditionally store, then read matching digest, exact original
bytes, MIME and both decoded frames. Native browser RED failed on the missing
GIF picker. Its final Chromium/Ory/API/PostgreSQL/RustFS/worker acceptance
passed in 67.652 s: upload GIF, READY, image/gif and logical 3x2 metadata,
then direct private preview with the existing grant/object retry checks.
The fixture was generated by the pinned standard-library GIF encoder.

Five-second local fuzzing executed 317,219 mutations without a failure.
An exact source-only candidate reused the 86-case cached corpus and completed
19,658 mutations in a configured 5 s (6.011 s wall time) without failure.
That clean candidate passed all Go race tests and strict existing HEAD lint.
Full worktree strict Go/admin lint, race, both TS projects, all 105 frontend
tests and admin codegen drift passed; no schema migration, dependency change,
new lint exception or lowered limit was needed.

**Gate.** GIF support is functional in the worktree. Other formats and
animation containers, physical cleanup and the P07 resource gate remain
open. No new API memory measurement or full mixed-load proof is claimed;
last read probe remains failed at 17.09765625 MiB. Native checks do not claim
production storage-policy acceptance. No production writes/deploy or push.

**Environment note.** Auto-review rejected reading the external Codex memory
file under the outside-project-file rule. Work continued from repository
sources and official decoder docs; no workaround or external memory access
was used. That rejection did not block implementation or verification.

## P07.02b3 source checkpoint: complete bounded GIF decoding

**What.** Extend the existing bounded raster library with GIF framing
preflight and complete DecodeAll, with normal/boundary/fuzz tests.
Existing pinned x/image and lint boundaries suffice; no dependency changes.
**Why.** A usable, independently verified validator can land before the
broader private worker/API/browser wiring. GIF must preserve logical canvas
and animation while rejecting malformed later frames and pre-allocation
budget violations under the owner's approved 1024-frame / 16M-canvas-pixel cap.
**Verification.** The exact candidate is HEAD plus four changed raster files.
In an isolated Dev Container checkout it passed all Go race tests, existing
HEAD strict lint and fuzzing (19,658 executions after 86 baseline cases;
configured 5 s, 6.011 s wall time). Worktree S3 and browser integration also
pass as recorded above, but are not included in this source checkpoint.
Worker/API/UI wiring, physical cleanup and the failed 16 MiB resource gate
remain open. Existing two staged generated GraphQL files are preserved.
No production operation or push.

## P07.02b3 CI checkpoint: bounded GIF fuzzing

**What.** Add test:fuzz:gif and run its five-second, two-worker GIF fuzz
command in the existing Woodpecker Go quality step, after race tests.
**Why.** Keep malformed-frame and allocation-budget invariants exercised
without a long-running benchmark, a new image or weaker quality thresholds.
**Verification.** The exact clean candidate passed strict local Woodpecker
lint for both pipelines and the Taskfile target in the matching Dev
Container: 297,302 fuzz executions, 87 baseline cases, seven new interesting
cases, 6.009 s wall time. No hosted CI run is claimed; push is not authorized.
Only the two pipeline/task files and checkpoint docs are committed. Original
staged GraphQL entries are preserved. Broader GIF worker/browser wiring
remains in the worktree; physical cleanup and the failed API RAM gate remain
open. This five-second fuzz target does not replace durability/load checks.

## P02.06d: continuously observe the owned API memory gate

**What.** Sample the owned API PID's kernel VmHWM/RSS every 100 ms from
startup readiness through warm-up and measurement. Retain only sample count
and maxima in report.sampling, join the observer before process shutdown,
and fail the unchanged gate on observer errors or an excessive sampled peak.
The existing three kernel/runtime observations remain. No forced GC or
network profiling route is added; the parent owns all sampling allocations.

**Why.** The current native read baseline failed. Its three observations
reported maximum 17,600,512 bytes, while an independent 200 ms sampler
observed 18,210,816 bytes (17.3671875 MiB) in the same run. At that observed
maximum, RSS comprised 11,748 KiB file and 6,036 KiB anonymous memory.
This is direct sample evidence; no unverified kernel-causality claim is made.
Checking only three observations can omit a larger actually observed value.
The strengthened probe must not accept an omitted sampled failure.

**Experiment.** An eight-document gqlgen parse cache reduced total reported
allocations from 191,121,592 to 144,017,232 bytes and GC count from 3,169 to
2,668. It still failed the kernel gate (17,915,904 bytes across three
observations); the cache was reverted exactly, preserving prior handler
changes. Sampling coverage differed, so these peaks do not establish a RAM
improvement. No cache policy or runtime/build default was changed.

**Verification.** RED: missing SampleProcessMemory. Four real Linux tests
now cover normal deadline completion, initial sampling despite pre-canceled
context, invalid PID and inaccessible procfs counters. The exact clean HEAD
candidate with only three load files passed all Go race tests and strict
Go lint. Full worktree race and the complete strict Go lint matrix passed. The final native Ory/PostgreSQL/API
resource run completed 1000 warm-up plus 6000 measured requests, zero failures,
20 maximum concurrency and 99.99894 req/s. Its 701 regular observations
recorded 18,067,456 bytes (17.23046875 MiB), above 16,777,216. The three
snapshots alone peaked at 17,645,568 bytes. The command correctly failed;
this is verification of the measurement change, not resource acceptance.

**Evidence.** docs/reports/p07-media-gif-protected-{baseline,baseline-samples,
query-cache,sampled}-2026-11-19.json. These artifacts describe the full current
worktree API and native fixtures, not only the small source checkpoint.
No browser/admin behavior, dependency, schema or lint exception changed.
Other image formats/animation containers, physical cleanup, full feature
implementation and final mixed-load acceptance remain open. No push/deploy.

## P02.06e: reject neutral memory changes and attribute resident segments

**What.** Compare normal API policy with JSON-v1 compatibility, an 8 MiB
runtime target, early one-processor startup and an ASCII signer refactor.
Retain aggregate inittrace and real native workload artifacts, then restore
all original source/build/runtime settings. Collect only owned-process
status/smaps and ELF layout in another normal-policy native probe.

**Why.** The 16 MiB miss requires evidence-led changes. Lower cumulative
allocation, a smaller binary or a lower individual failing peak is not
resource acceptance. Avoid retaining or repeatedly retrying neutral changes.
The independent read-only review distinguished file-backed RSS from text,
inittrace from retained heap, and measurement code from the application
paths it also exercises. These findings changed the attribution plan.

**Verification.** Every full probe completed all 7000 requests with zero
failures, target 100 req/s and concurrency 20. Four candidates all failed the
unchanged gate; detailed peaks, p99 and GC counts are in
reports/p07-api-memory-experiments-2026-11-19.md. The ASCII version passed
boundary/unit race, focused strict lint, real RustFS S3/raster race
(1.414/1.163 s), full Go race and full lint matrix. Its inittrace reduced
S3 cumulative startup allocations from 98,912 to 5,744 bytes, but VmHWM did
not improve, so it was reverted. Restored signer race passed in 1.021 s and
the normal API rebuilt. No new dependency, lint exception or schema change.

The separate mapping observer saw 18,182,144 bytes (17.33984375 MiB), larger
than the same run's regular sampler maximum 18,108,416. Keep both evidence
scopes and the larger observed miss. Near that snapshot, executable and
read-only mappings held about 5264 and 5928 KiB RSS. ELF metadata sizes are
not per-section resident measurements. Selective first-party/model inlining
only changed sections by a few KiB, leaving file sizes equal; neither was
load-tested or retained. No raw heap, credential or request body was read.

**Gate.** P02.06e attribution is verified; the API memory requirement remains
FAILED and final full mixed load remains unverified. Next: attribute live
schema/Go metadata and the existing observation path before choosing a
further implementation. Large feature expansion remains held under the
plan. Other implementation, physical cleanup/storage decision, format parity
and authorized production cutover requirements remain open. No push/deploy.

## P02.06f: direct section residency and bounded prototype decisions

**What.** Read only present bits for the owned normal API's five relevant
ELF sections during the actual native workload. Record static function-table
layout and isolated gqlgen/pgx prototype build results. Prepare an explicitly
unapproved phase-order proposal; leave the effective plan unchanged.

**Why.** Actual resident metadata, code size and cumulative initialization
allocations are different evidence. The current kernel gate fails, and the
plan's P02 stop condition requires owner approval before larger downstream
feature investment can resume. The proposal preserves full scope,16 MiB and
final mixed-workload acceptance, but makes the additional investment risk
reviewable. The asynchronous owner question remains pending.

**Verification.** The normal probe completed all 7000 responses, target 100
req/s and concurrency 20 with 701 samples; maximum18,173,952 bytes still FAILS.
After 60 s, present-bit observations show5,386,240 bytes .text,3,686,400
.gopclntab and1,736,704 .go.type. Reads are non-atomic and boundary pages can
overlap; no summed breakdown or removable-memory claim is made. The static
subtable inspector had no live PID and explicitly has no residency data.
See reports/p07-api-section-attribution-2026-11-19.md and its raw artifacts.

Source inspection ruled out redundant panic recovery. Isolated gqlgen
function-syntax generation/build succeeded but gave no file-size reduction.
A scratch pgx registry prototype removed 49 registrations and saved 256 KiB
of file size; PostgreSQL compatibility and RSS were not tested. Neither
prototype changes the project. Their builds used the existing Dev Container.
A malformed wrapper attempted go on the host, where it was absent; it was
corrected before the actual prototype workload. No host Go work executed.

Correct the earlier nm name-byte count: JavaScript string.length counted
UTF-16 code units for generated Unicode identifiers. Actual UTF-8 bytes are
1,369,485, not1,364,579. This does not change any kernel result or decision.

**Gate.** Resource acceptance remains failed and the full goal remains open.
The order proposal is a draft, not authority to bypass the existing plan.
Next independent task: expose aggregate runtime memory-class counters without
heap dumps or forced GC, then measure actual API metadata/live-heap pressure.
No codegen drift, staged-source change, dependency adoption, weaker quality
gate, production action or push was introduced.

## P02.06g: typed aggregate runtime classes and real native evidence

**What.** Extend the private memory snapshot with system stack/span/cache/
profile/collector/other classes, previous-GC live heap, last CPU-limiter
cycle, forced-GC count and actual profiling rate. Preserve existing fields,
read-only policy, bounded numeric output and separate kernel accounting.

**Why.** Operators need to distinguish reserved system classes, live heap
and actual file/anonymous RSS. Initializer totals and unused profiling
reservations are not sufficient evidence for a resident-memory optimization.
No diagnostic URL, heap dump, stack dump, credential or request data is added.

**Verification.** RED: missing class fields, then missing sampling-rate
field. Real-runtime accounting/no-forced-GC/policy tests passed, followed by
strict selected-package lint, exact clean HEAD full race/lint, and complete
worktree race/lint matrix. One unchecked test integer conversion was replaced
with numeric equality; no rule was suppressed. Native JSON checks verified
all class sums/units and zero forced collections throughout the workload.
The actual API and Ory/restricted PostgreSQL completed all 7000 responses in
each run at the fixed target 100 req/s/concurrency 20 with701 kernel samples.

The normal class run FAILED at 17,977,344 bytes. Early heap-sampling disable
and then an 8 MiB soft target also FAILED at 19,181,568 and 18,190,336 bytes.
The sampling option reduced profiling Sys from 1,444,529 to 4377 bytes, but
not kernel acceptance. These counters represent reservations, not class RSS.
No launch/runtime/CI flag was retained; the ordinary API was rebuilt. Exact
results, timing caveats and source scope are in
reports/p07-api-runtime-classes-2026-11-19.md and its three raw JSON reports.
The normal run predates the final extra profiling-rate counter; its absence
is not filled with zero or presented as measured data.

**Gate.** Instrumentation is independently verified; API memory acceptance
and full mixed workload remain open/failed. The existing phase-order
proposal still awaits owner decision and does not change the active plan.
Next: use the bounded runtime classes together with resident-section evidence
for a concrete optimization or complete independent requirement auditing.
No schema, public GraphQL, dependency, legacy source or production change.
Original staged generated GraphQL entries remain preserved; no push.

## 2026-11-19 — P02.06h: full requirement evidence inventory

**What.** Added one source/evidence row for every92 stable requirements, including
I18N, with explicit CODE/PARTIAL/MISSING/UNKNOWN/FAILED meanings. Recorded missing
search/rebuild, AI workflows, full importer, UI and operational acceptance. Corrected
P08's stale claim that protected publish does not call the projection writer and
P09's phase-level implication that its already implemented prerequisites are absent.

**Why.** Hundreds of current worktree changes and historical green subsets cannot
establish complete CMS acceptance. A traceable inventory prevents infrastructure,
numeric job kinds, search projections or planned tasks being counted as implemented
end-to-end workflows. Current read-subset memory still exceeds the mandatory16 MiB.

**Verification.** Exact ordered ID set/uniqueness against requirements.md, including
all92 IDs; every linked evidence path exists. Source inspection confirms publish
refresh occurs before receipt in the same transaction, and current worker executables
cover identity/retention/media only. CODE39/PARTIAL35/MISSING16/UNKNOWN1/FAILED1 are
inventory classifications, not a completion percentage or current test pass. No
application workloads were rerun for this documentation-only slice. Source code,
legacy submodule and quality thresholds were unchanged; no production or push.

**Gate.** Full implementation and final acceptance remain open. Unanswered phase-order
proposal is still proposed; dependent large-feature work remains subject to the P02
stop condition. Physical blob cleanup also retains its pending storage-contract decision.

Independent read-only audit review confirmed32 SEARCH/JOB/AI/MIG/OPS rows.
Corrected AI image/SEO/call-retention task ownership to P11, retained the160-scalar
absolute description cap/non-post version fences, and linked actual shared fan-out
and withdrawal evidence for SEARCH-005. P08/P09 reconciliation was completed.

## 2026-11-19 — P02.06i: rejected typed JSON preflight candidate

**What.** Compared direct current envelope decoding with installed Go JSONv2
under default and production compiler flags; provisionally exercised the typed
candidate through actual native API/Ory/restricted PostgreSQL. Archived source,
benchmark outputs and the unmodified failed resource report.

**Why.** Reduce observed short-lived request allocation before changing any
budget. A microbenchmark win must not substitute for the requested kernel gate.

**Verification.** Production-flags decoder allocations: public626→80 bytes/op,
viewer714→88, draft1243→240. Provisional rejection test was RED, then candidate
transport race suite passed. Native warm-up1000+measured6000 responses all correct,
701 samples, target100 req/s/concurrency20; VmHWM18,112,512 bytes FAILED. No paired
statistical RSS causality or full-mix claim. Nested extension duplicate-key behavior
also differed, so compatibility was not assumed. Candidate and owned provisional
tests removed; envelope source exactly restored, default probe report preserved.
Normal API rebuild, restored transport race and strict selected GraphQL lint passed;
existing linter deprecation warnings were emitted without config changes.

**Gate.** No optimization, wire behavior, dependency, compiler or runtime policy
adopted. Phase-order decision remains unanswered;16 MiB and final full mix remain
mandatory. No production action or push. See reports/p07-api-typed-envelope-2026-11-19.md.

Named observations of the restored original confirm HTTP200 for duplicate
variables, duplicate nested extensions and invalid UTF-8 variables; the candidate
required400 for all three. Its protocol tightening is rejected with the candidate.
The owned compatibility observation source was also removed.

## 2026-11-19 — P02.06j: rejected pinned compiler-wrapper experiment

**What.** Inspected pinned Garble v0.18.0 source and current operational caveats,
then built isolated temporary controls under existing Go1.27.3/Linux arm64.
Kept module sums/build logs/binary hashes/native raw reports. No project dependency
was added; normal container module/build caches only, no host install.

**Why.** Prior owned-PTE attribution measured substantial function/type metadata;
a smaller metadata representation deserved an actual kernel test before any
material compiler/diagnostic proposal. File size could not establish RSS.

**Verification.** Tiny/all-no-inlining failed the unchanged nosplit link check.
Runtime-only inlining built a12,714,108-byte candidate, but API and independent
fmt/runtime smoke program both exited2 before main/readiness. Tiny/default
inlining smoke/API controls reached main; non-Tiny API control also reached normal
missing-config validation. Exact internal fatal cause remains unknown; no check
was bypassed. Startup native report completed zero requests and is not acceptance.
Tiny/default-inlining API then completed7000 correct native Ory/PostgreSQL/HTTP
responses,701 samples, but VmHWM19,910,656 bytes FAILED. No single-mechanism causal
RSS claim because wrapper and inlining differ. Rebuilt/restored ordinary API;
build info confirms normal flags and missing-config exit1/structured error.
Project go.mod/go.sum hashes stayed exact; original staged GraphQL entries preserved.

**Gate.** All variants rejected, no source/compiler/CI/diagnostic policy adopted.
The pending order proposal does not change the large-feature stop condition.
Full92-requirement implementation/final mixed load and16 MiB remain open. No
production action or push. See reports/p07-api-garble-2026-11-19.md.

Fresh-context review requested retained reduced/control/restoration evidence and
Final/max reconciliation. Added actual minimal/API output, normal build metadata,
manifest/default-report hashes and exact original staged-blob comparison. The
rebuilt normal binary differs from the saved one (VCS defa6c5 versus4f3d92f);
no byte-identical binary claim. Final VmHWM19,619,840 and aggregate19,910,656
are not simultaneous: sampler is canceled/joined after Final, and its maximum
has no timestamp. Both fail; retain larger observation without assigning a load
phase or asserting kernel counter decrease. No complete dirty-tree hash snapshot
was retained. Cross-model review skipped: autonomous context.

Raw Go failure/build-info output contains whitespace rejected by Git checks.
Stored those three outputs losslessly as UTF-8 JSON text plus SHA256; verified
exact decode/hash round trips. No whitespace check or raw content was weakened.

## 2026-11-19 — P02.06k: owned CPU attribution and rejected collector control

**What.** Compared current private Memory JSON serialization with a test-only
24-field typed slog projection; captured a private, mode0600 CPU profile of the
actual API via a temporary Go overlay; tested an unprofiled nogreenteagc build.
Kept benchmark source/output, CPU summaries, build/profile hashes and real native
reports/logs. Private raw stack/count profile remains in the owned container
mode0700 directory; no labels, heap/request/credential content or remote lookup.

**Why.** Replace unsupported allocation/CPU-to-RSS assumptions with direct
measurements. The observer candidate used1216–1217 bytes/op versus384–385, so was
rejected without production implementation. CPU attribution now identifies GC
scan/assist and gqlgen parsing/validation costs without declaring them RSS causes.

**Verification.** Profiled API:7000 correct native responses/701 samples,5.22 s
weighted CPU samples over70.04 s; RSS18,350,080 is instrumented and explicitly not
normal acceptance. Heap sampling remained0. Cumulative CPU paths overlap; no
percentage summation or heap-saving inference. Separate unprofiled classic GC:
7000 correct responses,701 samples,18,243,584-byte VmHWM FAILED and p9941.092325 ms.
Automatic traps and retained exact SHA256 comparisons restore both ordinary binary
and pre-existing default report. Production main/capture source remains unchanged;
owned temporary benchmark source removed. No weakened assertions or full suite
claim for this source-unchanged outcome.

**Gate.** No observer, compiler/collector or CI change retained. Current16 MiB and
complete mixed workload remain mandatory; large-feature stop rule/proposed order
change unchanged. No production/push/lifecycle action. See
reports/p07-api-cpu-attribution-2026-11-19.md.

Fresh-context artifact review found one per-run restoration evidence gap.
Retained separately identified paths/hash pairs and exact-byte comparison
results for both CPU and classic-GC runs, plus directory mode0700. No other
material artifact issue found; reviewer did not access private container files.
Cross-model review skipped: autonomous context.

## 2026-11-19 — P02.06l/m: close compiler control and profile retained allocation

**What.** Resolved upstream Garble to immutable81f681835abb, retained minimal
safety/startup controls and actual API load; captured normal-Go owned allocation
counts/stacks through an overlay; measured fresh unit-only coverage for independent
quality-enforcement work. No permanent production source/flag change.

**Why.** The previous compiler failure left compatibility untested; CPU/PTE data
left heap sites unknown. Neither binary size nor profile estimates can replace
16 MiB, and further large implementation remains subject to the approved stop rule.
Existing90% core/80% handwritten quality enforcement is independently incomplete.

**Verification.** New compiler/runtime-only-inlining starts minimal/API controls,
but full all-no-inlining still fails unchanged nosplit checks. Native7000 correct
responses/701 samples,22,282,240-byte VmHWM FAILED. Normal-Go allocation run also
completed7000 correct responses with4096-byte sampling/forcedGC0. Its RSS is
instrumented, not acceptance. pprof in-use1850.31 kB≈1.81 MiB is estimated/delayed
up to2 GC cycles; corrected earlier conversational1.85 MiB label. Numeric bytes
labels are builtin size buckets, not arbitrary request data. No object contents,
HTTP profiling or remote symbol lookup. Raw private profiles remain mode0600 in
owned mode0700 directories. Separate retained saved-path/hash/byte comparisons
restore ordinary binary/default report; manifests unchanged.

Refreshed `task test:coverage -- -race -count=1 -coverprofile=...` passed. Core907/971
statements=93.4089%; handwritten files present in unit profile4144/10072=41.1438%,
excluding only3 known generated directories. This omits tagged native and binary
coverage and does not prove or redefine complete all-handwritten coverage. Actual
output and profile hash retained. No threshold lowered, runtime source/legacy
submodule/staged generated entry changed, production/push/lifecycle action.

**Gate.** Full16 MiB/mixed acceptance and missing CMS functionality remain open.
No decision is inferred from silence on the phase-order proposal. Next independent
P01.07 scope is strict coverage completeness/enforcement with real native evidence,
not a new large functional phase. See the compiler/allocation reports and P01.07.

Refreshed only evidence/rationale in the still-Proposed phase-order document;
no approval/order/threshold change. Promoted P01.07 as the independent next task
in current status, preserving the narrower historical P01.01–06 evidence.

## 2026-11-19 — P02.06n: report the largest of every stored kernel read

**What.** Added maximumObserved aggregation after sampler join, without changing
any existing counter/error/memory gate. Corrected the allocation prose: final
22,073,344 exceeds periodic20,209,664. Old raw JSON remains immutable.

**Why.** Independent review found that quoting only sampling.maximum understated
that profiled run. Both later-final and earlier-sampler peaks must be retained;
neither should be selected because it is smaller. Independent maxima have no
invented simultaneity/timestamp and cannot accept incomplete startup.

**Verification.** RED missing API/field, then actual-history regression/JSON/
partial/recompute cases and load race pass. Full Go race/coverage, strict selected
and default-tag root lint and source limits pass, no new exception. Whitespace
issues fixed; existing linter deprecation warnings retained. Fresh-context source
review found no material issue; no reviewer workload was run. Cross-model skipped:
autonomous context. Real normal API/Ory/restricted PG probe completed7000 correct
requests/701 samples; emitted aggregate18,063,360 bytes equals independent all-
source recomputation and still FAILS16 MiB. Default report restored exactly.
The refreshed unit/race profile contains907/971 core and4144/10072 handwritten
statements covered (93.4089%/41.1438%), excludes only3 generated dirs and omits
native counter merging. This supersedes the earlier unit-only4138/10066 baseline;
lossless current profile/task output is retained, not full coverage acceptance.

**Gate.** Reporting correctness improved; CMS resource/full functionality remains
unfinished. No API/schema/dependency/runtime/compiler/collector change, production
or push. P01.07 independent coverage enforcement remains the next approved scope.

Independent allocation artifact review corrected the higher final counter,
retaining both20,209,664 periodic and22,073,344 final bytes without rewriting
raw data. Private container facts were provenance, not independently rerun by
the reviewer. The report-maximum source review found no material issue.

Exact clean HEAD+4 source candidate8ef9a290789cf85cbcaf3f0b4db8f9d9db0e0af6
also passed load race and strict selected lint inside the existing Dev Container;
the real staged GraphQL index was not used or changed for that verification.

## 2026-11-19: P01.07 exact coverage reporter foundation

**What:** Pin go-test-coverage v2.23.0 in tools/coverage, add exact nonempty aggregate
90/80 checks, real reporter profile fixtures, strict tooling lint, fresh core Task
and Woodpecker gates. Tool imports are confined to this isolated module.
**Why:** Upstream zero totals pass and percentages round before threshold comparison;
those defaults would weaken the existing contract. API/runtime builds are unchanged.
**Verification:** RED undefined meetsThreshold; GREEN real reporter/race fixtures;
strict module lint0 issues; fresh core907/971 PASS; unit-only4144/10072 fails80% with
nonzero Task exit; source limits and strict Woodpecker config pass. Combined Go
lint passes all configured tag scopes with0 issues. No production/push/hosted run performed.
**Gate:** P01.07 in progress. Native/cross-process completeness and annotation
prevention are pending; global acceptance and resource/full-mix gates are unchanged.
See [checkpoint](reports/p01-exact-coverage-reporter-2026-11-19.md).

Exact isolated HEAD-plus-change tree `efd7bbb316d47cbe583e5eb896721283ea0d1ef9` also passes
reporter race/strict lint, core gate and CI config. Its committed core source
yields648/669=96.8609865%; this differs from907/971 in the larger dirty worktree.
Both are explicitly separate scopes; no uncommitted feature source is included.

## 2026-11-19: P01.07 native counters and source completeness

**What:** Add opt-in API/worker fixture coverage selection and separate binaries;
validate native Go source-file presence, atomic CMS profiles and forbidden ignore
annotations. Collect the real unit/PostgreSQL/Ory/S3 race suite plus child counters.
**Why:** Parent tests alone omit owned child execution; a partial profile must not
reduce the handwritten denominator. RAM binaries and constraints remain unchanged.
**Verification:** RED missing selector/validateSource; GREEN race/strict lint and
actual native suites. Core943/971=97.1164%; handwritten8514/10151=83.8735%;56 API and
18 worker counter files; omitted main.go returns nonzero. Exact isolated source
also passes selector/tool tests, coverage builds and matching-schema native API/
worker lifecycle with own-PID flush assertion. Initial symlink and old-schema
shared-worker setup failures are retained in the report and resolved by fixture
isolation, without weakening the version check. Ordinary binary hashes match.
**Gate:** P01.07b current-worktree verified; clean global/S3 integration and full CI
wiring remain pending. RAM/full-mix and large-feature boundaries are unchanged.
[Evidence and limits](reports/p01-native-coverage-2026-11-19.md). No push/production.

## 2026-11-19: P01.07 native S3 fixture prerequisite

**What:** Commit RustFS1.0.5 native test infrastructure, both archive checksum pins,
fixture smoke Task, narrow SDK signer dependencies and strict import boundary.
**Why:** Real S3 coverage must not depend on uncommitted application media source.
Explicit random credentials prevent any default-chain or production access.
**Verification:** Current and isolated snapshot native race cases pass signed
PUT/HEAD/GET, versioning, anonymous/foreign-key403 and store isolation. Fixture
strict lint0 issues; isolated tidy/source checks pass. Both archive digests match
upstream release metadata; only arm64 ran locally. Go tidied historical checksum
ordering/stale entries without changing dependency versions. No container rebuild,
production operation, push or deployment.
**Gate:** Foundation prerequisite verified; full native Task/CI integration remains
pending; RAM/full-mix conditions unchanged. [Evidence](reports/p01-s3-fixture-2026-11-19.md).

## 2026-11-19: P01.07 native coverage Task and CI gates

**What:** Wire fresh native collection and exact90/80/source-completeness into Task
and Woodpecker after the committed S3 fixture prerequisite. Preserve the ordinary
public API resource command as a separate step following coverage. Keep native
fixture scheduling bounded and explicit internal contention unchanged.
**Why:** Reporting unit coverage alone omits owned processes and real service
boundaries; missing/partial/stale inputs must not manufacture a pass.
**Verification:** Fresh current-tree unit/native race suite passes core943/971,
handwritten8513/10151, complete sources and56 API/19 worker counter files. Existing
run reuse exits201; CI-style environment assignment passes the real owned worker
PID flush test. Strict CI config, tooling race/default-all lint, source limits and
isolated Task expansion pass. Ordinary binary hashes match. Hosted image/package
installation and clean-HEAD full native collection are explicitly unverified.
**Gate:** Local wiring/evidence complete; no full CMS or RAM acceptance. Next
independent gap is enforced Go vulnerability scanning. [Evidence](reports/p01-native-ci-2026-11-19.md).
No production operation, container rebuild, push or deployment.

## 2026-11-19: P01.08 blocking Go vulnerability scanner

**What:** Pin official govulncheck1.10.0 in tools/security; add real affected/fixed
fixture regressions and text-mode root/native Task/Woodpecker gates. Q-031 is an
exact delegated lint exception for an owned test path, not a vulnerability waiver.
**Why:** The approved contract requires actual reachable-known-vulnerability checks;
JSON/SARIF successful exit status alone would silently bypass that bar.
**Verification:** Real x/text0.3.7 ParseAcceptLanguage fixture returns finding
GO-2022-1059/exit3;0.44.0 equivalent returns0. Strict scanner lint, module tidy,
CI config, source limits and exact isolated source regressions pass. Actual
runtime/native source scans both return3 for GO-2026-6859; Task propagates201.
The advisory's required MaxBytesReader/concurrent-header trigger is not shown in
the current JSON/io.LimitReader routes; conservative symbol match is not exploit
proof. No suppression was added and project security acceptance remains FAILED.
**Decision pending:** Prepared an unapplied16-file Go1.27.4 patch and inspected
its official pinned image manifest. CONSTRAINTS exact pin and Dev Container
configuration rules require owner approval; no SDK/config/container change occurred.
[Evidence](reports/p01-govuln-2026-11-19.md), [proposal](plans/go-1.27.4-security-upgrade.md).
**Gate:** P01.08 implementation verified, acceptance open/failed. OSV/gitleaks and
RAM/full-mix remain open. No push, production access or deployment.

## 2026-11-19: P01.09a bounded candidate-source export

**What:** Add an isolated security-tool CLI that exports current Git-selected
tracked/nonignored files to a fresh direct child of coverage/. Exclude legacy
and ignored output; reject authentication namespaces, symlinks, nonregular files
and multiple hardlinks before reading content. os.Root confines destination I/O;
no Git index mutation occurs. Deleted current files are absent from the snapshot.
**Why:** A Git-history scan alone cannot verify current uncommitted source, while
a recursive directory scan could inspect ignored runtime authentication state.
**Verification:** Real Git/filesystem race fixtures and strict default-all lint
pass. Added RED/GREEN tests for external hardlinks and an escaping destination
parent; read-only independent review found no remaining Linux-scope boundary
issue. Exact clean-candidate checks are recorded in the linked report.
**Gate:** Export helper only; gitleaks policy/Task/CI and final source/history
scan evidence land separately. Go upgrade/RAM decisions remain pending.
[What/Why and verification](reports/p01-source-snapshot-2026-11-19.md). No push.

## 2026-11-19: P01.09 redacted secrets Task/CI gate

**What:** Pin gitleaks8.30.1 in the isolated tool module; verify actual detection,
full output redaction and no-inline-allow behavior. Add exact-path/full-literal-line
policy with real canaries, history/staged/current-source Tasks and a full-clone CI
step before source-writing jobs. Q-032 scopes only a test invocation lint diagnostic.
**Why:** The existing security contract needed a real blocking scanner. Reviewed
SHA256/UUID/env-expression/prose false positives must not become broad exclusions.
**Verification:**68 findings classified with whitelisted metadata;62 source hashes
recomputed. Real scanner tests/race, strict lint, tidy, source and CI checks pass.
Actual local history/staged and1534-file final hardened source export scans pass.
Exact clean-candidate proof/limits are in [the report](reports/p01-secrets-2026-11-19.md).
Independent read-only reviews found no remaining policy/Linux boundary issue;
cross-model review skipped in autonomous mode. Original staged entries preserved.
**Gate:** Local secret gate verified; hosted CI/unseen remote refs not claimed.
Go vulnerability acceptance still fails pending Go1.27.4 approval; OSV and RAM/full
mixed acceptance stay open. Upgrade patch refreshed but unapplied. No push,
production access, credential validation, container rebuild or history rewrite.

## 2026-11-19: P01.10a pinned OSV scanner

**What:** Pin OSV-Scanner2.7.1 in its own development module; prove actual online
x/text0.3.7 advisory/exit1 and0.44.0 clean/exit0 with exact nonempty inventories.
Q-034 is limited to the fixed scanner's owned temporary manifest test invocation.
**Why:** Enforce the existing dependency-risk contract without changing runtime
or other tool graphs. No vulnerable fixture, package script or call analysis runs.
**Verification:** Real scanner/race and strict lint pass; exact clean candidate
checks and primary sources are [recorded](reports/p01-osv-tool-2026-11-19.md).
**Gate:** Foundation only. Severity/inventory/Task/CI remains a separate checkpoint;
Go upgrade/RAM decisions and overall rewrite acceptance remain open. No push.

## 2026-11-19: P01.10 complete OSV inventory/severity Task and CI

**What:** Add current Git manifest discovery, complete-report validation, exact
high/critical threshold, unresolved severity refusal and preserved native JSON.
Wire Task/CI before source writers. Q-033 scopes the upstream JSON tag; Q-034 also
covers the actual fixed-executable runner with owned inventory/config arguments.
**Why:** Native findings exit1 alone cannot enforce a severity-specific contract;
unknown scores, empty scans and malformed/contradictory reports must not pass.
**Verification:** RED/GREEN duplicate-field (including Unicode-folded keys),
severity/error/inventory cases; real vulnerable/fixed/missing/empty scanner tests;
full tool race/default-all lint, tidy, source and CI configuration checks pass.
Independent read-only reviews found no remaining substantive issue; cross-model
skipped in autonomous mode. [Actual scope/evidence](reports/p01-osv-gate-2026-11-19.md).
**Gate:** Actual current9-source scan FAILS:1133 package-source occurrences,
78 groups,13 high/critical and51 unresolved; native1/gate1/Task201. Next: isolated
tool dependency fixes; no waiver or runtime dependency change. Go upgrade proposal
refreshed to17 files but unapplied, no SDK/config/container change. RAM/full-mix,
phase order, hosted CI and full rewrite acceptance remain open. No push/production.

## 2026-11-19: P01.10b isolated tool library fixes

**What:** Patch archive/crypto/network/image/module dependencies in security, SQL,
coverage, Woodpecker and OSV tool graphs. Retain all primary tool versions, exact
Go1.27.3, runtime/root manifests and scanner policy. Add a real gzip token control
with full redaction; Q-032's existing owned-path evidence is renewed, scope unchanged.
**Why:** Actual inventory found13 high/critical and51 unresolved tool/compiler
groups. Resolve fixable library risks without disguising compiler or medium debt.
**Verification:** Real scanner/race/lint, SQL diff, coverage reporter controls,
Woodpecker config, OSV controls, all module tidy/source checks and actual secret
scans pass. Root go.mod/go.sum/pnpm hashes match. [Proof/limits](reports/p01-tool-dependencies-2026-11-19.md).
**Gate:** Same9 manifests/1133 package-source occurrences:0 high/critical,
8 unresolved (all GO-2026-6859),5 lower groups retained. Native1/gate1/Task201
correctly remains FAILED. Optional rardecode2.2 compile incompatibility was
reverted to the existing2.1 medium finding; no test or policy was weakened.
Go1.27.4 approval, RAM/full-mix, phase ordering and full CMS remain open.
No runtime/DB/production/container lifecycle change or push occurred.

## 2026-11-19: P02.06o bounded configuration controls

**What:** Test default DB maximum1 and isolated gqlgen list worker1 against the
unchanged native Ory/restricted PostgreSQL/API read probe; reject both, restore
exact config/test/report/index and ordinary build policy. No source candidate kept.
**Why:** Check two previously untested standard controls while16MiB feasibility
holds dependent large features. Preserve real failures and the full requested scope.
**Verification:** Default-policy RED/GREEN/race; snapshot generation differs only
at21 list-worker literals, models unchanged, transport race passed. Both native
runs complete7000 correct responses/701 samples; observed maxima17,809,408 and
18,051,072 bytes still FAIL. Restoration hashes and config/transport race pass.
[Reproduction and ownership boundaries](reports/p07-api-resource-controls-2026-11-19.md).
**Gate:** No adopted RAM fix/full mixed acceptance. Compiler upgrade and phase-order
owner decisions remain unanswered across preceding goal checkpoints; no new SDK,
container configuration, requirement, feature or production change is inferred.

**Scope follow-up:** Independent read-only review found the root-only collector
and completeness traversal omit handwritten nested tool modules. No runtime-only
coverage exception exists. P01.11 now records real collection/aggregation and
missing-source rejection as the next independent task; goal remains active.

## P01.11: include nested handwritten Go modules in coverage

**What:** Collect actual atomic/race tool-module profiles in the existing Task
and Woodpecker native path, including zero-hit CLI source. COMPLETE inventories
Git-selected modules/sources and validates every module's compiled native set;
allow genuine pin-only modules but reject missing tracked source and missing
profiles. Document the Git-checkout requirement.

**Why:** Root `./...` excludes nested modules, so prior83.8% did not establish
all-handwritten80%. An independent review additionally reproduced the empty-
module false pass caused by deleted tracked source. Both regressions were RED
before their fixes. No threshold/exclusion/runtime dependency relaxation.

**Verification:** Full current-tree native/race Task passes core943/971 and all
modules8929/10668;56 API/19 worker counters. Actual omitted-module and zero-hit
CLI negatives fail. Isolated exact source passes race/default-all lint/tidy,
source limits and Woodpecker strict lint. Redacted source/history/staged secret
checks pass. Ordinary binary hashes and unrelated staged GraphQL blobs stay
unchanged. [Metadata, output and limits](reports/p01-nested-coverage-2026-11-19.md).

**Gate:** P01.11 locally verified. Hosted CI and clean-HEAD full native coverage
remain unverified; RAM still FAILED, full mixed acceptance incomplete. SDK and
phase-order proposals remain unapproved. Continue bounded independent P02 work.

## P01.11 completed: explicit owner-decision handoff

**What:** Mark the overall goal blocked after completing the independent nested-
module coverage correction. Preserve the prepared SDK-upgrade patch and phase-
order proposal as unapproved. No source, runtime, compiler or container change.

**Why:** Security still requires a compiler fix outside the exact approved pin;
P02 still holds dependent large features after measured RAM failures. Those
same owner decisions remained unanswered across preceding goal turns. The
independent required coverage work is now complete; no further independent
implementation task is open. This is not a claim that16MiB is impossible.

**Verification:** Documentation-only status change; no workload rerun is needed.
P01.11 native/race, exact ratios, missing-module/CLI negatives, isolated strict
checks and final redacted secret checks remain the recorded factual evidence.
The remaining goal, hosted CI, RAM and full-mix gates are incomplete.

**Gate:** Blocked awaiting the two existing owner decisions; no duplicate question,
production access, write enablement, deploy or push. Resume against STATUS and
the owner's actual answer, never infer it from automatic continuation.

## 2026-11-19: owner resumes goal and approves security/phase-order changes

**What:** Record explicit approval for Go1.27.4 and continued functional phases
with open early RAM acceptance. Update the implementation plan and stable agent
instructions; begin P01.12. Apply only the reviewed prepared compiler-pin patch.
**Why:** Resolve both recorded owner-decision blockers while preserving16MiB,
complete final checks and production/push boundaries. Existing container reuse
with the official toolchain download avoids an unapproved rebuild/replacement.
**Verification:** Patch applicability checked against current tree; compiler,
security/native/drift/resource verification remains in progress. Prior failed
RAM results are preserved and are not acceptance for the upgraded compiler.
**Gate:** Implementation resumed by explicit owner instruction; not complete.

## P01.12: approved compiler upgrade verified locally

**What:** Pin Go1.27.4 in root/tool modules, Task, official CI images, feature
configuration and fixtures. Document the explicit selector for the reused
container. Add67 missing tool checksum lines; no selected dependency changes.
**Why:** Remove the known compiler advisory under the owner's dedicated upgrade
approval. Keep runtime/tool graphs isolated and all thresholds/final gates intact.
**Verification:** Real scanner controls and root/native govulncheck pass; OSV9
sources/1133 packages/5 lower groups/0 high/0 unresolved passes. Full native/race
coverage943/971 core and8931/10668 all Go passes COMPLETE. Exact isolated source
passes generation/race/lint/tidy; working tree strict/source/CI/admin/Atlas pass.
Pre-existing GraphQL/index drift remains explicit, with unchanged source bytes
and both staged blobs. Both real7000-response resource probes fail16MiB; maxima
17,989,632 public and18,186,240 protected bytes. Original report bytes restored.
[Actual evidence and scope](reports/p01-go1274-2026-11-19.md).
**Gate:** Security/toolchain verified, RAM/full mixed/hosted CI still open. No
existing-container rebuild, push or production. Continue approved tag admin.

## 2026-11-19: owner approves20MiB and autonomous continuation without goal mode

**What:** Record ADR-0012, update active policies and the actual load gate to20MiB;
keep old reports immutable. Open P04.04f tag admin create/list then edit/history.
**Why:** Explicit owner instruction increases only the memory ceiling and removes
reliance on unavailable goal-resume control. All full final checks remain required.
**Verification:** Boundary tests changed first and failed against the old16MiB
implementation; new20MiB implementation and fresh native verification follow.
**Gate:** Implementation in progress, no new full acceptance or production/push.

## ADR-0012: fresh20MiB native acceptance

**What:** Raise only the owner-approved API peak gate to20,971,520 bytes and
synchronize current constraints/specification/plan/agent rules. Preserve all old
16MiB reports. Fresh public/protected Go1.27.4 runs pass at18,038,784/18,251,776
bytes; each completes7000 correct responses and701 kernel observations.
**Why:** Explicit owner instruction changes the ceiling, never the workload,
correctness, sampling or required full final acceptance. Continue without goal
mode and without per-task stops. Worker memory remains separately reported.
**Verification:** Boundary RED at20MiB against old16MiB implementation, then load
race tests and unchanged strict lint pass. Both real native Task exits0;
original report files restored byte-for-byte. Full mixed workload still open.
[Actual fresh reports](reports/p02-20mib-2026-11-19.json).
**Gate:** Current read subsets pass20MiB; no full CMS/production/push acceptance.

## Frontend discovery: keep archived snapshots outside active source checks

**What:** Stop Biome traversing generated coverage snapshots as nested project
roots; exclude only coverage/** from Vitest discovery in Task and Woodpecker.
**Why:** Actual source snapshots caused nested-root configuration errors and338
Vitest workers with45 failures from archived copies. Existing explicit admin/src
and tools/frontend scope remains intact; no actual source test is excluded.
**Verification:** Pinned CLI documents --exclude. Complete actual admin suite
passes118 tests; full lint has zero errors/warnings (existing infos remain),
158 TypeScript files pass physical limits. Real full Chromium/native suite
passes after tag labels and responsive table styling were fixed. No rule disabled,
no coverage threshold changed. These are current-working-tree results.
**Gate:** Discovery correction verified; tag edit/history implementation continues.

## P04.04f1/f2a: real tag create/list and optimistic editing

**What:** Add typed tag transport, shadcn creation/list/detail/edit views and
in-memory tag/history/relation cache invalidation. Preserve exact pending
commands, typed errors, locale-null semantics and independent shared/local heads.
**Why:** Complete tag administration using the existing authoritative API and
legacy case-sensitive identifier decisions. Do not fake success after lost replies.
**Verification:** Create/list full browser54.248s, two-tab edit browser57.581s pass
with native Ory/PostgreSQL/API; initial missing UI RED and real responsive/label
failures were fixed. Focused32 transport/cache cases pass; six more history cases
RED/GREEN. Strict generated types and source limits pass. Earlier complete admin
118 tests and zero lint errors/warnings pass; infos remain visible.
**Gate:** Current-tree functional checkpoints, history/restore/retirement and final
acceptance in progress. Broader uncommitted frontend/codegen baseline remains;
land dependency-ordered commits without absorbing unrelated source/index changes.
[Evidence and exact limits](reports/p04-tag-admin-2026-11-19.md).

## 2026-12-12: owner-requested GitHub WIP checkpoint

**What:** Save all accumulated tracked/nonignored CMS-Go source and existing
local history in an explicit GitHub checkpoint branch. Ignore OS `.DS_Store`
metadata; preserve the legacy gitlink and all unfinished feature source.
**Why:** Explicit owner instruction to save everything to GitHub. A WIP branch
keeps the incomplete state distinct from a finished main release.
**Verification:** Origin fetched; Git whitespace checks and read-only strong
secret-marker inspection performed. No current runtime/lint/browser/scanner
rerun: matching container and Dev Container CLI are absent. Known incomplete
history/restore UI and final gates stay explicit. Verify remote SHA after push.
[Checkpoint scope and limits](reports/github-checkpoint-2026-12-12.md).
**Gate:** Backup checkpoint only; no completion, main merge or production action.

## Owner decision: archival notice and main merge

**What:** Add the owner's archival explanation to README and mark implementation
as discontinued in STATUS. The owner chose ordinary Excel with a simpler personal
architecture and abandoned the one-for-one CMS rewrite. Preserve the description
of this as a fully AI-generated project attempting almost everything in one prompt.
Merge the saved checkpoint branch into main as explicitly requested.

**Why:** Record the owner's final direction and publish the accumulated work in
the main branch with its unfinished state clearly documented.

**Verification:** Documentation-only edit, reviewed wording and Git whitespace
checks. No application/runtime test is needed for this notice. Historical failed,
pending and passing implementation checks remain unchanged; merge is not product
completion or production deployment.

## Archival notice wording and presentation

**What:** Translate the README archival notice into English, describe the project
as fully AI-generated, and use GitHub's yellow WARNING alert. Align the archival
wording in STATUS and this log with the owner's correction.
**Why:** Explicit owner request for English wording, AI attribution and a yellow
notice. Keep the Excel decision and single-prompt attempt as stated by the owner.
**Verification:** Documentation-only diff and Git whitespace checks; application
behavior is unchanged.
