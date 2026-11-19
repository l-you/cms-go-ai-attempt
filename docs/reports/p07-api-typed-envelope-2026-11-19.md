# P02.06i: typed JSON envelope allocation experiment

**What.** Compare the current token-based GraphQL preflight with a typed
`encoding/json/v2.Unmarshal` call under the installed Go1.27.3 compiler, then
measure the candidate API with actual native Ory/restricted PostgreSQL.
**Why.** Preflight runs before gqlgen for every GraphQL request and creates
short-lived token/interface allocations. Reduced allocation could reduce GC
pressure; it does not establish lower kernel RSS.

Status: **candidate rejected and exactly reverted**. Full CMS implementation,
the16 MiB API gate and the complete final mixed workload remain open.
No phase-order/constraint/production decision was inferred.

## Comparative allocation measurements

Three repetitions per case. The primary run uses production build tags
`nopgxregisterdefaulttypes,nethttpomithttp2` and `-gcflags=all=-l`.
These are direct decoder microbenchmarks, not fake API/DB/RSS acceptance.
They run with the test process's normal15 scheduler processors, whereas the
native API retains its normal one-processor policy. Do not extrapolate their
throughput to server latency. A second raw run uses normal compiler inlining.

| Envelope | Current bytes/op, allocs/op | Candidate bytes/op, allocs/op |
| --- | ---: | ---: |
| Public locale query | 626,10 | 80,1 |
| Viewer with null variables/operation name | 714,16 | 88,2 |
| Draft mutation envelope | 1243,18 | 240,2 |

The archived benchmark source is
[p07-api-envelope-benchmark-source-2026-11-19.go.txt](p07-api-envelope-benchmark-source-2026-11-19.go.txt).
To repeat the comparison, temporarily copy it to
`internal/transport/graphql/envelope_probe_test.go` against the restored decoder,
run the following inside the matching Dev Container, then remove that temporary file:

```text
go test -run '^$' -bench '^BenchmarkEnvelopeProbe$' -benchmem -count=3 \
  -tags=nopgxregisterdefaulttypes,nethttpomithttp2 -gcflags=all=-l ./internal/transport/graphql
```

Raw outputs preserve all timings and repetitions:
[pinned production flags](p07-api-envelope-benchmark-production-2026-11-19.txt),
[normal compiler](p07-api-envelope-benchmark-default-2026-11-19.txt).
The draft body is a decoder fixture, not proof that a mutation executed.

## Candidate and compatibility observations

Only `internal/transport/graphql/envelope.go` was provisionally replaced.
Its requestEnvelope fields retained their original types/tags; imports added
`jsonv2 "encoding/json/v2"`. The candidate decoder was:

```go
func decodeEnvelope(body []byte) (requestEnvelope, bool) {
    var envelope requestEnvelope
    body = bytes.TrimSpace(body)
    if len(body) == 0 || body[0] != '{' {
        return envelope, false
    }
    err := jsonv2.Unmarshal(body, &envelope, jsonv2.RejectUnknownMembers(true))
    return envelope, err == nil
}
```

Installed official Go documentation/source confirms unknown-member rejection,
case-sensitive matching and default duplicate-name rejection. Its json/v2
source remains guarded by `goexperiment.jsonv2`; the installed Go1.27.3
`internal/buildcfg/exp.go` enables JSONv2 by default. No experiment environment
flag, dependency or compiler was installed/changed. Package availability in
this toolchain is not a claim of compatibility with older Go releases.

The provisional pre-change rejection test was RED; the candidate and all
transport race tests then passed. The corpus covered duplicate variable keys,
nested extension keys and invalid UTF-8 in variables. A later named observation against the restored original returned HTTP200
for all three corpus cases; the provisional candidate test required HTTP400
for each and passed. Thus duplicate variables, duplicate nested extensions
and invalid UTF-8 in variables all differ from current accepted wire behavior. No claim of exact protocol parity is made. Rejecting
this memory experiment also preserves the original wire behavior; none of its
additional rejections is adopted implicitly.

## Native result: FAILED

`task test:load:auth` built the actual production-flags API and exercised real
native Ory and the restricted PostgreSQL role, using the existing unmodified
fixture/load assertions. It completed1000 correct warm-up and6000 correct measured
responses, zero HTTP failures, concurrency20, target100 req/s, and701 kernel
samples. The measured rate was99.9983745 req/s and p99 was36.182904 ms.

Maximum sampled VmHWM: **18,112,512 bytes =17.2734375 MiB**, above16,777,216.
The command failed (Task exit201 / underlying Go test exit1) specifically on
VmHWM/pass assertions. All correctness assertions passed. The report is retained
as [raw native evidence](p07-api-typed-envelope-2026-11-19.json).

The historical normal class run observed17,977,344 bytes. These separate runs
are not a statistical paired experiment; no causal RSS regression or improvement
is claimed from their difference. The candidate failed the required threshold,
so its microbenchmark win does not justify retaining the changed decoder/contract.
This read subset still does not cover the final complete CMS mixed workload.

## Restoration and verification

Restored envelope.go byte-for-byte from its saved original; Git reports no diff
for that tracked source. Removed only the two owned temporary benchmark/validation
files after preserving benchmark source/output as report artifacts. Restored the
pre-existing default probe report; the new failed run has its own immutable file.

Rebuilt the ordinary API with its existing production flags. The restored transport
race suite passed and strict selected GraphQL lint reported0 issues. The linter
also emitted existing wsl/gomodguard/exhaustruct deprecation warnings; no linter
configuration was modified. Original staged generated GraphQL entries and unrelated
source/worktree edits remain preserved. No full suite rerun is claimed for this
reverted documentation-only outcome. No push, production access, deploy or cleanup.
