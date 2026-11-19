# ADR-0012: API memory budget20MiB

Status: Accepted by explicit owner instruction on2026-11-19.

## What

Replace the API VmHWM ceiling16MiB with20MiB (20,971,520 bytes). This supersedes
prior16MiB references in current policy and ADR-0010; historical measurements
and pass/fail results keep their original limits and are never rewritten.
Continue autonomous implementation without goal mode and without per-task stops.

## Why and consequences

The owner explicitly accepted the higher budget while preserving every final
check. Go1.27.4 public/protected probes previously peaked17,989,632/18,186,240
bytes at the old16MiB ceiling. Those observations motivated the decision but
are not retrospectively relabeled as passing20MiB runs.

Keep10s warm-up +60s measured100req/s/concurrency20, independent kernel samples,
zero unexpected responses, full final mix, browser, migration, recovery, coverage,
security, lint and codegen checks. Worker memory stays separately reported.
Fresh real probes must exercise the new gate; final full-mix acceptance remains
open until every specified operation exists. No production or push approval.
