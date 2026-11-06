ALTER TABLE public.media
    ADD COLUMN available boolean GENERATED ALWAYS AS (deleted_at IS NULL) STORED NOT NULL,
    ADD CONSTRAINT media_available_key UNIQUE (id, available);

ALTER TABLE public.authors
    DROP CONSTRAINT authors_avatar_id_fkey,
    ADD COLUMN avatar_available boolean GENERATED ALWAYS AS (true) STORED NOT NULL,
    ADD CONSTRAINT authors_avatar_available_fk FOREIGN KEY (avatar_id, avatar_available)
        REFERENCES public.media(id, available) ON UPDATE RESTRICT ON DELETE RESTRICT;

ALTER TABLE public.author_revisions
    DROP CONSTRAINT author_revisions_avatar_id_fkey,
    ADD COLUMN avatar_available boolean GENERATED ALWAYS AS (true) STORED NOT NULL,
    ADD CONSTRAINT author_revisions_avatar_available_fk FOREIGN KEY (avatar_id, avatar_available)
        REFERENCES public.media(id, available) ON UPDATE RESTRICT ON DELETE RESTRICT;

COMMENT ON COLUMN public.media.available IS 'Derived identity key for retained references requiring live media.';
COMMENT ON COLUMN public.authors.avatar_available IS 'Non-null avatar links require an available media identity.';
COMMENT ON COLUMN public.author_revisions.avatar_available IS 'Retained avatar snapshots protect media from soft deletion.';
