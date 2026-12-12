"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useEffect, useRef, useState } from "react";
import type { MediaTextScope, MediaTranslationText } from "../../generated/graphql.ts";
import { mediaFileKey } from "./media-file.ts";
import { mediaPageKey } from "./media-index.ts";
import { type MediaTextDetail, type MediaTextHead, mediaTextKey } from "./media-text.ts";
import { MediaTextFields } from "./media-text-fields.tsx";
import { type MediaTextCommand, type MediaTextResult, writeMediaText } from "./write-media-text.ts";

const labels = {
  save: "Save media text",
  add: "Add media translation",
  retry: "Retry media text save",
  reload: "Reload current media text",
  stale: "Media text changed elsewhere. Reload current text before saving.",
  unknown: "Save outcome unknown. Retry the same text.",
  rejected: "Media text could not be saved. Check your access and text.",
  saved: "Media text saved.",
  missing: "This language has no text.",
};

function readText(form: HTMLFormElement): MediaTranslationText | null {
  const values = new FormData(form);
  const alt = values.get("alt");
  const description = values.has("descriptionPresent") ? values.get("description") : null;
  const caption = values.has("captionPresent") ? values.get("caption") : null;
  if (
    typeof alt === "string" &&
    (description === null || typeof description === "string") &&
    (caption === null || typeof caption === "string")
  ) {
    return { alt, description, caption };
  }
  return null;
}

function prepareTextCommand(
  scope: MediaTextScope,
  head: MediaTextHead | null,
  text: MediaTranslationText,
): MediaTextCommand {
  const commandId = crypto.randomUUID();
  if (head === null) {
    return { kind: "add", input: { commandId, scope, text } };
  }
  return {
    kind: "edit",
    input: {
      commandId,
      target: { scope, expectedRevisionId: head.revisionId, expectedVersion: head.version },
      text,
    },
  };
}

function textStatus(result: MediaTextResult | null): string {
  return result === null ? "" : labels[result.kind];
}

function useMediaTextWrite(
  scope: MediaTextScope,
  initial: MediaTextDetail | null,
  blocked: boolean,
) {
  const cache = useQueryClient();
  const [head, setHead] = useState<MediaTextHead | null>(initial?.head ?? null);
  const [result, setResult] = useState<MediaTextResult | null>(null);
  const [busy, setBusy] = useState(false);
  const pending = useRef<MediaTextCommand | null>(null);
  const active = useRef<AbortController | null>(null);
  useEffect(() => () => active.current?.abort(), []);
  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (blocked || active.current !== null || result?.kind === "stale") {
        return;
      }
      let command = pending.current;
      if (command === null) {
        const text = readText(event.currentTarget);
        if (text === null) {
          return;
        }
        command = prepareTextCommand(scope, head, text);
      }
      pending.current = command;
      const controller = new AbortController();
      active.current = controller;
      setBusy(true);
      const outcome = await writeMediaText(command, controller.signal);
      if (controller.signal.aborted) {
        return;
      }
      if (outcome.kind !== "unknown") {
        pending.current = null;
      }
      if (outcome.kind === "saved") {
        setHead(outcome.head);
      }
      if (outcome.kind === "saved" || outcome.kind === "stale") {
        await Promise.all([
          cache.invalidateQueries({ queryKey: [...mediaTextKey, scope] }),
          cache.invalidateQueries({ queryKey: mediaPageKey }),
          cache.invalidateQueries({ queryKey: [...mediaFileKey, { id: scope.id }] }),
        ]);
      }
      if (!controller.signal.aborted) {
        setResult(outcome);
        setBusy(false);
        active.current = null;
      }
    },
    [blocked, cache, head, result, scope],
  );
  return { head, result, busy, submit };
}

function MediaTextForm(
  props: Readonly<{
    scope: MediaTextScope;
    text: MediaTextDetail | null;
    reload: () => Promise<boolean>;
    blocked: boolean;
    lock: (value: boolean) => void;
  }>,
) {
  const { scope, text, reload, blocked, lock } = props;
  const [initialText] = useState(text);
  const state = useMediaTextWrite(scope, initialText, blocked);
  const writeLocked = state.busy || state.result?.kind === "unknown";
  useEffect(() => lock(writeLocked), [lock, writeLocked]);
  useEffect(() => () => lock(false), [lock]);
  const retry = state.result?.kind === "unknown";
  const stale = state.result?.kind === "stale";
  const action = retry ? labels.retry : state.head === null ? labels.add : labels.save;
  return (
    <>
      <p>{state.head === null ? labels.missing : `Translation version ${state.head.version}`}</p>
      <form data-slot="media-text-form" method="post" onSubmit={state.submit}>
        <MediaTextFields text={initialText} locked={blocked || state.busy || retry || stale} />
        <button disabled={blocked || state.busy || stale} type="submit">
          {action}
        </button>
      </form>
      <output>{textStatus(state.result)}</output>
      {stale === true && (
        <button disabled={blocked} onClick={reload} type="button">
          {labels.reload}
        </button>
      )}
    </>
  );
}

export { MediaTextForm };
