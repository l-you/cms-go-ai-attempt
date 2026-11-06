CREATE TABLE public.tags (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    identifier text COLLATE "C" NOT NULL UNIQUE CHECK (identifier ~ '^[A-Za-z0-9_]+$'),
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamptz NULL,
    CONSTRAINT tags_times CHECK (
        isfinite(created_at) AND isfinite(updated_at) AND updated_at >= created_at
        AND (deleted_at IS NULL OR (isfinite(deleted_at) AND deleted_at BETWEEN created_at AND updated_at))
    )
);

CREATE TABLE public.tag_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    tag_id uuid NOT NULL REFERENCES public.tags(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 2 CHECK (subject_kind = 2),
    identifier text COLLATE "C" NOT NULL CHECK (identifier ~ '^[A-Za-z0-9_]+$'),
    deleted_at timestamptz NULL CHECK (deleted_at IS NULL OR isfinite(deleted_at)),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT tag_revisions_scope_version UNIQUE (tag_id, row_version),
    CONSTRAINT tag_revisions_head_key UNIQUE (tag_id, row_version, id),
    CONSTRAINT tag_revisions_scope_change UNIQUE (tag_id, change_id),
    CONSTRAINT tag_revisions_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.tags ADD CONSTRAINT tags_current_revision_fk
    FOREIGN KEY (id, row_version, current_revision_id)
    REFERENCES public.tag_revisions(tag_id, row_version, id)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

-- The Unicode White_Space set matches Go strings.TrimSpace.
CREATE FUNCTION public.metadata_title_valid(value text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT SET search_path = pg_catalog AS $$
    SELECT btrim(value, U&'\0009\000A\000B\000C\000D\0020\0085\00A0\1680\2000\2001\2002\2003\2004\2005\2006\2007\2008\2009\200A\2028\2029\202F\205F\3000') <> '';
$$;

CREATE TABLE public.tag_translations (
    tag_id uuid NOT NULL REFERENCES public.tags(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    title text NOT NULL CHECK (public.metadata_title_valid(title)),
    origin smallint NOT NULL CHECK (origin IN (1, 3)),
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    PRIMARY KEY (tag_id, locale)
);

CREATE TABLE public.tag_translation_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    tag_id uuid NOT NULL,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 2 CHECK (subject_kind = 2),
    title text NOT NULL CHECK (public.metadata_title_valid(title)),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT tag_translation_revisions_scope_version UNIQUE (tag_id, locale, row_version),
    CONSTRAINT tag_translation_revisions_head_key UNIQUE (tag_id, locale, row_version, id),
    CONSTRAINT tag_translation_revisions_scope_change UNIQUE (tag_id, locale, change_id),
    CONSTRAINT tag_translation_revisions_scope_fk FOREIGN KEY (tag_id, locale)
        REFERENCES public.tag_translations(tag_id, locale) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT tag_translation_revisions_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.tag_translations ADD CONSTRAINT tag_translations_current_revision_fk
    FOREIGN KEY (tag_id, locale, row_version, current_revision_id)
    REFERENCES public.tag_translation_revisions(tag_id, locale, row_version, id)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

-- Existing author triggers retain the same function OID and rules.
ALTER FUNCTION public.check_author_head_version() RENAME TO check_metadata_head_version;

CREATE OR REPLACE FUNCTION public.check_metadata_head_version() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.row_version = 1 THEN
            RETURN NEW;
        END IF;
    ELSIF NEW.current_revision_id = OLD.current_revision_id THEN
        IF NEW.row_version = OLD.row_version THEN
            RETURN NEW;
        END IF;
    ELSIF NEW.row_version > OLD.row_version AND NEW.row_version - OLD.row_version = 1 THEN
        RETURN NEW;
    END IF;

    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid metadata revision version sequence';
END;
$$;

CREATE TRIGGER tags_version_sequence BEFORE INSERT OR UPDATE ON public.tags
    FOR EACH ROW EXECUTE FUNCTION public.check_metadata_head_version();
CREATE TRIGGER tag_translations_version_sequence BEFORE INSERT OR UPDATE ON public.tag_translations
    FOR EACH ROW EXECUTE FUNCTION public.check_metadata_head_version();

CREATE TRIGGER tag_revisions_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.tag_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();
CREATE TRIGGER tag_translation_revisions_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.tag_translation_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE FUNCTION public.check_tag_revision_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'tags' THEN
        IF EXISTS (
            SELECT 1 FROM public.tag_revisions AS revision
            WHERE revision.id = NEW.current_revision_id AND revision.tag_id = NEW.id
                AND revision.row_version = NEW.row_version AND revision.identifier = NEW.identifier
                AND revision.deleted_at IS NOT DISTINCT FROM NEW.deleted_at
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'tag head and revision disagree';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.metadata_changes AS change
        WHERE change.id = NEW.change_id AND change.restored_from_change_id IS NOT NULL
            AND NOT EXISTS (
                SELECT 1 FROM public.tag_revisions AS source
                WHERE source.tag_id = NEW.tag_id AND source.change_id = change.restored_from_change_id
                    AND source.identifier = NEW.identifier
                    AND (source.deleted_at IS NULL) = (NEW.deleted_at IS NULL)
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'restore source does not match tag scope and fields';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.tags AS head WHERE head.id = NEW.tag_id AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'tag revision was not applied';
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION public.check_tag_translation_revision_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'tag_translations' THEN
        IF EXISTS (
            SELECT 1 FROM public.tag_translation_revisions AS revision
            JOIN public.metadata_changes AS change ON change.id = revision.change_id
            WHERE revision.id = NEW.current_revision_id AND revision.tag_id = NEW.tag_id
                AND revision.locale = NEW.locale AND revision.row_version = NEW.row_version
                AND revision.title = NEW.title AND change.origin = NEW.origin
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'tag locale head and revision disagree';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.metadata_changes AS change
        WHERE change.id = NEW.change_id AND change.restored_from_change_id IS NOT NULL
            AND NOT EXISTS (
                SELECT 1 FROM public.tag_translation_revisions AS source
                WHERE source.tag_id = NEW.tag_id AND source.locale = NEW.locale
                    AND source.change_id = change.restored_from_change_id AND source.title = NEW.title
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'restore source does not match tag locale and title';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.tag_translations AS head
        WHERE head.tag_id = NEW.tag_id AND head.locale = NEW.locale AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'tag locale revision was not applied';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER tags_revision_matches_head AFTER INSERT OR UPDATE ON public.tags
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_tag_revision_head();
CREATE CONSTRAINT TRIGGER tag_revisions_match_head AFTER INSERT ON public.tag_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_tag_revision_head();
CREATE CONSTRAINT TRIGGER tag_translations_revision_matches_head AFTER INSERT OR UPDATE ON public.tag_translations
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_tag_translation_revision_head();
CREATE CONSTRAINT TRIGGER tag_translation_revisions_match_head AFTER INSERT ON public.tag_translation_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_tag_translation_revision_head();

COMMENT ON TABLE public.tags IS 'Stable tag identity and current shared metadata.';
COMMENT ON TABLE public.tag_translation_revisions IS 'Immutable tag title snapshots in the exact locale.';
