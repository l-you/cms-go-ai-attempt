-- name: FindMediaUploadProgress :one
SELECT upload.id, upload.expires_at, upload.verification_job_id,
    upload.upload_state=3 AS finalized, upload.expires_at <= statement_timestamp() AS expired,
    coalesce(job.job_state,0)::smallint AS job_state, completion.media_id
FROM public.media_uploads AS upload
LEFT JOIN public.jobs AS job ON job.id=upload.verification_job_id
LEFT JOIN public.media_upload_completions AS completion ON completion.upload_id=upload.id
WHERE upload.id=sqlc.arg(upload_id)::uuid AND upload.actor_id=sqlc.arg(actor_id)::uuid;
