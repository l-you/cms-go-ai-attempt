ALTER TABLE public.media_uploads DROP CONSTRAINT media_uploads_state;
ALTER TABLE public.media_uploads ADD CONSTRAINT media_uploads_state CHECK ((
    (upload_state = 1 AND verification_job_id IS NULL AND uploaded_at IS NULL)
    OR (upload_state IN (2, 3) AND verification_job_id IS NOT NULL AND uploaded_at IS NOT NULL
        AND uploaded_at >= created_at AND uploaded_at < expires_at)
) IS TRUE);

CREATE TABLE public.media_upload_completions (
    upload_id uuid PRIMARY KEY REFERENCES public.media_uploads(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    media_id uuid NOT NULL UNIQUE REFERENCES public.media(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    completed_at timestamptz NOT NULL CHECK (isfinite(completed_at))
);

CREATE TRIGGER media_upload_completions_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.media_upload_completions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE FUNCTION public.complete_media_verification(
    requested_job uuid, requested_owner uuid, requested_attempt integer,
    verified_digest bytea, verified_width integer, verified_height integer
) RETURNS uuid
LANGUAGE plpgsql VOLATILE STRICT SECURITY DEFINER SET search_path = pg_catalog AS $complete_media$
DECLARE
    expires_at timestamptz;
    accepted record;
    stored public.media_blobs%ROWTYPE;
    registered_media uuid;
    finished timestamptz;
BEGIN
    SELECT job.lease_expires_at INTO expires_at FROM public.jobs AS job
    WHERE job.id = requested_job AND job.job_kind = 11 AND job.job_state = 2
        AND job.lease_owner = requested_owner AND job.attempt_count = requested_attempt
    FOR UPDATE;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;

    PERFORM 1 FROM public.job_attempts AS attempt
    WHERE attempt.job_id = requested_job AND attempt.attempt_number = requested_attempt
        AND attempt.lease_owner = requested_owner AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL
        AND attempt.lease_expires_at = expires_at
    FOR UPDATE;
    IF NOT FOUND OR expires_at <= clock_timestamp() THEN
        RETURN NULL;
    END IF;

    SELECT upload.id, upload.actor_id, upload.original_filename,
        receipt.observed_length, receipt.observed_mime, receipt.observed_checksum
    INTO STRICT accepted
    FROM public.media_upload_finalizations AS receipt
    JOIN public.media_uploads AS upload ON upload.id = receipt.upload_id
    WHERE receipt.job_id = requested_job AND upload.verification_job_id = requested_job AND upload.upload_state = 2
    FOR UPDATE OF upload;

    IF octet_length(verified_digest) <> 32 OR verified_width NOT BETWEEN 1 AND 8192
        OR verified_height NOT BETWEEN 1 AND 8192
        OR verified_width::bigint * verified_height > 16777216
        OR (accepted.observed_checksum IS NOT NULL AND accepted.observed_checksum <> verified_digest) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid verified media metadata';
    END IF;

    INSERT INTO public.media_blobs (id, sha256_digest, byte_length, mime_type, width, height)
    VALUES (pg_catalog.uuidv7(), verified_digest, accepted.observed_length,
        accepted.observed_mime, verified_width, verified_height)
    ON CONFLICT (sha256_digest, byte_length) DO NOTHING;

    SELECT blob.* INTO STRICT stored FROM public.media_blobs AS blob
    WHERE blob.sha256_digest = verified_digest AND blob.byte_length = accepted.observed_length
    FOR SHARE;
    IF stored.mime_type <> accepted.observed_mime OR stored.width <> verified_width OR stored.height <> verified_height THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'verified blob metadata conflict';
    END IF;

    INSERT INTO public.media (id, blob_id, original_filename, created_by)
    VALUES (pg_catalog.uuidv7(), stored.id, accepted.original_filename, accepted.actor_id)
    RETURNING id INTO registered_media;

    -- Blob deduplication can wait for another transaction. Check time again before settlement.
    finished := clock_timestamp();
    IF expires_at <= finished THEN
        RAISE EXCEPTION USING ERRCODE = '40001', MESSAGE = 'media verification lease expired before completion';
    END IF;

    INSERT INTO public.media_upload_completions (upload_id, media_id, completed_at)
    VALUES (accepted.id, registered_media, finished);

    UPDATE public.media_uploads SET upload_state = 3 WHERE id = accepted.id;
    UPDATE public.job_attempts SET outcome = 3, finished_at = finished
    WHERE job_id = requested_job AND attempt_number = requested_attempt;
    UPDATE public.jobs SET job_state = 3, lease_owner = NULL, lease_expires_at = NULL,
        updated_at = finished, finished_at = finished
    WHERE id = requested_job;
    RETURN registered_media;
END;
$complete_media$;

REVOKE ALL ON FUNCTION public.complete_media_verification(uuid, uuid, integer, bytea, integer, integer) FROM PUBLIC;
COMMENT ON FUNCTION public.complete_media_verification(uuid, uuid, integer, bytea, integer, integer) IS
    'Registers verified bytes and settles a live media verification attempt in one transaction.';
