CREATE TABLE public.post_global_revisions (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    post_id uuid NOT NULL REFERENCES public.posts(id),
    change_id uuid NOT NULL,
    sequence bigint NOT NULL CHECK (sequence > 0),
    attachment_id uuid NULL REFERENCES public.media(id),
    author_count integer NOT NULL CHECK (author_count >= 0),
    tag_count integer NOT NULL CHECK (tag_count >= 0),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP CHECK (isfinite(created_at)),
    CONSTRAINT post_global_revisions_scope_id UNIQUE (post_id, id),
    CONSTRAINT post_global_revisions_scope_sequence UNIQUE (post_id, sequence),
    CONSTRAINT post_global_revisions_scope_head UNIQUE (post_id, sequence, id),
    CONSTRAINT post_global_revisions_scope_change UNIQUE (post_id, change_id),
    CONSTRAINT post_global_revisions_author_count_key UNIQUE (id, author_count),
    CONSTRAINT post_global_revisions_tag_count_key UNIQUE (id, tag_count),
    CONSTRAINT post_global_revisions_change_fk FOREIGN KEY (post_id, change_id)
        REFERENCES public.post_changes(post_id, id)
);

ALTER TABLE public.posts
    ADD COLUMN draft_global_revision_id uuid NULL,
    ADD COLUMN draft_global_sequence bigint NOT NULL DEFAULT 0,
    ADD COLUMN published_global_revision_id uuid NULL,
    ADD CONSTRAINT posts_draft_global_shape CHECK (
        (draft_global_revision_id IS NULL AND draft_global_sequence = 0)
        OR (draft_global_revision_id IS NOT NULL AND draft_global_sequence > 0)
    ),
    ADD CONSTRAINT posts_draft_global_fk FOREIGN KEY (id, draft_global_sequence, draft_global_revision_id)
        REFERENCES public.post_global_revisions(post_id, sequence, id) DEFERRABLE INITIALLY DEFERRED,
    ADD CONSTRAINT posts_published_global_fk FOREIGN KEY (id, published_global_revision_id)
        REFERENCES public.post_global_revisions(post_id, id) DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION public.check_post_global_draft_sequence() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $global_sequence$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.draft_global_sequence IN (0, 1) THEN
            RETURN NEW;
        END IF;
    ELSIF (NEW.draft_global_sequence = OLD.draft_global_sequence
            AND NEW.draft_global_revision_id IS NOT DISTINCT FROM OLD.draft_global_revision_id)
        OR NEW.draft_global_sequence - 1 = OLD.draft_global_sequence THEN
        RETURN NEW;
    END IF;

    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post global draft sequence must advance by one';
END;
$global_sequence$;

CREATE TRIGGER posts_sequential_global_draft
    BEFORE INSERT OR UPDATE OF draft_global_sequence, draft_global_revision_id ON public.posts
    FOR EACH ROW EXECUTE FUNCTION public.check_post_global_draft_sequence();

CREATE TABLE public.post_global_revision_authors (
    revision_id uuid NOT NULL,
    author_id uuid NOT NULL REFERENCES public.authors(id),
    position integer NOT NULL CHECK (position >= 0 AND position < relation_count),
    relation_count integer NOT NULL,
    PRIMARY KEY (revision_id, position),
    UNIQUE (revision_id, author_id),
    FOREIGN KEY (revision_id, relation_count) REFERENCES public.post_global_revisions(id, author_count) ON DELETE CASCADE
);

CREATE TABLE public.post_global_revision_tags (
    revision_id uuid NOT NULL,
    tag_id uuid NOT NULL REFERENCES public.tags(id),
    position integer NOT NULL CHECK (position >= 0 AND position < relation_count),
    relation_count integer NOT NULL,
    PRIMARY KEY (revision_id, position),
    UNIQUE (revision_id, tag_id),
    FOREIGN KEY (revision_id, relation_count) REFERENCES public.post_global_revisions(id, tag_count) ON DELETE CASCADE
);

CREATE FUNCTION public.check_post_global_relation_counts() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $relation_counts$
DECLARE
    snapshot_id uuid;
BEGIN
    snapshot_id := NEW.id;

    IF EXISTS (
        SELECT 1 FROM public.post_global_revisions AS revision
        WHERE revision.id = snapshot_id AND (
            revision.author_count <> (SELECT count(*) FROM public.post_global_revision_authors
                WHERE revision_id = snapshot_id)
            OR revision.tag_count <> (SELECT count(*) FROM public.post_global_revision_tags
                WHERE revision_id = snapshot_id)
        )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post global relation snapshot is incomplete';
    END IF;

    RETURN NULL;
END;
$relation_counts$;

CREATE CONSTRAINT TRIGGER post_global_revisions_complete AFTER INSERT ON public.post_global_revisions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_post_global_relation_counts();

CREATE FUNCTION public.reject_retained_post_relation_delete() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $relation_delete$
BEGIN
    IF EXISTS (SELECT 1 FROM public.post_global_revisions WHERE id = OLD.revision_id) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'post revision relations are immutable';
    END IF;

    RETURN OLD;
END;
$relation_delete$;

CREATE TRIGGER post_global_revision_authors_retained BEFORE DELETE ON public.post_global_revision_authors
    FOR EACH ROW EXECUTE FUNCTION public.reject_retained_post_relation_delete();

CREATE TRIGGER post_global_revision_tags_retained BEFORE DELETE ON public.post_global_revision_tags
    FOR EACH ROW EXECUTE FUNCTION public.reject_retained_post_relation_delete();

CREATE TRIGGER post_global_revisions_immutable BEFORE UPDATE OR TRUNCATE ON public.post_global_revisions
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE TRIGGER post_global_revision_authors_immutable BEFORE UPDATE OR TRUNCATE ON public.post_global_revision_authors
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE TRIGGER post_global_revision_tags_immutable BEFORE UPDATE OR TRUNCATE ON public.post_global_revision_tags
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();
