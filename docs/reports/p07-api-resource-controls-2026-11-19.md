# Pool and GraphQL list-worker memory controls, 2026-11-19

What: test two bounded configuration candidates against the unchanged native
protected-read resource workload, then restore the ordinary source/build policy.
Why: mandatory16MiB feasibility still fails; test existing standard controls
before considering a material change to phase ordering or architecture.

Go1.27.3, real local Ory, restricted PostgreSQL and production API builds are
used. Each run has1000 warm-up plus6000 measurement responses, concurrency20,
target100req/s,10s+60s,701 parent-owned100ms kernel observations and zero failed
responses. Peak is maximumObserved across every stored kernel read. This is the
existing health/live, health/ready, publicLocales and viewer mix, not final CMS
media/mutation/search/jobs acceptance. The16,777,216-byte limit is unchanged.

| Candidate | Observed peak bytes | MiB | Measurement p99 | Decision |
| --- | ---: | ---: | ---: | --- |
| Default DB maximum4->1 only |17,809,408|16.984375|39.812945ms|Rejected, still over16MiB|
| gqlgen list workers20->1 only, DB4 |18,051,072|17.21484375|31.289721ms|Rejected, still over16MiB|

No causal or repeatable improvement is claimed from differences between these
failing single runs. No favorable sample replaces an observed peak and no
candidate is retained. No combined candidate is claimed as tested.

## DB control

Changed the default config assertion first: RED expected1/actual4. The temporary
implementation passed config/race in1.039s, then the actual resource test failed.
Restored the exact config and test bytes, verified their original SHA256 values,
and restored the previous unrelated resource-report bytes. Normal API rebuilt
with the same Task flags. Its current VCS build metadata differs from the older
baseline binary; byte identity to that old build is deliberately not claimed.
The process policy and all source defaults are restored to DB4.

[Actual probe](p07-api-pool-one-2026-11-19.json),
[provenance/restoration](p07-api-pool-one-metadata-2026-11-19.json).

## GraphQL list control

Exported1556 current Git-candidate files into an ignored owned snapshot using the
bounded source exporter. Only that snapshot's worker_limit changed to1. The pinned
generator produced21 changed MarshalSliceConcurrently arguments; normalizing
those1->20 literals exactly reproduces the root executable source. Model bytes
are identical. Root configuration/generated files and their staged entries were
never rewritten. Worker limit applies to list marshaling, not HTTP admission.
The template still enables panic recovery and existing abuse/cost limits remain.
See the [pinned generator template](https://github.com/99designs/gqlgen/blob/v0.17.97/codegen/type.gotpl).

Snapshot transport race passes in1.029s. Built with ordinary Task flags and ran
that actual binary through the existing native test without rebuilding over it.
It failed the kernel gate after all7000 correct responses. Restored the exact
ordinary binary backup and original unrelated report. Post-restoration root
config/transport race pass in1.011s/1.029s; hashes prove original config/test/report
bytes and the ordinary733c0f15 binary. No runtime/generation policy was adopted.

[Actual probe](p07-api-worker-one-2026-11-19.json),
[exact generation delta/restoration](p07-api-worker-one-metadata-2026-11-19.json).

## Remaining decisions and scope

Full objective remains the complete specified CMS and final mixed load <=16MiB.
The P02 plan explicitly stops investment in dependent large features while the
required stack exceeds that budget. [Phase-order proposal](../plans/resource-gate-order-proposal.md)
is still unapproved; frontend80/75/bundle/WCAG belong to P12, not a replacement
foundation task to bypass that order. Prior source audit remains incomplete.

Separately, after all high/critical tool-library fixes, the security gate still
fails the same Go1.27.3 compiler advisory. The reviewable
[17-file Go1.27.4 patch](../plans/go-1.27.4-security-upgrade.patch) and
[explanation](../plans/go-1.27.4-security-upgrade.md) remain unapplied. Exact
compiler constraints and Dev Container configuration boundaries require the
recorded owner approval. Neither repeated goal continuation nor unrelated global
instruction updates constitute an answer to those pending material decisions.

A fresh independent source review found another required foundation gap:
root-module Go coverage/completeness omits handwritten code in nested tool
modules. CONSTRAINTS has no runtime-only exception. P01.11 will collect those
profiles and extend completeness without coupling runtime/tool dependency graphs.
Earlier root83.8% evidence is not complete repository-wide80% acceptance.
That independent correction remains available while compiler/phase decisions
are pending. These failures do not prove16MiB impossible or authorize forks,
a weaker budget, large-feature investment, production or push.
No source feature, SDK, container config, schema, production data or runtime
policy changed in this documentation/evidence checkpoint.
