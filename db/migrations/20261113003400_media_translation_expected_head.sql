ALTER TABLE public.media_translation_command_receipts ADD COLUMN expected_revision_id uuid;

-- Prior accepted receipts held a version and scope. Their immutable history
-- determines the exact prior revision without rewriting the command or result.
DROP TRIGGER media_translation_command_immutable ON public.media_translation_command_receipts;

UPDATE public.media_translation_command_receipts AS receipt
SET expected_revision_id = revision.id
FROM public.media_translation_revisions AS revision
WHERE receipt.media_id = revision.media_id AND receipt.locale = revision.locale
    AND receipt.expected_version = revision.row_version AND receipt.action IN (2, 3);

CREATE TRIGGER media_translation_command_immutable BEFORE UPDATE ON public.media_translation_command_receipts
    FOR EACH ROW WHEN (OLD.result_revision_id IS NOT NULL) EXECUTE FUNCTION public.reject_metadata_history_mutation();

ALTER TABLE public.media_translation_command_receipts
    ADD CONSTRAINT media_translation_command_expected_shape CHECK ((action = 1) = (expected_revision_id IS NULL)),
    ADD CONSTRAINT media_translation_command_expected_head
        FOREIGN KEY (media_id, locale, expected_version, expected_revision_id)
        REFERENCES public.media_translation_revisions(media_id, locale, row_version, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT;
