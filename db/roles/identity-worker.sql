-- Apply only to a fresh dedicated LOGIN role without administrative attributes or memberships.
-- Existing roles/credentials/database CONNECT policy are provisioned separately.
-- psql: --single-transaction --set=ON_ERROR_STOP=1 --set=worker_role=ROLE --file=...
GRANT USAGE ON SCHEMA public, atlas_schema_revisions TO :"worker_role";

GRANT SELECT ON public.jobs, public.job_attempts TO :"worker_role";
GRANT UPDATE (
    job_state, attempt_count, lease_owner, lease_expires_at, updated_at,
    finished_at, error_class, next_run_at
) ON public.jobs TO :"worker_role";
GRANT INSERT (
    job_id, attempt_number, lease_owner, started_at, lease_expires_at
) ON public.job_attempts TO :"worker_role";
GRANT UPDATE (
    lease_expires_at, dispatched_at, outcome, finished_at, error_class,
    retry_at, retry_delay_ms, retry_minimum_ms
) ON public.job_attempts TO :"worker_role";

-- SECURITY INVOKER mapping needs only the inserted columns and RETURNING id.
GRANT INSERT (id, ory_identity_id, email, user_role, active)
    ON public.cms_users TO :"worker_role";
GRANT SELECT (id) ON public.cms_users TO :"worker_role";
GRANT SELECT (version, applied, total, error)
    ON atlas_schema_revisions.atlas_schema_revisions TO :"worker_role";

GRANT EXECUTE ON FUNCTION
    public.apply_provision_identity_result(uuid, uuid, integer, uuid, text, smallint, uuid),
    public.fail_owned_job(uuid, uuid, smallint, integer, smallint),
    public.reschedule_owned_job(uuid, uuid, smallint, integer, integer, integer)
TO :"worker_role";
