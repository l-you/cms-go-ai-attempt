CREATE FUNCTION public.serialize_locale_registry_write() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(763002, 4);
    RETURN NULL;
END;
$$;

CREATE TRIGGER locales_serialize_write BEFORE INSERT OR UPDATE OR DELETE ON public.locales
    FOR EACH STATEMENT EXECUTE FUNCTION public.serialize_locale_registry_write();

COMMENT ON FUNCTION public.serialize_locale_registry_write() IS
    'Pairs registry changes with the shared transaction lock held by localized editorial writes.';
