"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useRef, useState } from "react";
import type { LinkDetail } from "./external-link-detail.ts";
import { pageKey } from "./external-link-index.ts";
import type { Scope } from "./link-history.ts";
import {
  type RestoreInput,
  type RestoreResult,
  restoreExternalLink,
} from "./restore-external-link.ts";

const labels = {
  start: "Restore this revision",
  confirm: "Confirm restore",
  retry: "Retry restore",
  cancel: "Cancel restore",
  restored: "Revision restored.",
  stale: "The current revision changed. Review it before restoring again.",
  rejected: "This revision could not be restored.",
  unknown: "Restore outcome unknown. Retry the same command.",
};

type RestoreSelection = Readonly<{
  scope: Scope;
  head: LinkDetail["head"];
  revisionId: string;
}>;

function LinkRestoreButton(props: RestoreSelection) {
  const { scope, head, revisionId } = props;
  const cache = useQueryClient();
  const [input, setInput] = useState<RestoreInput | null>(null);
  const [result, setResult] = useState<RestoreResult | null>(null);
  const [busy, setBusy] = useState<boolean>(false);
  const inFlight = useRef<boolean>(false);
  const start = useCallback(() => {
    setResult(null);
    setInput({
      commandId: crypto.randomUUID(),
      sourceRevisionId: revisionId,
      target: {
        linkId: scope.id,
        locale: scope.locale ?? null,
        expectedRevisionId: head.revisionId,
        expectedVersion: head.version,
      },
    });
  }, [scope, head, revisionId]);
  const cancel = useCallback(() => setInput(null), []);
  const submit = useCallback(async () => {
    if (input === null || inFlight.current) {
      return;
    }
    inFlight.current = true;
    setBusy(true);
    const outcome = await restoreExternalLink(input);
    if (outcome === "restored" || outcome === "stale") {
      await cache.invalidateQueries({ queryKey: ["externalLink", scope.id] });
    }
    if (outcome === "restored") {
      await cache.invalidateQueries({ queryKey: ["linkHistory", { id: scope.id }] });
      await cache.invalidateQueries({ queryKey: pageKey });
    }
    if (outcome !== "unknown") {
      setInput(null);
    }
    setResult(outcome);
    setBusy(false);
    inFlight.current = false;
  }, [cache, input, scope.id]);
  let { confirm } = labels;
  if (result === "unknown") {
    confirm = labels.retry;
  }
  return (
    <div>
      {input === null && revisionId !== head.revisionId && (
        <button onClick={start} type="button">
          {labels.start}
        </button>
      )}
      {input !== null && (
        <button disabled={busy} onClick={submit} type="button">
          {confirm}
        </button>
      )}
      {input !== null && result !== "unknown" && (
        <button disabled={busy} onClick={cancel} type="button">
          {labels.cancel}
        </button>
      )}
      {result !== null && <output>{labels[result]}</output>}
    </div>
  );
}

export { LinkRestoreButton };
