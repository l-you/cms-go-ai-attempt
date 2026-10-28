# Application use cases

Depend only on standard library and core/application types. Define narrow ports here; adapters
implement them. Generated GraphQL/SQL, provider wire types and environment access stay outside.

Use cases own authorization, transactions, idempotency and publication policy. Resolver/adapters
must not duplicate those decisions. Unit port fixtures complement real boundary integration
tests; they never replace PostgreSQL/Ory/S3 acceptance evidence.
