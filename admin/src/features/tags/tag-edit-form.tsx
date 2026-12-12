"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useRef, useState } from "react";
import { invalidateTag } from "./tag-cache.ts";
import type { TagDetail, TagSelector } from "./tag-detail.ts";
import { type TagWriteCommand, type TagWriteResult, writeTag } from "./write-tag.ts";

type EditScope = "identifier" | "translation";
type TagHead = TagDetail["head"];

const titleLabels = {
  title: "Tag translation title",
  save: "Save tag title",
  retry: "Retry tag title save",
  stale: "The tag title changed elsewhere. Review the current title.",
  rejected: "The tag title could not be saved.",
  unavailable: "Save outcome unknown. Retry the same command.",
  review: "Use current tag version for next save",
  add: "Add tag translation",
};

const targetLabels = {
  title: "Tag identifier value",
  save: "Save tag identifier",
  retry: "Retry tag identifier save",
  stale: "The tag identifier changed elsewhere. Review the current identifier.",
  rejected: "The tag identifier could not be saved.",
  unavailable: titleLabels.unavailable,
  review: titleLabels.review,
  add: titleLabels.add,
};

function status(result: TagWriteResult | null, labels: typeof titleLabels): string {
  switch (result?.__typename) {
    case "TagWriteStale":
      return labels.stale;
    case "TagWriteRejected":
    case "TagWriteInvalidInput":
    case "CommandConflict":
      return labels.rejected;
    case "Unavailable":
      return labels.unavailable;
    default:
      return "";
  }
}

function prepareCommand(
  selector: TagSelector,
  scope: EditScope,
  head: TagHead | null,
  text: string,
): TagWriteCommand | undefined {
  const { id: tagId, locale } = selector;
  const commandId = crypto.randomUUID();
  if (head === null) {
    if (scope === "translation") {
      return { kind: "add", input: { commandId, tagId, locale, title: text } };
    }
    return;
  }

  const target = { tagId, expectedRevisionId: head.revisionId, expectedVersion: head.version };
  if (scope === "identifier") {
    return { kind: "identifier", input: { commandId, target, identifier: text } };
  }
  return { kind: "title", input: { commandId, target: { ...target, locale }, title: text } };
}

function TagEditForm(
  props: Readonly<{
    selector: TagSelector;
    scope: EditScope;
    head: TagHead | null;
    value: string;
  }>,
) {
  const { selector, scope, head, value } = props;
  const { id } = selector;
  let labels = titleLabels;
  if (scope === "identifier") {
    labels = targetLabels;
  }
  const cache = useQueryClient();
  const [result, setResult] = useState<TagWriteResult | null>(null);
  const [busy, setBusy] = useState(false);
  const base = useRef<TagHead | null>(head);
  const pending = useRef<TagWriteCommand | undefined>(undefined);
  const inFlight = useRef<boolean>(false);

  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      const text = new FormData(event.currentTarget).get("value");
      if (inFlight.current || result?.__typename === "TagWriteStale") {
        return;
      }
      let command = pending.current;
      if (command === undefined && typeof text === "string") {
        command = prepareCommand(selector, scope, base.current, text);
      }
      if (command === undefined) {
        return;
      }
      pending.current = command;
      inFlight.current = true;
      setBusy(true);
      const outcome = await writeTag(command);
      if (outcome.__typename !== "Unavailable") {
        pending.current = undefined;
      }
      if (outcome.__typename === "TagWriteAccepted") {
        base.current = outcome.head;
        await invalidateTag(cache, id);
      }
      if (outcome.__typename === "TagWriteAccepted" || outcome.__typename === "TagWriteStale") {
        await cache.invalidateQueries({ queryKey: ["tag", id] });
      }
      setResult(outcome);
      setBusy(false);
      inFlight.current = false;
    },
    [cache, id, result, scope, selector],
  );

  const review = useCallback(() => {
    base.current = head;
    setResult(null);
  }, [head]);

  return (
    <TagEditControls
      busy={busy}
      result={result}
      review={review}
      submit={submit}
      head={head}
      labels={labels}
      scope={scope}
      value={value}
    />
  );
}

function TagEditControls(
  props: Readonly<{
    busy: boolean;
    result: TagWriteResult | null;
    review: () => void;
    submit: (event: SubmitEvent<HTMLFormElement>) => Promise<void>;
    head: TagHead | null;
    labels: typeof titleLabels;
    scope: EditScope;
    value: string;
  }>,
) {
  const { busy, head, labels, result, review, submit, value } = props;
  const retry = result?.__typename === "Unavailable";
  const stale = result?.__typename === "TagWriteStale";
  let action = labels.save;
  if (head === null) {
    action = labels.add;
  }
  if (retry) {
    action = labels.retry;
  }
  return (
    <form method="post" onSubmit={submit}>
      <label>
        {labels.title}
        <input
          defaultValue={value}
          disabled={busy || retry}
          name="value"
          required={true}
          type="text"
        />
      </label>
      <button disabled={busy || stale} type="submit">
        {action}
      </button>
      {result?.__typename === "TagWriteStale" && (
        <button
          disabled={head === null || BigInt(head.version) < BigInt(result.current.version)}
          onClick={review}
          type="button"
        >
          {labels.review}
        </button>
      )}
      <output>{status(result, labels)}</output>
    </form>
  );
}

export { TagEditForm };
