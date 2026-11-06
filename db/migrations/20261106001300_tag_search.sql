ALTER TABLE public.search_documents
    DROP CONSTRAINT search_documents_subject_kind_check,
    DROP CONSTRAINT search_documents_subject_priority_check,
    DROP CONSTRAINT search_documents_display_title_check,
    DROP CONSTRAINT search_documents_author_identity,
    ALTER COLUMN author_id DROP NOT NULL,
    ALTER COLUMN author_global_version DROP NOT NULL,
    ALTER COLUMN author_locale_version DROP NOT NULL,
    ALTER COLUMN author_global_revision_id DROP NOT NULL,
    ALTER COLUMN author_locale_revision_id DROP NOT NULL,
    ADD COLUMN tag_id uuid,
    ADD COLUMN tag_global_version bigint,
    ADD COLUMN tag_locale_version bigint,
    ADD COLUMN tag_global_revision_id uuid,
    ADD COLUMN tag_locale_revision_id uuid,
    ADD CONSTRAINT search_documents_tag_global_fk
        FOREIGN KEY (tag_id, tag_global_version, tag_global_revision_id)
        REFERENCES public.tag_revisions(tag_id, row_version, id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT search_documents_tag_locale_fk
        FOREIGN KEY (tag_id, locale, tag_locale_version, tag_locale_revision_id)
        REFERENCES public.tag_translation_revisions(tag_id, locale, row_version, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT search_documents_subject_shape CHECK (
        CASE subject_kind
            WHEN 2 THEN subject_id = author_id AND subject_priority = 20 AND public.author_name_valid(display_title)
                AND num_nonnulls(author_id, author_global_version, author_locale_version,
                    author_global_revision_id, author_locale_revision_id) = 5
                AND num_nonnulls(tag_id, tag_global_version, tag_locale_version,
                    tag_global_revision_id, tag_locale_revision_id) = 0
            WHEN 3 THEN subject_id = tag_id AND subject_priority = 15 AND public.metadata_title_valid(display_title)
                AND body_text COLLATE "C" ~ '^[A-Za-z0-9_]+$'
                AND num_nonnulls(tag_id, tag_global_version, tag_locale_version,
                    tag_global_revision_id, tag_locale_revision_id) = 5
                AND num_nonnulls(author_id, author_global_version, author_locale_version,
                    author_global_revision_id, author_locale_revision_id) = 0
            ELSE false
        END
    );

COMMENT ON TABLE public.search_documents IS
    'Public search projection for AUTHOR (2) and TAG (3), backed by exact typed revision references.';
COMMENT ON COLUMN public.search_documents.subject_priority IS 'Legacy ranking tie-breaker: AUTHOR 20, TAG 15.';
