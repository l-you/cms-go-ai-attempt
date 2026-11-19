# P02.06l: immutable upstream compiler compatibility control

**What.** Resolve Garble upstream once to an immutable module and test the exact
previous no-inlining failure against a minimal program and the real CMS API.
**Why.** The previous release's startup failure prevented evaluating its smaller
binary under the current compiler policy. A newer source may fix that failure;
it still must pass the actual unchanged kernel gate before any adoption proposal.

Status: **REJECTED**. API source, default compiler/diagnostics, CI, manifests and
16 MiB/full-mix requirement remain unchanged. This is current dirty-tree evidence
at HEAD958088d, not a release or complete CMS verification.

## Pin and operational limits

Resolved version: `v0.18.1-0.20261118164635-81f681835abb`, full source commit
`81f681835abbed847576075a1e11de95bf3de8d2`. All builds then used that exact
version, not a moving branch. See [module archive/go.mod sums](p07-api-garble-upstream-module-2026-11-19.json)
and [source/commands/control output](p07-api-garble-upstream-controls-2026-11-19.json).
Only normal container module/build caches were used; no host tool or project
dependency was installed. Exact go.mod/go.sum baseline checks passed.

The [pinned README](https://github.com/burrowers/garble/blob/81f681835abbed847576075a1e11de95bf3de8d2/README.md#tiny-mode)
changes Tiny panic output relative to v0.18.0: it can print a compact panic token,
but positions/traces are still removed and fatal diagnostics remain silent.
This is a material diagnostic tradeoff, not an approved default. No literals,
word-list or control-flow obfuscation option was enabled.

## Minimal and API controls

All compilation retains CGO0, trimpath, stripped debug sections and Go1.27.3.
The all-no-inlining minimal build still fails the ordinary nosplit stack check.
That check was not disabled or increased. Adding only the runtime-package
inlining exception now builds and reaches main; the prior v0.18.0 control with
that combination exited2 before main. This identifies a local compatibility
improvement for the pinned source, not universal compatibility or the exact
internal cause of the previous fatal exit.

```text
CGO_ENABLED=0 go run mvdan.cc/garble@v0.18.1-0.20261118164635-81f681835abb \
  -tiny build -trimpath -tags=nopgxregisterdefaulttypes,nethttpomithttp2 \
  -gcflags=all=-l -gcflags=runtime= -ldflags='-s -w' \
  -o /tmp/cms-go-garble-upstream-api ./cmd/cms-api
```

The API file is12,583,036 bytes versus13,762,720 for the saved ordinary API.
It reaches normal missing-CMS_ENV validation under an empty environment and
exits1 with a structured generic configuration error. File-size savings are
not physical-memory acceptance or evidence for all application commands.

## Native load result: FAILED

The temporary API ran through unchanged real Ory/restricted PostgreSQL/HTTP
assertions:1000 correct warm-up plus6000 correct measured responses, failures0,
100 req/s target/concurrency20 and701 kernel samples. The measured native test
exited1 on the original memory/pass assertions. Largest retained sampled VmHWM
was **22,282,240 bytes =21.25 MiB**, above16,777,216.
[Raw resource report](p07-api-garble-upstream-2026-11-19.json) and original test
output in control evidence retain that failure. Full mixed CMS acceptance is absent.

The final observer reported last-GC live heap5,868,424 bytes. That is a separate
runtime observation, not per-class RSS. Pinned source contains reflection-name
mapping reconstruction, but this experiment does not attribute the entire heap
or RSS difference to that map or prove a paired causal regression. More
transformation/state can offset a smaller file; the actual candidate fails.

## Restoration and next scope

Separate saved paths/hash pairs and exact byte comparisons in control evidence
confirm the ordinary API and pre-existing default report were restored. No API source,
manifest, normal runtime policy or staged GraphQL entry was intentionally changed.
No new compiler/protocol/diagnostic behavior is retained; no production/push or
container lifecycle action occurred. No full test-suite rerun is claimed for
this rejected source-unchanged compiler experiment.

The unanswered phase-order proposal still does not authorize large downstream
features. Independent attribution and foundation quality enforcement remain
available under the original approved scope; neither changes final acceptance.
