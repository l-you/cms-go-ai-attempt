ALTER TABLE public.search_documents
    DROP CONSTRAINT search_documents_subject_shape,
    DROP CONSTRAINT search_documents_seo_text_check,
    ADD COLUMN post_id uuid,
    ADD COLUMN post_global_revision_id uuid,
    ADD COLUMN post_locale_revision_id uuid,
    ADD CONSTRAINT search_documents_post_global_fk
        FOREIGN KEY (post_id, post_global_revision_id)
        REFERENCES public.post_global_revisions(post_id, id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT search_documents_post_locale_fk
        FOREIGN KEY (post_id, locale, post_locale_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT search_documents_seo_text_check CHECK (subject_kind = 1 OR seo_text = ''),
    ADD CONSTRAINT search_documents_subject_shape CHECK (
        CASE subject_kind
            WHEN 1 THEN subject_id = post_id AND subject_priority = 10
                AND num_nonnulls(post_id, post_global_revision_id, post_locale_revision_id) = 3
                AND num_nonnulls(author_id, author_global_version, author_locale_version,
                    author_global_revision_id, author_locale_revision_id) = 0
                AND num_nonnulls(tag_id, tag_global_version, tag_locale_version,
                    tag_global_revision_id, tag_locale_revision_id) = 0
            WHEN 2 THEN subject_id = author_id AND subject_priority = 20 AND public.author_name_valid(display_title)
                AND num_nonnulls(author_id, author_global_version, author_locale_version,
                    author_global_revision_id, author_locale_revision_id) = 5
                AND num_nonnulls(tag_id, tag_global_version, tag_locale_version,
                    tag_global_revision_id, tag_locale_revision_id) = 0
                AND num_nonnulls(post_id, post_global_revision_id, post_locale_revision_id) = 0
            WHEN 3 THEN subject_id = tag_id AND subject_priority = 15 AND public.metadata_title_valid(display_title)
                AND body_text COLLATE "C" ~ '^[A-Za-z0-9_]+$'
                AND num_nonnulls(tag_id, tag_global_version, tag_locale_version,
                    tag_global_revision_id, tag_locale_revision_id) = 5
                AND num_nonnulls(author_id, author_global_version, author_locale_version,
                    author_global_revision_id, author_locale_revision_id) = 0
                AND num_nonnulls(post_id, post_global_revision_id, post_locale_revision_id) = 0
            ELSE false
        END IS TRUE
    );

COMMENT ON TABLE public.search_documents IS
    'Public search projection for POST (1), AUTHOR (2), and TAG (3), backed by exact typed revision references.';
COMMENT ON COLUMN public.search_documents.subject_priority IS 'Legacy ranking tie-breaker: POST 10, AUTHOR 20, TAG 15.';
