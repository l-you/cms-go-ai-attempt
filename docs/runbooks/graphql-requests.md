# GraphQL request boundary

The internal handler is tested; standalone API startup is the next lifecycle task. It accepts
POST with `Content-Type: application/json`. Use `Accept: application/graphql-response+json`.
GET, multipart, upgrades, batching and persisted-query extensions are not enabled transports.

The envelope permits `query`, `operationName`, `variables`, and `extensions` once each. Unknown
or duplicate envelope keys, malformed JSON, trailing documents and empty queries are rejected.
Variables must be an object or null. Object/array nesting includes the outer variables object.
The approved default limits are implemented as configured in the configuration runbook.

Before application execution:

- Known/unknown-length bodies are capped; oversize returns 413.
- JSON variables nesting is capped at 20 by default.
- Lexer preflight caps 10000 tokens and syntax nesting at configured query + variable depth.
  Strings and comments are lexed rather than counted as raw brackets.
- Validated AST traversal caps depth 12, renaming aliases 20 and root fields 20. Fragment spreads
  are expanded with bounded visits and conservative accounting, including skipped selections.
- The official gqlgen complexity calculator enforces 600 after bounded traversal. publicLocales
  costs `1 + 8 * childComplexity`; the maximum list size is eight even if fewer are enabled.

Pre-execution limits are protocol errors. The default GraphQL response media type returns 400;
legacy `Accept: application/json` retains gqlgen's 422 for AST validation errors. Unsupported
methods return 405 and unsupported content types return 415. All paths have a stable code and
fresh server-generated request ID. Incoming request IDs are not trusted. Responses use nosniff.

Execution uses 10-second read and 15-second write deadlines by default. The current read path is
tested with real client-to-PostgreSQL cancellation. Mutation execution deadline evidence is added
with the first real mutation; there is no fake mutation solely to make this phase look complete.

Unexpected errors and panic values never become response messages or log values. Logs contain
the stable internal-error event and request ID. Q-003 permits only the ignored opaque argument
required by gqlgen's recovery callback. No panic stack, SQL, body, variables or credentials are
printed. Ordinary request errors also omit reflected user input. Production introspection is
disabled; development/CI may explicitly enable it.

Verification: `task test -- -run TestGraphQL`; `task test:integration -- -run TestGraphQLLimits`;
the real HTTP cancellation test is `TestPublicLocalesGraphQLCancellation` in the integration suite.

What: bounded GraphQL input/execution and redacted correlated failures.
Why: reject abusive or ambiguous requests before SQL while keeping sensitive internals private.
