-- The API may move a draft head but may not delete or rewrite route reservations.
ALTER FUNCTION public.sync_post_draft_slug() SECURITY DEFINER;
REVOKE EXECUTE ON FUNCTION public.sync_post_draft_slug() FROM PUBLIC;

ALTER TABLE public.post_draft_receipts
    ADD COLUMN request_id text CHECK (octet_length(request_id) BETWEEN 1 AND 128);
