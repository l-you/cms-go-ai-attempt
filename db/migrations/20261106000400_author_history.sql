CREATE TABLE public.authors (
    id uuid PRIMARY KEY,
    slug text COLLATE "C" NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9_-]+$'),
    user_id uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    avatar_id uuid NULL REFERENCES public.media(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamptz NULL,
    CONSTRAINT authors_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT authors_times CHECK (
        isfinite(created_at) AND isfinite(updated_at) AND updated_at >= created_at
        AND (deleted_at IS NULL OR (isfinite(deleted_at) AND deleted_at BETWEEN created_at AND updated_at))
    )
);

CREATE TABLE public.author_revisions (
    id uuid PRIMARY KEY,
    author_id uuid NOT NULL REFERENCES public.authors(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 1 CHECK (subject_kind = 1),
    slug text COLLATE "C" NOT NULL CHECK (slug ~ '^[a-z0-9_-]+$'),
    user_id uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    avatar_id uuid NULL REFERENCES public.media(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    deleted_at timestamptz NULL CHECK (deleted_at IS NULL OR isfinite(deleted_at)),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT author_revisions_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT author_revisions_scope_version UNIQUE (author_id, row_version),
    CONSTRAINT author_revisions_head_key UNIQUE (author_id, row_version, id),
    CONSTRAINT author_revisions_scope_change UNIQUE (author_id, change_id),
    CONSTRAINT author_revisions_author_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.authors ADD CONSTRAINT authors_current_revision_fk
    FOREIGN KEY (id, row_version, current_revision_id)
    REFERENCES public.author_revisions(author_id, row_version, id)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

-- The Unicode White_Space set matches Go strings.TrimSpace.
CREATE FUNCTION public.author_name_valid(value text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT SET search_path = pg_catalog AS $$
    SELECT char_length(value) BETWEEN 1 AND 32 AND
        btrim(value, U&'\0009\000A\000B\000C\000D\0020\0085\00A0\1680\2000\2001\2002\2003\2004\2005\2006\2007\2008\2009\200A\2028\2029\202F\205F\3000') <> '';
$$;

CREATE TABLE public.author_translations (
    author_id uuid NOT NULL REFERENCES public.authors(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    name text NOT NULL CHECK (public.author_name_valid(name)),
    bio text NULL,
    origin smallint NOT NULL CHECK (origin IN (1, 3)),
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    PRIMARY KEY (author_id, locale)
);

CREATE TABLE public.author_translation_revisions (
    id uuid PRIMARY KEY,
    author_id uuid NOT NULL,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 1 CHECK (subject_kind = 1),
    name text NOT NULL CHECK (public.author_name_valid(name)),
    bio text NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT author_translation_revisions_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT author_translation_revisions_scope_version UNIQUE (author_id, locale, row_version),
    CONSTRAINT author_translation_revisions_head_key UNIQUE (author_id, locale, row_version, id),
    CONSTRAINT author_translation_revisions_scope_change UNIQUE (author_id, locale, change_id),
    CONSTRAINT author_translation_revisions_scope_fk FOREIGN KEY (author_id, locale)
        REFERENCES public.author_translations(author_id, locale) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT author_translation_revisions_author_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.author_translations ADD CONSTRAINT author_translations_current_revision_fk
    FOREIGN KEY (author_id, locale, row_version, current_revision_id)
    REFERENCES public.author_translation_revisions(author_id, locale, row_version, id)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION public.check_author_head_version() RETURNS trigger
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

    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid author revision version sequence';
END;
$$;

CREATE TRIGGER authors_version_sequence BEFORE INSERT OR UPDATE ON public.authors
    FOR EACH ROW EXECUTE FUNCTION public.check_author_head_version();
CREATE TRIGGER author_translations_version_sequence BEFORE INSERT OR UPDATE ON public.author_translations
    FOR EACH ROW EXECUTE FUNCTION public.check_author_head_version();

CREATE TRIGGER author_revisions_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.author_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();
CREATE TRIGGER author_translation_revisions_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.author_translation_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE FUNCTION public.check_author_revision_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'authors' THEN
        IF EXISTS (
            SELECT 1 FROM public.author_revisions AS revision
            WHERE revision.id = NEW.current_revision_id AND revision.author_id = NEW.id
                AND revision.row_version = NEW.row_version
                AND revision.slug = NEW.slug AND revision.user_id = NEW.user_id
                AND revision.avatar_id IS NOT DISTINCT FROM NEW.avatar_id
                AND revision.deleted_at IS NOT DISTINCT FROM NEW.deleted_at
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'author head and revision disagree';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.metadata_changes AS change
        WHERE change.id = NEW.change_id AND change.restored_from_change_id IS NOT NULL
            AND NOT EXISTS (
                SELECT 1 FROM public.author_revisions AS source
                WHERE source.author_id = NEW.author_id AND source.change_id = change.restored_from_change_id
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'restore source does not own author scope';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.authors AS head
        WHERE head.id = NEW.author_id AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'author revision was not applied';
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION public.check_author_translation_revision_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'author_translations' THEN
        IF EXISTS (
            SELECT 1 FROM public.author_translation_revisions AS revision
            JOIN public.metadata_changes AS change ON change.id = revision.change_id
            WHERE revision.id = NEW.current_revision_id AND revision.author_id = NEW.author_id
                AND revision.locale = NEW.locale AND revision.row_version = NEW.row_version
                AND revision.name = NEW.name AND revision.bio IS NOT DISTINCT FROM NEW.bio
                AND change.origin = NEW.origin
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'author locale head and revision disagree';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.metadata_changes AS change
        WHERE change.id = NEW.change_id AND change.restored_from_change_id IS NOT NULL
            AND NOT EXISTS (
                SELECT 1 FROM public.author_translation_revisions AS source
                WHERE source.author_id = NEW.author_id AND source.locale = NEW.locale
                    AND source.change_id = change.restored_from_change_id
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'restore source does not own author locale scope';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.author_translations AS head
        WHERE head.author_id = NEW.author_id AND head.locale = NEW.locale AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'author locale revision was not applied';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER authors_revision_matches_head AFTER INSERT OR UPDATE ON public.authors
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_author_revision_head();
CREATE CONSTRAINT TRIGGER author_revisions_match_head AFTER INSERT ON public.author_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_author_revision_head();
CREATE CONSTRAINT TRIGGER author_translations_revision_matches_head AFTER INSERT OR UPDATE ON public.author_translations
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_author_translation_revision_head();
CREATE CONSTRAINT TRIGGER author_translation_revisions_match_head AFTER INSERT ON public.author_translation_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_author_translation_revision_head();

CREATE INDEX authors_avatar_references ON public.authors (avatar_id) WHERE avatar_id IS NOT NULL;
CREATE INDEX author_revisions_avatar_references ON public.author_revisions (avatar_id) WHERE avatar_id IS NOT NULL;

COMMENT ON TABLE public.authors IS 'CMS current shared author profile. Multiple authors can reference the same CMS user.';
COMMENT ON TABLE public.author_revisions IS 'Immutable shared author snapshots, including retained avatar references.';
COMMENT ON TABLE public.author_translations IS 'CMS current name and optional biography for an exact author locale.';
COMMENT ON TABLE public.author_translation_revisions IS 'Immutable author text snapshots scoped by author and locale.';
