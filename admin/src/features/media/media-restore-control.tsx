"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import type { MediaTextScope, RestoreMediaTranslationInput } from "../../generated/graphql.ts";
import { mediaFileKey } from "./media-file.ts";
import { mediaHistoryKey } from "./media-history.ts";
import { mediaPageKey } from "./media-index.ts";
import { type MediaTextHead, mediaTextKey } from "./media-text.ts";
import { type MediaTextResult, writeMediaText } from "./write-media-text.ts";

const labels = {
  start: "Restore media revision",
  confirm: "Confirm media restore",
  cancel: "Cancel media restore",
  retry: "Retry media restore",
  review: "Reload before media restore",
  saved: "Media revision restored.",
  stale: "Current media text changed. Review it before restoring.",
  rejected: "This media revision could not be restored.",
  unknown: "Restore outcome unknown. Retry the same revision.",
  warning: "Restoring replaces all localized text and discards unsaved changes.",
};

type RestoreProps = Readonly<{
  scope: MediaTextScope;
  head: MediaTextHead;
  revisionId: string;
  disabled: boolean;
  lock: (value: boolean) => void;
  reload: () => Promise<boolean>;
}>;

function useRestoreMedia(props: RestoreProps) {
  const { scope, head, revisionId, disabled, reload, lock } = props;
  const cache = useQueryClient();
  const [input, setInput] = useState<RestoreMediaTranslationInput | null>(null);
  const [result, setResult] = useState<MediaTextResult | null>(null);
  const [busy, setBusy] = useState(false);
  const active = useRef<AbortController | null>(null);
  const locked = input !== null || busy || result?.kind === "stale";
  useEffect(() => lock(locked), [lock, locked]);
  useEffect(
    () => () => {
      active.current?.abort();
      lock(false);
    },
    [lock],
  );
  const start = useCallback(() => {
    if (disabled || busy || result?.kind === "stale") {
      return;
    }
    setResult(null);
    setInput({
      commandId: crypto.randomUUID(),
      sourceRevisionId: revisionId,
      target: { scope, expectedRevisionId: head.revisionId, expectedVersion: head.version },
    });
  }, [disabled, busy, head, result, revisionId, scope]);
  const cancel = useCallback(() => {
    setInput(null);
    setResult(null);
  }, []);
  const review = useCallback(async () => {
    setBusy(true);
    if (await reload()) {
      setResult(null);
    }
    setBusy(false);
  }, [reload]);
  const submit = useCallback(async () => {
    if (input === null || active.current !== null) {
      return;
    }
    const controller = new AbortController();
    active.current = controller;
    setBusy(true);
    const outcome = await writeMediaText({ kind: "restore", input }, controller.signal);
    if (controller.signal.aborted) {
      return;
    }
    if (outcome.kind === "saved") {
      await Promise.all([
        cache.invalidateQueries({ queryKey: [...mediaHistoryKey, scope] }),
        cache.invalidateQueries({ queryKey: mediaPageKey }),
        cache.invalidateQueries({ queryKey: [...mediaFileKey, { id: scope.id }] }),
      ]);
      await reload();
    } else if (outcome.kind === "stale") {
      await cache.invalidateQueries({ queryKey: [...mediaTextKey, scope] });
    }
    if (!controller.signal.aborted) {
      if (outcome.kind !== "unknown") {
        setInput(null);
      }
      setResult(outcome);
      setBusy(false);
      active.current = null;
    }
  }, [cache, input, reload, scope]);
  return { input, result, busy, start, cancel, review, submit };
}

function MediaRestoreControl(props: RestoreProps) {
  const state = useRestoreMedia(props);
  const confirm = useRef<HTMLButtonElement | null>(null);
  const output = useRef<HTMLOutputElement | null>(null);
  useEffect(() => {
    if (state.input !== null) {
      confirm.current?.focus();
    } else if (state.result !== null) {
      output.current?.focus();
    }
  }, [state.input, state.result]);
  const message = state.result === null ? "" : labels[state.result.kind];
  const stale = state.result?.kind === "stale";
  return (
    <div>
      {state.input === null && props.revisionId !== props.head.revisionId && stale !== true && (
        <button disabled={props.disabled || state.busy} onClick={state.start} type="button">
          {labels.start}
        </button>
      )}
      {state.input !== null && (
        <>
          <p>{labels.warning}</p>
          <button disabled={state.busy} onClick={state.submit} ref={confirm} type="button">
            {state.result?.kind === "unknown" ? labels.retry : labels.confirm}
          </button>
          {state.result?.kind !== "unknown" && (
            <button disabled={state.busy} onClick={state.cancel} type="button">
              {labels.cancel}
            </button>
          )}
        </>
      )}
      {stale === true && (
        <button disabled={state.busy} onClick={state.review} type="button">
          {labels.review}
        </button>
      )}
      <output ref={output} tabIndex={-1}>
        {message}
      </output>
    </div>
  );
}

export { MediaRestoreControl };
