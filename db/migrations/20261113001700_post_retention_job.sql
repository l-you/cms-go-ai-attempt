CREATE FUNCTION public.valid_post_retention_payload(body jsonb) RETURNS boolean
LANGUAGE plpgsql IMMUTABLE STRICT SET search_path = pg_catalog AS $retention_payload$
DECLARE
    post_id uuid;
BEGIN
    IF jsonb_typeof(body) <> 'object' OR NOT (body ?& ARRAY['postId', 'locale'])
        OR body - ARRAY['postId', 'locale'] <> '{}'::jsonb
        OR jsonb_typeof(body->'postId') <> 'string' THEN
        RETURN false;
    END IF;

    post_id := (body->>'postId')::uuid;
    RETURN (uuid_extract_version(post_id) = 7 AND post_id::text = body->>'postId'
        AND (body->'locale' = 'null'::jsonb OR body->>'locale' IN (
            'en-US', 'uk-UA', 'de-DE', 'hi-IN', 'ja-JP', 'ru-RU', 'fr-FR', 'es-ES'
        ))) IS TRUE;
EXCEPTION WHEN invalid_text_representation THEN
    RETURN false;
END;
$retention_payload$;

ALTER TABLE public.jobs
    DROP CONSTRAINT jobs_supported_kind,
    DROP CONSTRAINT jobs_typed_payload,
    DROP CONSTRAINT jobs_semantic_key,
    ADD CONSTRAINT jobs_supported_kind CHECK (job_kind IN (9, 10, 12)),
    ADD CONSTRAINT jobs_typed_payload CHECK ((
        CASE WHEN job_kind = 12 THEN public.valid_post_retention_payload(payload)
            ELSE public.valid_identity_job_payload(job_kind, payload) END
    ) IS TRUE),
    ADD CONSTRAINT jobs_semantic_key CHECK ((
        octet_length(semantic_key) BETWEEN 1 AND 254
        AND semantic_key = CASE job_kind WHEN 9 THEN payload->>'email' WHEN 10 THEN payload->>'identityId'
            WHEN 12 THEN (payload->>'postId') || ':' || coalesce(payload->>'locale', 'shared') END
    ) IS TRUE);

CREATE FUNCTION public.prune_claimed_post_autosaves(requested_job uuid, requested_owner uuid, requested_attempt integer)
RETURNS integer LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $claimed_retention$
DECLARE
    scope_body jsonb;
    target_post uuid;
    expires_at timestamptz;
    removed integer;
BEGIN
    SELECT job.payload INTO scope_body FROM public.jobs AS job
    WHERE job.id = requested_job AND job.job_kind = 12 AND job.job_state = 2
        AND job.lease_owner = requested_owner AND job.attempt_count = requested_attempt
        AND job.lease_expires_at > clock_timestamp();
    IF NOT FOUND THEN
        RETURN -1;
    END IF;

    target_post := (scope_body->>'postId')::uuid;

    -- Editorial writes and scheduling take the post lock before touching the queue.
    PERFORM id FROM public.posts WHERE id = target_post FOR UPDATE;

    SELECT job.lease_expires_at INTO expires_at FROM public.jobs AS job
    WHERE job.id = requested_job AND job.job_kind = 12 AND job.job_state = 2
        AND job.lease_owner = requested_owner AND job.attempt_count = requested_attempt
    FOR UPDATE;
    IF NOT FOUND THEN
        RETURN -1;
    END IF;

    PERFORM 1 FROM public.job_attempts AS attempt
    WHERE attempt.job_id = requested_job AND attempt.attempt_number = requested_attempt
        AND attempt.lease_owner = requested_owner AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL
    FOR UPDATE;
    IF NOT FOUND OR expires_at <= clock_timestamp() THEN
        RETURN -1;
    END IF;

    removed := public.prune_post_autosaves(target_post, scope_body->>'locale', 100);
    IF expires_at <= clock_timestamp() THEN
        RAISE EXCEPTION USING ERRCODE = '40001', MESSAGE = 'post retention lease expired before batch completion';
    END IF;
    RETURN removed;
END;
$claimed_retention$;

REVOKE ALL ON FUNCTION public.prune_claimed_post_autosaves(uuid, uuid, integer) FROM PUBLIC;
