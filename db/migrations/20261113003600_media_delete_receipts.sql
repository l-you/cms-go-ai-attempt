CREATE TABLE public.media_delete_receipts (
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    media_id uuid NOT NULL UNIQUE REFERENCES public.media(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    deleted_at timestamptz,
    PRIMARY KEY (actor_id, command_id),
    CONSTRAINT media_delete_finite_time CHECK (deleted_at IS NULL OR isfinite(deleted_at))
);

COMMENT ON TABLE public.media_delete_receipts IS
    'Immutable accepted media retirement, original request and result; object cleanup is worker-owned.';

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14, 15, 16, 17, 18, 19)) = (target_post_id IS NOT NULL))
        AND ((operation_code IN (20, 21)) = (target_media_id IS NOT NULL))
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
            WHEN 13 THEN action_code = 25 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 14 THEN action_code = 26 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 15 THEN action_code = 27 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 16 THEN action_code = 28 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 17 THEN action_code = 29 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 18 THEN action_code = 30 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 19 THEN action_code = 31 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 20 THEN action_code IN (32, 33, 34) AND target_type = 7
                AND target_id IS NULL AND target_user_id IS NULL
            WHEN 21 THEN action_code = 35 AND target_type = 7
                AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

-- The previous audit constraint forbids operation 21.
CREATE UNIQUE INDEX audit_events_media_delete_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 21;

CREATE FUNCTION public.apply_media_delete_receipt() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $media_delete$
DECLARE
    retired_at timestamptz;
BEGIN
    PERFORM 1 FROM public.cms_users
    WHERE id=NEW.actor_id AND active AND user_role IN (1, 2) FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE='23514', CONSTRAINT='media_delete_active_actor',
            MESSAGE='media deletion requires an active editorial actor';
    END IF;

    UPDATE public.media SET deleted_at=greatest(updated_at, statement_timestamp()),
        updated_at=greatest(updated_at, statement_timestamp())
    WHERE id=NEW.media_id AND deleted_at IS NULL
    RETURNING deleted_at INTO retired_at;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE='23514', CONSTRAINT='media_delete_live_transition',
            MESSAGE='media deletion requires live media';
    END IF;

    UPDATE public.media_delete_receipts SET deleted_at=retired_at
    WHERE actor_id=NEW.actor_id AND command_id=NEW.command_id;

    INSERT INTO public.audit_events (id, actor_id, operation_code, action_code, target_type,
        target_media_id, command_id, request_id, metadata)
    VALUES (pg_catalog.uuidv7(), NEW.actor_id, 21, 35, 7,
        NEW.media_id, NEW.command_id, NEW.request_id, '{}'::jsonb);
    RETURN NULL;
END;
$media_delete$;

REVOKE ALL ON FUNCTION public.apply_media_delete_receipt() FROM PUBLIC;

CREATE TRIGGER media_delete_receipt_apply AFTER INSERT ON public.media_delete_receipts
    FOR EACH ROW EXECUTE FUNCTION public.apply_media_delete_receipt();

CREATE FUNCTION public.check_media_delete_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $media_delete_complete$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.media_delete_receipts AS receipt
        JOIN public.media AS medium ON medium.id=receipt.media_id AND medium.deleted_at=receipt.deleted_at
        JOIN public.audit_events AS audit ON audit.operation_code=21 AND audit.actor_id=receipt.actor_id
            AND audit.command_id=receipt.command_id AND audit.target_media_id=receipt.media_id
            AND audit.request_id=receipt.request_id
        WHERE receipt.actor_id=NEW.actor_id AND receipt.command_id=NEW.command_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE='23514', CONSTRAINT='media_delete_receipt_complete',
            MESSAGE='media deletion requires a matching state and audit';
    END IF;
    RETURN NULL;
END;
$media_delete_complete$;

CREATE CONSTRAINT TRIGGER media_delete_receipt_complete AFTER INSERT ON public.media_delete_receipts
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_media_delete_receipt();

CREATE TRIGGER media_delete_receipt_immutable BEFORE UPDATE ON public.media_delete_receipts
    FOR EACH ROW WHEN (OLD.deleted_at IS NOT NULL) EXECUTE FUNCTION public.reject_metadata_history_mutation();
CREATE TRIGGER media_delete_receipt_permanent BEFORE DELETE OR TRUNCATE ON public.media_delete_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE FUNCTION public.check_media_delete_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $media_delete_audit$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.media_delete_receipts AS receipt
        WHERE receipt.actor_id=NEW.actor_id AND receipt.command_id=NEW.command_id
            AND receipt.media_id=NEW.target_media_id AND receipt.request_id=NEW.request_id
            AND receipt.deleted_at IS NOT NULL
    ) THEN
        RAISE EXCEPTION USING ERRCODE='23514', CONSTRAINT='audit_events_media_delete_receipt',
            MESSAGE='media deletion audit requires an accepted receipt';
    END IF;
    RETURN NULL;
END;
$media_delete_audit$;

CREATE CONSTRAINT TRIGGER audit_events_media_delete_receipt AFTER INSERT ON public.audit_events
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code=21)
    EXECUTE FUNCTION public.check_media_delete_audit();

COMMENT ON COLUMN public.audit_events.target_media_id IS
    'Media target for operation 20 text actions 32/33/34 and operation 21 deletion action 35.';
