CREATE TABLE public.posts (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(updated_at) AND updated_at >= created_at),
    first_published_at timestamptz NULL CHECK (isfinite(first_published_at) AND first_published_at >= created_at),
    deleted_at timestamptz NULL CHECK (isfinite(deleted_at) AND deleted_at BETWEEN created_at AND updated_at)
);

CREATE TABLE public.post_changes (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    post_id uuid NOT NULL REFERENCES public.posts(id),
    actor_id uuid NOT NULL REFERENCES public.cms_users(id),
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    origin smallint NOT NULL CHECK (origin IN (1, 3)),
    save_kind smallint NOT NULL CHECK (save_kind IN (1, 2, 3, 4)),
    source_change_id uuid NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT post_changes_command_once UNIQUE (actor_id, command_id),
    CONSTRAINT post_changes_post_change_key UNIQUE (post_id, id),
    CONSTRAINT post_changes_restore_shape CHECK ((save_kind = 3) = (source_change_id IS NOT NULL)),
    CONSTRAINT post_changes_no_self_source CHECK (source_change_id <> id),
    CONSTRAINT post_changes_source_fk FOREIGN KEY (post_id, source_change_id)
        REFERENCES public.post_changes(post_id, id)
);

CREATE TABLE public.post_translations (
    post_id uuid NOT NULL REFERENCES public.posts(id),
    locale text NOT NULL REFERENCES public.locales(code),
    draft_sequence bigint NOT NULL CHECK (draft_sequence > 0),
    draft_revision_id uuid NOT NULL,
    published_revision_id uuid NULL,
    PRIMARY KEY (post_id, locale)
);

CREATE TABLE public.post_translation_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    post_id uuid NOT NULL,
    locale text NOT NULL,
    change_id uuid NOT NULL,
    sequence bigint NOT NULL CHECK (sequence > 0),
    title text NOT NULL CHECK (char_length(title) <= 100),
    content text NOT NULL CHECK (char_length(content) BETWEEN 2 AND 10000),
    post_kind smallint GENERATED ALWAYS AS (
        (CASE WHEN char_length(content) < 255 THEN 1 ELSE 2 END)::smallint
    ) STORED NOT NULL,
    slug text COLLATE "C" NOT NULL CHECK (slug <> ''),
    seo_title text NULL,
    seo_description text NULL,
    seo_media_id uuid NULL REFERENCES public.media(id),
    source_revision_id uuid NULL,
    source_sequence bigint NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT post_translation_revisions_long_title CHECK (
        post_kind = 1 OR btrim(title,
            U&'\0009\000A\000B\000C\000D\0020\0085\00A0\1680\2000\2001\2002\2003\2004\2005\2006\2007\2008\2009\200A\2028\2029\202F\205F\3000') <> ''
    ),
    CONSTRAINT post_translation_revisions_scope_id UNIQUE (post_id, locale, id),
    CONSTRAINT post_translation_revisions_scope_sequence UNIQUE (post_id, locale, sequence),
    CONSTRAINT post_translation_revisions_scope_head UNIQUE (post_id, locale, sequence, id),
    CONSTRAINT post_translation_revisions_scope_change UNIQUE (post_id, locale, change_id),
    CONSTRAINT post_translation_revisions_translation_fk FOREIGN KEY (post_id, locale)
        REFERENCES public.post_translations(post_id, locale) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT post_translation_revisions_change_fk FOREIGN KEY (post_id, change_id)
        REFERENCES public.post_changes(post_id, id),
    CONSTRAINT post_translation_revisions_source_shape CHECK (
        (source_revision_id IS NULL) = (source_sequence IS NULL) AND source_sequence < sequence
    ),
    CONSTRAINT post_translation_revisions_source_fk FOREIGN KEY (post_id, locale, source_sequence, source_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, sequence, id)
);

ALTER TABLE public.post_translations
    ADD CONSTRAINT post_translations_draft_fk FOREIGN KEY (post_id, locale, draft_sequence, draft_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, sequence, id)
        DEFERRABLE INITIALLY DEFERRED,
    ADD CONSTRAINT post_translations_published_fk FOREIGN KEY (post_id, locale, published_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, id)
        DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION public.check_post_translation_draft_sequence() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_sequence$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.draft_sequence = 1 THEN
            RETURN NEW;
        END IF;
    ELSIF (NEW.draft_sequence = OLD.draft_sequence AND NEW.draft_revision_id = OLD.draft_revision_id)
        OR NEW.draft_sequence - 1 = OLD.draft_sequence THEN
        RETURN NEW;
    END IF;

    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post translation draft sequence must advance by one';
END;
$post_sequence$;

CREATE TRIGGER post_translations_sequential_draft BEFORE INSERT OR UPDATE OF draft_sequence, draft_revision_id
    ON public.post_translations
    FOR EACH ROW EXECUTE FUNCTION public.check_post_translation_draft_sequence();

CREATE FUNCTION public.reject_post_snapshot_update() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post revisions are immutable';
END;
$$;

CREATE TRIGGER post_translation_revisions_immutable BEFORE UPDATE OR TRUNCATE
    ON public.post_translation_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE TRIGGER post_changes_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_changes
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

COMMENT ON COLUMN public.post_changes.origin IS '1 HUMAN, 3 IMPORT. AI requires the future call provenance schema.';
COMMENT ON COLUMN public.post_translation_revisions.post_kind IS 'Derived scalar count. 1 SHORT, 2 LONG.';
