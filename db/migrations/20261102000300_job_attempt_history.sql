CREATE FUNCTION public.check_retained_job_attempts() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    target_id uuid;
    head_number integer;
BEGIN
    IF TG_TABLE_NAME = 'jobs' THEN
        target_id := NEW.id;
    ELSE
        target_id := NEW.job_id;
    END IF;
    SELECT attempt_count INTO head_number FROM public.jobs WHERE id = target_id;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM public.job_attempts
        WHERE job_id = target_id AND attempt_number < head_number
            AND (finished_at IS NULL OR outcome IS NULL)) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'replaced job attempt must be terminal';
    END IF;
    RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER jobs_retained_attempts AFTER INSERT OR UPDATE ON public.jobs
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_retained_job_attempts();
CREATE CONSTRAINT TRIGGER job_attempts_retained AFTER INSERT OR UPDATE ON public.job_attempts
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_retained_job_attempts();

COMMENT ON TABLE public.job_attempts IS
    'Retained claims; closed attempts immutable. Removing a whole job is an explicit administrative aggregate deletion.';
