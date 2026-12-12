ALTER TABLE public.posts
    ADD COLUMN referenceable boolean GENERATED ALWAYS AS (deleted_at IS NULL) STORED NOT NULL,
    ADD CONSTRAINT posts_referenceable_target UNIQUE (id, referenceable);

COMMENT ON COLUMN public.posts.referenceable IS 'The live key used by canonical references from retained post revisions.';

ALTER TABLE public.translation_revision_links
    ADD COLUMN target_post_referenceable boolean NOT NULL DEFAULT true
        CHECK (target_post_referenceable),
    ADD CONSTRAINT translation_revision_links_live_post_target_fk
        FOREIGN KEY (target_post_id, target_post_referenceable)
        REFERENCES public.posts(id, referenceable)
        ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE public.translation_revision_links
    DROP CONSTRAINT translation_revision_links_target_post_id_fkey;
