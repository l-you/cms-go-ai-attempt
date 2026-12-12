"use client";

import { useCallback, useRef, useState } from "react";
import { type Draft, loadDraft } from "./post-draft.ts";
import type { PublicationHeads } from "./post-publication.ts";
import {
  loadWidePublication,
  unpublishWholePost,
  type WidePublication,
  type WideUnpublishCommand,
  wideUnpublicationInput,
} from "./post-wide-unpublication.ts";

type Target = Pick<Draft, "postId" | "locale">;
type Props = Readonly<{
  target: Target;
  disabled: boolean;
  onLock: (locked: boolean) => void;
  onAccepted: (heads: PublicationHeads) => void;
}>;

type State =
  | { kind: "confirm"; snapshot: WidePublication; input: WideUnpublishCommand }
  | { kind: "unavailable"; input: WideUnpublishCommand }
  | {
      kind:
        | "idle"
        | "loading"
        | "empty"
        | "loadFailed"
        | "working"
        | "unpublished"
        | "stale"
        | "rejected";
    };

const messages = {
  idle: "",
  loading: "Reading published languages…",
  empty: "This post has no published languages.",
  loadFailed: "Could not read the published languages. Try again.",
  confirm: "",
  working: "Unpublishing entire post…",
  unavailable: "Whole-post withdrawal outcome unknown. Retry the same command.",
  unpublished: "Whole-post withdrawal accepted.",
  stale: "Publication changed elsewhere. Review the published languages again.",
  rejected: "Whole-post withdrawal rejected.",
} satisfies Record<State["kind"], string>;

async function runWideWithdrawal(
  input: WideUnpublishCommand,
  target: Target,
  onAccepted: Props["onAccepted"],
): Promise<State> {
  const result = await unpublishWholePost(input);
  if (result === "unavailable") {
    return { kind: "unavailable", input };
  }
  if (result !== "unpublished") {
    return { kind: result };
  }
  try {
    const draft = await loadDraft({ postId: target.postId, locale: target.locale });
    if (draft === null) {
      return { kind: "unavailable", input };
    }
    onAccepted({ shared: draft.sharedPublishedRevisionId, localized: draft.publishedRevisionId });
    return { kind: "unpublished" };
  } catch {
    return { kind: "unavailable", input };
  }
}

function useWideWithdrawal({ target, onLock, onAccepted }: Props) {
  const [state, setState] = useState<State>({ kind: "idle" });
  const running = useRef<boolean>(false);

  const begin = useCallback(async () => {
    if (running.current) {
      return;
    }
    running.current = true;
    onLock(true);
    setState({ kind: "loading" });
    try {
      const snapshot = await loadWidePublication(target.postId);
      if (snapshot === null) {
        setState({ kind: "empty" });
        onLock(false);
      } else {
        const input = wideUnpublicationInput(snapshot, crypto.randomUUID());
        setState({ kind: "confirm", snapshot, input });
      }
    } catch {
      setState({ kind: "loadFailed" });
      onLock(false);
    } finally {
      running.current = false;
    }
  }, [target.postId, onLock]);

  const cancel = useCallback(() => {
    setState({ kind: "idle" });
    onLock(false);
  }, [onLock]);

  const confirm = useCallback(async () => {
    if (running.current || (state.kind !== "confirm" && state.kind !== "unavailable")) {
      return;
    }
    running.current = true;
    setState({ kind: "working" });
    const result = await runWideWithdrawal(state.input, target, onAccepted);
    if (result.kind !== "unavailable") {
      onLock(false);
    }
    setState(result);
    running.current = false;
  }, [state, target, onAccepted, onLock]);

  return { state, begin, confirm, cancel };
}

function WholePostUnpublicationControl(props: Props) {
  const { disabled } = props;
  const { state, begin, cancel, confirm } = useWideWithdrawal(props);
  const canBegin =
    state.kind !== "confirm" &&
    state.kind !== "loading" &&
    state.kind !== "working" &&
    state.kind !== "unavailable";
  return (
    <div>
      {canBegin ? (
        <button disabled={disabled} onClick={begin} type="button">
          Unpublish entire post
        </button>
      ) : null}
      {state.kind === "confirm" && (
        <fieldset aria-label="Confirm whole-post withdrawal">
          <p>
            Remove all published languages from the public site? Drafts and history stay available.
          </p>
          <ul>
            {state.snapshot.locales.map(({ locale, enabled }) => (
              <li key={locale}>
                {locale}
                {!enabled && " (disabled)"}
              </li>
            ))}
          </ul>
          <button disabled={disabled} onClick={confirm} type="button">
            Confirm unpublish entire post
          </button>
          <button onClick={cancel} type="button">
            Cancel
          </button>
        </fieldset>
      )}
      {state.kind === "unavailable" && (
        <button disabled={disabled} onClick={confirm} type="button">
          Retry whole-post withdrawal
        </button>
      )}
      <output>{messages[state.kind]}</output>
    </div>
  );
}

export { WholePostUnpublicationControl };
