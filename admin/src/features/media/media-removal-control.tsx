"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import type { DeleteMediaInput } from "../../generated/graphql.ts";
import { mediaFileKey } from "./media-file.ts";
import { mediaPageKey } from "./media-index.ts";
import { mediaTextKey } from "./media-text.ts";
import { type RemovalResult, removeMedia } from "./remove-media.ts";

const labels = {
  start: "Remove media",
  confirmation: "Remove media confirmation",
  confirm: "Confirm media removal",
  cancel: "Cancel media removal",
  retry: "Retry media removal",
  removed: "Media removed from library.",
  referenced: "This media is referenced by retained content or an author.",
  denied: "You do not have permission to remove this media.",
  missing: "This media is no longer available.",
  invalid: "The media could not be removed.",
  conflict: "This removal conflicts with another command.",
  unknown: "Removal outcome unknown. Retry the same removal.",
};
type RemovalProps = Readonly<{
  mediaId: string;
  filename: string;
  disabled: boolean;
  removed: boolean;
  lock: (value: boolean) => void;
  onRemoved: () => void;
}>;

function useMediaRemoval(props: RemovalProps) {
  const { mediaId, disabled, removed, lock, onRemoved } = props;
  const cache = useQueryClient();
  const [input, setInput] = useState<DeleteMediaInput | null>(null);
  const [result, setResult] = useState<RemovalResult | null>(null);
  const [busy, setBusy] = useState(false);
  const active = useRef<AbortController | null>(null);
  const locked = input !== null || busy;
  useEffect(() => lock(locked), [lock, locked]);
  useEffect(
    () => () => {
      active.current?.abort();
      lock(false);
    },
    [lock],
  );
  const start = useCallback(() => {
    if (disabled || removed || busy) {
      return;
    }
    setResult(null);
    setInput({ commandId: crypto.randomUUID(), mediaId });
  }, [disabled, removed, busy, mediaId]);
  const cancel = useCallback(() => {
    setInput(null);
    setResult(null);
  }, []);
  const submit = useCallback(async () => {
    if (input === null || active.current !== null) {
      return;
    }
    const controller = new AbortController();
    active.current = controller;
    setBusy(true);
    const outcome = await removeMedia(input, controller.signal);
    if (controller.signal.aborted) {
      return;
    }
    if (outcome.kind === "removed" || outcome.kind === "missing") {
      onRemoved();
      await Promise.all([
        cache.invalidateQueries({ queryKey: mediaPageKey }),
        cache.invalidateQueries({ queryKey: [...mediaFileKey, { id: mediaId }] }),
        cache.invalidateQueries({ queryKey: [...mediaTextKey, { id: mediaId }] }),
      ]);
    }
    if (!controller.signal.aborted) {
      if (outcome.kind !== "unknown") {
        setInput(null);
      }
      setResult(outcome);
      setBusy(false);
      active.current = null;
    }
  }, [cache, input, mediaId, onRemoved]);
  return { input, result, busy, start, cancel, submit };
}

function MediaRemovalControl(props: RemovalProps) {
  const state = useMediaRemoval(props);
  const confirm = useRef<HTMLButtonElement | null>(null);
  const start = useRef<HTMLButtonElement | null>(null);
  const output = useRef<HTMLOutputElement | null>(null);
  const cancelled = useRef<boolean>(false);
  const cancel = useCallback(() => {
    cancelled.current = true;
    state.cancel();
  }, [state.cancel]);
  useEffect(() => {
    if (state.input !== null) {
      confirm.current?.focus();
    } else if (state.result !== null) {
      output.current?.focus();
    } else if (cancelled.current) {
      start.current?.focus();
      cancelled.current = false;
    }
  }, [state.input, state.result]);
  return (
    <div data-slot="media-removal">
      {!props.removed && state.input === null && (
        <button
          disabled={props.disabled || state.busy}
          onClick={state.start}
          ref={start}
          type="button"
        >
          {labels.start}
        </button>
      )}
      {state.input !== null && (
        <fieldset>
          <legend>{labels.confirmation}</legend>
          <p>{`Remove ${props.filename} from the library?`}</p>
          <button disabled={state.busy} onClick={state.submit} ref={confirm} type="button">
            {state.result?.kind === "unknown" ? labels.retry : labels.confirm}
          </button>
          {state.result?.kind !== "unknown" && (
            <button disabled={state.busy} onClick={cancel} type="button">
              {labels.cancel}
            </button>
          )}
        </fieldset>
      )}
      <output ref={output} tabIndex={-1}>
        {state.result === null ? "" : labels[state.result.kind]}
      </output>
    </div>
  );
}

export { MediaRemovalControl };
