CREATE TABLE public.external_link_translations (
    external_link_id uuid NOT NULL REFERENCES public.external_links(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    title text NOT NULL CHECK (public.metadata_title_valid(title)),
    origin smallint NOT NULL CHECK (origin IN (1, 3)),
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    PRIMARY KEY (external_link_id, locale)
);

CREATE TABLE public.external_link_translation_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    external_link_id uuid NOT NULL,
    locale text NOT NULL REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 3 CHECK (subject_kind = 3),
    title text NOT NULL CHECK (public.metadata_title_valid(title)),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT external_link_translation_revisions_scope_version UNIQUE (external_link_id, locale, row_version),
    CONSTRAINT external_link_translation_revisions_head_key UNIQUE (external_link_id, locale, row_version, id),
    CONSTRAINT external_link_translation_revisions_scope_change UNIQUE (external_link_id, locale, change_id),
    CONSTRAINT external_link_translation_revisions_scope_fk FOREIGN KEY (external_link_id, locale)
        REFERENCES public.external_link_translations(external_link_id, locale) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT external_link_translation_revisions_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.external_link_translations ADD CONSTRAINT external_link_translations_current_revision_fk
    FOREIGN KEY (external_link_id, locale, row_version, current_revision_id)
    REFERENCES public.external_link_translation_revisions(external_link_id, locale, row_version, id)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

CREATE TRIGGER external_link_translations_version_sequence BEFORE INSERT OR UPDATE ON public.external_link_translations
    FOR EACH ROW EXECUTE FUNCTION public.check_metadata_head_version();
CREATE TRIGGER external_link_translation_revisions_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.external_link_translation_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE FUNCTION public.check_external_link_translation_revision_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'external_link_translations' THEN
        IF EXISTS (
            SELECT 1 FROM public.external_link_translation_revisions AS revision
            JOIN public.metadata_changes AS change ON change.id = revision.change_id
            WHERE revision.id = NEW.current_revision_id AND revision.external_link_id = NEW.external_link_id
                AND revision.locale = NEW.locale AND revision.row_version = NEW.row_version
                AND revision.title = NEW.title AND change.origin = NEW.origin
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'external_link locale head and revision disagree';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.metadata_changes AS change
        WHERE change.id = NEW.change_id AND change.restored_from_change_id IS NOT NULL
            AND NOT EXISTS (
                SELECT 1 FROM public.external_link_translation_revisions AS source
                WHERE source.external_link_id = NEW.external_link_id AND source.locale = NEW.locale
                    AND source.change_id = change.restored_from_change_id AND source.row_version < NEW.row_version
                    AND source.title = NEW.title
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'restore source does not match external_link locale and title';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.external_link_translations AS head
        WHERE head.external_link_id = NEW.external_link_id AND head.locale = NEW.locale AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'external_link locale revision was not applied';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER external_link_translations_revision_matches_head AFTER INSERT OR UPDATE ON public.external_link_translations
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_external_link_translation_revision_head();
CREATE CONSTRAINT TRIGGER external_link_translation_revisions_match_head AFTER INSERT ON public.external_link_translation_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_external_link_translation_revision_head();

COMMENT ON TABLE public.external_link_translations IS 'CMS current title heads in exact registered locales, with explicit source origin.';
COMMENT ON TABLE public.external_link_translation_revisions IS 'CMS append-only title snapshots with same-entity, same-locale, earlier-version restore provenance.';
