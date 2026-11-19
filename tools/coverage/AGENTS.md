# Coverage tooling

This isolated module pins go-test-coverage v2.23.0. It is never a runtime dependency.
Use the root `task test:coverage:tool` and `task test:coverage:core` in the CMS Dev Container.

The upstream reporter accepts empty totals and compares rounded percentages. Keep the exact
nonempty ratio guard and its real reporter fixtures. Generated exclusions are exactly sqlgen,
gqlgen generated, and gqlgen model output. Core is an aggregate, not a per-package threshold.

`coverage:report:go COMPLETE=true` requires a Git checkout and verifies compiled handwritten
source across the root and every Git-selected tools module, including integration build tags.
Pin-only modules with no packages are valid; failed discovery/listing or missing executable
source profiles are not. Keep current module profile collection in both Task and Woodpecker;
future handwritten modules must acquire collection before complete acceptance can pass.

The check requires atomic mode and rejects coverage-ignore annotations. File presence is not
proof of unedited per-block counters. Without COMPLETE, it only evaluates supplied profile data.
Native collection needs its real fixtures; never claim a partial profile passes full Go acceptance.
Normal API/resource binaries remain uninstrumented. Record What/Why and actual failures without
lowering 90/80 or adding exclusions for helper/CLI packages with zero counters.
