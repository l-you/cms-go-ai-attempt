ALTER TABLE public.locales ADD CONSTRAINT locales_search_config_key UNIQUE (code, search_config);

CREATE TABLE public.search_documents (
    subject_kind smallint NOT NULL CHECK (subject_kind = 2),
    subject_id uuid NOT NULL,
    locale text NOT NULL,
    author_id uuid NOT NULL,
    author_global_version bigint NOT NULL,
    author_locale_version bigint NOT NULL,
    author_global_revision_id uuid NOT NULL,
    author_locale_revision_id uuid NOT NULL,
    display_title text NOT NULL CHECK (public.author_name_valid(display_title)),
    body_text text NOT NULL,
    seo_text text NOT NULL DEFAULT '' CHECK (seo_text = ''),
    search_config regconfig NOT NULL,
    subject_priority smallint NOT NULL CHECK (subject_priority = 20),
    source_updated_at timestamptz NOT NULL CHECK (isfinite(source_updated_at)),
    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector(search_config, display_title), 'A') ||
        setweight(to_tsvector(search_config, body_text), 'B') ||
        setweight(to_tsvector(search_config, seo_text), 'C')
    ) STORED NOT NULL,
    PRIMARY KEY (subject_kind, subject_id, locale),
    CONSTRAINT search_documents_author_identity CHECK (subject_id = author_id),
    CONSTRAINT search_documents_locale_config_fk FOREIGN KEY (locale, search_config)
        REFERENCES public.locales(code, search_config) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT search_documents_author_global_fk
        FOREIGN KEY (author_id, author_global_version, author_global_revision_id)
        REFERENCES public.author_revisions(author_id, row_version, id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT search_documents_author_locale_fk
        FOREIGN KEY (author_id, locale, author_locale_version, author_locale_revision_id)
        REFERENCES public.author_translation_revisions(author_id, locale, row_version, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT
);

CREATE INDEX search_documents_vector_gin ON public.search_documents USING gin (search_vector);
CREATE INDEX search_documents_locale_subject ON public.search_documents (locale, subject_kind, subject_id);

COMMENT ON TABLE public.search_documents IS
    'CMS public search projection. AUTHOR (2) is the first supported subject; rows reference exact source snapshots.';
COMMENT ON COLUMN public.search_documents.subject_priority IS 'Legacy ranking tie-breaker: AUTHOR has priority 20.';

CREATE FUNCTION public.check_author_creation_projection() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.idempotency_keys AS command
        JOIN public.author_translation_revisions AS localized ON localized.id = command.result_author_locale_revision_id
        JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
        WHERE command.actor_id = NEW.actor_id AND command.operation_code = NEW.operation_code
            AND command.command_id = NEW.command_id AND command.command_state = 2
            AND NOT EXISTS (
                SELECT 1 FROM public.search_documents AS document
                WHERE document.subject_kind = 2 AND document.subject_id = command.result_author_id
                    AND document.locale = localized.locale
                    AND document.author_global_revision_id = command.result_author_global_revision_id
                    AND document.author_locale_revision_id = command.result_author_locale_revision_id
                    AND document.display_title = localized.name AND document.body_text = coalesce(localized.bio, '')
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing initial author search projection';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_author_projection_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 4)
    EXECUTE FUNCTION public.check_author_creation_projection();
