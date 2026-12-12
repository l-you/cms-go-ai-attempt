ALTER TABLE public.post_global_revisions
    ADD COLUMN attachment_available boolean NOT NULL DEFAULT true CHECK (attachment_available),
    ADD CONSTRAINT post_global_revisions_attachment_available_fk
        FOREIGN KEY (attachment_id, attachment_available)
        REFERENCES public.media (id, available) ON UPDATE RESTRICT ON DELETE RESTRICT;

ALTER TABLE public.post_translation_revisions
    ADD COLUMN seo_media_available boolean NOT NULL DEFAULT true CHECK (seo_media_available),
    ADD CONSTRAINT post_translation_revisions_seo_media_available_fk
        FOREIGN KEY (seo_media_id, seo_media_available)
        REFERENCES public.media (id, available) ON UPDATE RESTRICT ON DELETE RESTRICT;

ALTER TABLE public.post_global_revisions DROP CONSTRAINT post_global_revisions_attachment_id_fkey;
ALTER TABLE public.post_translation_revisions DROP CONSTRAINT post_translation_revisions_seo_media_id_fkey;

CREATE INDEX post_global_revisions_attachment_lookup
    ON public.post_global_revisions (attachment_id) WHERE attachment_id IS NOT NULL;
CREATE INDEX post_translation_revisions_seo_media_lookup
    ON public.post_translation_revisions (seo_media_id) WHERE seo_media_id IS NOT NULL;

COMMENT ON COLUMN public.post_global_revisions.attachment_available IS
    'A retained attachment can reference only the live media key.';
COMMENT ON COLUMN public.post_translation_revisions.seo_media_available IS
    'A retained localized SEO image can reference only the live media key.';
