-- Both local worker kinds use the same private claim and renewal implementation.
CREATE FUNCTION public.claim_private_local_job(requested_kind smallint, requested_milliseconds integer)
RETURNS TABLE (id uuid, job_kind smallint, attempt_count integer, lease_owner uuid,
    updated_at timestamptz, lease_expires_at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $claim_local$
WITH candidate AS MATERIALIZED (
    SELECT job.id, job.job_state, job.attempt_count, job.lease_owner
    FROM public.jobs AS job
    WHERE job.job_kind = requested_kind AND requested_kind IN (11, 12)
        AND requested_milliseconds BETWEEN 1 AND 60000
        AND (
            (job.job_state = 1 AND job.next_run_at <= clock_timestamp())
            OR (job.job_state = 2 AND job.lease_expires_at <= clock_timestamp()
                AND EXISTS (SELECT 1 FROM public.job_attempts AS attempt
                    WHERE attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count
                        AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL))
        )
    ORDER BY job.priority DESC, job.next_run_at, job.id
    LIMIT 1 FOR UPDATE OF job SKIP LOCKED
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS granted_at FROM candidate
), closed AS (
    UPDATE public.job_attempts AS attempt
    SET outcome = 4, error_class = 1, finished_at = instant.granted_at
    FROM candidate CROSS JOIN instant
    WHERE candidate.job_state = 2 AND attempt.job_id = candidate.id
        AND attempt.attempt_number = candidate.attempt_count AND attempt.lease_owner = candidate.lease_owner
        AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL
        AND attempt.lease_expires_at <= instant.granted_at
    RETURNING attempt.job_id
), exhausted AS (
    UPDATE public.jobs AS job
    SET job_state = 4, error_class = 1, finished_at = instant.granted_at,
        updated_at = instant.granted_at, lease_owner = NULL, lease_expires_at = NULL
    FROM candidate CROSS JOIN instant
    WHERE job.id = candidate.id AND candidate.job_state = 2 AND candidate.attempt_count >= 5
        AND EXISTS (SELECT 1 FROM closed WHERE closed.job_id = candidate.id)
    RETURNING job.id
), leased AS (
    UPDATE public.jobs AS job
    SET job_state = 2, attempt_count = job.attempt_count + 1,
        lease_owner = uuidv7(), updated_at = instant.granted_at,
        lease_expires_at = instant.granted_at + requested_milliseconds * interval '1 millisecond'
    FROM candidate CROSS JOIN instant
    WHERE job.id = candidate.id AND candidate.attempt_count < 5
        AND (candidate.job_state = 1 OR EXISTS (SELECT 1 FROM closed WHERE closed.job_id = candidate.id))
    RETURNING job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
), recorded AS (
    INSERT INTO public.job_attempts (job_id, attempt_number, lease_owner, started_at, lease_expires_at)
    SELECT id, attempt_count, lease_owner, updated_at, lease_expires_at FROM leased
    RETURNING job_id
)
SELECT leased.id, leased.job_kind, leased.attempt_count, leased.lease_owner,
    leased.updated_at, leased.lease_expires_at
FROM leased JOIN recorded ON recorded.job_id = leased.id;
$claim_local$;

CREATE FUNCTION public.renew_private_local_job(
    requested_kind smallint,
    requested_job uuid, requested_owner uuid, requested_attempt integer, requested_milliseconds integer
)
RETURNS TABLE (id uuid, job_kind smallint, attempt_count integer, lease_owner uuid,
    updated_at timestamptz, lease_expires_at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $renew_local$
WITH locked AS MATERIALIZED (
    SELECT job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
    FROM public.jobs AS job
    WHERE job.id = requested_job AND job.job_kind = requested_kind AND requested_kind IN (11, 12)
        AND job.job_state = 2 AND job.lease_owner = requested_owner
        AND job.attempt_count = requested_attempt
        AND requested_milliseconds BETWEEN 1 AND 60000
    FOR UPDATE OF job
), attempt_locked AS MATERIALIZED (
    SELECT attempt.job_id
    FROM public.job_attempts AS attempt JOIN locked
        ON attempt.job_id = locked.id AND attempt.attempt_number = locked.attempt_count
    WHERE attempt.lease_owner = locked.lease_owner AND attempt.outcome IS NULL
    FOR UPDATE OF attempt
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS checked_at FROM attempt_locked
), renewed AS (
    UPDATE public.jobs AS job
    SET updated_at = CASE
            WHEN instant.checked_at + requested_milliseconds * interval '1 millisecond'
                > locked.lease_expires_at THEN instant.checked_at ELSE locked.updated_at END,
        lease_expires_at = greatest(locked.lease_expires_at,
            instant.checked_at + requested_milliseconds * interval '1 millisecond')
    FROM locked CROSS JOIN instant
    WHERE job.id = locked.id AND locked.lease_expires_at > instant.checked_at
    RETURNING job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
), synchronized AS (
    UPDATE public.job_attempts AS attempt
    SET lease_expires_at = renewed.lease_expires_at
    FROM renewed
    WHERE attempt.job_id = renewed.id AND attempt.attempt_number = renewed.attempt_count
        AND attempt.lease_owner = renewed.lease_owner AND attempt.outcome IS NULL
    RETURNING attempt.job_id
)
SELECT renewed.id, renewed.job_kind, renewed.attempt_count, renewed.lease_owner,
    renewed.updated_at, renewed.lease_expires_at
FROM renewed JOIN synchronized ON synchronized.job_id = renewed.id;
$renew_local$;

REVOKE ALL ON FUNCTION public.claim_private_local_job(smallint, integer),
    public.renew_private_local_job(smallint, uuid, uuid, integer, integer) FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.claim_post_retention_job(requested_milliseconds integer)
RETURNS TABLE (id uuid, job_kind smallint, attempt_count integer, lease_owner uuid,
    updated_at timestamptz, lease_expires_at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $claim_retention$
SELECT * FROM public.claim_private_local_job(12::smallint, requested_milliseconds);
$claim_retention$;

CREATE OR REPLACE FUNCTION public.renew_post_retention_job(
    requested_job uuid, requested_owner uuid, requested_attempt integer, requested_milliseconds integer
)
RETURNS TABLE (id uuid, job_kind smallint, attempt_count integer, lease_owner uuid,
    updated_at timestamptz, lease_expires_at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $renew_retention$
SELECT * FROM public.renew_private_local_job(
    12::smallint, requested_job, requested_owner, requested_attempt, requested_milliseconds);
$renew_retention$;

CREATE FUNCTION public.claim_media_verification_job(requested_milliseconds integer)
RETURNS TABLE (id uuid, job_kind smallint, attempt_count integer, lease_owner uuid,
    updated_at timestamptz, lease_expires_at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $claim_media$
SELECT * FROM public.claim_private_local_job(11::smallint, requested_milliseconds);
$claim_media$;

CREATE FUNCTION public.renew_media_verification_job(
    requested_job uuid, requested_owner uuid, requested_attempt integer, requested_milliseconds integer
)
RETURNS TABLE (id uuid, job_kind smallint, attempt_count integer, lease_owner uuid,
    updated_at timestamptz, lease_expires_at timestamptz)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $renew_media$
SELECT * FROM public.renew_private_local_job(
    11::smallint, requested_job, requested_owner, requested_attempt, requested_milliseconds);
$renew_media$;

CREATE FUNCTION public.read_media_verification_work(
    requested_job uuid, requested_owner uuid, requested_attempt integer
)
RETURNS TABLE (upload_id uuid, observed_length bigint, observed_mime text,
    observed_checksum bytea, object_etag text, object_version text)
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog AS $read_media$
SELECT receipt.upload_id, receipt.observed_length, receipt.observed_mime,
    receipt.observed_checksum, receipt.object_etag, receipt.object_version
FROM public.jobs AS job
JOIN public.job_attempts AS attempt ON attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count
JOIN public.media_upload_finalizations AS receipt ON receipt.job_id = job.id
JOIN public.media_uploads AS upload ON upload.id = receipt.upload_id AND upload.verification_job_id = job.id
WHERE job.id = requested_job AND job.job_kind = 11 AND job.job_state = 2
    AND job.lease_owner = requested_owner AND job.attempt_count = requested_attempt
    AND attempt.lease_owner = requested_owner AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL
    AND attempt.lease_expires_at = job.lease_expires_at AND job.lease_expires_at > clock_timestamp()
    AND upload.upload_state = 2;
$read_media$;

CREATE FUNCTION public.fail_media_verification(requested_job uuid, requested_owner uuid, requested_attempt integer)
RETURNS boolean
LANGUAGE sql STRICT SECURITY DEFINER SET search_path = pg_catalog AS $fail_media$
SELECT public.fail_owned_job(requested_job, requested_owner, 11::smallint, requested_attempt, 2::smallint);
$fail_media$;

REVOKE ALL ON FUNCTION public.claim_media_verification_job(integer),
    public.renew_media_verification_job(uuid, uuid, integer, integer),
    public.read_media_verification_work(uuid, uuid, integer),
    public.fail_media_verification(uuid, uuid, integer) FROM PUBLIC;
