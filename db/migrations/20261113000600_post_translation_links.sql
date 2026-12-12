ALTER TABLE public.post_translation_revisions
    ADD COLUMN reference_count integer NOT NULL DEFAULT 0 CHECK (reference_count >= 0),
    ADD CONSTRAINT post_translation_revisions_reference_count_key UNIQUE (id, reference_count);

CREATE TABLE public.translation_revision_links (
    revision_id uuid NOT NULL,
    position integer NOT NULL CHECK (position >= 0 AND position < reference_count),
    reference_count integer NOT NULL,
    target_post_id uuid NULL REFERENCES public.posts(id),
    external_link_id uuid NULL REFERENCES public.external_links(id),
    PRIMARY KEY (revision_id, position),
    CHECK ((target_post_id IS NULL) <> (external_link_id IS NULL)),
    FOREIGN KEY (revision_id, reference_count)
        REFERENCES public.post_translation_revisions(id, reference_count) ON DELETE CASCADE
);

CREATE INDEX translation_revision_links_post_target_idx
    ON public.translation_revision_links (target_post_id, revision_id) WHERE target_post_id IS NOT NULL;

CREATE INDEX translation_revision_links_external_target_idx
    ON public.translation_revision_links (external_link_id, revision_id) WHERE external_link_id IS NOT NULL;

CREATE VIEW public.translation_revision_internal_links AS
    SELECT revision_id, position, target_post_id
    FROM public.translation_revision_links WHERE target_post_id IS NOT NULL;

CREATE VIEW public.translation_revision_external_links AS
    SELECT revision_id, position, external_link_id
    FROM public.translation_revision_links WHERE external_link_id IS NOT NULL;

CREATE FUNCTION public.check_post_translation_reference_count() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $reference_count$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.post_translation_revisions AS revision
        WHERE revision.id = NEW.id AND revision.reference_count <> (
            SELECT count(*) FROM public.translation_revision_links WHERE revision_id = NEW.id
        )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post translation link snapshot is incomplete';
    END IF;

    RETURN NULL;
END;
$reference_count$;

CREATE CONSTRAINT TRIGGER post_translation_revisions_links_complete
    AFTER INSERT ON public.post_translation_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_post_translation_reference_count();

CREATE FUNCTION public.reject_retained_post_translation_link_delete() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $reference_delete$
BEGIN
    IF EXISTS (SELECT 1 FROM public.post_translation_revisions WHERE id = OLD.revision_id) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post translation links are immutable';
    END IF;

    RETURN OLD;
END;
$reference_delete$;

CREATE TRIGGER translation_revision_links_retained BEFORE DELETE ON public.translation_revision_links
    FOR EACH ROW EXECUTE FUNCTION public.reject_retained_post_translation_link_delete();

CREATE TRIGGER translation_revision_links_immutable BEFORE UPDATE OR TRUNCATE ON public.translation_revision_links
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();
