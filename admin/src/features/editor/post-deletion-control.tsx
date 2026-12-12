"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import {
  type DeleteCommand,
  type DeletionResult,
  deletePost,
  loadDeletionToken,
} from "./post-deletion.ts";

type Props = Readonly<{
  postId: string;
  disabled: boolean;
  onLock: (locked: boolean) => void;
  onDeleted: () => void;
}>;

type State =
  | { kind: "confirm" | "unavailable"; input: DeleteCommand }
  | { kind: "idle" | "cancelled" | "loading" | "working" | "loadFailed" }
  | { kind: Exclude<DeletionResult, "unavailable"> };

const messages = {
  idle: "",
  cancelled: "",
  confirm: "",
  loading: "Reading the current post state…",
  working: "Deleting post…",
  loadFailed: "Could not read the current post. Try again.",
  unavailable: "Deletion outcome unknown. Retry the same command.",
  deleted: "",
  stale: "The post changed. Review the current state before deleting.",
  referenced: "This post is linked from a retained revision.",
  rejected: "Post deletion rejected.",
} satisfies Record<State["kind"], string>;

function usePostDeletion({ postId, onLock, onDeleted }: Props) {
  const [state, setState] = useState<State>({ kind: "idle" });
  const active = useRef<boolean>(false);
  const begin = useCallback(async () => {
    if (active.current) {
      return;
    }
    active.current = true;
    onLock(true);
    setState({ kind: "loading" });
    try {
      const expectedState = await loadDeletionToken(postId);
      if (expectedState === null) {
        setState({ kind: "rejected" });
        onLock(false);
      } else {
        const input = { commandId: crypto.randomUUID(), postId, expectedState };
        setState({ kind: "confirm", input });
      }
    } catch {
      setState({ kind: "loadFailed" });
      onLock(false);
    } finally {
      active.current = false;
    }
  }, [postId, onLock]);

  const cancel = useCallback(() => {
    setState({ kind: "cancelled" });
    onLock(false);
  }, [onLock]);

  const commit = useCallback(async () => {
    if (active.current || (state.kind !== "confirm" && state.kind !== "unavailable")) {
      return;
    }
    active.current = true;
    const { input } = state;
    setState({ kind: "working" });
    const result = await deletePost(input);
    active.current = false;
    if (result === "unavailable") {
      setState({ kind: result, input });
      return;
    }
    setState({ kind: result });
    onLock(false);
    if (result === "deleted") {
      onDeleted();
    }
  }, [onDeleted, onLock, state]);

  return { state, begin, cancel, commit };
}

function PostDeletionControl(props: Props) {
  const { disabled } = props;
  const { state, begin, cancel, commit } = usePostDeletion(props);
  const cancelButton = useRef<HTMLButtonElement>(null);
  const beginButton = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (state.kind === "confirm") {
      cancelButton.current?.focus();
    }
    if (state.kind === "cancelled") {
      beginButton.current?.focus();
    }
  }, [state.kind]);

  const canBegin =
    state.kind !== "confirm" &&
    state.kind !== "loading" &&
    state.kind !== "working" &&
    state.kind !== "unavailable" &&
    state.kind !== "deleted";
  return (
    <div>
      {canBegin ? (
        <button disabled={disabled} onClick={begin} ref={beginButton} type="button">
          Delete post
        </button>
      ) : null}
      {state.kind === "confirm" && (
        <fieldset aria-label="Confirm post deletion">
          <p>Delete this post, including all drafts and public languages?</p>
          <button disabled={disabled} onClick={commit} type="button">
            Confirm delete post
          </button>
          <button onClick={cancel} ref={cancelButton} type="button">
            Cancel
          </button>
        </fieldset>
      )}
      {state.kind === "unavailable" && (
        <button disabled={disabled} onClick={commit} type="button">
          Retry post deletion
        </button>
      )}
      <output>{messages[state.kind]}</output>
    </div>
  );
}

export { PostDeletionControl };
