# Database role provisioning

These files define reviewed object grants, separately from Atlas schema evolution.
Use a fresh dedicated role with no administrative attributes or memberships. Role credentials,
database CONNECT policy and production application require separately authorized operator work.

Keep invoker-security functions unchanged. Grant only named columns/tables/functions needed by
authored SQL; no PUBLIC/default grants, ALL TABLES/FUNCTIONS IN SCHEMA, ownership or grant-option expansion. Record What/
Why and prove positive workflows plus actual denied operations whenever this boundary changes.

Use psql identifier substitution in templates. Test fixtures replace only the exact identifier
placeholder through pgx.Identifier.Sanitize, inside an owned transaction and local database guard.
Never store credentials or apply grants at API/worker startup. Keep role fixture cleanup verified.
