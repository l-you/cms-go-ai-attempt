CREATE TABLE public.locales (
    code text PRIMARY KEY,
    enabled boolean NOT NULL,
    is_default boolean NOT NULL,
    search_config regconfig NOT NULL,
    display_name text NOT NULL,
    display_order smallint NOT NULL UNIQUE,
    CONSTRAINT locales_known_code CHECK (
        code IN ('en-US', 'uk-UA', 'de-DE', 'hi-IN', 'ja-JP', 'ru-RU', 'fr-FR', 'es-ES')
    ),
    CONSTRAINT locales_default_enabled CHECK (NOT is_default OR enabled),
    CONSTRAINT locales_name_nonempty CHECK (
        char_length(btrim(display_name)) BETWEEN 1 AND 64
    ),
    CONSTRAINT locales_order_range CHECK (display_order BETWEEN 1 AND 8),
    CONSTRAINT locales_search_dictionary CHECK (
        (code = 'en-US' AND search_config = 'pg_catalog.english'::regconfig) OR
        (code = 'de-DE' AND search_config = 'pg_catalog.german'::regconfig) OR
        (code = 'ru-RU' AND search_config = 'pg_catalog.russian'::regconfig) OR
        (code = 'fr-FR' AND search_config = 'pg_catalog.french'::regconfig) OR
        (code = 'es-ES' AND search_config = 'pg_catalog.spanish'::regconfig) OR
        (code IN ('uk-UA', 'hi-IN', 'ja-JP') AND search_config = 'pg_catalog.simple'::regconfig)
    )
);

COMMENT ON TABLE public.locales IS
    'CMS locale registry; application translations reference code with explicit foreign keys.';
COMMENT ON COLUMN public.locales.search_config IS
    'Approved PostgreSQL dictionary; simple is deliberate for uk-UA, hi-IN and ja-JP.';

CREATE UNIQUE INDEX locales_single_default ON public.locales (is_default) WHERE is_default;

CREATE FUNCTION public.check_locale_default() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF (SELECT count(*) FROM public.locales WHERE is_default AND enabled) <> 1 THEN
        RAISE EXCEPTION USING
            ERRCODE = '23514', MESSAGE = 'locales require exactly one enabled default';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER locales_require_default
AFTER INSERT OR UPDATE OR DELETE ON public.locales
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
EXECUTE FUNCTION public.check_locale_default();

CREATE FUNCTION public.reject_locale_truncate() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'locale registry cannot be truncated';
END;
$$;

CREATE TRIGGER locales_reject_truncate BEFORE TRUNCATE ON public.locales
FOR EACH STATEMENT EXECUTE FUNCTION public.reject_locale_truncate();

INSERT INTO public.locales (code, enabled, is_default, search_config, display_name, display_order)
VALUES
    ('en-US', true, true, 'pg_catalog.english', 'English', 1),
    ('uk-UA', true, false, 'pg_catalog.simple', 'Українська', 2),
    ('de-DE', true, false, 'pg_catalog.german', 'Deutsch', 3),
    ('hi-IN', true, false, 'pg_catalog.simple', 'हिन्दी', 4),
    ('ja-JP', true, false, 'pg_catalog.simple', '日本語', 5),
    ('ru-RU', true, false, 'pg_catalog.russian', 'Русский', 6),
    ('fr-FR', true, false, 'pg_catalog.french', 'Français', 7),
    ('es-ES', true, false, 'pg_catalog.spanish', 'Español', 8);
