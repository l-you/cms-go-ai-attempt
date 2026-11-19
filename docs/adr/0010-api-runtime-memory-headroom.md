# ADR-0010: API runtime memory headroom

Current ceiling superseded by [ADR-0012](0012-api-memory-budget-20mib.md):20MiB.
The16MiB measurements and decisions below remain historical evidence.

Status: Implementation decision under the unchanged owner-approved 16 MiB API VmHWM
requirement and autonomous implementation gates. Production deployment remains separate.

## What

Keep one API scheduler processor and GOGC 25 as defaults. Add a 9.5 MiB runtime-managed
memory target (9,961,472 bytes), only when GOMEMLIMIT is unset. Explicit GOMAXPROCS, GOGC
and GOMEMLIMIT settings retain their standard precedence. Workers and external services
are unchanged.

The runtime target is soft and excludes some process memory. Only measured kernel VmHWM
against the unchanged 16,777,216-byte ceiling establishes resource acceptance.
[Go memory limit API](https://pkg.go.dev/runtime/debug#SetMemoryLimit) and
[GC guide](https://go.dev/doc/gc-guide#Memory_limit) explain this distinction.

## Why

Tag history passed functional acceptance but the production API peaked at 17,010,688 bytes
on the existing protected-read subset. Reducing GOGC to 20 and 10 left GC counts nearly
unchanged and still failed. Installed Go 1.27.3 pacing applies a minimum sweep distance
outside the memory-limit regime. A runtime target provides another collection/scavenging
control without changing requests, data, concurrency or the kernel pass condition.

A 9 MiB candidate passed but used 6,057 GC cycles and p99 27.139 ms. The chosen 9.5 MiB
setting passed two fresh-process runs at 16,375,808 and 16,404,480 bytes. Each completed
7,000 correct responses at target 100 req/s and concurrency 20. GC counts were 1,663/2,263
and p99 18.534/24.982 ms. This trades additional collector work for RSS headroom, with
less pressure than the 9 MiB candidate. No latency threshold was invented or relaxed.

## Compatibility, rollback and limits

There is no database schema or content change. Existing explicit runtime overrides remain
effective and must pass the same actual-process gate. A different kernel, architecture or
feature mix requires fresh measurements. This does not establish P14 mixed-workload acceptance.

Rollback restores the prior runtime policy and requires remeasurement; this tag-history build
failed under the previous no-soft-target default. Do not hide that failure by restoring a green
historical report. Every kept/rejected attempt remains in
[the experiment record](../reports/p04-tag-history-resource.md).

## P07 observation coverage and rejected cache experiment (2026-11-19)

The fresh read baseline's three observations peaked at 17,600,512 bytes.
An independent sampler observed 18,210,816 bytes in the same process; near
that maximum RSS was 11,748 KiB file-backed plus 6,036 KiB anonymous. Keep
regular parent-owned kernel sampling every 100 ms, bounded to count/maxima,
and include its maximum in the unchanged gate. Sampling errors fail closed.
This strengthens measurement without changing runtime policy or requests.

An eight-document gqlgen parse cache reduced total allocations by 47,104,360
bytes but still failed the kernel ceiling. It was reverted. No unproven cache
or lower memory target is retained. The final continuously sampled probe
observed 18,067,456 bytes (701 samples; 7000 correct responses). Resource
acceptance remains failed. Full mixed-workload proof is still outstanding.
See p07-media-gif-protected-{baseline,baseline-samples,query-cache,sampled}
reports under ../reports/. Historical three-point reports are not promoted
to equivalent sampling coverage or used to claim present compliance.

## P07 isolated experiments and mapping attribution (2026-11-19)

Retain the existing runtime/build policy. JSON-v1 compatibility, an 8 MiB
soft target and one processor before package initialization still failed.
An ASCII signing-scope refactor reduced cumulative initializer allocations
but not measured RSS and was reverted. Selective inlining changed only a
few KiB of sections and was not retained or promoted to a resource claim.
See ../reports/p07-api-memory-experiments-2026-11-19.md for exact results.

A separate normal-process observer saw 18,182,144 bytes (17.33984375 MiB),
above the regular sampler's 18,108,416-byte maximum in the same run. Both
remain failed evidence. File-backed RSS is not specifically code: adjacent
smaps observations show about 5264 KiB executable and 5928 KiB read-only
mapping RSS. ELF section sizes cannot establish each section's residency.
Global schema and observation-path attribution are next hypotheses, not
accepted changes. The 16 MiB ceiling and full-workload obligation stand.
