# API process after provisioning wiring

On 2026-11-06 the Linux arm64 API built with production linking flags passed the public
resource probe under an ephemeral restricted API login. The process used its existing
single-processor and GC 25 defaults.

| Measure | Observed |
| --- | --- |
| Kernel VmHWM | 15,994,880 bytes (15.254 MiB) |
| Limit | 16,777,216 bytes (16 MiB) |
| Correct responses | 7,000 of 7,000 |
| Maximum concurrent requests | 20 |
| Measurement | 6,000 in 60 seconds (99.998 req/s) |
| Measurement p95 and p99 | 11.125 ms and 18.048 ms |

The mix was 25% live, 25% ready and 50% public locales. The provisioning mutation was present
in the running binary. Native provisioning and worker completion have separate integration
tests. The resource gate for the complete product mix remains pending.
See [raw report](p03-api-provision-resource.json).

The native protected read probe passed independently. Its mix was one live health, one ready
health, one public locale query and one signed-cookie viewer query per group of four. Every
viewer matched the expected CMS ID and EDITOR role.

| Measure | Observed |
| --- | --- |
| Kernel VmHWM | 16,052,224 bytes (15.309 MiB) |
| Correct responses | 7,000 of 7,000 |
| Maximum concurrent requests | 20 |
| Measurement | 6,000 in 60 seconds (99.993 req/s) |
| Measurement p95 and p99 | 5.090 ms and 8.210 ms |

See [protected raw report](p03-protected-provision-resource.json).
