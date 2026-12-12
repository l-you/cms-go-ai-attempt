CREATE TABLE public.post_slugs (
    locale text NOT NULL,
    normalized_slug text COLLATE "C" NOT NULL CHECK (normalized_slug <> ''),
    post_id uuid NOT NULL,
    is_draft boolean NOT NULL DEFAULT false,
    is_published boolean NOT NULL DEFAULT false,
    redirect_slug text COLLATE "C",
    CONSTRAINT post_slugs_pkey PRIMARY KEY (locale, normalized_slug),
    CONSTRAINT post_slugs_owner_key UNIQUE (post_id, locale, normalized_slug),
    CONSTRAINT post_slugs_translation_fk FOREIGN KEY (post_id, locale)
        REFERENCES public.post_translations(post_id, locale),
    CONSTRAINT post_slugs_redirect_fk FOREIGN KEY (post_id, locale, redirect_slug)
        REFERENCES public.post_slugs(post_id, locale, normalized_slug) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT post_slugs_route_state CHECK (
        (redirect_slug IS NULL AND (is_draft OR is_published))
        OR (redirect_slug IS NOT NULL AND redirect_slug <> normalized_slug AND NOT is_draft AND NOT is_published)
    )
);

CREATE UNIQUE INDEX post_slugs_one_draft ON public.post_slugs (post_id, locale) WHERE is_draft;
CREATE UNIQUE INDEX post_slugs_one_published ON public.post_slugs (post_id, locale) WHERE is_published;

CREATE FUNCTION public.sync_post_draft_slug() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $draft_slug$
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
        AND NOT is_published AND normalized_slug <> current_slug;

    UPDATE public.post_slugs SET is_draft = false
    WHERE post_id = NEW.post_id AND locale = NEW.locale AND is_draft
        AND is_published AND normalized_slug <> current_slug;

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

INSERT INTO public.post_slugs (locale, normalized_slug, post_id, is_draft, is_published)
SELECT head.locale, revision.slug, head.post_id,
    bool_or(revision.id = head.draft_revision_id),
    bool_or(COALESCE(revision.id = head.published_revision_id, false))
FROM public.post_translations AS head
JOIN public.post_translation_revisions AS revision
    ON revision.post_id = head.post_id AND revision.locale = head.locale
        AND revision.id IN (head.draft_revision_id, head.published_revision_id)
GROUP BY head.locale, revision.slug, head.post_id;

CREATE CONSTRAINT TRIGGER post_translations_reserve_draft_slug
    AFTER INSERT OR UPDATE OF draft_revision_id ON public.post_translations
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.sync_post_draft_slug();
