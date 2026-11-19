# P02.06m: private allocation-site attribution

**What.** Collect statistical allocation counts/sizes and call stacks for the
owned API under the existing real Ory/PostgreSQL/HTTP read workload.
**Why.** CPU and mapped-section observations do not identify which application
objects retain heap. An allocation profile can rank sites without dumping
object contents or pretending heap bytes are process RSS.

Status: investigation only; no API production source, sampling/default runtime
policy, CI or constraint change retained. Current16 MiB/full CMS acceptance
remains open/failed. Source is the current dirty tree at HEAD958088d.

## Controlled capture and privacy

An owned Go overlay replaces only cmd/cms-api/memory.go in a private container
temporary directory. It counts the existing three SIGUSR1 observations and
writes pprof.Lookup("allocs") once before the final aggregate observation.
GODEBUG appends memprofilerate=4096 for this one native run, sampling from
startup. Both the overlay and build use normal Go1.27.3/current production flags;
no compiler wrapper or CPU profiling is used. No actual project source is edited.

The profile stores allocation counts/sizes/stack locations, not live object
bytes, request bodies, credentials or database records. No HTTP diagnostics or
forced GC are introduced. The original profile remains private in a mode0700
owned directory, mode0600 file; exact path/hash, overlay source, separate
restoration comparisons and modes are in
[control provenance](p07-api-allocation-controls-2026-11-19.json).

Unlike the CPU profile, allocation profiles have a built-in numeric `bytes`
label. [Captured size labels](p07-api-allocation-size-labels-2026-11-19.json)
show allocation-size buckets only; no arbitrary request/context labels were
captured. Local-only symbolization was used. Raw binary profile is not committed.

```text
CGO_ENABLED=0 go build -overlay=<owned-overlay.json> -trimpath \
  -tags=nopgxregisterdefaulttypes,nethttpomithttp2 -gcflags=all=-l \
  -ldflags='-s -w' -o <owned-allocation-api> ./cmd/cms-api
go tool pprof -symbolize=local -inuse_space -top <owned-allocation-api> <owned-profile>
go tool pprof -symbolize=local -inuse_space -top -cum <owned-allocation-api> <owned-profile>
go tool pprof -symbolize=local -alloc_space -top <owned-allocation-api> <owned-profile>
```

## Actual native result and sampling limits

1000 warm-up plus6000 measured responses were correct, failures0, target100 req/s,
concurrency20 and701 kernel samples. The fixture retained its original memory
assertions. The periodic sampler retained20,209,664 VmHWM bytes, while the
later final kernel read after profile writing reported22,073,344 bytes, the
largest recorded value. Retain both scopes; a final read can beat the last
100 ms sample. These instrumented RSS observations are
**not normal API acceptance**. Capture buffers/sampling perturb the process.
No peak timestamp identifies where the periodic maximum fell within the workload.
The actual rate remained4096 and forcedGcCount remained0 in all three snapshots.
See [explicit non-acceptance raw result](p07-api-allocation-profiled-not-acceptance-2026-11-19.json).

[Runtime MemProfile](https://pkg.go.dev/runtime#MemProfile) documents that records
can be up to two GC cycles old. Profile writing occurs before the final aggregate
snapshot and itself allocates. Consequently the sampled in-use estimate cannot
be equated to final HeapLive/HeapAlloc, nor subtracted from kernel RSS.
Cumulative parent paths overlap and must not be summed.

The tool's1850.31 kB in-use total is approximately **1.81 MiB**, not1.85 MiB.
Installed pprof measurement code uses1024 for the kB display and1048576 for MB.
This is a statistically weighted estimate, not an exact inventory or lower bound.
The earlier conversational1.85 MiB label was a unit conversion error, corrected here.

## Observed sites

[Flat in-use output](p07-api-allocation-inuse-2026-11-19.json) and
[cumulative in-use output](p07-api-allocation-inuse-cumulative-2026-11-19.json)
retain the full displayed rows. Values below use pprof's1024-byte kB display:

| Site/path | Estimated kB | Attribution |
| --- | ---: | --- |
| gqlparser MustLoadSchema | 385.90 | cumulative schema initialization |
| runtime.procresize | 216.54 | cumulative startup allocation |
| bufio readers / writers | 101.25 /98.75 | separate flat sites |
| pgx Conn.getRows | 165.69 | flat sampled allocation site |
| Goldmark util initialization | 80.00 | flat |
| pgtype initDefaultMap | 27.81 | cumulative |

These are ranked sites, not proven leaks or removable byte budgets. In-use row
allocations can be recent objects under the delayed accounting; their displayed
charge alone does not establish an unclosed-row defect. Startup/runtime paths
also cannot be treated as application heap that can simply be removed.

[Total allocation output](p07-api-allocation-total-2026-11-19.json) estimates
182.89 pprof MB allocated over the run, not currently retained memory.
ValidateWithRules accounts for13.08 MB flat/30.60 MB cumulative; Rules.AddRule
9.26 MB flat and Rules.GetInner5.50 MB flat. This corroborates repeated query
validation allocation seen in CPU samples, but does not override the failed
prior bounded-cache RSS result or justify skipping validation.

## Restoration and next work

The saved ordinary binary and pre-existing default report match the current
files byte-for-byte; hashes and saved paths are retained independently for this
run. Main/capture source, manifests, default flags and original staged GraphQL
entries remain unchanged. Raw outputs are lossless UTF-8 JSON text plus SHA256;
no whitespace check was weakened. No production action, push, new diagnostics
endpoint or lifecycle operation occurred.

Resource investigations now have direct section, runtime-class, CPU and sampled
allocation evidence. None of these results closes16 MiB or the final full mix.
Large features remain subject to the existing stop rule/pending order decision.
The next independent work is enforcing the already approved quality contracts;
new [unit-only baseline](p01-unit-coverage-baseline-2026-11-19.json) and
[actual task output/profile provenance](p01-unit-coverage-baseline-output-2026-11-19.json)
show core907/971 statements (93.4089%) and4144/10072 statements (41.1438%) in
non-generated files present in that unit profile. Tagged native/cross-process
coverage is absent, so this is not complete all-handwritten coverage acceptance.
No new exclusions or lower thresholds are inferred from those gaps.

Independent review corrected the peak scope: periodic20,209,664 versus later
final22,073,344 bytes. Other reviewed project artifacts had no material issue;
private container/profile/source attestations were not independently reproduced.
Cross-model review skipped: autonomous context.
