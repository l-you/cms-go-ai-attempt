"use client";

import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useCallback, useRef, useState } from "react";
import type { LinkDetail, LinkSelector } from "./external-link-detail.ts";
import { pageKey } from "./external-link-index.ts";
import {
  type LinkWriteCommand,
  type LinkWriteResult,
  writeExternalLink,
} from "./write-external-link.ts";

type EditScope = "target" | "translation";
type LinkHead = LinkDetail["head"];

const titleLabels = {
  title: "Translation title",
  save: "Save title",
  retry: "Retry title save",
  stale: "The title changed elsewhere. Review the current title before saving.",
  rejected: "The title could not be saved.",
  unavailable: "Save outcome unknown. Retry the same command.",
  review: "Use current version for next save",
  add: "Add translation",
};

const targetLabels = {
  title: "Target URL",
  save: "Save URL",
  retry: "Retry URL save",
  stale: "The URL changed elsewhere. Review the current URL before saving.",
  rejected: "The URL could not be saved.",
  unavailable: titleLabels.unavailable,
  review: titleLabels.review,
  add: titleLabels.add,
};

function status(result: LinkWriteResult | null, labels: typeof titleLabels): string {
  switch (result?.kind) {
    case "stale":
      return labels.stale;
    case "rejected":
      return labels.rejected;
    case "unavailable":
      return labels.unavailable;
    default:
      return "";
  }
}

function prepareCommand(
  selector: LinkSelector,
  scope: EditScope,
  head: LinkHead | null,
  text: string,
): LinkWriteCommand | undefined {
  const { id: linkId, locale } = selector;
  const commandId = crypto.randomUUID();
  if (head === null) {
    if (scope === "translation") {
      return { kind: "add", input: { commandId, linkId, locale, title: text } };
    }
    return;
  }

  const target = { linkId, expectedRevisionId: head.revisionId, expectedVersion: head.version };
  if (scope === "target") {
    return { kind: "target", input: { commandId, target, targetUrl: text } };
  }
  return { kind: "title", input: { commandId, target: { ...target, locale }, title: text } };
}

function LinkEditForm(
  props: Readonly<{
    selector: LinkSelector;
    scope: EditScope;
    head: LinkHead | null;
    value: string;
  }>,
) {
  const { selector, scope, head, value } = props;
  const { id } = selector;
  let labels = titleLabels;
  if (scope === "target") {
    labels = targetLabels;
  }
  const cache = useQueryClient();
  const [result, setResult] = useState<LinkWriteResult | null>(null);
  const [busy, setBusy] = useState(false);
  const base = useRef<LinkHead | null>(head);
  const pending = useRef<LinkWriteCommand | undefined>(undefined);
  const inFlight = useRef<boolean>(false);

  const submit = useCallback(
    async (event: SubmitEvent<HTMLFormElement>) => {
      event.preventDefault();
      const text = new FormData(event.currentTarget).get("value");
      if (inFlight.current || result?.kind === "stale") {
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
      const outcome = await writeExternalLink(command);
      if (outcome.kind !== "unavailable") {
        pending.current = undefined;
      }
      if (outcome.kind === "saved") {
        base.current = outcome.head;
        await cache.invalidateQueries({ queryKey: pageKey });
        await cache.invalidateQueries({ queryKey: ["linkHistory", { id }] });
      }
      if (outcome.kind === "saved" || outcome.kind === "stale") {
        await cache.invalidateQueries({ queryKey: ["externalLink", id] });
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
    <LinkEditControls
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

function LinkEditControls(
  props: Readonly<{
    busy: boolean;
    result: LinkWriteResult | null;
    review: () => void;
    submit: (event: SubmitEvent<HTMLFormElement>) => Promise<void>;
    head: LinkHead | null;
    labels: typeof titleLabels;
    scope: EditScope;
    value: string;
  }>,
) {
  const { busy, head, labels, result, review, scope, submit, value } = props;
  const retry = result?.kind === "unavailable";
  const stale = result?.kind === "stale";
  let action = labels.save;
  if (head === null) {
    action = labels.add;
  }
  if (retry) {
    action = labels.retry;
  }
  let inputType = "text";
  if (scope === "target") {
    inputType = "url";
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
          type={inputType}
        />
      </label>
      <button disabled={busy || stale} type="submit">
        {action}
      </button>
      {result?.kind === "stale" && (
        <button
          disabled={head === null || BigInt(head.version) < BigInt(result.head.version)}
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

export { LinkEditForm };
