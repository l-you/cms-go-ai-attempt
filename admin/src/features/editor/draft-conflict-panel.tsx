"use client";

import { useCallback, useState } from "react";
import { MediaReference } from "../media/media-reference.tsx";
import { type Draft, type DraftFields, draftFields, loadDraft } from "./post-draft.ts";

function DraftConflictPanel({
  draft,
  fields,
  replace,
}: Readonly<{
  draft: Draft;
  fields: DraftFields;
  replace: (draft: Draft, fields: DraftFields) => void;
}>) {
  const [current, setCurrent] = useState<Draft | undefined>(undefined);
  const [readError, setReadError] = useState<boolean>(false);
  const compare = useCallback(async () => {
    setReadError(false);
    try {
      const result = await loadDraft({ postId: draft.postId, locale: draft.locale });
      if (result !== null) {
        setCurrent(result);
        return;
      }
    } catch {
      setCurrent(undefined);
    }
    setReadError(true);
  }, [draft]);

  const reload = useCallback(() => {
    if (current !== undefined) {
      replace(current, draftFields(current));
    }
  }, [current, replace]);
  const keep = useCallback(() => {
    if (current !== undefined) {
      replace(current, fields);
    }
  }, [current, fields, replace]);
  return (
    <div>
      <button onClick={compare} type="button">
        Compare current draft
      </button>
      {readError === true && <output>Current draft unavailable.</output>}
      {current !== undefined && (
        <div>
          <p>Current server revision {current.draftVersion}</p>
          <dl>
            <dt>Server title</dt>
            <dd>{current.title}</dd>
            <dt>Server slug</dt>
            <dd>{current.slug}</dd>
            <dt>Server SEO title</dt>
            <dd>{current.seoTitle}</dd>
            <dt>Server SEO description</dt>
            <dd>{current.seoDescription}</dd>
            <dt>Server SEO image</dt>
            <dd>
              <MediaReference id={current.seoMediaId} locale={current.locale} />
            </dd>
          </dl>
          <pre>{current.markdown}</pre>
          <button onClick={reload} type="button">
            Load server draft
          </button>
          <button onClick={keep} type="button">
            Save my draft as a new revision
          </button>
        </div>
      )}
    </div>
  );
}

export { DraftConflictPanel };
