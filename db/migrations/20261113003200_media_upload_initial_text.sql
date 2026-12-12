ALTER TABLE public.media_uploads
    ADD COLUMN initial_locale text REFERENCES public.locales(code) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN initial_alt_text text,
    ADD COLUMN initial_description text,
    ADD COLUMN initial_caption text,
    ADD CONSTRAINT media_upload_initial_text_shape CHECK ((
        (initial_locale IS NULL AND initial_alt_text IS NULL AND initial_description IS NULL AND initial_caption IS NULL)
        OR (initial_locale IS NOT NULL AND initial_alt_text IS NOT NULL
            AND public.media_alt_text_valid(initial_alt_text)
            AND (initial_description IS NULL OR octet_length(initial_description) <= 16384)
            AND (initial_caption IS NULL OR octet_length(initial_caption) <= 4096))
    ) IS TRUE);

CREATE FUNCTION public.check_media_upload_initial_locale() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $upload_locale$
BEGIN
    PERFORM 1 FROM public.locales WHERE code = NEW.initial_locale AND enabled FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_upload_initial_locale_enabled',
            MESSAGE = 'media upload requires an enabled initial locale';
    END IF;

    RETURN NULL;
END;
$upload_locale$;
REVOKE ALL ON FUNCTION public.check_media_upload_initial_locale() FROM PUBLIC;

CREATE TRIGGER media_upload_initial_locale AFTER INSERT ON public.media_uploads
    FOR EACH ROW WHEN (NEW.initial_locale IS NOT NULL)
    EXECUTE FUNCTION public.check_media_upload_initial_locale();

CREATE FUNCTION public.publish_media_upload_initial_text() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $initial_text$
DECLARE
    declaration public.media_uploads%ROWTYPE;
    change_id uuid;
    revision_id uuid;
BEGIN
    SELECT upload.* INTO STRICT declaration FROM public.media_uploads AS upload WHERE upload.id = NEW.upload_id;

    IF declaration.initial_locale IS NULL THEN
        RETURN NULL;
    END IF;

    change_id := pg_catalog.uuidv7();
    revision_id := pg_catalog.uuidv7();
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id, created_at)
    VALUES (change_id, declaration.actor_id, 4, 1, 1, declaration.command_id, NEW.completed_at);

    INSERT INTO public.media_translations (media_id, locale, alt_text, description, caption, origin,
        row_version, current_revision_id)
    VALUES (NEW.media_id, declaration.initial_locale, declaration.initial_alt_text, declaration.initial_description,
        declaration.initial_caption, 1, 1, revision_id);

    INSERT INTO public.media_translation_revisions (id, media_id, locale, row_version, change_id,
        alt_text, description, caption, created_at)
    VALUES (revision_id, NEW.media_id, declaration.initial_locale, 1, change_id,
        declaration.initial_alt_text, declaration.initial_description, declaration.initial_caption, NEW.completed_at);
    RETURN NULL;
END;
$initial_text$;
REVOKE ALL ON FUNCTION public.publish_media_upload_initial_text() FROM PUBLIC;

CREATE TRIGGER media_upload_publish_initial_text AFTER INSERT ON public.media_upload_completions
    FOR EACH ROW EXECUTE FUNCTION public.publish_media_upload_initial_text();
