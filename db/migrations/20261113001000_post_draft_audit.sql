-- Operation 12 is forbidden by the old constraint while the partial index is built.
CREATE UNIQUE INDEX audit_events_post_draft_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 12;

ALTER TABLE public.audit_events
    ADD COLUMN target_post_id uuid REFERENCES public.posts(id),
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code = 12) = (target_post_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN action_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN action_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN action_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN action_code = 4 AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 5 THEN action_code IN (5, 6, 7) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 6 THEN action_code IN (8, 9, 10) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 7 THEN action_code = 11 AND target_type = 4 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 8 THEN action_code IN (12, 13, 14, 15, 16, 17) AND target_type = 4
                AND target_id IS NULL AND target_user_id IS NULL
            WHEN 9 THEN action_code = 18 AND target_type = 5 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 10 THEN action_code = 19 AND target_type = 5 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 11 THEN action_code IN (20, 21, 22, 23) AND target_type = 5
                AND target_id IS NULL AND target_user_id IS NULL
            WHEN 12 THEN action_code = 24 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.record_post_draft_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $audit$
BEGIN
    INSERT INTO public.audit_events (
        id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
    ) VALUES (
        pg_catalog.uuidv7(), NEW.actor_id, 12, 24, 6, NEW.post_id, NEW.command_id, NEW.request_id, '{}'::jsonb
    );

    RETURN NULL;
END;
$audit$;

CREATE TRIGGER post_draft_receipts_audit AFTER INSERT ON public.post_draft_receipts
    FOR EACH ROW EXECUTE FUNCTION public.record_post_draft_audit();

CREATE FUNCTION public.check_post_draft_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $audit_match$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_draft_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.post_id = NEW.target_post_id AND receipt.request_id = NEW.request_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post draft audit does not match its receipt';
    END IF;

    RETURN NULL;
END;
$audit_match$;

CREATE CONSTRAINT TRIGGER audit_events_post_draft_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 12) EXECUTE FUNCTION public.check_post_draft_audit();

COMMENT ON COLUMN public.audit_events.target_post_id IS
    'Post targeted by operation 12 SAVE_POST_DRAFT, action 24 POST_DRAFT_SAVED, target type 6 POST.';
