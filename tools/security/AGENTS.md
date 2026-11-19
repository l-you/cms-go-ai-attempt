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
