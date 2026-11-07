CREATE TABLE public.external_links (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    target_url public.https_target NOT NULL,
    row_version bigint NOT NULL CHECK (row_version > 0),
    current_revision_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamptz NULL,
    CONSTRAINT external_links_times CHECK (
        isfinite(created_at) AND isfinite(updated_at) AND updated_at >= created_at
        AND (deleted_at IS NULL OR (isfinite(deleted_at) AND deleted_at BETWEEN created_at AND updated_at))
    )
);

CREATE TABLE public.external_link_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    external_link_id uuid NOT NULL REFERENCES public.external_links(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    row_version bigint NOT NULL CHECK (row_version > 0),
    change_id uuid NOT NULL,
    subject_kind smallint NOT NULL DEFAULT 3 CHECK (subject_kind = 3),
    target_url public.https_target NOT NULL,
    deleted_at timestamptz NULL CHECK (deleted_at IS NULL OR isfinite(deleted_at)),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT external_link_revisions_scope_version UNIQUE (external_link_id, row_version),
    CONSTRAINT external_link_revisions_head_key UNIQUE (external_link_id, row_version, id),
    CONSTRAINT external_link_revisions_scope_change UNIQUE (external_link_id, change_id),
    CONSTRAINT external_link_revisions_change_fk FOREIGN KEY (change_id, subject_kind)
        REFERENCES public.metadata_changes(id, subject_kind) ON UPDATE RESTRICT ON DELETE RESTRICT
);

ALTER TABLE public.external_links ADD CONSTRAINT external_links_current_revision_fk
    FOREIGN KEY (id, row_version, current_revision_id)
    REFERENCES public.external_link_revisions(external_link_id, row_version, id)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

CREATE TRIGGER external_links_version_sequence BEFORE INSERT OR UPDATE ON public.external_links
    FOR EACH ROW EXECUTE FUNCTION public.check_metadata_head_version();

CREATE TRIGGER external_link_revisions_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.external_link_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE FUNCTION public.check_external_link_revision_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'external_links' THEN
        IF EXISTS (
            SELECT 1 FROM public.external_link_revisions AS revision
            WHERE revision.id = NEW.current_revision_id AND revision.external_link_id = NEW.id
                AND revision.row_version = NEW.row_version AND revision.target_url = NEW.target_url
                AND revision.deleted_at IS NOT DISTINCT FROM NEW.deleted_at
        ) THEN
            RETURN NULL;
        END IF;
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'external_link head and revision disagree';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.metadata_changes AS change
        WHERE change.id = NEW.change_id AND change.restored_from_change_id IS NOT NULL
            AND NOT EXISTS (
                SELECT 1 FROM public.external_link_revisions AS source
                WHERE source.external_link_id = NEW.external_link_id AND source.change_id = change.restored_from_change_id AND source.row_version < NEW.row_version
                    AND source.target_url = NEW.target_url
                    AND (source.deleted_at IS NULL) = (NEW.deleted_at IS NULL)
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'restore source does not match external_link scope and fields';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.external_links AS head WHERE head.id = NEW.external_link_id AND head.row_version >= NEW.row_version
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'external_link revision was not applied';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER external_links_revision_matches_head AFTER INSERT OR UPDATE ON public.external_links
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_external_link_revision_head();
CREATE CONSTRAINT TRIGGER external_link_revisions_match_head AFTER INSERT ON public.external_link_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_external_link_revision_head();

CREATE TABLE public.external_link_url_locks (
    bucket_id smallint PRIMARY KEY CHECK (bucket_id BETWEEN 0 AND 255)
);
INSERT INTO public.external_link_url_locks SELECT generate_series(0, 255)::smallint;

CREATE FUNCTION public.guard_external_link_url_lock() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.bucket_id = OLD.bucket_id THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'external link lock registry is fixed';
END;
$$;

CREATE TRIGGER external_link_url_locks_fixed BEFORE INSERT OR UPDATE OR DELETE ON public.external_link_url_locks
    FOR EACH ROW EXECUTE FUNCTION public.guard_external_link_url_lock();
CREATE TRIGGER external_link_url_locks_no_truncate BEFORE TRUNCATE ON public.external_link_url_locks
    FOR EACH STATEMENT EXECUTE FUNCTION public.guard_external_link_url_lock();

CREATE INDEX external_links_target_lookup ON public.external_links USING hash (target_url);

CREATE FUNCTION public.check_external_link_url_unique() RETURNS trigger
LANGUAGE plpgsql VOLATILE SET search_path = pg_catalog AS $$
DECLARE
    keys smallint[];
    lock_id smallint;
BEGIN
    IF NEW.target_url IS NULL THEN
        RETURN NEW;
    END IF;
    IF TG_OP = 'UPDATE' AND NEW.target_url = OLD.target_url THEN
        RETURN NEW;
    END IF;

    keys := ARRAY[get_byte(sha256(convert_to(NEW.target_url::text, 'UTF8')), 0)::smallint];
    IF TG_OP = 'UPDATE' THEN
        keys := array_append(keys, get_byte(sha256(convert_to(OLD.target_url::text, 'UTF8')), 0)::smallint);
    END IF;

    FOR lock_id IN SELECT DISTINCT slot FROM unnest(keys) AS slots(slot) ORDER BY slot LOOP
        -- An actual tuple update supplies both a transaction lock and a repeatable-read conflict fence.
        UPDATE public.external_link_url_locks SET bucket_id = external_link_url_locks.bucket_id
        WHERE bucket_id = lock_id;
        IF NOT FOUND THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'external link lock registry is incomplete';
        END IF;
    END LOOP;

    IF EXISTS (
        SELECT 1 FROM public.external_links
        WHERE target_url = NEW.target_url AND id <> NEW.id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23505', CONSTRAINT = 'external_links_target_url_key',
            MESSAGE = 'external link target already exists';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER external_links_url_unique BEFORE INSERT OR UPDATE OF target_url ON public.external_links
    FOR EACH ROW EXECUTE FUNCTION public.check_external_link_url_unique();

COMMENT ON TABLE public.external_link_url_locks IS
    'CMS-owned fixed 256-row URL equality lock registry. No-op updates serialize writes, including digest collisions.';
COMMENT ON INDEX public.external_links_target_lookup IS
    'Nonunique equality lookup for arbitrarily long targets. Full text is rechecked; hash equality never defines identity.';

COMMENT ON TABLE public.external_links IS 'CMS stable external-link identity and current shared target/retirement metadata.';
COMMENT ON TABLE public.external_link_revisions IS 'CMS append-only exact shared target snapshots with same-entity prior restore provenance.';
