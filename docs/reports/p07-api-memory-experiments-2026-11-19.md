# P07 API memory experiments, 2026-11-19

**What.** Compare four isolated candidates against the current production
API's protected-read workload, then restore the original source/build/runtime
policy. **Why.** The 16 MiB gate fails; keep evidence of rejected attempts
instead of retaining unproven changes or repeating the same experiments.

Each run uses real Ory, restricted PostgreSQL and the Linux arm64 API inside
the matching Dev Container. The fixed mix remains health/live, health/ready,
publicLocales and viewer, with 1000 warm-up and 6000 measurement requests,
target 100 req/s, concurrency 20 and 100 ms parent-owned kernel sampling.
All runs below recorded 701 samples and 7000 correct responses, zero failures.
They do not implement or prove the required final full CMS workload.

| Candidate | Sampled VmHWM bytes | Measurement p99 ms | Final GC count | Decision |
| --- | ---: | ---: | ---: | --- |
| Current normal baseline | 18,067,456 | 34.342 | 3485 | Fails 16,777,216-byte limit |
| GOEXPERIMENT=nojsonv2 | 18,006,016 | 38.723 | 3353 | Rejected; no memory acceptance |
| GOMEMLIMIT=8MiB | 18,042,880 | 86.785 | 4669 | Rejected; still fails, higher observed latency |
| GOMAXPROCS=1 before package init | 17,874,944 | 38.670 | 3477 | Rejected; still fails |
| ASCII signing-scope checks | 18,083,840 | 42.093 | 3209 | Reverted; no observed RSS benefit |

Differences between individual failing peaks do not establish a reproducible
improvement. No repeat is used to choose a fortunate passing sample. No
quality threshold, required operation, dependency or resource scope changed.

## JSON compatibility experiment

Go 1.27 implements the encoding/json API with its v2 engine and documents
GOEXPERIMENT=nojsonv2 as a temporary compatibility opt-out. See the
[official release notes](https://go.dev/doc/go1.27#encodingjsonv2).
The candidate removed encoding/json/v2 and encoding/json/jsontext from the
API dependency graph and reduced the stripped binary from 13,762,720 to
13,435,040 bytes, a 320 KiB difference. It still failed the same kernel gate.
No source switched JSON APIs; the standard build was restored.

## Signing-scope experiment

Boundary tests first confirmed the existing bucket/region syntax. Direct
ASCII checks then preserved that syntax, including lengths, lowercase/digit
endpoints, invalid Unicode/control bytes and the region's allowed final
hyphen. Race and strict S3 lint passed. Real RustFS S3/raster race tests
passed in 1.414 / 1.163 s. The complete worktree Go race/lint matrix passed.

Aggregate inittrace changed the S3 initializer from 98,912 bytes / 1048
allocations to 5,744 bytes / 87 allocations. These are cumulative startup
allocations, not retained heap or kernel RSS. The actual API workload still
failed and its sampled peak did not improve. The helper/test files and signer
replacement were removed; baseline signer race and the normal API rebuild
passed after restoration. None of the four candidates is retained.

## Attribution limits and next evidence

RssFile is file-backed RSS, not specifically executable instructions. It can
include read-only data, Go type/function metadata and other file mappings.
ELF file size likewise does not prove resident memory. The independent
read-only review identified mapping/section attribution as the next missing
evidence, alongside the globally parsed gqlgen schema and the private
SIGUSR1 observation path. Inittrace alone does not justify changing them.

Collect only the owned API's mapping counters and ELF segment/section layout
in the same normal workload. Do not dump heap contents, credentials or request
data. Mapping RSS can distinguish executable from read-only/data segments;
when one mapping covers several sections it cannot prove per-section RSS.
The sampler's independently maximized HWM/RSS fields are not one simultaneous
breakdown; use timestamped snapshots for attribution. Keep memory-observer
work in acceptance rather than removing it to obtain a pass.

Raw evidence is in the corresponding p07-media-protected-{nojsonv2,limit8,
early-procs1,ascii-scope}-2026-11-19.json files, the prior sampled baseline,
and p07-api-{package,ascii-scope}-initialization-2026-11-19.json. These runs
exercise the current broader worktree API, not only committed HEAD. No push,
production access, deployment, configuration change or container rebuild.

## Owned mapping attribution and review reconciliation

The normal-policy attribution run completed 7000 correct responses. Its
regular load sampler recorded 18,108,416 bytes across 701 samples, while the
separate timestamped mapping observer saw VmHWM/RSS 17,756 KiB
(18,182,144 bytes). Retain the larger observed value: 17.33984375 MiB, still
above the unchanged limit. Cadences differ; neither report claims to observe
every transient. The external observer made 683 reads and retained initial,
after-warmup, largest-current-RSS and last available mapping snapshots.

Near its largest current RSS, smaps attributed 5264 KiB to the API r-x mapping
and 5928 KiB to its r-- mapping. The latter covers .rodata, .gopclntab,
.go.type and .go.func. ELF lists .gopclntab size 0x483de1 and .go.type size
0x1a8d08; these section sizes do not establish each section's resident bytes.
Status and smaps reads are adjacent, not an atomic simultaneous snapshot.
No heap contents or credentials were collected.

An otherwise equivalent unstripped binary has 21,331 text symbols with
1,369,485 UTF-8 bytes of symbol names in the nm listing. The largest repeated
first-party generic family examined contributed about 36 KiB of text and
37 KiB of names; this is insufficient evidence to redesign transaction
or receipt logic. Selectively enabling first-party or model inlining changed
individual sections by only a few KiB; both stripped files remained
13,762,720 bytes. Those were build-only comparisons, with no RSS claim or
retained compiler policy.

The fresh-context read-only review's three findings were reconciled:
file-backed RSS is now separated by mapping; cumulative inittrace allocation
is explicitly separated from retained memory; and SIGUSR1 runtime/logging
work remains part of the measured API. The schema-source/global-AST and
observation-serialization hypotheses still need retained-memory/page-level
evidence before implementation. No claim that 16 MiB is impossible is made.

Attribution artifacts: p07-api-resident-{mappings,probe}-2026-11-19.json
and p07-api-resident-elf-2026-11-19.txt. All experimental source and runtime
settings were removed and the ordinary API binary rebuilt. The full goal,
resource ceiling and final workload remain active.
