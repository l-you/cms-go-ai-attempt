-- The scalar validates canonical URI syntax; IDNA host mapping remains an application boundary.
CREATE FUNCTION public.canonical_https_component(candidate text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE SET search_path = pg_catalog AS $$
    SELECT candidate COLLATE "C" !~ '[^A-Za-z0-9._~!$&''()*+,;=:@/?%-]'
        AND strpos(regexp_replace(candidate COLLATE "C", '%[0-9A-F]{2}', '', 'g'), '%') = 0
        AND candidate COLLATE "C" !~ '%(2[DE]|3[0-9]|4[1-9A-F]|5[0-9AF]|6[1-9A-F]|7[0-9AE])'
$$;

CREATE FUNCTION public.canonical_https_authority(candidate text) RETURNS boolean
LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE SET search_path = pg_catalog AS $$
DECLARE
    parts text[];
    address inet;
BEGIN
    IF left(candidate, 1) = '[' THEN
        parts := regexp_match(candidate COLLATE "C", '^\[([0-9a-f:.]+)\](:([1-9][0-9]{0,4}))?$');
        IF parts IS NULL THEN
            RETURN false;
        END IF;
        BEGIN
            address := parts[1]::inet;
        EXCEPTION WHEN invalid_text_representation THEN
            RETURN false;
        END;
        IF family(address) <> 6 OR host(address) <> parts[1] THEN
            RETURN false;
        END IF;
    ELSE
        parts := regexp_match(candidate COLLATE "C", '^([a-z0-9.-]+)(:([1-9][0-9]{0,4}))?$');
        IF parts IS NULL OR octet_length(rtrim(parts[1], '.')) > 253
            OR parts[1] COLLATE "C" !~
                '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*\.?$' THEN
            RETURN false;
        END IF;
    END IF;

    IF parts[3] IS NOT NULL AND (parts[3]::integer > 65535 OR parts[3] = '443') THEN
        RETURN false;
    END IF;

    RETURN true;
END;
$$;

CREATE FUNCTION public.is_normalized_https_target(candidate text) RETURNS boolean
LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE SET search_path = pg_catalog AS $$
DECLARE
    parts text[];
    path text;
BEGIN
    parts := regexp_match(candidate COLLATE "C", '^https://([^/?#]+)(/[^#]*)(#.*)?$');
    IF parts IS NULL OR NOT public.canonical_https_authority(parts[1])
        OR NOT public.canonical_https_component(parts[2]) THEN
        RETURN false;
    END IF;
    IF parts[3] IS NOT NULL AND NOT public.canonical_https_component(substr(parts[3], 2)) THEN
        RETURN false;
    END IF;

    path := split_part(parts[2], '?', 1);
    IF path COLLATE "C" ~ '(^|/)\.{1,2}(/|$)' THEN
        RETURN false;
    END IF;

    RETURN true;
END;
$$;

CREATE DOMAIN public.https_target AS text COLLATE "C"
    CONSTRAINT https_target_normal_form CHECK (public.is_normalized_https_target(VALUE));

COMMENT ON DOMAIN public.https_target IS
    'Canonical HTTPS URI scalar. Owning columns require NOT NULL. Application owns Unicode host IDNA validation.';
COMMENT ON FUNCTION public.is_normalized_https_target(text) IS
    'Pure canonical URI syntax predicate, matching Go target normalization without DNS lookup or URL length truncation.';
