import { useCallback, useEffect, useRef, useState } from "react";
import { type Draft, type DraftFields, draftFields, loadDraft } from "../post-draft.ts";
import type { HistoryScope } from "./post-history.ts";

function useDraftRestore(
  draft: Draft | undefined,
  replace: (draft: Draft, fields: DraftFields) => void,
  replaceSharedHead: (revision: string) => void,
) {
  const [locked, setEditorLocked] = useState<boolean>(false);
  const [sharedKey, setSharedKey] = useState<string | undefined>();
  const [notice, setNotice] = useState("");
  const noticeRef = useRef<HTMLOutputElement>(null);
  const setLocked = useCallback((next: boolean) => {
    setEditorLocked(next);
    if (next) {
      setNotice("");
    }
  }, []);
  useEffect(() => {
    if (notice !== "") {
      noticeRef.current?.focus();
    }
  }, [notice]);
  const refresh = useCallback(
    async (scope: HistoryScope, revision: string) => {
      if (draft === undefined) {
        return false;
      }
      try {
        const latest = await loadDraft({ postId: draft.postId, locale: draft.locale });
        const expected =
          scope.locale === null || scope.locale === undefined
            ? latest?.sharedDraftRevisionId
            : latest?.draftRevisionId;
        if (latest === null || expected !== revision) {
          return false;
        }
        setSharedKey(crypto.randomUUID());
        replaceSharedHead(latest.sharedDraftRevisionId);
        replace(latest, draftFields(latest));
        setNotice("Revision restored as a new draft.");
        return true;
      } catch {
        return false;
      }
    },
    [draft, replace, replaceSharedHead],
  );
  const announceDeletion = useCallback(() => setNotice("Post deleted."), []);
  return { announceDeletion, locked, setLocked, sharedKey, notice, noticeRef, refresh };
}

export { useDraftRestore };
