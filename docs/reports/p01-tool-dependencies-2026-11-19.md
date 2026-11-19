# Isolated tool dependency remediation, 2026-11-19

What: update only five isolated development-tool dependency graphs. Keep Go1.27.3,
gitleaks8.30.1, govulncheck1.10.0, sqlc1.31.1, coverage reporter2.23.0,
Woodpecker CLI3.18.1 and OSV2.7.1 unchanged. Root go.mod/go.sum/pnpm lockfile hashes
match before/after. No runtime, database/schema, API or production data changes.

Why: actual OSV inventory found13 high/critical and51 unresolved advisory groups.
Apply published fixed module versions without lowering the severity contract,
adding ignored vulnerabilities or changing reachability/source scope.

## Selected fixes and compatibility

Security tooling: compress1.20.2, brotli1.2.7, xz0.5.15, crypto0.59.0 and its
required text0.44.0. The new stable crypto release exceeds the advisory's fixed
0.58.1 pseudo-version. Minimum Go requirements were checked with GOTOOLCHAIN=local;
all updates used that setting so no compiler upgrade could occur implicitly.

SQL tooling: gRPC1.83.2 and net0.62.0, with their required transitive minimums.
Real sqlc diff remains identical across the complete current query/migration set.
Coverage tooling: image0.45.0 and mod0.40.0, with sys0.47.0/tools0.49.0 selected by
Go's graph. Reporter threshold/source-completeness regressions pass. Woodpecker's
net0.62.0/crypto0.59.0 and OSV's crypto0.59.0 remove the remaining fixable unscored
library matches. Each owning real tool was executed after its graph changed.

The attempted optional rardecode2.2.0 update removed WriteTo, breaking the current
mholt/archives0.1.2 adapter at compile time. Restored existing rardecode2.1.0 and
verified actual scanner controls. Its5.3 medium finding stays visible under the
existing high/critical rule. No RAR parser workaround, tool-version change,
ignore entry or unverified compatibility claim is introduced.

## Actual result

The same9 manifests/1133 package-source occurrences now yield13 advisory groups:
**0 high/critical,8 unresolved and5 lower severity**. Before:78 groups,
13 high/critical and51 unresolved. Counts are per source/package alias group,
not globally unique vulnerabilities. All8 unresolved groups are the same
GO-2026-6859 repeated for the eight Go1.27.3 module compiler pins. The overall
gate remains FAILED: native1, gate1, Task201. Go1.27.4 approval remains pending;
no compiler pin, Dev Container config, existing upgrade proposal or image changed.

Lower findings retained: minimatch6.9, two source occurrences of OTel trace5.3,
rardecode5.3 and cel-go6.3. None is hidden or reclassified. A lockfile match is not
proof of an application exploit; runtime and tool graphs remain distinct.
[Provenance/manifest hashes/residuals](p01-tool-dependencies-2026-11-19.json) and
[reduced replayable snapshot](p01-tool-dependencies-reduced-2026-11-19.json.gz).
The online service supplies no single global database timestamp.

## Verification

A new owned gzip token canary was RED before the scanner test helper enabled the
same depth1 contract already used in source scans; afterward detection and full
stdout/report redaction pass. Synthetic tokens are never provider-issued or
validated. Existing exact-path/line policy canaries remain enabled. Q-032 evidence
is renewed for that same owned directory/config invocation; no lint scope widened.

Current-tree security scanner/race4.252s and filesystem1.032s pass; strict lint0.
Coverage-tool race1.014s and strict lint0 pass. Real SQL diff and Woodpecker strict
configuration checks pass. OSV scanner/race15.172s, runner15.356s and policy1.037s
pass with strict lint0. All five module tidy -diff checks, root source limits,
existing unapplied SDK patch --check and actual history/current-source secret
scans pass. No runtime/native/browser suite is claimed for this tool-only change.

Exact clean candidate: security scanner/race4.376s and filesystem1.047s;
coverage race1.015s; OSV scanner16.459s/runner17.023s/policy1.036s. All strict
linters report0 issues; SQL diff, CI config, five tidy/source checks and SDK
patch --check pass. Its actual complete inventory has9 sources/816 package-source
occurrences,12 groups,0 high/critical and8 unresolved, Task201. Four lower groups
remain in that clean scope; the additional unfinished pnpm state has a fifth.
These scopes are distinct and neither establishes compiler/full CMS acceptance. Hosted CI
is unverified. Reverting these tool module files reintroduces the observed risks;
it is not a security acceptance or production rollback plan. No runtime migration
is required. RAM16MiB/full mixed load, phase ordering and full rewrite remain open.
No push, production access/deploy, container rebuild or SDK download occurred.

Primary fix records:
[compress](https://pkg.go.dev/vuln/GO-2026-6865),
[brotli](https://pkg.go.dev/vuln/GO-2026-6888),
[crypto](https://pkg.go.dev/vuln/GO-2026-5932),
[gRPC](https://pkg.go.dev/vuln/GO-2026-6443).
