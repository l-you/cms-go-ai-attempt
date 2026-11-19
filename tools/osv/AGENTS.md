# OSV dependency tooling

This isolated development-only module pins OSV-Scanner. Never import it into the
API or worker. Run workloads in the matching project's Dev Container.

Scan explicit project manifests/lockfiles only; never recursively inspect legacy,
build output, host authentication state or production data. Disable call analysis
and dependency/script execution. Real online regression fixtures must distinguish
findings, clean input, tool/network failure and no packages. Never execute vulnerable
fixtures or query credentials. Missing/unknown severity is unresolved, never a pass.
Use upstream structured severity, preserve all findings and do not add ignores.

Run the root security:dependencies Task from the matching Dev Container. It emits
structured JSON on stdout; diagnostics/status are separate. Native exit0/1 are
classified only after a complete nonempty report; other exits and malformed data
fail. Missing/unknown severity fails unresolved, not zero. Preserve low findings.
The CLI is run through go -C tools/osv so fixed module/policy paths remain owned.
Inventory uses current Git candidates and refuses unexpected/linked manifests;
its view is not an atomic snapshot. CI runs before source-writing Go/TS jobs.
