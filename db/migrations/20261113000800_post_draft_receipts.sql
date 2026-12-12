CREATE TABLE public.post_draft_receipts (
    actor_id uuid NOT NULL,
    command_id uuid NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    post_id uuid NOT NULL,
    locale text NOT NULL,
    change_id uuid NOT NULL,
    revision_id uuid NOT NULL CHECK ((uuid_extract_version(revision_id) = 7) IS TRUE),
    sequence bigint NOT NULL CHECK (sequence > 0),
    PRIMARY KEY (actor_id, command_id),
    FOREIGN KEY (post_id, locale) REFERENCES public.post_translations(post_id, locale),
    FOREIGN KEY (post_id, change_id) REFERENCES public.post_changes(post_id, id)
);

CREATE FUNCTION public.check_post_draft_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $receipt$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_changes AS change
        JOIN public.post_translation_revisions AS revision
            ON revision.change_id = change.id AND revision.post_id = change.post_id
        WHERE change.id = NEW.change_id AND change.post_id = NEW.post_id
            AND change.actor_id = NEW.actor_id AND change.command_id = NEW.command_id
            AND change.origin = 1 AND change.save_kind IN (1, 2)
            AND revision.id = NEW.revision_id AND revision.locale = NEW.locale
            AND revision.sequence = NEW.sequence
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post draft receipt does not match its change';
    END IF;

    RETURN NULL;
END;
$receipt$;

CREATE CONSTRAINT TRIGGER post_draft_receipt_provenance
    AFTER INSERT ON public.post_draft_receipts DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_draft_receipt();

CREATE TRIGGER post_draft_receipts_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_draft_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

COMMENT ON COLUMN public.post_draft_receipts.revision_id IS
    'Validated at acceptance. Kept without a revision foreign key so pruning cannot erase retry results.';
