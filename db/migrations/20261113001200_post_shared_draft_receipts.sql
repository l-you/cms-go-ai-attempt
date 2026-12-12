CREATE TABLE public.post_shared_draft_receipts (
    actor_id uuid NOT NULL,
    command_id uuid NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    post_id uuid NOT NULL,
    change_id uuid NOT NULL,
    revision_id uuid NOT NULL,
    sequence bigint NOT NULL CHECK (sequence > 1),
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    PRIMARY KEY (actor_id, command_id),
    FOREIGN KEY (post_id, change_id) REFERENCES public.post_changes(post_id, id),
    FOREIGN KEY (post_id, sequence, revision_id) REFERENCES public.post_global_revisions(post_id, sequence, id)
        DEFERRABLE INITIALLY DEFERRED
);

-- Operation 14 cannot exist until the audit shape changes.
CREATE UNIQUE INDEX audit_events_post_shared_draft_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 14;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14)) = (target_post_id IS NOT NULL))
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
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_post_shared_draft_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $shared_draft_receipt$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_changes AS change
        JOIN public.posts AS post ON post.id = change.post_id
        JOIN public.post_global_revisions AS revision ON revision.id = NEW.revision_id
        WHERE change.id = NEW.change_id AND change.post_id = NEW.post_id
            AND change.actor_id = NEW.actor_id AND change.command_id = NEW.command_id
            AND change.origin = 1 AND change.save_kind = 2
            AND revision.change_id = change.id AND revision.author_count > 0
            AND post.draft_global_revision_id = revision.id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post shared draft receipt does not match its change';
    END IF;

    RETURN NULL;
END;
$shared_draft_receipt$;

CREATE CONSTRAINT TRIGGER post_shared_draft_receipt_provenance
    AFTER INSERT ON public.post_shared_draft_receipts DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_shared_draft_receipt();

CREATE TRIGGER post_shared_draft_receipts_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_shared_draft_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE FUNCTION public.record_post_shared_draft_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $shared_draft_audit$
BEGIN
    INSERT INTO public.audit_events (
        id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
    ) VALUES (
        pg_catalog.uuidv7(), NEW.actor_id, 14, 26, 6, NEW.post_id, NEW.command_id, NEW.request_id, '{}'::jsonb
    );

    RETURN NULL;
END;
$shared_draft_audit$;

CREATE TRIGGER post_shared_draft_receipts_audit AFTER INSERT ON public.post_shared_draft_receipts
    FOR EACH ROW EXECUTE FUNCTION public.record_post_shared_draft_audit();

CREATE FUNCTION public.check_post_shared_draft_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $shared_draft_audit_match$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_shared_draft_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.post_id = NEW.target_post_id AND receipt.request_id = NEW.request_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post shared draft audit does not match its receipt';
    END IF;

    RETURN NULL;
END;
$shared_draft_audit_match$;

CREATE CONSTRAINT TRIGGER audit_events_post_shared_draft_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 14) EXECUTE FUNCTION public.check_post_shared_draft_audit();
