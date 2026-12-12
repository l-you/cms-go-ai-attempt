ALTER TABLE public.authors
    ADD COLUMN referenceable boolean GENERATED ALWAYS AS (deleted_at IS NULL) STORED NOT NULL,
    ADD CONSTRAINT authors_referenceable_target UNIQUE (id, referenceable);

COMMENT ON COLUMN public.authors.referenceable IS 'The live key required by retained post author memberships.';

CREATE INDEX post_global_revision_authors_author_idx ON public.post_global_revision_authors (author_id);

ALTER TABLE public.post_global_revision_authors
    ADD COLUMN author_referenceable boolean NOT NULL DEFAULT true CHECK (author_referenceable),
    ADD CONSTRAINT post_global_revision_authors_live_target_fk
        FOREIGN KEY (author_id, author_referenceable)
        REFERENCES public.authors(id, referenceable)
        ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE public.post_global_revision_authors
    DROP CONSTRAINT post_global_revision_authors_author_id_fkey;
