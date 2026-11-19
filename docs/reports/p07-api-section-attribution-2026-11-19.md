# P07 API section attribution and isolated prototypes

**What.** Measure only the owned API's ELF-section page-present bits during
the normal protected-read workload. Inspect function-table layout from the
pinned Go runtime and compare two isolated source-equivalent build options.
**Why.** Mapping RSS alone cannot distinguish code, Go function tables and
type metadata, and initializer allocation totals do not prove retained RSS.

## Actual native observations

The unchanged native Ory/restricted PostgreSQL/API probe completed 1000
warm-up and 6000 measurement requests, zero failures, maximum concurrency 20,
target 100 req/s and achieved 99.99234 req/s. The regular sampler recorded
18,173,952 bytes across 701 samples. The command correctly failed the unchanged
16,777,216-byte gate. This is still the read subset, not the final full mix.

The parent observer read only present bits from the owned PID's pagemap;
no physical frame numbers, heap contents, credentials or request data were
collected. Pagemap counters are actual PTE residency observations, not a
substitute runtime-memory estimate. Times are relative to discovering the
owned executable. Status and section reads are adjacent rather than atomic.

| Section | Initial resident bytes | After 10 s | After 60 s |
| --- | ---: | ---: | ---: |
| .text | 4,468,736 | 5,386,240 | 5,386,240 |
| .rodata | 638,976 | 638,976 | 638,976 |
| .gopclntab | 1,978,368 | 3,641,344 | 3,686,400 |
| .go.type | 1,601,536 | 1,736,704 | 1,736,704 |
| .go.func | 12,288 | 12,288 | 12,288 |

Page size is 4096 bytes. Section boundary pages can overlap: these per-section
counts must not be summed as an exact RSS breakdown. The values show a
substantial actual metadata footprint; they do not prove those bytes are
unnecessary or safely removable. The growing table residency does not by
itself identify which runtime path touches each page.

The pinned runtime pcHeader describes 21,329 functions. Static subtable sizes
include 1,390,040 bytes of function names,1,009,776 bytes of PC data and
2,237,049 bytes of function data. The separate subtable inspector ran after
the API exited; its pid is null and it makes no subtable-residency claim.
Raw section and native reports are p07-api-section-{residency,probe}-2026-11-19.json;
static layout is p07-api-function-metadata-residency-2026-11-19.json.

## Isolated prototypes, no adopted dependency or configuration change

The pinned gqlgen field template passes its recovery option into the runtime
ResolveField helper. omit_panic_handler would disable that recovery; it is
not duplicate protection that can simply be removed. The option was not
changed. Existing redaction, partial-response and panic boundaries remain.

The documented execution-context function syntax option was generated in a
source snapshot inside the existing Dev Container. The build succeeded and
sections changed by tens of KiB, but the stripped file stayed 13,762,720 bytes.
It was not load-tested, and no runtime saving is claimed. See the
[gqlgen configuration documentation](https://gqlgen.com/config/).

A separate scratch copy of pgx 5.11.0 removed 49 default registry entries,
retaining conservative CMS-relevant scalar/array codecs. The ordinary API
built at 13,500,576 bytes, only 256 KiB below baseline. It was not tested against
PostgreSQL, so schema/driver compatibility and RSS benefits are unproven.
No fork, local replace, overlay, registry restriction or generation option
was added to the project. The original module cache was not edited.

A search of selected production dependency source found no MethodByName or
Method calls outside reflect itself; dynamic method-name retention was not
confirmed as an explanation. No change was made on that hypothesis.

One shell wrapper accidentally attempted the final go invocation on the
host; go was absent and no host workload executed. The task-specific editing
helper was copied into the Dev Container and all actual generation/builds
and probes above ran there. Repository source, original staged entries and
runtime/build policy remain preserved.

## Gate and next work

The full memory requirement remains failed; these observations do not
establish that 16 MiB is impossible. The phase-order proposal under
../plans/resource-gate-order-proposal.md is pending owner decision and does
not change the currently effective stop rule. Continue independent resource
attribution, including runtime-managed class accounting, while that rule
holds. Final full CMS mix, other functional capabilities and cutover remain
required. No push or production action.
