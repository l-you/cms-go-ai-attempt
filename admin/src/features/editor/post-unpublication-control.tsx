"use client";

import { useCallback, useRef, useState } from "react";
import { type Draft, loadDraft } from "./post-draft.ts";
import type { PublicationHeads } from "./post-publication.ts";
import {
  type UnpublicationResult,
  type UnpublishCommand,
  unpublicationInput,
  unpublishPost,
} from "./post-unpublication.ts";

type Target = Pick<Draft, "postId" | "locale">;
type State = "idle" | "confirm" | "working" | UnpublicationResult;

type Controls = Readonly<{
  target: Target;
  heads: PublicationHeads;
  disabled: boolean;
  onLock: (locked: boolean) => void;
  onAccepted: (heads: PublicationHeads) => void;
}>;

const messages = {
  idle: "",
  confirm: "",
  working: "Unpublishing…",
  unpublished: "Withdrawal accepted.",
  stale: "Publication changed elsewhere. Reopen the draft to review it.",
  rejected: "Withdrawal rejected. Reopen the draft to check its publication state.",
  unavailable: "Withdrawal outcome unknown. Retry the same command.",
} satisfies Record<State, string>;

async function confirmUnpublication(
  input: UnpublishCommand,
  onAccepted: Controls["onAccepted"],
): Promise<UnpublicationResult> {
  const result = await unpublishPost(input);
  if (result !== "unpublished") {
    return result;
  }
  try {
    const current = await loadDraft({ postId: input.postId, locale: input.locale });
    if (current === null) {
      return "unavailable";
    }
    onAccepted({
      shared: current.sharedPublishedRevisionId,
      localized: current.publishedRevisionId,
    });
    return result;
  } catch {
    return "unavailable";
  }
}

function useUnpublication({ target, heads, onLock, onAccepted }: Controls) {
  const [state, setState] = useState<State>("idle");
  const pending = useRef<UnpublishCommand | null>(null);
  const running = useRef(false);

  const begin = useCallback(() => {
    const input = unpublicationInput(target, heads, crypto.randomUUID());
    if (input !== null) {
      pending.current = input;
      onLock(true);
      setState("confirm");
    }
  }, [target, heads, onLock]);

  const cancel = useCallback(() => {
    pending.current = null;
    onLock(false);
    setState("idle");
  }, [onLock]);

  const confirm = useCallback(async () => {
    const input = pending.current;
    if (input === null || running.current) {
      return;
    }
    running.current = true;
    setState("working");
    const result = await confirmUnpublication(input, onAccepted);
    running.current = false;
    if (result !== "unavailable") {
      pending.current = null;
    }
    if (result === "unpublished") {
      onLock(false);
    }
    setState(result);
  }, [onAccepted, onLock]);

  return { state, begin, cancel, confirm };
}

function PostUnpublicationControl(controls: Controls) {
  const { heads, disabled, target } = controls;
  const { state, begin, cancel, confirm } = useUnpublication(controls);
  return (
    <div>
      {heads.localized !== null && (state === "idle" || state === "unpublished") && (
        <button disabled={disabled} onClick={begin} type="button">
          Unpublish {target.locale}
        </button>
      )}
      {state === "confirm" && (
        <fieldset aria-label={`Confirm withdrawal of ${target.locale}`}>
          <p>Remove {target.locale} from the public site? Its draft and history stay available.</p>
          <button disabled={disabled} onClick={confirm} type="button">
            Confirm unpublish
          </button>
          <button onClick={cancel} type="button">
            Cancel
          </button>
        </fieldset>
      )}
      {state === "unavailable" && (
        <button disabled={disabled} onClick={confirm} type="button">
          Retry withdrawal
        </button>
      )}
      <output>{messages[state]}</output>
    </div>
  );
}

export { PostUnpublicationControl };
