-- Apply only to a fresh dedicated LOGIN role without administrative attributes or memberships.
-- Credentials/database CONNECT policy belong to separately authorized operator provisioning.
-- psql: --single-transaction --set=ON_ERROR_STOP=1 --set=api_role=ROLE --file=...
GRANT USAGE ON SCHEMA public, atlas_schema_revisions TO :"api_role";

GRANT SELECT (code, enabled, is_default, display_name, display_order, search_config)
    ON public.locales TO :"api_role";
GRANT SELECT (id, ory_identity_id, email, user_role, active)
    ON public.cms_users TO :"api_role";
-- The API changes local authority through guarded owner-command transactions.
GRANT UPDATE (active, user_role, updated_at) ON public.cms_users TO :"api_role";

-- Invoker-security deferred integrity checks read the complete linked records.
GRANT SELECT ON public.jobs, public.idempotency_keys, public.audit_events TO :"api_role";
-- Deferred head/retention checks read count and terminal status, never private lease/provider data.
GRANT SELECT (job_id, attempt_number, finished_at, outcome) ON public.job_attempts TO :"api_role";
GRANT INSERT (id, job_kind, semantic_key, payload, created_by)
    ON public.jobs TO :"api_role";
GRANT INSERT (actor_id, operation_code, command_id, request_hash)
    ON public.idempotency_keys TO :"api_role";
GRANT UPDATE (command_state, result_job_id, result_user_id, completed_at)
    ON public.idempotency_keys TO :"api_role";
GRANT INSERT (
    id, actor_id, operation_code, action_code, target_type, target_id, target_user_id, command_id, request_id, metadata
) ON public.audit_events TO :"api_role";
GRANT SELECT (version, applied, total, error)
    ON atlas_schema_revisions.atlas_schema_revisions TO :"api_role";
