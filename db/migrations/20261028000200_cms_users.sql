CREATE TABLE public.cms_users (
    id uuid PRIMARY KEY,
    ory_identity_id uuid NOT NULL UNIQUE,
    email text NOT NULL UNIQUE,
    user_role smallint NOT NULL,
    active boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT cms_users_owned_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT cms_users_external_uuid CHECK ((uuid_extract_version(ory_identity_id) BETWEEN 1 AND 8) IS TRUE),
    CONSTRAINT cms_users_known_role CHECK (user_role IN (1, 2)),
    CONSTRAINT cms_users_canonical_email CHECK (
        email = lower(btrim(email))
        AND octet_length(email) BETWEEN 3 AND 254
        AND email ~ '^[^@[:space:][:cntrl:]]+@[^@[:space:][:cntrl:]]+$'
    ),
    CONSTRAINT cms_users_finite_times CHECK (isfinite(created_at) AND isfinite(updated_at)),
    CONSTRAINT cms_users_time_order CHECK (updated_at >= created_at)
);

COMMENT ON TABLE public.cms_users IS
    'CMS-owned local authority mapping. Ory credentials and sessions live in a separate database.';
COMMENT ON COLUMN public.cms_users.id IS
    'Application-generated RFC UUIDv7; external Ory identifiers never replace this key.';
COMMENT ON COLUMN public.cms_users.ory_identity_id IS
    'Unique externally owned Ory UUID. No cross-database foreign key or credential data.';
COMMENT ON COLUMN public.cms_users.email IS
    'Canonical lowercase mailbox for display/import consistency; never proof of authentication.';
COMMENT ON COLUMN public.cms_users.user_role IS 'Stable numeric CMS role: 1 OWNER, 2 EDITOR.';
COMMENT ON COLUMN public.cms_users.active IS
    'Local disablement is checked on every protected request independently of Ory session state.';
