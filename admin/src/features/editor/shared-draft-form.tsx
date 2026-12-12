"use client";

import { type ChangeEvent, type SubmitEvent, useCallback, useRef, useState } from "react";
import { MediaPicker } from "../media/media-picker.tsx";
import { MediaReference } from "../media/media-reference.tsx";
import { type Draft, loadDraft } from "./post-draft.ts";
import { RelationPicker } from "./relation-picker.tsx";
import { readSharedFields, type SharedCommand, saveSharedDraft } from "./shared-draft.ts";

const messages = {
  idle: "",
  invalid: "Enter valid IDs with at least one author and no duplicates.",
  saved: "Shared draft saved.",
  stale: "Shared draft changed elsewhere. Compare before saving again.",
  rejected: "Shared draft rejected. Check the referenced records.",
  unavailable: "Shared save outcome unknown. Retry the same command.",
};
type State = keyof typeof messages;

function SharedDraftForm({
  draft,
  locked,
  onHead,
}: Readonly<{
  draft: Draft;
  locked: boolean;
  onHead: (revision: string | null) => void;
}>) {
  const markDirty = useCallback(() => onHead(null), [onHead]);
  const [revision, setRevision] = useState(draft.sharedDraftRevisionId);
  const [state, setState] = useState<State>("idle");
  const [busy, setBusy] = useState<boolean>(false);
  const pending = useRef<SharedCommand | undefined>(undefined);
  const active = useRef<boolean>(false);

  const save = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (locked || active.current || state === "stale") {
        return;
      }
      let input = pending.current;
      if (input === undefined) {
        const fields = readSharedFields(new FormData(event.currentTarget));
        if (fields === null) {
          setState("invalid");
          return;
        }
        input = {
          ...fields,
          postId: draft.postId,
          expectedRevisionId: revision,
          commandId: crypto.randomUUID(),
        };
      }

      pending.current = input;
      onHead(null);
      active.current = true;
      setBusy(true);
      const result = await saveSharedDraft(input);
      if (result.kind === "saved") {
        setRevision(result.revision);
        onHead(result.revision);
      }
      if (result.kind !== "unavailable") {
        pending.current = undefined;
      }
      setState(result.kind);
      setBusy(false);
      active.current = false;
    },
    [draft.postId, locked, onHead, revision, state],
  );

  const useRevision = useCallback((revisionId: string) => {
    setRevision(revisionId);
    setState("idle");
  }, []);
  return (
    <form aria-label="Shared draft" data-slot="post-form" onSubmit={save}>
      <SharedDraftFields
        draft={draft}
        locked={locked || busy || state === "unavailable"}
        markDirty={markDirty}
      />
      <button disabled={locked || busy || state === "stale"} type="submit">
        {state === "unavailable" ? "Retry shared save" : "Save shared draft"}
      </button>
      <output>{messages[state]}</output>
      {state === "stale" && <SharedDraftConflict draft={draft} onUse={useRevision} />}
    </form>
  );
}

export { SharedDraftForm };

function SharedDraftConflict({
  draft,
  onUse,
}: Readonly<{
  draft: Draft;
  onUse: (revisionId: string) => void;
}>) {
  const [current, setCurrent] = useState<Draft | undefined>(undefined);
  const [readFailed, setReadFailed] = useState<boolean>(false);
  const compare = useCallback(async () => {
    setCurrent(undefined);
    setReadFailed(false);
    try {
      const server = await loadDraft({ postId: draft.postId, locale: draft.locale });
      if (server !== null) {
        setCurrent(server);
        return;
      }
    } catch {
      setReadFailed(true);
      return;
    }
    setReadFailed(true);
  }, [draft.postId, draft.locale]);

  const useRevision = useCallback(() => {
    if (current !== undefined) {
      onUse(current.sharedDraftRevisionId);
    }
  }, [current, onUse]);
  return (
    <div>
      <button onClick={compare} type="button">
        Compare shared draft
      </button>
      {readFailed === true && <output>Current shared draft unavailable.</output>}
      {current !== undefined && (
        <SharedDraftComparison current={current} useRevision={useRevision} />
      )}
    </div>
  );
}

function SharedDraftComparison({
  current,
  useRevision,
}: Readonly<{ current: Draft; useRevision: () => void }>) {
  return (
    <div>
      <p>Server shared revision {current.sharedDraftVersion}</p>
      <dl>
        <dt>Server author IDs</dt>
        <dd>{current.authorIds.join(", ")}</dd>
        <dt>Server tag IDs</dt>
        <dd>{current.tagIds.join(", ")}</dd>
        <dt>Server attachment</dt>
        <dd>
          <MediaReference id={current.attachmentId} locale={current.locale} />
        </dd>
      </dl>
      <button onClick={useRevision} type="button">
        Use server revision for next shared save
      </button>
    </div>
  );
}

function SharedDraftFields({
  draft,
  locked,
  markDirty,
}: Readonly<{ draft: Draft; locked: boolean; markDirty: () => void }>) {
  const [attachment, setAttachment] = useState(draft.attachmentId);
  const pickAttachment = useCallback(
    (value: string | null) => {
      markDirty();
      setAttachment(value);
    },
    [markDirty],
  );
  const [authors, setAuthors] = useState(draft.authorIds.join(", "));
  const [tags, setTags] = useState(draft.tagIds.join(", "));
  const pickAuthors = useCallback(
    (value: string) => {
      markDirty();
      setAuthors(value);
    },
    [markDirty],
  );
  const pickTags = useCallback(
    (value: string) => {
      markDirty();
      setTags(value);
    },
    [markDirty],
  );
  const changeAuthors = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => pickAuthors(event.currentTarget.value),
    [pickAuthors],
  );
  const changeTags = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => pickTags(event.currentTarget.value),
    [pickTags],
  );
  return (
    <fieldset disabled={locked}>
      <legend>Shared draft relations</legend>
      <label>
        Author IDs (comma-separated, in order)
        <input name="authors" onChange={changeAuthors} required={true} value={authors} />
      </label>
      <label>
        Tag IDs (comma-separated, in order)
        <input name="tags" onChange={changeTags} value={tags} />
      </label>
      <RelationPicker kind="authors" locale={draft.locale} onChange={pickAuthors} value={authors} />
      <RelationPicker kind="tags" locale={draft.locale} onChange={pickTags} value={tags} />
      <input name="attachment" type="hidden" value={attachment ?? ""} />
      <MediaPicker
        label="Post attachment"
        locale={draft.locale}
        value={attachment}
        disabled={locked}
        onChange={pickAttachment}
      />
    </fieldset>
  );
}
