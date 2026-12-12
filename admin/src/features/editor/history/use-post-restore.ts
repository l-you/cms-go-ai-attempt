import { useCallback, useRef, useState } from "react";
import type { HistoryScope } from "./post-history.ts";
import {
  type Comparison,
  type RestoreCommand,
  type RestoreResult,
  restoreInput,
  restorePost,
} from "./post-restore.ts";

type RestoreState = RestoreResult["kind"] | "idle" | "restoring" | "refresh-failed";
type RestoreHandlers = Readonly<{
  onLock: (locked: boolean) => void;
  onRestored: (scope: HistoryScope, revisionId: string) => Promise<boolean>;
}>;
type RestoreOptions = RestoreHandlers &
  Readonly<{
    scope: HistoryScope;
    comparison: Comparison | null;
    current: () => string | null;
  }>;

function usePostRestore({ scope, comparison, current, onLock, onRestored }: RestoreOptions) {
  const pending = useRef<RestoreCommand | null>(null);
  const active = useRef<boolean>(false);
  const [state, setState] = useState<RestoreState>("idle");

  const restore = useCallback(async () => {
    if (active.current || comparison === null) {
      return;
    }
    const command =
      pending.current ?? restoreInput(scope, current(), comparison, crypto.randomUUID());
    if (command === null) {
      setState("stale");
      return;
    }
    pending.current = command;
    active.current = true;
    onLock(true);
    setState("restoring");
    const result = await restorePost(command);
    if (result.kind === "unavailable") {
      setState(result.kind);
      active.current = false;
      return;
    }
    pending.current = null;
    if (result.kind === "restored") {
      const refreshed = await onRestored(scope, result.revisionId);
      if (refreshed) {
        onLock(false);
      } else {
        setState("refresh-failed");
      }
    } else {
      setState(result.kind);
      onLock(false);
    }
    active.current = false;
  }, [comparison, current, scope, onLock, onRestored]);

  return { restore, state, setState };
}

export type { RestoreHandlers, RestoreState };
export { usePostRestore };
