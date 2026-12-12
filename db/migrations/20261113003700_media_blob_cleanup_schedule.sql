ALTER TABLE public.jobs
    DROP CONSTRAINT jobs_supported_kind,
    DROP CONSTRAINT jobs_typed_payload,
    DROP CONSTRAINT jobs_semantic_key,
    ADD CONSTRAINT jobs_supported_kind CHECK (job_kind IN (7, 9, 10, 11, 12)),
    ADD CONSTRAINT jobs_typed_payload CHECK ((
        CASE job_kind
            WHEN 7 THEN payload=jsonb_build_object('blobId', payload->>'blobId')
                AND (payload->>'blobId') COLLATE "C" ~
                    '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
            WHEN 11 THEN payload=jsonb_build_object('uploadId', payload->>'uploadId')
                AND (payload->>'uploadId') COLLATE "C" ~
                    '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
            WHEN 12 THEN public.valid_post_retention_payload(payload)
            ELSE public.valid_identity_job_payload(job_kind,payload) END
    ) IS TRUE),
    ADD CONSTRAINT jobs_semantic_key CHECK ((
        octet_length(semantic_key) BETWEEN 1 AND 254
        AND semantic_key=CASE job_kind
            WHEN 7 THEN payload->>'blobId'
            WHEN 9 THEN payload->>'email'
            WHEN 10 THEN payload->>'identityId'
            WHEN 11 THEN payload->>'uploadId'
            WHEN 12 THEN (payload->>'postId') || ':' || coalesce(payload->>'locale','shared') END
    ) IS TRUE);

CREATE FUNCTION public.schedule_media_blob_deletion() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $schedule_blob$
DECLARE
    queued_at timestamptz;
BEGIN
    PERFORM id FROM public.media_blobs WHERE id=NEW.blob_id FOR NO KEY UPDATE;
    IF EXISTS (SELECT 1 FROM public.media WHERE blob_id=NEW.blob_id AND deleted_at IS NULL) THEN
        RETURN NULL;
    END IF;

    queued_at:=clock_timestamp();
    INSERT INTO public.jobs (id,job_kind,semantic_key,payload,created_by,created_at,updated_at,next_run_at)
    VALUES (pg_catalog.uuidv7(),7,NEW.blob_id::text,jsonb_build_object('blobId',NEW.blob_id),
        NULL,queued_at,queued_at,queued_at+interval '24 hours')
    ON CONFLICT (job_kind,semantic_key) WHERE job_state IN (1,2) DO NOTHING;
    RETURN NULL;
END;
$schedule_blob$;
REVOKE ALL ON FUNCTION public.schedule_media_blob_deletion() FROM PUBLIC;

CREATE TRIGGER media_retirement_schedule_blob AFTER UPDATE OF deleted_at ON public.media
    FOR EACH ROW WHEN (OLD.deleted_at IS NULL AND NEW.deleted_at IS NOT NULL)
    EXECUTE FUNCTION public.schedule_media_blob_deletion();

CREATE FUNCTION public.protect_new_media_blob_reference() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $new_blob_reference$
BEGIN
    PERFORM id FROM public.media_blobs WHERE id=NEW.blob_id FOR NO KEY UPDATE;

    -- A future cleanup executor must retain this fence across its recoverable external operation.
    IF EXISTS (
        SELECT 1 FROM public.jobs WHERE job_kind=7 AND semantic_key=NEW.blob_id::text AND job_state=2
    ) THEN
        RAISE EXCEPTION USING ERRCODE='40001', CONSTRAINT='media_blob_cleanup_running',
            MESSAGE='blob cleanup is running; verification must be retried';
    END IF;

    UPDATE public.jobs SET job_state=5, finished_at=clock_timestamp(),updated_at=clock_timestamp()
    WHERE job_kind=7 AND semantic_key=NEW.blob_id::text AND job_state=1;
    RETURN NEW;
END;
$new_blob_reference$;
REVOKE ALL ON FUNCTION public.protect_new_media_blob_reference() FROM PUBLIC;

CREATE TRIGGER media_new_blob_reference BEFORE INSERT ON public.media
    FOR EACH ROW WHEN (NEW.deleted_at IS NULL) EXECUTE FUNCTION public.protect_new_media_blob_reference();

-- Keep completion's explicit blob lock in the same mode as scheduling and registration.
CREATE OR REPLACE FUNCTION public.complete_media_verification(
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
    FOR NO KEY UPDATE;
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

INSERT INTO public.jobs (id,job_kind,semantic_key,payload,next_run_at)
SELECT pg_catalog.uuidv7(),7,blob.id::text,jsonb_build_object('blobId',blob.id),
    clock_timestamp()+interval '24 hours'
FROM public.media_blobs AS blob
WHERE EXISTS (SELECT 1 FROM public.media WHERE blob_id=blob.id)
    AND NOT EXISTS (SELECT 1 FROM public.media WHERE blob_id=blob.id AND deleted_at IS NULL)
ON CONFLICT (job_kind,semantic_key) WHERE job_state IN (1,2) DO NOTHING;

COMMENT ON FUNCTION public.schedule_media_blob_deletion() IS
    'Durable kind-7 request after the last live reference, with a 24-hour recovery delay.';
