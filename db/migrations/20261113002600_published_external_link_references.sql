DO $publication_fence$
BEGIN
    LOCK TABLE public.post_translations IN SHARE ROW EXCLUSIVE MODE;
END;
$publication_fence$;

ALTER TABLE public.external_links
    ADD COLUMN referenceable boolean GENERATED ALWAYS AS (deleted_at IS NULL) STORED NOT NULL,
    ADD CONSTRAINT external_links_referenceable_target UNIQUE (id, referenceable);

CREATE TABLE public.published_post_external_links (
    post_id uuid NOT NULL,
    locale text NOT NULL,
    external_link_id uuid NOT NULL,
    external_link_referenceable boolean NOT NULL DEFAULT true CHECK (external_link_referenceable),
    PRIMARY KEY (post_id, locale, external_link_id),
    FOREIGN KEY (post_id, locale) REFERENCES public.post_translations(post_id, locale) ON DELETE CASCADE,
    CONSTRAINT published_post_external_links_live_target_fk
        FOREIGN KEY (external_link_id, external_link_referenceable)
        REFERENCES public.external_links(id, referenceable) ON DELETE RESTRICT ON UPDATE RESTRICT
);
CREATE INDEX published_post_external_links_target_idx ON public.published_post_external_links(external_link_id);

INSERT INTO public.published_post_external_links (post_id, locale, external_link_id)
SELECT DISTINCT head.post_id, head.locale, link.external_link_id
FROM public.post_translations AS head
JOIN public.translation_revision_links AS link ON link.revision_id = head.published_revision_id
WHERE link.external_link_id IS NOT NULL;

COMMENT ON TABLE public.published_post_external_links IS
    'External link memberships derived from current published translation heads. Historical revisions keep their own references.';

CREATE FUNCTION public.sync_published_post_external_links() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $published_links$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.published_revision_id IS NOT DISTINCT FROM OLD.published_revision_id THEN
            RETURN NULL;
        END IF;

        DELETE FROM public.published_post_external_links WHERE post_id = NEW.post_id AND locale = NEW.locale;
    END IF;

    IF NEW.published_revision_id IS NULL THEN
        RETURN NULL;
    END IF;

    -- Publication must observe the complete immutable reference snapshot.
    IF NOT EXISTS (
        SELECT 1 FROM public.post_translation_revisions AS revision
        WHERE revision.id = NEW.published_revision_id AND revision.reference_count = (
            SELECT count(*) FROM public.translation_revision_links WHERE revision_id = revision.id
        )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'published_post_external_links_complete',
            MESSAGE = 'publication requires a complete translation reference snapshot';
    END IF;

    INSERT INTO public.published_post_external_links (post_id, locale, external_link_id)
    SELECT DISTINCT NEW.post_id, NEW.locale, link.external_link_id
    FROM public.translation_revision_links AS link
    WHERE link.revision_id = NEW.published_revision_id AND link.external_link_id IS NOT NULL
    ORDER BY link.external_link_id;

    RETURN NULL;
END;
$published_links$;
REVOKE ALL ON FUNCTION public.sync_published_post_external_links() FROM PUBLIC;

CREATE TRIGGER post_translations_published_external_links
    AFTER INSERT OR UPDATE OF published_revision_id ON public.post_translations
    FOR EACH ROW EXECUTE FUNCTION public.sync_published_post_external_links();
