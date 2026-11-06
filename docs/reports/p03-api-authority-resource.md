# API resources after authority wiring

The Linux arm64 API ran in the existing Dev Container on 2026-11-06 with production linking
flags, a restricted API login, one scheduler processor and GC 25. Each probe used a ten-second
warm-up and 60 seconds at 100 req/s with concurrency capped at 20. The kernel VmHWM limit was
16 MiB (16,777,216 bytes).

| Probe | Kernel VmHWM | Correct responses | Max concurrency | Measurement rate | p95 / p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Public | 16,105,472 bytes (15.359 MiB) | 7,000 of 7,000 | 20 | 99.998 req/s | 6.809 / 8.182 ms |
| Protected | 16,396,288 bytes (15.637 MiB) | 7,000 of 7,000 | 20 | 99.998 req/s | 6.715 / 9.308 ms |

The public profile uses live health, ready health and locale reads. The protected profile also
includes a signed-cookie viewer query with real Ory and checks the mapped ID and role. The
binary includes the authority mutations, which are exercised separately in native integration.
The final CMS workload remains a separate acceptance gate.

[Public measurements](p03-api-authority-resource.json) ·
[Protected measurements](p03-protected-authority-resource.json)
