ALTER TABLE public.jobs
    DROP CONSTRAINT jobs_supported_kind,
    DROP CONSTRAINT jobs_typed_payload,
    DROP CONSTRAINT jobs_semantic_key,
    ADD CONSTRAINT jobs_supported_kind CHECK (job_kind IN (9, 10, 11, 12)),
    ADD CONSTRAINT jobs_typed_payload CHECK ((
        CASE job_kind
            WHEN 11 THEN payload = jsonb_build_object('uploadId', payload->>'uploadId')
                AND (payload->>'uploadId') COLLATE "C" ~
                    '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
            WHEN 12 THEN public.valid_post_retention_payload(payload)
            ELSE public.valid_identity_job_payload(job_kind, payload) END
    ) IS TRUE),
    ADD CONSTRAINT jobs_semantic_key CHECK ((
        octet_length(semantic_key) BETWEEN 1 AND 254
        AND semantic_key = CASE job_kind
            WHEN 9 THEN payload->>'email' WHEN 10 THEN payload->>'identityId'
            WHEN 11 THEN payload->>'uploadId'
            WHEN 12 THEN (payload->>'postId') || ':' || coalesce(payload->>'locale', 'shared') END
    ) IS TRUE);

ALTER TABLE public.media_uploads
    DROP CONSTRAINT media_uploads_state,
    ADD COLUMN uploaded_at timestamptz,
    ADD COLUMN verification_job_id uuid UNIQUE REFERENCES public.jobs(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT media_uploads_scope_identity UNIQUE (id, actor_id, command_id),
    ADD CONSTRAINT media_uploads_state CHECK ((
        (upload_state = 1 AND verification_job_id IS NULL AND uploaded_at IS NULL)
        OR (upload_state = 2 AND verification_job_id IS NOT NULL AND uploaded_at IS NOT NULL
            AND uploaded_at >= created_at AND uploaded_at < expires_at)
    ) IS TRUE);

CREATE TABLE public.media_upload_finalizations (
    upload_id uuid PRIMARY KEY,
    actor_id uuid NOT NULL,
    command_id uuid NOT NULL,
    job_id uuid NOT NULL UNIQUE REFERENCES public.jobs(id) DEFERRABLE INITIALLY DEFERRED,
    observed_length bigint NOT NULL CHECK (observed_length BETWEEN 1 AND 20971520),
    observed_mime text NOT NULL CHECK (octet_length(observed_mime) BETWEEN 1 AND 127),
    observed_checksum bytea CHECK (octet_length(observed_checksum) = 32),
    object_etag text NOT NULL CHECK (octet_length(object_etag) <= 256 AND object_etag COLLATE "C" ~ '^"[!#-~]+"$'),
    object_version text CHECK (octet_length(object_version) <= 1024 AND object_version COLLATE "C" ~ '^[!-~]+$'),
    CONSTRAINT media_upload_finalization_scope FOREIGN KEY (upload_id, actor_id, command_id)
        REFERENCES public.media_uploads(id, actor_id, command_id) ON DELETE RESTRICT ON UPDATE RESTRICT
);

COMMENT ON TABLE public.media_upload_finalizations IS
    'One immutable storage observation and verification job acceptance per upload.';

CREATE FUNCTION public.apply_media_upload_finalization() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $media_finalize$
DECLARE
    declaration public.media_uploads%ROWTYPE;
    accepted_at timestamptz;
BEGIN
    PERFORM 1 FROM public.cms_users WHERE id = NEW.actor_id AND active AND user_role IN (1, 2) FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_upload_finalize_active_actor',
            MESSAGE = 'upload finalization requires an active editor';
    END IF;

    SELECT * INTO declaration FROM public.media_uploads
    WHERE id = NEW.upload_id AND actor_id = NEW.actor_id AND command_id = NEW.command_id
    FOR UPDATE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23503', CONSTRAINT = 'media_upload_finalization_scope',
            MESSAGE = 'upload declaration unavailable';
    END IF;

    accepted_at := clock_timestamp();
    IF declaration.upload_state <> 1 OR accepted_at >= declaration.expires_at THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_upload_finalize_state',
            MESSAGE = 'upload declaration cannot be finalized';
    END IF;
    IF NEW.observed_length <> declaration.byte_length OR NEW.observed_mime <> declaration.declared_mime
        OR (declaration.checksum_sha256 IS NOT NULL
            AND NEW.observed_checksum IS DISTINCT FROM declaration.checksum_sha256) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_upload_finalize_mismatch',
            MESSAGE = 'observed object does not match the upload declaration';
    END IF;

    INSERT INTO public.jobs (id, job_kind, semantic_key, payload, created_by)
    VALUES (NEW.job_id, 11, NEW.upload_id::text, jsonb_build_object('uploadId', NEW.upload_id), NEW.actor_id);

    UPDATE public.media_uploads
    SET upload_state = 2, verification_job_id = NEW.job_id, uploaded_at = accepted_at
    WHERE id = NEW.upload_id;

    RETURN NULL;
END;
$media_finalize$;
REVOKE ALL ON FUNCTION public.apply_media_upload_finalization() FROM PUBLIC;

CREATE TRIGGER media_upload_finalization_apply AFTER INSERT ON public.media_upload_finalizations
    FOR EACH ROW EXECUTE FUNCTION public.apply_media_upload_finalization();

CREATE TRIGGER media_upload_finalizations_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.media_upload_finalizations
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE FUNCTION public.check_media_verification_job() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $media_verify_job$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.media_upload_finalizations AS receipt
        JOIN public.media_uploads AS upload ON upload.id = receipt.upload_id
        WHERE receipt.job_id = NEW.id AND upload.verification_job_id = NEW.id
            AND NEW.payload->>'uploadId' = receipt.upload_id::text AND NEW.created_by = receipt.actor_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_verification_job_provenance',
            MESSAGE = 'verification job requires an accepted upload';
    END IF;
    RETURN NULL;
END;
$media_verify_job$;
REVOKE ALL ON FUNCTION public.check_media_verification_job() FROM PUBLIC;

CREATE CONSTRAINT TRIGGER jobs_media_verification_provenance AFTER INSERT ON public.jobs
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.job_kind = 11)
    EXECUTE FUNCTION public.check_media_verification_job();
