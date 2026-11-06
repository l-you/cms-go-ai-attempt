CREATE TABLE public.metadata_changes (
    id uuid PRIMARY KEY,
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    subject_kind smallint NOT NULL,
    action smallint NOT NULL,
    origin smallint NOT NULL,
    command_id uuid NOT NULL,
    restored_from_change_id uuid NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT metadata_changes_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT metadata_changes_command_uuid CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    CONSTRAINT metadata_changes_known_subject CHECK (subject_kind IN (1, 2, 3, 4)),
    CONSTRAINT metadata_changes_known_action CHECK (action IN (1, 2, 3, 4)),
    CONSTRAINT metadata_changes_known_origin CHECK (origin IN (1, 3)),
    CONSTRAINT metadata_changes_import_is_initial CHECK (origin <> 3 OR action = 1),
    CONSTRAINT metadata_changes_restore_shape CHECK ((action = 3) = (restored_from_change_id IS NOT NULL)),
    CONSTRAINT metadata_changes_finite_time CHECK (isfinite(created_at)),
    CONSTRAINT metadata_changes_subject_key UNIQUE (id, subject_kind),
    CONSTRAINT metadata_changes_command_once UNIQUE (actor_id, subject_kind, action, command_id),
    CONSTRAINT metadata_changes_restore_source_fk FOREIGN KEY (restored_from_change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

COMMENT ON TABLE public.metadata_changes IS
    'CMS editorial command history. Typed content snapshots own their fields and reference the change.';
COMMENT ON COLUMN public.metadata_changes.subject_kind IS 'Closed numeric subject: 1 AUTHOR, 2 TAG, 3 EXTERNAL_LINK, 4 MEDIA.';
COMMENT ON COLUMN public.metadata_changes.action IS 'Closed numeric action: 1 CREATE, 2 UPDATE, 3 RESTORE, 4 DELETE.';
COMMENT ON COLUMN public.metadata_changes.origin IS
    '1 HUMAN, 3 IMPORT. 2 AI is reserved until the referenced AI call schema exists.';
COMMENT ON COLUMN public.metadata_changes.restored_from_change_id IS
    'Prior accepted change of the same subject kind. Owning snapshots must also enforce exact entity and locale.';

CREATE FUNCTION public.reject_metadata_history_mutation() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'metadata history is append-only';
END;
$$;

CREATE TRIGGER metadata_changes_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.metadata_changes
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

-- The foreign key alone permits two new rows to reference each other in a single INSERT.
CREATE FUNCTION public.check_prior_metadata_restore_source() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.metadata_changes
        WHERE id = NEW.restored_from_change_id AND subject_kind = NEW.subject_kind
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23503', CONSTRAINT = 'metadata_changes_restore_source_fk',
            MESSAGE = 'metadata restore source must already exist';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER metadata_changes_prior_restore_source BEFORE INSERT ON public.metadata_changes
    FOR EACH ROW WHEN (NEW.restored_from_change_id IS NOT NULL)
    EXECUTE FUNCTION public.check_prior_metadata_restore_source();
