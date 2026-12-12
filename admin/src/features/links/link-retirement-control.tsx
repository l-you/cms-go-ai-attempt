"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import { Card } from "../../components/ui/card.tsx";
import type { LinkDetail } from "./external-link-detail.ts";
import { pageKey } from "./external-link-index.ts";
import {
  type RetirementInput,
  type RetirementResult,
  retireExternalLink,
} from "./retire-external-link.ts";

type State =
  | { kind: "confirm" | "sending" | "unknown"; input: RetirementInput }
  | { kind: "idle" | "cancelled" | Exclude<RetirementResult, "unknown"> };

const labels = {
  begin: "Retire external link",
  ask: "Retire this link from public use? Its history will remain available.",
  confirm: "Confirm retire external link",
  cancel: "Cancel retirement",
  retry: "Retry retirement",
};

const messages = {
  idle: "",
  cancelled: "",
  confirm: "",
  sending: "Retiring external link…",
  unknown: "Retirement outcome unknown. Retry the same command.",
  retired: "External link retired.",
  stale: "The link changed. Review the current version before retiring.",
  referenced: "A published post uses this link. Remove the reference or withdraw the publication.",
  rejected: "External link retirement rejected.",
} satisfies Record<State["kind"], string>;

function useLinkRetirement(link: LinkDetail) {
  const { id, head } = link;
  const cache = useQueryClient();
  const [state, setState] = useState<State>({ kind: "idle" });
  const sending = useRef<boolean>(false);
  const begin = useCallback(() => {
    const target = {
      linkId: id,
      expectedRevisionId: head.revisionId,
      expectedVersion: head.version,
    };
    setState({ kind: "confirm", input: { commandId: crypto.randomUUID(), target } });
  }, [id, head]);
  const cancel = useCallback(() => setState({ kind: "cancelled" }), []);
  const send = useCallback(async () => {
    if (sending.current || (state.kind !== "confirm" && state.kind !== "unknown")) {
      return;
    }
    sending.current = true;
    const { input } = state;
    setState({ kind: "sending", input });
    const result = await retireExternalLink(input);
    if (result === "retired") {
      await Promise.all([
        cache.invalidateQueries({ queryKey: ["externalLink", id] }),
        cache.invalidateQueries({ queryKey: ["linkHistory", { id }] }),
        cache.invalidateQueries({ queryKey: pageKey }),
      ]);
    } else if (result === "stale") {
      await cache.invalidateQueries({ queryKey: ["externalLink", id] });
    }
    if (result === "unknown") {
      setState({ kind: result, input });
    } else {
      setState({ kind: result });
    }
    sending.current = false;
  }, [cache, id, state]);

  return { state, begin, cancel, send };
}

function LinkRetirementControl(props: Readonly<{ link: LinkDetail }>) {
  const { link } = props;
  const { state, begin, cancel, send } = useLinkRetirement(link);
  const beginButton = useRef<HTMLButtonElement>(null);
  const cancelButton = useRef<HTMLButtonElement>(null);
  const status = useRef<HTMLOutputElement>(null);
  const { kind } = state;
  useEffect(() => {
    if (kind === "confirm") {
      cancelButton.current?.focus();
    } else if (kind === "cancelled") {
      beginButton.current?.focus();
    } else if (kind !== "idle" && kind !== "sending") {
      status.current?.focus();
    }
  }, [kind]);

  return (
    <div>
      {!link.retired && kind !== "confirm" && kind !== "sending" && kind !== "unknown" && (
        <button onClick={begin} ref={beginButton} type="button">
          {labels.begin}
        </button>
      )}
      {kind === "confirm" && (
        <Card>
          <fieldset aria-label="Confirm external link retirement">
            <p>{labels.ask}</p>
            <button onClick={send} type="button">
              {labels.confirm}
            </button>
            <button onClick={cancel} ref={cancelButton} type="button">
              {labels.cancel}
            </button>
          </fieldset>
        </Card>
      )}
      {kind === "unknown" && (
        <button onClick={send} type="button">
          {labels.retry}
        </button>
      )}
      <output ref={status} tabIndex={-1}>
        {messages[kind]}
      </output>
    </div>
  );
}

export { LinkRetirementControl };
