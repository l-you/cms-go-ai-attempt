# SQL code generation

This nested module pins sqlc for local, deterministic generation. Its dependencies never become
API dependencies. Use `task generate:sql` and `task generate:check`; author changes in db/queries
or db/migrations. Never edit sqlgen output or use hosted schema/push/verify services.
