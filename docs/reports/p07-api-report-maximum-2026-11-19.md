# P02.06n: maximum across all recorded kernel observations

**What.** Add `maximumObserved` to the internal load report, computed after joining
the periodic sampler from baseline, warm, final and sampled kernel counters.
**Why.** A final runtime/profile observation can produce a larger reported VmHWM
than the last100 ms sample, while another run can have an earlier sampled peak
above Final. Reading only either field understated the evidence in prose.

This is additive load-report metadata, not a public CMS GraphQL change. Peak and
RSS maxima are independent and need not describe the same instant. Zero/partial
observations cannot certify startup or completed load. No timestamp is invented.
Existing per-observation/parser/sample errors and16 MiB checks are unchanged;
`passed` is never inferred from the new field. Normal API code/binary/settings,
request mix, concurrency, duration and collector policy are unchanged.

Implementation: [report_peak.go](../../internal/load/report_peak.go),
[tests](../../internal/load/report_peak_test.go), [report DTO](../../internal/load/probe.go),
[sampler completion](../../internal/load/sampling.go).

## TDD and actual verification

RED: new regression tests failed to compile before the field/method existed.
Cases reproduce the actual final22,073,344 versus sampled20,209,664 profile run,
and earlier sampled19,910,656 versus final19,619,840 run. Tests cover additive
JSON, independent counter maxima, recomputation and unchanged acceptance flags
for partial/zero reports. No source counter is overwritten by aggregation.

The load race suite and full Go race/coverage suite pass. The exact clean\nHEAD-plus-four-source-file candidate (tree8ef9a290789cf85cbcaf3f0b4db8f9d9db0e0af6)\nalso passes load race/strict selected lint independently of the dirty tree. Strict selected and
full default-tag Go lint report0 issues; existing upstream linter deprecation
warnings remain, with no config change. Whitespace diagnostics were corrected
without exceptions. Physical source limits pass. Static fresh-context review found
no material issue in the scoped source change. Cross-model review skipped:
autonomous context. No new GraphQL/SQL/codegen input changed.

An unprofiled normal API plus real Ory/restricted PostgreSQL/HTTP then completed
1000 warm-up and6000 measured correct responses, zero failures, target100 req/s,
concurrency20 and701 periodic samples. The new maximum matches an independent
recalculation over all four stored sources: **18,063,360 bytes =17.2265625 MiB**.
The original native resource assertions correctly FAILED; no RSS improvement or
full CMS mix is claimed. See [raw report](p07-api-all-observed-maximum-2026-11-19.json)
and [original output/recomputation/restoration](p07-api-all-observed-maximum-output-2026-11-19.json).

Older raw JSON is immutable: absent maximumObserved is not filled retrospectively.
For old records, compute the maximum of all stored sources rather than treating
sampling.maximum as the whole report. The private allocation report now explicitly
retains sampled20,209,664 and later final22,073,344, without using either profiled
run as normal acceptance. No full-mix, production, push or lifecycle action.
