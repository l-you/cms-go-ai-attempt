CREATE TABLE public.media_uploads (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    original_filename text NOT NULL,
    declared_mime text NOT NULL,
    byte_length bigint NOT NULL CHECK (byte_length BETWEEN 1 AND 20971520),
    checksum_sha256 bytea NULL CHECK (octet_length(checksum_sha256) = 32),
    temporary_key text GENERATED ALWAYS AS ('uploads/' || id::text) STORED NOT NULL,
    upload_state smallint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    CONSTRAINT media_uploads_scoped_command UNIQUE (actor_id, command_id),
    CONSTRAINT media_uploads_state CHECK (upload_state = 1),
    CONSTRAINT media_uploads_original_basename CHECK (
        octet_length(original_filename) BETWEEN 1 AND 255
        AND btrim(original_filename,
            U&'\0009\000A\000B\000C\000D\0020\0085\00A0\1680\2000\2001\2002\2003\2004\2005\2006\2007\2008\2009\200A\2028\2029\202F\205F\3000'
        ) NOT IN ('', '.', '..')
        AND original_filename COLLATE "C" !~ '[[:cntrl:]/]'
        AND original_filename COLLATE "C" !~ U&'[\007F-\009F]'
        AND position(chr(92) IN original_filename) = 0
    ),
    CONSTRAINT media_uploads_declared_image CHECK (
        octet_length(declared_mime) <= 127
        AND declared_mime COLLATE "C" ~ '^image/[a-z0-9][a-z0-9.+-]*$'
        AND declared_mime NOT IN ('image/svg+xml', 'image/svg')
    ),
    CONSTRAINT media_uploads_fixed_lifetime CHECK (
        isfinite(created_at) AND isfinite(expires_at) AND expires_at - created_at = interval '15 minutes'
    )
);

COMMENT ON TABLE public.media_uploads IS 'Scoped declarations for direct single-part media uploads.';
COMMENT ON COLUMN public.media_uploads.request_hash IS 'Canonical declaration fingerprint for exact command replay.';
