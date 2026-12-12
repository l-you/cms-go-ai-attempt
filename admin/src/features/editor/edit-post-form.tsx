"use client";

import { useCallback, useEffect, useId, useRef, useState } from "react";
import { type LocaleRegistry, useLocaleRegistry } from "../links/locale-registry.ts";
import { DraftAutosave, type SaveState } from "./draft-autosave.ts";
import { DraftConflictPanel } from "./draft-conflict-panel.tsx";
import { DraftFieldsEditor } from "./draft-fields.tsx";
import { DraftOpenForm } from "./draft-open-form.tsx";
import { PostHistoryPanel } from "./history/post-history-panel.tsx";
import { useDraftRestore } from "./history/use-draft-restore.ts";
import type { RestoreHandlers } from "./history/use-post-restore.ts";
import {
  type Draft,
  type DraftFields,
  type DraftSelector,
  draftFields,
  loadDraft,
  sameDraftFields,
  saveDraft,
} from "./post-draft.ts";
import { PostListPanel } from "./post-list-panel.tsx";
import { PostPublicationPanel } from "./post-publication-panel.tsx";
import { SharedDraftForm } from "./shared-draft-form.tsx";

const messages: Readonly<Record<SaveState, string>> = {
  idle: "Draft loaded.",
  dirty: "Unsaved changes.",
  saving: "Saving draft…",
  saved: "Draft saved.",
  stale: "The draft changed elsewhere. Autosave paused.",
  unavailable: "Save outcome unknown. Retry the same save.",
  rejected: "Draft rejected. Check the content and referenced media.",
};

type DraftEditorProps = RestoreHandlers &
  Readonly<{
    locked: boolean;
    deletionLocked: boolean;
    onDeletionLock: (locked: boolean) => void;
    onDeleted: () => void;
    draft: Draft;
    initial: DraftFields;
    sharedHead: string | null;
    replace: (draft: Draft, fields: DraftFields) => void;
  }>;

function DraftEditor(props: DraftEditorProps) {
  const { draft, initial, replace, sharedHead } = props;
  const [fields, setFields] = useState(initial);
  const latestFields = useRef(initial);
  const [state, setState] = useState<SaveState>("idle");
  const controller = useRef<DraftAutosave<DraftFields> | null>(null);

  useEffect(() => {
    const autosave = new DraftAutosave(draftFields(draft), draft.draftRevisionId, {
      save: (body, revision, command) => saveDraft(draft, body, revision, command),
      status: setState,
      equal: sameDraftFields,
      newCommand: () => crypto.randomUUID(),
    });
    controller.current = autosave;
    autosave.edit(initial);
    return () => {
      autosave.dispose();
      controller.current = null;
    };
  }, [draft, initial]);

  const change = useCallback((patch: Partial<DraftFields>) => {
    const next = { ...latestFields.current, ...patch };
    latestFields.current = next;
    setFields(next);
    controller.current?.edit(next);
  }, []);

  const currentHeads = useCallback(
    () => ({
      localized: controller.current?.confirmedRevision() ?? null,
      shared: sharedHead,
    }),
    [sharedHead],
  );

  const retry = useCallback(async () => controller.current?.retry(), []);

  return (
    <div>
      <DraftFieldsEditor
        fields={fields}
        locale={draft.locale}
        locked={props.locked || props.deletionLocked}
        onChange={change}
      />
      <PostPublicationPanel
        currentHeads={currentHeads}
        draft={draft}
        editorLocked={props.locked}
        deletionLocked={props.deletionLocked}
        onDeletionLock={props.onDeletionLock}
        onDeleted={props.onDeleted}
        localReady={!props.locked && (state === "idle" || state === "saved")}
        sharedHead={sharedHead}
      />
      <fieldset disabled={props.deletionLocked}>
        <PostHistoryPanel
          currentHeads={currentHeads}
          draft={draft}
          onLock={props.onLock}
          onRestored={props.onRestored}
        />
      </fieldset>
      <output>{messages[state]}</output>
      {state === "unavailable" && (
        <button disabled={props.deletionLocked} onClick={retry} type="button">
          Retry save
        </button>
      )}
      {state === "stale" && <DraftConflictPanel draft={draft} fields={fields} replace={replace} />}
    </div>
  );
}

function PostEditorFields({ registry }: Readonly<{ registry: LocaleRegistry }>) {
  const headingId = useId();
  const [loaded, setLoaded] = useState<
    { draft: Draft; initial: DraftFields; key: string } | undefined
  >(undefined);
  const [shared, setShared] = useState<string | null>(null);
  const replace = useCallback((draft: Draft, initial: DraftFields) => {
    setLoaded({ draft, initial, key: crypto.randomUUID() });
  }, []);

  const restore = useDraftRestore(loaded?.draft, replace, setShared);
  const [deletionLocked, setDeletionLocked] = useState<boolean>(false);
  const { announceDeletion } = restore;
  const onDeleted = useCallback(() => {
    setLoaded(undefined);
    setShared(null);
    announceDeletion();
  }, [announceDeletion]);

  const { error, loading, openDraft } = useDraftOpening(replace, setShared);

  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId}>Edit post draft</h2>
      <output ref={restore.noticeRef} tabIndex={-1}>
        {restore.notice}
      </output>
      {loaded === undefined && (
        <PostListPanel loading={loading} openDraft={openDraft} registry={registry} />
      )}
      {loaded === undefined && (
        <DraftOpenForm error={error} loading={loading} openDraft={openDraft} registry={registry} />
      )}
      {loaded !== undefined && (
        <SharedDraftForm
          draft={loaded.draft}
          key={restore.sharedKey ?? loaded.draft.postId}
          locked={restore.locked || deletionLocked}
          onHead={setShared}
        />
      )}
      {loaded !== undefined && (
        <DraftEditor
          draft={loaded.draft}
          initial={loaded.initial}
          key={loaded.key}
          replace={replace}
          locked={restore.locked}
          deletionLocked={deletionLocked}
          onDeletionLock={setDeletionLocked}
          onDeleted={onDeleted}
          onLock={restore.setLocked}
          onRestored={restore.refresh}
          sharedHead={shared}
        />
      )}
    </section>
  );
}

function useDraftOpening(
  replace: (draft: Draft, fields: DraftFields) => void,
  setShared: (head: string) => void,
) {
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const inFlight = useRef<boolean>(false);
  const openDraft = useCallback(
    async (selector: DraftSelector) => {
      if (inFlight.current) {
        return;
      }
      inFlight.current = true;
      setLoading(true);
      setError("");
      try {
        const draft = await loadDraft(selector);
        if (draft === null) {
          setError("Draft not found in the selected language.");
        } else {
          setShared(draft.sharedDraftRevisionId);
          replace(draft, draftFields(draft));
        }
      } catch {
        setError("Draft unavailable.");
      } finally {
        inFlight.current = false;
        setLoading(false);
      }
    },
    [replace, setShared],
  );

  return { error, loading, openDraft };
}

function EditPostForm() {
  const registry = useLocaleRegistry();
  return registry.data === undefined ? null : <PostEditorFields registry={registry.data} />;
}

export { EditPostForm };
