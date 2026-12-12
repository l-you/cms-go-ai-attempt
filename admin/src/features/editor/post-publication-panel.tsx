"use client";

import { type ChangeEvent, useCallback, useId, useRef, useState } from "react";
import { Card } from "../../components/ui/card.tsx";
import { PostDeletionControl } from "./post-deletion-control.tsx";
import type { Draft } from "./post-draft.ts";
import {
  type PublicationHeads,
  type PublishCommand,
  publicationInput,
  publishPost,
} from "./post-publication.ts";
import { PostUnpublicationControl } from "./post-unpublication-control.tsx";
import { WholePostUnpublicationControl } from "./post-wide-unpublication-control.tsx";

const messages = {
  idle: "",
  publishing: "Publishing…",
  published: "Post published.",
  stale: "A draft changed elsewhere. Reopen it to review the current revisions.",
  rejected: "Publication rejected. Reopen the draft to check its publication state.",
  unavailable: "Publication outcome unknown. Retry the same command.",
};
type State = keyof typeof messages;

function usePublication(draft: Draft, currentHeads: () => PublicationHeads) {
  const [mode, setMode] = useState<PublishCommand["mode"]>(
    draft.sharedPublishedRevisionId === null ? "LOCALE_AND_SHARED" : "LOCALE_ONLY",
  );
  const [heads, setHeads] = useState<PublicationHeads>({
    shared: draft.sharedPublishedRevisionId,
    localized: draft.publishedRevisionId,
  });
  const [state, setState] = useState<State>("idle");
  const [active, setActive] = useState(false);
  const activeRequest = useRef<boolean>(false);
  const pending = useRef<PublishCommand | undefined>(undefined);
  const { shared: sharedPublished, localized: localePublished } = heads;
  const retrying = state === "unavailable";
  const publish = useCallback(async () => {
    if (activeRequest.current || state === "stale") {
      return;
    }
    const input =
      pending.current ??
      publicationInput(
        { ...draft, sharedPublishedRevisionId: sharedPublished },
        currentHeads(),
        mode,
        crypto.randomUUID(),
      );
    if (input === null) {
      return;
    }
    pending.current = input;
    activeRequest.current = true;
    setActive(true);
    setState("publishing");

    const result = await publishPost(input);
    if (result.kind === "published") {
      setHeads({ shared: result.sharedRevisionId, localized: result.localeRevisionId });
    }
    if (result.kind !== "unavailable") {
      pending.current = undefined;
    }
    setState(result.kind);
    setActive(false);
    activeRequest.current = false;
  }, [currentHeads, draft, mode, sharedPublished, state]);
  const acceptWithdrawal = useCallback((latest: PublicationHeads) => {
    setHeads(latest);
    setState("idle");
  }, []);
  return {
    active,
    acceptWithdrawal,
    localePublished,
    mode,
    publish,
    retrying,
    setMode,
    sharedPublished,
    state,
  };
}
type PublicationPanelProps = Readonly<{
  draft: Draft;
  localReady: boolean;
  editorLocked: boolean;
  deletionLocked: boolean;
  onDeletionLock: (locked: boolean) => void;
  onDeleted: () => void;
  sharedHead: string | null;
  currentHeads: () => PublicationHeads;
}>;

function PostPublicationPanel({
  draft,
  localReady,
  editorLocked,
  sharedHead,
  currentHeads,
  deletionLocked,
  onDeletionLock,
  onDeleted,
}: PublicationPanelProps) {
  const heading = useId();
  const [localeLocked, setLocaleLocked] = useState(false);
  const [wholePostLocked, setWholePostLocked] = useState(false);
  const {
    active,
    acceptWithdrawal,
    localePublished,
    mode,
    publish,
    retrying,
    setMode,
    sharedPublished,
    state,
  } = usePublication(draft, currentHeads);
  const withdrawalLocked = localeLocked || wholePostLocked;
  const blocked = deletionLocked || active || withdrawalLocked || state === "stale";
  const withdrawalDisabled =
    deletionLocked || editorLocked || active || retrying || state === "stale";
  return (
    <Card>
      <section aria-labelledby={heading}>
        <h3 id={heading}>Publication</h3>
        <p>
          {draft.locale} · {localePublished === null ? "Unpublished" : "Published"}
        </p>
        <PublicationScope
          disabled={blocked || retrying}
          sharedPublished={sharedPublished}
          mode={mode}
          setMode={setMode}
        />
        {sharedPublished === null && <p>First publication includes the shared details.</p>}
        <button
          disabled={blocked || (!retrying && (!localReady || sharedHead === null))}
          onClick={publish}
          type="button"
        >
          {retrying ? "Retry publication" : "Publish post"}
        </button>
        <output>{withdrawalLocked ? "" : messages[state]}</output>
        <PostUnpublicationControl
          disabled={withdrawalDisabled || wholePostLocked}
          heads={{ shared: sharedPublished, localized: localePublished }}
          onAccepted={acceptWithdrawal}
          onLock={setLocaleLocked}
          target={draft}
        />
        <WholePostUnpublicationControl
          disabled={withdrawalDisabled || localeLocked}
          onAccepted={acceptWithdrawal}
          onLock={setWholePostLocked}
          target={draft}
        />
        <PostDeletionControl
          disabled={
            !deletionLocked &&
            (withdrawalDisabled || withdrawalLocked || !localReady || sharedHead === null)
          }
          onDeleted={onDeleted}
          onLock={onDeletionLock}
          postId={draft.postId}
        />
      </section>
    </Card>
  );
}

function PublicationScope({
  disabled,
  sharedPublished,
  mode,
  setMode,
}: Readonly<{
  disabled: boolean;
  sharedPublished: string | null;
  mode: PublishCommand["mode"];
  setMode: (mode: PublishCommand["mode"]) => void;
}>) {
  const changeMode = useCallback(
    (event: ChangeEvent<HTMLSelectElement>) => {
      if (event.currentTarget.value === "LOCALE_ONLY") {
        setMode("LOCALE_ONLY");
      } else {
        setMode("LOCALE_AND_SHARED");
      }
    },
    [setMode],
  );

  return (
    <label>
      Publish scope
      <select disabled={disabled} onChange={changeMode} value={mode}>
        <option disabled={sharedPublished === null} value="LOCALE_ONLY">
          This language
        </option>
        <option value="LOCALE_AND_SHARED">This language and shared details</option>
      </select>
    </label>
  );
}

export { PostPublicationPanel };
