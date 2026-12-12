CREATE FUNCTION public.schedule_post_revision_retention() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $schedule_retention$
DECLARE
    target_locale text;
BEGIN
    IF TG_TABLE_NAME = 'post_translation_revisions' THEN
        target_locale := NEW.locale;
    END IF;

    -- Match the lock order used by prune_claimed_post_autosaves.
    PERFORM id FROM public.posts WHERE id = NEW.post_id FOR UPDATE;

    INSERT INTO public.jobs (id, job_kind, semantic_key, payload)
    VALUES (
        uuidv7(), 12, NEW.post_id::text || ':' || coalesce(target_locale, 'shared'),
        jsonb_build_object('postId', NEW.post_id, 'locale', target_locale)
    )
    ON CONFLICT (job_kind, semantic_key) WHERE job_state IN (1, 2) DO NOTHING;
    RETURN NULL;
END;
$schedule_retention$;

REVOKE ALL ON FUNCTION public.schedule_post_revision_retention() FROM PUBLIC;

CREATE TRIGGER post_global_revisions_schedule_retention AFTER INSERT ON public.post_global_revisions
    FOR EACH ROW WHEN (NEW.sequence > 50) EXECUTE FUNCTION public.schedule_post_revision_retention();

CREATE TRIGGER post_translation_revisions_schedule_retention AFTER INSERT ON public.post_translation_revisions
    FOR EACH ROW WHEN (NEW.sequence > 50) EXECUTE FUNCTION public.schedule_post_revision_retention();

INSERT INTO public.jobs (id, job_kind, semantic_key, payload)
SELECT uuidv7(), 12, scope.post_id::text || ':' || coalesce(scope.locale, 'shared'),
    jsonb_build_object('postId', scope.post_id, 'locale', scope.locale)
FROM (
    SELECT post.id AS post_id, NULL::text AS locale FROM public.posts AS post WHERE post.draft_global_sequence > 50
    UNION ALL
    SELECT head.post_id, head.locale FROM public.post_translations AS head WHERE head.draft_sequence > 50
) AS scope
ON CONFLICT (job_kind, semantic_key) WHERE job_state IN (1, 2) DO NOTHING;

CREATE OR REPLACE FUNCTION public.prune_claimed_post_autosaves(requested_job uuid, requested_owner uuid, requested_attempt integer)
RETURNS integer LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $claimed_retention$
DECLARE
    scope_body jsonb;
    target_post uuid;
    expires_at timestamptz;
    removed integer;
    checked_at timestamptz;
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
    checked_at := clock_timestamp();
    IF expires_at <= checked_at THEN
        RAISE EXCEPTION USING ERRCODE = '40001', MESSAGE = 'post retention lease expired before batch completion';
    END IF;
    -- A deletion can release a source reference, so settle only after an empty batch.
    IF removed = 0 THEN
        UPDATE public.jobs
        SET job_state = 3, lease_owner = NULL, lease_expires_at = NULL,
            updated_at = checked_at, finished_at = checked_at
        WHERE id = requested_job;

        UPDATE public.job_attempts
        SET outcome = 3, finished_at = checked_at
        WHERE job_id = requested_job AND attempt_number = requested_attempt;
    END IF;
    RETURN removed;
END;
$claimed_retention$;
