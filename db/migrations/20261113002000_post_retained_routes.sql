ALTER TABLE public.post_slugs
    ADD COLUMN is_retained boolean NOT NULL DEFAULT false,
    DROP CONSTRAINT post_slugs_route_state,
    ADD CONSTRAINT post_slugs_route_state CHECK (
        (redirect_slug IS NULL AND (is_draft OR is_published OR is_retained) AND NOT (is_published AND is_retained))
        OR (redirect_slug IS NOT NULL AND redirect_slug <> normalized_slug
            AND NOT is_draft AND NOT is_published AND NOT is_retained)
    );

COMMENT ON COLUMN public.post_slugs.is_retained IS
    'Reserves the last published slug for its post while the locale has no public route.';
CREATE OR REPLACE FUNCTION public.sync_post_draft_slug() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $draft_slug$
DECLARE
    current_slug text;
BEGIN
    SELECT revision.slug INTO current_slug
    FROM public.post_translations AS head
    JOIN public.post_translation_revisions AS revision
        ON revision.id = head.draft_revision_id AND revision.post_id = head.post_id AND revision.locale = head.locale
    WHERE head.post_id = NEW.post_id AND head.locale = NEW.locale;

    IF NOT FOUND THEN
        RETURN NULL;
    END IF;

    DELETE FROM public.post_slugs
    WHERE post_id = NEW.post_id AND locale = NEW.locale AND is_draft
        AND NOT is_published AND NOT is_retained AND normalized_slug <> current_slug;

    UPDATE public.post_slugs SET is_draft = false
    WHERE post_id = NEW.post_id AND locale = NEW.locale AND is_draft
        AND (is_published OR is_retained) AND normalized_slug <> current_slug;

    INSERT INTO public.post_slugs (locale, normalized_slug, post_id, is_draft)
    VALUES (NEW.locale, current_slug, NEW.post_id, true)
    ON CONFLICT (locale, normalized_slug) DO UPDATE SET is_draft = true
        WHERE post_slugs.post_id = EXCLUDED.post_id AND post_slugs.redirect_slug IS NULL;

    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23505', CONSTRAINT = 'post_slugs_pkey',
            MESSAGE = 'post slug is already reserved';
    END IF;

    RETURN NULL;
END;
$draft_slug$;
