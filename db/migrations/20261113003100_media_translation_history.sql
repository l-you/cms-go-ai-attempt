CREATE FUNCTION public.media_alt_text_valid(value text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT SET search_path = pg_catalog AS $alt$
SELECT octet_length(value) <= 1024 AND btrim(value,
    U&'\0009\000A\000B\000C\000D\0020\0085\00A0\1680\2000\2001\2002\2003\2004\2005\2006\2007\2008\2009\200A\2028\2029\202F\205F\3000'
) <> '';
$alt$;

CREATE TABLE public.media_translations (
    media_id uuid NOT NULL REFERENCES public.media(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    alt_text text NOT NULL CHECK (public.media_alt_text_valid(alt_text)),
    description text CHECK (octet_length(description) <= 16384),
    caption text CHECK (octet_length(caption) <= 4096),
    origin smallint NOT NULL CHECK (origin IN (1, 3)),
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    PRIMARY KEY (media_id, locale)
);

CREATE TABLE public.media_translation_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    media_id uuid NOT NULL,
    locale text NOT NULL,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 4 CHECK (subject_kind = 4),
    alt_text text NOT NULL CHECK (public.media_alt_text_valid(alt_text)),
    description text CHECK (octet_length(description) <= 16384),
    caption text CHECK (octet_length(caption) <= 4096),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT media_translation_revisions_scope_version UNIQUE (media_id, locale, row_version),
    CONSTRAINT media_translation_revisions_head_key UNIQUE (media_id, locale, row_version, id),
    CONSTRAINT media_translation_revisions_scope_change UNIQUE (media_id, locale, change_id),
    CONSTRAINT media_translation_revisions_scope_fk FOREIGN KEY (media_id, locale)
        REFERENCES public.media_translations(media_id, locale) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT media_translation_revisions_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.media_translations ADD CONSTRAINT media_translations_current_revision_fk
    FOREIGN KEY (media_id, locale, row_version, current_revision_id)
    REFERENCES public.media_translation_revisions(media_id, locale, row_version, id)
    DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION public.check_media_translation_version() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $version$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.row_version = 1 THEN
            RETURN NEW;
        END IF;
    ELSIF NEW.media_id = OLD.media_id AND NEW.locale = OLD.locale THEN
        IF NEW.current_revision_id = OLD.current_revision_id AND NEW.row_version = OLD.row_version THEN
            RETURN NEW;
        END IF;
        IF NEW.current_revision_id <> OLD.current_revision_id AND NEW.row_version > OLD.row_version
            AND NEW.row_version - OLD.row_version = 1 THEN
            RETURN NEW;
        END IF;
    END IF;

    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid media translation revision sequence';
END;
$version$;

CREATE FUNCTION public.check_media_translation_history() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $history$
DECLARE
    recorded_action smallint;
    source_change uuid;
BEGIN
    IF TG_TABLE_NAME = 'media_translations' THEN
        IF EXISTS (
            SELECT 1 FROM public.media_translation_revisions AS revision
            JOIN public.metadata_changes AS change ON change.id = revision.change_id
            WHERE revision.id = NEW.current_revision_id AND revision.media_id = NEW.media_id
                AND revision.locale = NEW.locale AND revision.row_version = NEW.row_version
                AND revision.alt_text = NEW.alt_text
                AND revision.description IS NOT DISTINCT FROM NEW.description
                AND revision.caption IS NOT DISTINCT FROM NEW.caption
                AND change.origin = NEW.origin
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'media locale head and revision disagree';
    END IF;

    SELECT change.action, change.restored_from_change_id INTO STRICT recorded_action, source_change
    FROM public.metadata_changes AS change WHERE change.id = NEW.change_id;

    IF recorded_action NOT IN (1, 2, 3) OR (recorded_action = 1 AND NEW.row_version <> 1) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid media text action';
    END IF;

    IF source_change IS NOT NULL AND NOT EXISTS (
        SELECT 1 FROM public.media_translation_revisions AS source
        WHERE source.media_id = NEW.media_id AND source.locale = NEW.locale
            AND source.change_id = source_change AND source.row_version < NEW.row_version
            AND source.alt_text = NEW.alt_text
            AND source.description IS NOT DISTINCT FROM NEW.description
            AND source.caption IS NOT DISTINCT FROM NEW.caption
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'media restore requires exact source scope and text';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.media_translations AS head
        WHERE head.media_id = NEW.media_id AND head.locale = NEW.locale AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'media locale revision was not applied';
    END IF;

    RETURN NULL;
END;
$history$;

CREATE TRIGGER media_translations_version_sequence BEFORE INSERT OR UPDATE ON public.media_translations
    FOR EACH ROW EXECUTE FUNCTION public.check_media_translation_version();
CREATE TRIGGER media_translation_revisions_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.media_translation_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE CONSTRAINT TRIGGER media_translation_head_matches AFTER INSERT OR UPDATE ON public.media_translations
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_media_translation_history();
CREATE CONSTRAINT TRIGGER media_translation_revision_applied AFTER INSERT ON public.media_translation_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_media_translation_history();

COMMENT ON TABLE public.media_translations IS 'Current editable media text in one exact locale.';
COMMENT ON TABLE public.media_translation_revisions IS 'Append-only media text snapshots without object bytes.';
