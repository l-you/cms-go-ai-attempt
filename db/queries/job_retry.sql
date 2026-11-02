-- name: ScheduleJobRetry :one
SELECT public.reschedule_owned_job(
    sqlc.arg(job_id)::uuid, sqlc.arg(owner_id)::uuid, sqlc.arg(kind)::smallint,
    sqlc.arg(attempt_number)::integer, sqlc.arg(delay_ms)::integer, sqlc.arg(minimum_ms)::integer
)::boolean AS rescheduled;
