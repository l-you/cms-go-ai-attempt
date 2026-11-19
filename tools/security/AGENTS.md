# Go vulnerability tooling

This isolated module pins the official govulncheck executable. It is never imported by runtime
code. Use root Task commands inside the matching CMS Dev Container.

The blocking command uses text output: JSON/SARIF output exits successfully even when findings
exist. Never add suppression, ignore exit codes, replace the online database with an empty one,
or equate an import-level finding with proved production reachability. Record the exact source
scope, Go/scanner versions, vulnerability database timestamp, findings and verification limits.

Known-vulnerable regression modules live only in owned temporary directories and are analyzed,
never executed. They must not become project runtime dependencies. Scanner network/cache errors
are failures, not a clean security result. Do not query credentials or production data.

Candidate-source exports use sourcesnapshot only for Git-selected current files.
Never recursively inspect ignored runtime/authentication state. Reject symlinks,
multiple hardlinks, nonregular files and known authentication namespaces before
content reads. Use fresh direct children of project coverage/ and os.Root for
source/destination I/O. Keep index/history checks separate from current bytes.
This filesystem boundary is verified for the Linux Dev Container.

Gitleaks is pinned here and runs offline. Use upstream default rules, redact100%,
explicit project config and no inline/ignore/fingerprint/baseline bypass. Reviewed
generic-api-key allowances require an exact file AND full literal non-secret
line, with real same-file/same-line canaries retained. Never export raw reports
with match/source/commit-message fields. History and staged checks are distinct
from current-source snapshots. CI scans sources before codegen/build writers.

Archive dependency updates must retain the real one-layer gzip token canary and
full redaction checks. Keep parser compatibility and lower-severity residuals
explicit; never disable scanning or broaden policy allowances to pass an update.
