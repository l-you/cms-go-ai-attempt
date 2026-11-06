CREATE TABLE public.media_blobs (
    id uuid PRIMARY KEY,
    sha256_digest bytea NOT NULL,
    byte_length bigint NOT NULL,
    object_key text GENERATED ALWAYS AS (
        'blobs/sha256/' || encode(sha256_digest, 'hex') || '/' || byte_length::text
    ) STORED NOT NULL,
    mime_type text NOT NULL,
    width integer NOT NULL,
    height integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT media_blobs_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT media_blobs_sha256_length CHECK (octet_length(sha256_digest) = 32),
    CONSTRAINT media_blobs_byte_length CHECK (byte_length BETWEEN 1 AND 20971520),
    CONSTRAINT media_blobs_raster_mime CHECK (
        mime_type COLLATE "C" ~ '^image/[a-z0-9][a-z0-9.+-]*$' AND mime_type <> 'image/svg+xml'
    ),
    CONSTRAINT media_blobs_dimensions CHECK (width > 0 AND height > 0),
    CONSTRAINT media_blobs_finite_time CHECK (isfinite(created_at)),
    CONSTRAINT media_blobs_content_identity UNIQUE (sha256_digest, byte_length)
);

CREATE TABLE public.media (
    id uuid PRIMARY KEY,
    blob_id uuid NOT NULL REFERENCES public.media_blobs(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    original_filename text NOT NULL,
    created_by uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamptz NULL,
    CONSTRAINT media_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT media_basename CHECK (
        btrim(original_filename) NOT IN ('', '.', '..')
        AND original_filename COLLATE "C" !~ '[[:cntrl:]/]'
        AND position(chr(92) IN original_filename) = 0
    ),
    CONSTRAINT media_finite_times CHECK (
        isfinite(created_at) AND isfinite(updated_at) AND (deleted_at IS NULL OR isfinite(deleted_at))
    ),
    CONSTRAINT media_time_order CHECK (
        updated_at >= created_at AND (deleted_at IS NULL OR deleted_at BETWEEN created_at AND updated_at)
    )
);

CREATE INDEX media_blob_references ON public.media (blob_id);

COMMENT ON TABLE public.media_blobs IS
    'CMS registry of content-addressed objects verified by the media worker before registration.';
COMMENT ON COLUMN public.media_blobs.object_key IS
    'Derived final S3 key from the exact verified SHA-256 and object length.';
COMMENT ON TABLE public.media IS
    'CMS stable finalized media identities. Distinct records may reference the same verified blob.';
COMMENT ON COLUMN public.media.deleted_at IS
    'Soft deletion preserves historical identity. Worker-side object cleanup is separately coordinated.';
