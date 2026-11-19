# Coverage tooling

This isolated module pins go-test-coverage v2.23.0. It is never a runtime dependency.
Use the root `task test:coverage:tool` and `task test:coverage:core` in the CMS Dev Container.

The upstream reporter accepts empty totals and compares rounded percentages. Keep the exact
nonempty ratio guard and its real reporter fixtures. Generated exclusions are exactly sqlgen,
gqlgen generated, and gqlgen model output. Core is an aggregate, not a per-package threshold.

`coverage:report:go COMPLETE=true` checks compiled native file presence, atomic profile mode,\nmodule scope and forbidden coverage-ignore annotations. File presence is not proof of unedited\nper-block counters. Without COMPLETE, it only evaluates supplied profile data. It does not prove complete package,
native boundary, subprocess or crash coverage. Native collection needs its real fixtures; never claim
that a supplied partial profile passes full Go acceptance. Normal API/resource binaries remain
uninstrumented. Record What/Why and actual failures without lowering 90/80.
