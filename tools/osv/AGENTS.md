# OSV dependency tooling

This isolated development-only module pins OSV-Scanner. Never import it into the
API or worker. Run workloads in the matching project's Dev Container.

Scan explicit project manifests/lockfiles only; never recursively inspect legacy,
build output, host authentication state or production data. Disable call analysis
and dependency/script execution. Real online regression fixtures must distinguish
findings, clean input, tool/network failure and no packages. Never execute vulnerable
fixtures or query credentials. Missing/unknown severity is unresolved, never a pass.
Use upstream structured severity, preserve all findings and do not add ignores.
