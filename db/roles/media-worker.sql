-- The private media role may only act on kind-11 jobs through the granted functions.
GRANT USAGE ON SCHEMA public, atlas_schema_revisions TO :"worker_role";
GRANT SELECT (version, applied, total, error)
    ON atlas_schema_revisions.atlas_schema_revisions TO :"worker_role";
GRANT EXECUTE ON FUNCTION public.claim_media_verification_job(integer),
    public.renew_media_verification_job(uuid, uuid, integer, integer),
    public.read_media_verification_work(uuid, uuid, integer),
    public.complete_media_verification(uuid, uuid, integer, bytea, integer, integer),
    public.fail_media_verification(uuid, uuid, integer) TO :"worker_role";
