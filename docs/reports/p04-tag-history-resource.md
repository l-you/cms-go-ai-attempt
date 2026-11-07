# Tag history resource experiments

**What:** Measure the production API with tag history mounted against the existing protected
health/readiness/locales/viewer workload. **Why:** Functional acceptance passed, but the
unchanged 16 MiB kernel peak gate failed after this API slice.

All attempts use the same 1,000-request warmup and 6,000-request measurement, target
100 req/s, concurrency 20, real Ory and restricted PostgreSQL. Only API collector policy changes, one candidate at a time.
The worker, Ory, generator, request mix, limits and build flags remain unchanged. The first three runs have no soft memory limit. The retained policy restores GOGC 25
and sets an API-only 9.5 MiB runtime soft target.

| API GOGC | Maximum independent VmHWM | Measurement p99 | Responses | Outcome |
| --- | ---: | ---: | ---: | --- |
| 25 baseline | 17,010,688 bytes | 13.953 ms | 7,000 correct | Fails 16,777,216-byte ceiling |
| 20 experiment | 16,945,152 bytes | 12.144 ms | 7,000 correct | Insufficient; not kept |
| 10 experiment | 16,846,848 bytes | 11.539 ms | 7,000 correct | Insufficient; not kept |
| 25 + runtime soft target 9 MiB | 16,138,240 bytes | 27.139 ms | 7,000 correct | Passes; 6,057 GC cycles |
| 25 + runtime soft target 9.5 MiB, run 1 | 16,375,808 bytes | 18.534 ms | 7,000 correct | Pass; 1,663 GC cycles |
| 25 + runtime soft target 9.5 MiB, run 2 | 16,404,480 bytes | 24.982 ms | 7,000 correct | Pass; 2,263 GC cycles |

The 20 experiment left final GC counts nearly unchanged (188 versus 189), with comparable
heap in-use and runtime-used counters. Its 64 KiB peak reduction does not establish enough
headroom. GOGC 10 also leaves the final count at 188. Installed Go 1.27.3 source in
`runtime/mgcpacer.go` applies a minimum sweep distance outside the memory-limit regime.
The memory-limit candidates restore GOGC 25 and change only the API runtime soft target.
[SetMemoryLimit](https://pkg.go.dev/runtime/debug#SetMemoryLimit) controls runtime-managed
memory; kernel VmHWM remains the separate unchanged pass condition.

Raw failed evidence is retained in
[p04-tag-history-protected-resource-gc25.json](p04-tag-history-protected-resource-gc25.json)
and [p04-tag-history-protected-resource-gc20.json](p04-tag-history-protected-resource-gc20.json).
The 9 MiB target passes, but increases final GC count from 189 to 6,057 and roughly
doubles p99. The retained 9.5 MiB policy passed twice with less collector work and lower
p99 than that candidate. It still costs more collection work than the failing baseline.
No latency pass threshold or kernel threshold changed.

Retained evidence: [run 1](p04-tag-history-protected-resource-limit9p5.json),
[run 2](p04-tag-history-protected-resource-limit9p5-repeat.json). The canonical
[p04-tag-history-protected-resource.json](p04-tag-history-protected-resource.json) is run 2.
Rejected/other candidates also remain in the gc10 and limit9 raw files. See
[ADR-0010](../adr/0010-api-runtime-memory-headroom.md) for precedence and rollback. This is not full P14 mixed-workload acceptance.
