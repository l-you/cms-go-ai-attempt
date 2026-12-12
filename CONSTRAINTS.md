# Constraints

Status: **accepted with the specifications on 2026-10-28**

Read this file before writing code. Do not weaken it to make a change pass. A changed constraint
requires an isolated owner-approved change with measurements or concrete diagnostics.

## Floor

- No secrets, credentials, session values, presigned URLs, or production content in source/tests.
- No new suppression comments or directives without an exception row below.
- No `any`, `@ts-ignore`, `biome-ignore`, `nolint`, skipped tests, empty catches, or unimplemented
  production stubs.
- No deleted/weakened assertion, test, limit, or gate merely to obtain green output.
- No manual edits to generated gqlgen, sqlc, or GraphQL client output.
- No application policy in generated code, resolvers, database adapters, or UI visibility checks.
- No generic repository Bash wrappers; Taskfile commands invoke tools directly.
- No modification of the `cms/` submodule content.
- No change may lower this file in the same commit as the code that fails the existing rule.

## Architecture

| Rule | Enforcement |
| --- | --- |
| `internal/core` imports only standard library and core packages | architecture test plus import scan |
| GraphQL/generated/adapter types do not enter core | architecture test |
| API never performs AI/social calls inline | application tests and dependency boundary |
| API never buffers media bodies | integration memory test |
| Network calls never occur inside DB transactions | application/adapter tests and review |
| Ory Admin API is absent from public API binary wiring | composition test and deployment config review |

## Go

| Dimension | Rule | Command |
| --- | --- | --- |
| Toolchain | Go 1.27.4 exactly until a dedicated upgrade | `go version` plus `go.mod`/CI check |
| Format | zero drift | `gofmt`/`goimports` check through Taskfile |
| Lint | golangci-lint `default: all`, zero findings | `task lint:go` |
| Line length | maximum 120, generated/vendor excluded | golangci configuration |
| Function length | maximum 80 physical lines | golangci `funlen` configuration |
| File length | maximum 400 physical lines, generated excluded | lint configuration |
| Complexity | no undocumented linter exception | golangci configuration |
| Race safety | race suite passes for eligible packages | `task test:race` |
| Vulnerabilities | no reachable known Go vulnerability | `govulncheck ./...` |
| Coverage | core at least 90%, all handwritten Go at least 80% | pinned `go-test-coverage` report |

`default: all` exclusions are added only when a specific diagnostic demonstrably harms clarity or
correctness. Every exclusion names the linter, evidence, scope, owner, and expiry in this file.

## TypeScript and administration UI

| Dimension | Rule | Command |
| --- | --- | --- |
| Language | TypeScript/TSX only; no JavaScript source | `task lint:admin` |
| Types | strict TypeScript, zero errors, no `any` | `task typecheck:admin` |
| Format/lint | Biome strict, zero warnings/errors | `task lint:admin` |
| Line length | maximum 100 | Biome configuration |
| Function length | maximum 80 physical lines | Biome/custom supported rule in Task |
| File length | maximum 250 physical lines, generated excluded | Task validation |
| Tests | statements/lines/functions at least 80%; branches at least 75% | Vitest coverage thresholds |
| Accessibility | zero critical/serious axe findings | browser test suite |
| Bundle | measured per route and ratcheted before first release | `task admin:bundle-report` |

Generated GraphQL types live in one excluded directory and are drift-checked. Exclusion from size
or lint rules never exempts generated output from reproducibility.

## PostgreSQL

- Every table has primary key, explicit nullability, and ownership/documentation.
- Every foreign key names update/delete behavior.
- Closed numeric values have database checks and matching Go/GraphQL tests.
- Locale values have foreign keys; slugs have normalized uniqueness constraints.
- Canonical revision rows are append-only and protected by tests/permissions.
- Queries are sqlc-authored and parameterized. Dynamic SQL is limited to reviewed typed builders.
- Migration replay from empty and latest-release fixture is blocking.
- Atlas checksum drift is blocking.
- Destructive schema change uses expand/migrate/contract and backup evidence.

## Security

| Dimension | Rule | Gate |
| --- | --- | --- |
| Dependency risk | no high/critical known vulnerability without exception | govulncheck and OSV scanner in CI |
| Secrets | no detected secret; output always redacted | gitleaks CI step |
| GraphQL abuse | all documented size/depth/complexity limits tested | transport integration suite |
| Authorization | every command has OWNER/EDITOR/public matrix tests | application suite |
| Browser | exact-origin mutation policy and Ory CSRF flow tested | integration/browser suite |
| Objects | MIME/signature/size/pixel/path validation tested | S3 integration suite |

## Performance and durability

| Metric | Rule | Command |
| --- | --- | --- |
| API peak RSS | `VmHWM <= 20 MiB` | `task test:load` |
| Workload | 10 s warm-up + 60 s at 100 req/s, concurrency 20 | `task test:load` |
| HTTP correctness | zero unexpected responses in the fixed mix | load harness assertions |
| Worker memory | measured and reported separately; no hidden API attribution | worker load report |
| Job durability | reclaim, duplicate claim, crash, and stale lease scenarios pass | PostgreSQL integration tests |
| Migration durability | resume/repeat import is identical | migration integration suite |

Latency percentiles are reported and ratcheted after the first production-shaped baseline. They are
not silently converted into a pass/fail number before the benchmark exists.

## CI and release

- Woodpecker only; no GitHub Actions.
- Official images and native plugins are digest-pinned.
- No config extension dependency or hidden remote workflow composition.
- Codegen drift, unit, race, integration, migration replay, build, and memory/load are blocking.
- Production image is non-root, contains no Node runtime, and is scanned before release.
- No push, deployment, migration, cutover, or container lifecycle action without explicit user
  authorization.

## Current enforcement status

The repository is implementing the approved foundation. `task validate:foundation` checks actual
Go/TS code with formatting, default-all Go lint, stable-all Biome, strict TypeScript, architecture,
physical source sizes, meaningful unit tests, race checks, and compilation of existing Go packages.
Coverage is currently reported; automated coverage thresholds remain pending.

Full `task validate`, generation drift, service integration, migration replay, browser journeys,
production images, and the API memory/load gate remain contracts until their features exist.
Passing the foundation gate does not prove full-product acceptance.

## Exceptions

Q-001: Biome `noNodejsModules`, limited to `tools/frontend/check.ts`.

- Evidence: the Node-only CLI requires fs/path/process; the browser prohibition remains enabled.
- Authority: the owner's strict-tooling policy and autonomous implementation request permit
  demonstrated applicability choices, with written explanation.
- Owner: project maintainer. Expiry: 2026-11-27.

Q-001 changes applicability of a browser-only rule for the Node development entrypoint. It does
not allow Node APIs in browser code or introduce a production Node runtime. Verify both the
allowed CLI and rejected browser import before accepting this exception's configuration.

Future rows require: ID, exact rule/tool, narrow path, evidence, owner, approval reference, and
expiry no later than 90 days.

Q-002: golangci `ireturn`, only `Query` in `internal/transport/graphql/resolver.go`.

- Evidence: generated `ResolverRoot` requires `Query() generated.QueryResolver`; returning a
  concrete type does not implement that interface in Go. Default-all lint reports this exact
  required signature. Resolver methods return concrete values everywhere else.
- Scope: exact path and diagnostic beginning `Query returns interface`; no inline suppression.
- Authority: owner's strict default-all policy permits demonstrably harmful applicability changes;
  autonomous implementation is approved. This is a transport framework signature, not a core port.
- Owner: project maintainer. Expiry: 2026-11-27.

This isolated documentation decision does not prove GraphQL acceptance. The implementation and
lint configuration must be verified in the following slice; no unverified code is committed here.

Q-003: Go `any`, exclusively the ignored second argument of the gqlgen recovery callback in
`internal/transport/graphql/errors.go`.

- Evidence: gqlgen RecoverFunc requires `func(context.Context, any) error`. Its default callback
  prints the panic value and stack to stderr, which can expose sensitive data.
- Decision: discard the opaque panic argument and return a stable internal error with request ID.
  Never inspect, assert, log, stringify or return that argument. No other use of `any` is permitted.
- Authority: explicit owner approval on 2026-10-28: "Так, лише цей аргумент".
- Owner: project maintainer. Review: 2026-11-27.

Q-004: golangci tagliatelle, only the current pinned Ory wire DTOs in
internal/adapters/ory/session_fixture_integration_test.go and
internal/adapters/ory/session_protocol_integration_test.go,
internal/adapters/ory/gateway_fixture_integration_test.go and production wire-only
internal/adapters/ory/session/response.go.

- Evidence: native v26.2.0 requires schema_id, session_token and expires_at. Default camel-case
  diagnostics demand different keys, which break the verified external protocol. Hand-authored
  internal/application/GraphQL JSON remains camel-case; only this external DTO boundary is scoped.
- Scope: exact three fixture paths plus the production response DTO file and tagliatelle only. New provider DTO paths require their own
  demonstrated diagnostic and isolated scope update; no global exclusion or inline suppression.
- Authority: owner's default-all policy allows demonstrably harmful applicability changes, with
  written reasons; autonomous implementation/task gates are approved. No floor is relaxed.
- Gateway fixture evidence: default-all lint reports logout_url -> logoutUrl and logout_token ->
  logoutToken; real pinned browser logout issues these exact required keys and passes end to end.
- Production evidence: default-all lint reports expires_at -> expiresAt and schema_id -> schemaId
  in session/response.go. Actual native whoami requires the existing snake-case fields. This scope
  permits only the external response DTO; request handling and internal types stay strict.
- Owner: project maintainer. Expiry: 2026-11-27.

Q-005: golangci gosec G117, only Password/password JSON serialization in
internal/adapters/ory/session_fixture_integration_test.go.

- Evidence: G117 flags the typed native login payload at json.Marshal(input). Login and private
  synthetic identity creation must transmit a password to the actual owned local provider; this
  is intentional credential transport, not diagnostic serialization.
- Scope: exact fixture path and diagnostic matching G117 plus struct field Password and JSON key
  password. No other gosec finding is excluded. Passwords are generated at runtime, held only by
  the owned fixture and sent to loopback endpoints; they are never source literals, committed,
  returned by CMS GraphQL, or logged. Real protocol tests assert password/token/session-ID/email
  absence from complete captured provider logs. Normal and Go-syntax fixture formatting redacts.
- Authority: owner's harmful-applicability policy and autonomous implementation authorization.
  This does not permit logging secrets, importing production credentials or sending to arbitrary
  external endpoints; those existing floor/access boundaries stay mandatory.
- Owner: project maintainer. Expiry: 2026-11-27.

Q-006: golangci gosec G704, only the public auth gateway HTTP exchange in
internal/transport/authproxy/exchange.go.

- Evidence: G704 reports SSRF at client.Do(upstream) because the request includes external query
  data. The URL authority/scheme come exclusively from the validated private configuration; a
  copied URL receives only an exact allowlisted path and query. External Host/forwarded headers
  cannot change that authority; outbound Host is the canonical public host. No redirect, HTTP/2
  retry or environment proxy is enabled. The request constructor/exchange remain private.
- Scope: exact file, G704 diagnostic and source line response, err := gateway.client.Do(upstream).
  No other gosec check or HTTP
  call site is excluded. The configured upstream must never be derived from request data.
- Verification: real HTTP tests pin request authority/Host and use a second private canary server;
  URL-shaped query data reaches only the configured provider and the canary count stays zero.
  Private/foreign/dot redirects fail before cookies/body fragments are returned. Three race
  repetitions pass; full lint remains red until this isolated applicability decision is applied.
- Authority: owner harmful-applicability policy and autonomous implementation approval. This
  corrects a field-insensitive taint false positive; it does not allow arbitrary network targets.
- Owner: project maintainer. Expiry: 2026-11-28.

Q-007: golangci tagliatelle, only the pinned Ory Admin wire DTOs in
internal/adapters/ory/admin/wire.go.

- Evidence: default-all lint reports schema_id -> schemaId and external_id -> externalId on
  both the create request and identity reply. Native pinned v26.2.0 create/external lookup
  passes with the documented snake-case keys; changing them changes the provider protocol.
- Scope: exact wire.go path and tagliatelle only. No application/GraphQL fields are exempt.
  The DTO accepts no credentials or roles. Private Admin remains absent from API dependencies.
- Authority: owner's strict default-all policy permits demonstrably harmful applicability
  changes with written reasons; autonomous implementation/task gates are approved.
- Owner: project maintainer. Expiry: 2026-12-02.

This isolated documentation decision authorizes only those external wire names. Other current
lint findings must be fixed without exceptions; private worker/provisioning acceptance stays pending.

Q-008: golangci `ireturn` for the generated mutation root and provision union signatures.

- Evidence. gqlgen requires `Mutation() generated.MutationResolver` and
  `ProvisionIdentity(context.Context, model.ProvisionIdentityInput) (model.ProvisionIdentityResult, error)`.
  Default-all lint reports both signatures. The generated union admits the four declared types.
- Scope. Only `internal/transport/graphql/provision_resolver.go` diagnostics beginning
  `Mutation returns interface` or `ProvisionIdentity returns interface`.
- Authority. The owner's default-all policy allows documented, demonstrably harmful applicability changes.
- Owner. Project maintainer. Expiry 2026-11-27.

Q-009 covers golangci `ireturn` on the two generated authority result signatures.

- Evidence. gqlgen requires the resolver to return the generated result interface for each union.
  A concrete return type does not implement the generated resolver interface in Go.
- Scope. Only `internal/transport/graphql/authority_resolver.go` diagnostics beginning
  `DisableUser returns interface` or `ChangeUserRole returns interface`.
- Authority. The owner's strict default-all policy permits documented framework requirements.
- Owner. Project maintainer. Expiry 2027-02-04.

Q-010 covers golangci `tagliatelle` for Ory's credential import JSON.

- Evidence. The pinned Admin API uses `schema_id`, `external_id` and `hashed_password`
  on the credential request and identity reply. The native import test exercises these names.
- Scope. Only those fields in `internal/adapters/ory/importer/wire.go`.
- Authority. The owner's strict default-all policy permits documented external protocol requirements.
- Owner. Project maintainer. Expiry 2027-02-04.

Q-011 covers golangci `tagliatelle` and `gosec G117` in the native recovery fixture.

- Evidence. Kratos v26.2.0 requires the exact snake-case recovery/continuation fields and a
  password field when the isolated test client submits a synthetic password to native settings.
- Scope. Only `internal/adapters/ory/recovery_integration_test.go` and the listed diagnostics.
- Authority. The owner's strict default-all policy permits exact external wire requirements.
- Owner. Project maintainer. Expiry 2027-02-04.

Q-012 covers golangci `tagliatelle` and `gosec G117` in the browser recovery fixture.

- Evidence. Kratos v26.2.0 requires `csrf_token`, `redirect_browser_to` and the synthetic
  password field in the exact browser recovery/settings protocol.
- Scope. Only the listed diagnostics in `internal/adapters/ory/browser_recovery_integration_test.go`.
- Authority. The owner's strict default-all policy permits exact external wire requirements.
- Owner. Project maintainer. Expiry 2027-02-04.

Q-013 covers golangci `ireturn` for the generated `CreateAuthorResult` union signature.

- Evidence. gqlgen requires `CreateAuthor` to return the schema-derived union interface.
  Returning a concrete result does not implement the generated mutation resolver.
- Scope. Only the `CreateAuthor returns interface` diagnostic in
  `internal/transport/graphql/author_creation_resolver.go`.
- Authority. The owner's strict default-all policy permits documented framework requirements.
- Owner. Project maintainer. Expiry: 2027-02-04.

Q-014 covers golangci `ireturn` for the generated `AuthorTranslationResult` union.

- Evidence. gqlgen requires the add, edit and restore resolvers to return its generated union
  interface. Their shared private mapper returns the same interface for the closed outcomes.
- Scope. Only those four diagnostics in `internal/transport/graphql/author_translation_resolver.go`.
- Authority. The owner's strict default-all policy permits documented framework requirements.
- Owner. Project maintainer. Expiry: 2027-02-04.

Q-015 covers golangci `ireturn` for the generated `AuthorSharedResult` union.

- Evidence. gqlgen requires the three shared author resolvers to return the generated union
  interface. Their private result mapper uses the same closed outcome type.
- Scope. Only those four diagnostics in `internal/transport/graphql/author_shared_resolver.go`.
- Authority. The owner's strict default-all policy permits documented framework requirements.
- Owner. Project maintainer. Expiry: 2027-02-04.

Q-016 covers golangci `ireturn` for the generated `CreateTagResult` union.

- Evidence. gqlgen requires the tag-create resolver to return the generated union interface.
- Scope. Only `CreateTag returns interface` in `internal/transport/graphql/tag_creation_resolver.go`.
- Authority. The owner's strict default-all policy permits documented framework requirements.
- Owner. Project maintainer. Expiry: 2027-02-04.

Q-017 covers golangci `ireturn` for the generated `TagWriteResult` union.

- Evidence. Default-all lint reports the six required resolver signatures and their shared
  private mapper. gqlgen's MutationResolver requires the schema-derived union interface.
- Scope. Only EditTagIdentifier, RestoreTagShared and RetireTag in
  `internal/transport/graphql/tag_shared_resolver.go`; EditTagTitle, AddTagLocale and
  RestoreTagTranslation in `internal/transport/graphql/tag_translation_resolver.go`;
  and applyTagWrite in `internal/transport/graphql/tag_write_result.go`.
- Authority. The owner's strict default-all policy permits documented framework requirements.
- Owner. Project maintainer. Expiry: 2027-02-04.

Q-018 covers golangci `ireturn` for nine named gqlgen result signatures.

- Evidence. Strict lint reported these exact signatures on 2026-11-18. The eight
  resolver methods must implement gqlgen's union-returning `MutationResolver`.
  The ninth method, `applyExternalLinkWrite`, maps the same generated union for
  all three external-link write mutations.
- Scope. Only `CreateExternalLink` in `link_creation_resolver.go`,
  `RestoreExternalLink` in `link_restore_resolver.go`,
  `EditExternalLinkTarget`, `EditExternalLinkTitle`, `AddExternalLinkLocale` and
  `applyExternalLinkWrite` in `link_write_resolver.go`, `CreatePost` in
  `post_creation_resolver.go`, `SavePostTranslationDraft` in
  `post_draft_resolver.go`, and `SavePostSharedDraft` in
  `post_shared_draft_resolver.go`, all under `internal/transport/graphql/`.
- Authority. The owner explicitly approved exactly these nine signatures on 2026-11-18.
- Owner: project maintainer. Expiry: 2027-02-04.

Q-019 covers golangci `ireturn` for two named gqlgen publication and restore signatures.

- Evidence. Strict lint reported the exact `PublishPostResult` and
  `RestorePostResult` union signatures. Both methods implement gqlgen's generated
  `MutationResolver` and the GraphQL mutation contract requires a result union.
- Scope. Only `PublishPost` in `internal/transport/graphql/post_publish_resolver.go`
  and `RestorePost` in `internal/transport/graphql/post_restore_resolver.go`.
- Authority. The owner explicitly approved both exact diagnostics on 2026-11-18.
- Owner: project maintainer. Expiry: 2027-02-04.

Q-020 covers Biome `noDefaultExport` for the nine existing Next.js entry points.

- Evidence. Warnings-as-errors reports these default exports. The static export
  loads its root layout, six pages, not-found component and configuration using
  the framework entry-point contract.
- Scope. Only `admin/next.config.ts`, `admin/src/app/layout.tsx`,
  `admin/src/app/not-found.tsx`, `admin/src/app/page.tsx`, and
  `account/page.tsx`, `auth-error/page.tsx`, `login/page.tsx`,
  `recovery/page.tsx`, `verification/page.tsx` under `admin/src/app/`.
- Authority. The owner approved only these nine files on 2026-11-18.
- Owner: project maintainer. Expiry: 2027-02-04.

Q-021 covers golangci `ireturn` for the exact-locale withdrawal resolver.

- Evidence. Default-all lint reports the generated `UnpublishPostResult`
  interface. gqlgen requires the union to return acceptance, rejection,
  or command conflict through the typed GraphQL contract.
- Scope. Only `UnpublishPost` in
  `internal/transport/graphql/post_unpublish_resolver.go` and its exact diagnostic.
- Authority. The owner approved this signature on 2026-11-18 and delegated
  approval of justified future lint exceptions in this project.
- Owner. Project maintainer. Expiry. 2027-02-04.

The delegation applies to lint exceptions. Each exception still needs a
specific framework or correctness requirement, the narrowest enforceable
scope, and a ledger entry with the exact diagnostic and verification.
Other quality gates and approval boundaries are unchanged.

Q-022 covers golangci `ireturn` for the whole-post withdrawal resolver.

- Evidence. Default-all lint reports the generated
  `UnpublishAllPostLocalesResult` interface. gqlgen requires that union
  for typed acceptance, rejection and command conflict.
- Scope. Only `UnpublishAllPostLocales` in
  `internal/transport/graphql/post_wide_unpublish_resolver.go` and its exact diagnostic.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-023 covers golangci `ireturn` for the post deletion resolver.

- Evidence. Default-all lint reported the generated `DeletePostResult`
  interface. gqlgen requires the union for acceptance, rejection and
  command conflict.
- Scope. Only `DeletePost` in
  `internal/transport/graphql/post_delete_resolver.go` and its exact diagnostic.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-024 covers golangci `ireturn` for the external-link retirement resolver.

- Evidence. Default-all lint reports `RetireExternalLink returns interface
  (github.com/RevoTale/cms-go/internal/transport/graphql/model.ExternalLinkWriteResult)`.
  gqlgen requires this type for the shared external-link write result union.
- Scope. Only `RetireExternalLink` in
  `internal/transport/graphql/link_write_resolver.go` and its exact diagnostic.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-025 covers golangci `ireturn` for the two GraphQL upload mutation resolvers.

- Evidence. Default-all lint reports `CreateMediaUpload returns interface
  (github.com/RevoTale/cms-go/internal/transport/graphql/model.CreateMediaUploadResult)`
  and `FinalizeMediaUpload returns interface
  (github.com/RevoTale/cms-go/internal/transport/graphql/model.FinalizeMediaUploadResult)`.
  gqlgen requires these types for the generated result unions.
- Scope. Only those exact diagnostics in
  `internal/transport/graphql/media_upload_resolver.go`.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-026 covers golangci `ireturn` for GraphQL media translation writes.

- Evidence. Default-all lint reports `AddMediaLocale`, `EditMediaTranslation`,
  `RestoreMediaTranslation` and `applyMediaTranslation` return the generated
  `model.MediaTranslationResult` interface. gqlgen requires the three public
  signatures. The shared method assembles that same union for all three.
- Scope. Only these four signatures and their exact diagnostic in
  `internal/transport/graphql/media_translation_resolver.go`.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-027 covers golangci `ireturn` for GraphQL media deletion.

- Evidence. Default-all lint reports `DeleteMedia returns interface
  (github.com/RevoTale/cms-go/internal/transport/graphql/model.DeleteMediaResult)`.
  gqlgen requires the result union for accepted, rejected and conflicting commands.
- Scope. Only that exact diagnostic in
  `internal/transport/graphql/media_delete_resolver.go`.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-028 covers the generated UUID contract in the upload status resolver.

- Evidence. gqlgen QueryResolver requires `github.com/google/uuid.UUID`
  for the upload ID argument and uses pointers to that same concrete type
  for nullable job and media IDs. The default dependency guard rejects
  that import from its GraphQL list.
- Scope. Only the exact depguard diagnostic for `github.com/google/uuid`
  in `internal/transport/graphql/media_upload_status_resolver.go`.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-029 covers Biome default exports for the media library Next.js route.

- Evidence. Strict lint rejects the default export in admin/src/app/media/page.tsx.
  Next.js App Router requires a default page component export.
- Scope. Only noDefaultExport in that exact file. Q-020 remains unchanged.
- Authority. Owner delegation recorded in Q-021 and reaffirmed on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-030 covers Biome noReactSpecificProps for the media choice label.

- What. Permit React htmlFor only in admin/src/features/media/media-choices.tsx.
- Why. React DOM and its strict TypeScript label contract use htmlFor. The
  matching useId binds one exact accessible label to its select independently
  of option text. Replacing it with native for fails the React type contract.
- Scope. Only noReactSpecificProps in this exact file; no other rule changes.
- Authority. Owner delegation recorded in Q-021; necessary framework contract.
- Verification. Strict TypeScript and native browser selection/axe validate
  the association. No source suppressions or general React rule exclusion.
- Owner. Project maintainer. Expiry. 2027-02-04.

Q-031 covers gosec G204 for the real scanner regression's owned temporary path.

- Evidence. `scanFixture` invokes the fixed `go tool -modfile=go.mod govulncheck`
  command with `-C` set only from `scannerFixture`/`t.TempDir`. Both private callers
  use generated fixed source and versions; argv is passed directly without a shell.
  The scanner analyzes that source; the vulnerable fixture is never executed.
- Scope. Only the exact G204 message in `tools/security/scanner_integration_test.go`
  and the exact source line naming that fixed pinned command. No other process,
  security check or scanner finding is exempt. The actual net/http finding remains
  blocking and has no suppression.
- Authority. Owner delegation recorded in Q-021 on 2026-11-18.
- Owner. Project maintainer. Expiry. 2027-02-04; remove sooner if the command/provenance
  changes or the analyzer recognizes this owned-fixture path.

Q-032 covers gosec G204 for the exact secret-policy canary scanner invocation.

- Evidence. assertPolicyScan selects only the pinned tool-module file and the
  repository policy; command.Dir is an owned t.TempDir with fixed generated
  nonfunctional canaries. No shell or external credential/provider lookup occurs.
  The reviewed max-archive-depth=1 gzip canary uses the same owned directory
  and config boundary; real detection/full-redaction tests pass after dependency updates.
- Scope. Only the exact G204 diagnostic/file/source line in
  tools/security/secrets_policy_integration_test.go. No scanner rule, real finding,
  other command or source path is exempt.
- Authority. Owner's useful-lint-exception delegation recorded in Q-021.
- Owner. Project maintainer. Expiry. 2027-02-04, or earlier on invocation/provenance change.

Q-033 covers the pinned OSV JSON field max_severity.

- Evidence. OSV-Scanner2.7.1 emits max_severity in pkg/models/results.go.
  Renaming that tag to camelCase would silently lose upstream severity.
- Scope. Only the exact tagliatelle diagnostic in tools/osv/gate/report.go.
- Authority. Owner's useful-lint-exception delegation recorded in Q-021.
- Owner. Project maintainer. Expiry. 2027-02-04, or earlier on report-contract change.

Q-034 covers gosec G204 for two fixed OSV scanner invocations.

- Evidence. The development-only runner invokes the pinned Go tool with explicit
  owned module/config files and Git-selected manifest paths; its CLI obtains them
  from Inventory, which rejects missing, unexpected and linked source inputs.
  The integration test invokes that same scanner on an owned temporary manifest.
  Neither invocation uses a shell, executes fixture code or queries credentials.
- Scope. Exact G204 file/message/source diagnostics in tools/osv/scan/run.go and
  tools/osv/scanner_integration_test.go; no other subprocess or finding is exempt.
- Authority. Owner's useful-lint-exception delegation recorded in Q-021.
- Owner. Project maintainer. Expiry. 2027-02-04, or earlier on invocation/provenance change.
