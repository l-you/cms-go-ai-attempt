CREATE TABLE public.post_delete_receipts (
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    post_id uuid NOT NULL UNIQUE REFERENCES public.posts(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    deleted_at timestamptz NOT NULL CHECK (isfinite(deleted_at)),
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    PRIMARY KEY (actor_id, command_id)
);

COMMENT ON TABLE public.post_delete_receipts IS 'Immutable outcomes of accepted whole-post deletion commands.';

CREATE FUNCTION public.apply_post_delete_receipt() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $post_delete$
BEGIN
    PERFORM 1 FROM public.cms_users WHERE id = NEW.actor_id AND active AND user_role IN (1, 2) FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_delete_active_actor',
            MESSAGE = 'post delete requires an active editorial actor';
    END IF;

    UPDATE public.posts
    SET deleted_at = NEW.deleted_at, updated_at = NEW.deleted_at, published_global_revision_id = NULL
    WHERE id = NEW.post_id AND deleted_at IS NULL
        AND NEW.deleted_at = greatest(updated_at, statement_timestamp());
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_delete_live_transition',
            MESSAGE = 'post deletion must advance a live post';
    END IF;

    UPDATE public.post_translations SET published_revision_id = NULL
    WHERE post_id = NEW.post_id AND published_revision_id IS NOT NULL;
    DELETE FROM public.post_slugs WHERE post_id = NEW.post_id;
    DELETE FROM public.search_documents WHERE subject_kind = 1 AND subject_id = NEW.post_id;

    INSERT INTO public.audit_events (
        id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
    ) VALUES (
        pg_catalog.uuidv7(), NEW.actor_id, 19, 31, 6, NEW.post_id, NEW.command_id, NEW.request_id, '{}'::jsonb
    );

    RETURN NULL;
END;
$post_delete$;
REVOKE ALL ON FUNCTION public.apply_post_delete_receipt() FROM PUBLIC;

CREATE TRIGGER post_delete_receipt_apply AFTER INSERT ON public.post_delete_receipts
    FOR EACH ROW EXECUTE FUNCTION public.apply_post_delete_receipt();

CREATE FUNCTION public.check_post_delete_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_delete_check$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.posts AS post
        WHERE post.id = NEW.post_id AND post.deleted_at = NEW.deleted_at
            AND post.published_global_revision_id IS NULL
    ) OR EXISTS (SELECT 1 FROM public.post_translations WHERE post_id = NEW.post_id AND published_revision_id IS NOT NULL)
      OR EXISTS (SELECT 1 FROM public.post_slugs WHERE post_id = NEW.post_id)
      OR EXISTS (SELECT 1 FROM public.search_documents WHERE subject_kind = 1 AND subject_id = NEW.post_id)
    THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_delete_receipt_provenance',
            MESSAGE = 'post deletion has remaining public state';
    END IF;
    RETURN NULL;
END;
$post_delete_check$;

CREATE CONSTRAINT TRIGGER post_delete_receipt_provenance
    AFTER INSERT ON public.post_delete_receipts DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_delete_receipt();

CREATE TRIGGER post_delete_receipt_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_delete_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE UNIQUE INDEX audit_events_post_delete_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 19;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14, 15, 16, 17, 18, 19)) = (target_post_id IS NOT NULL))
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
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_post_delete_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_delete_audit_match$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_delete_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.post_id = NEW.target_post_id AND receipt.request_id = NEW.request_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'audit_events_post_delete_receipt',
            MESSAGE = 'post deletion audit does not match its receipt';
    END IF;

    RETURN NULL;
END;
$post_delete_audit_match$;

CREATE CONSTRAINT TRIGGER audit_events_post_delete_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 19) EXECUTE FUNCTION public.check_post_delete_audit();
