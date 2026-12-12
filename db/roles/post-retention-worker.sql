-- Execute only the typed lease and batch actions for the private retention worker.
GRANT USAGE ON SCHEMA public, atlas_schema_revisions TO :"worker_role";
GRANT SELECT (version, applied, total, error)
    ON atlas_schema_revisions.atlas_schema_revisions TO :"worker_role";
GRANT EXECUTE ON FUNCTION public.claim_post_retention_job(integer),
    public.renew_post_retention_job(uuid, uuid, integer, integer),
    public.prune_claimed_post_autosaves(uuid, uuid, integer) TO :"worker_role";
