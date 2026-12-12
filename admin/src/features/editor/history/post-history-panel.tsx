"use client";

import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { type ChangeEvent, useCallback, useId, useState } from "react";
import { Card } from "../../../components/ui/card.tsx";
import type { Draft } from "../post-draft.ts";
import type { PublicationHeads } from "../post-publication.ts";
import { type HistoryScope, readPostHistory, readPostRevision } from "./post-history.ts";
import { PostHistoryComparison } from "./post-history-comparison.tsx";
import type { Comparison } from "./post-restore.ts";
import { type RestoreHandlers, type RestoreState, usePostRestore } from "./use-post-restore.ts";

type HistoryPanelProps = RestoreHandlers &
  Readonly<{
    draft: Draft;
    currentHeads: () => PublicationHeads;
  }>;

const messages: Readonly<Record<RestoreState, string>> = {
  idle: "",
  restoring: "Restoring revision…",
  restored: "Revision restored as a new draft.",
  stale: "A draft changed. Reload it and compare again.",
  "slug-taken": "The historical slug now belongs to another post.",
  "source-unavailable": "This historical revision is unavailable.",
  rejected: "Restore rejected.",
  unavailable: "Restore outcome unknown. Retry the same command.",
  "refresh-failed": "Revision restored. Reload the page to open the current draft.",
};
const emptyCursor: string | null = null;

function PostHistoryPanel(props: HistoryPanelProps) {
  const heading = useId();
  const [visible, setVisible] = useState<boolean>(false);
  const [shared, setShared] = useState<boolean>(false);
  const show = useCallback(() => setVisible(true), []);
  const changeScope = useCallback((event: ChangeEvent<HTMLSelectElement>) => {
    setShared(event.currentTarget.value === "shared");
  }, []);
  const [disabled, setDisabled] = useState<boolean>(false);
  const lock = useCallback(
    (next: boolean) => {
      setDisabled(next);
      props.onLock(next);
    },
    [props.onLock],
  );

  return (
    <Card>
      <section aria-labelledby={heading}>
        <h3 id={heading}>Revision history</h3>
        {!visible && (
          <button onClick={show} type="button">
            Show revision history
          </button>
        )}
        {visible === true && (
          <>
            <label>
              History scope
              <select
                disabled={disabled}
                onChange={changeScope}
                value={shared ? "shared" : "locale"}
              >
                <option value="locale">Current language</option>
                <option value="shared">Shared details</option>
              </select>
            </label>
            <HistoryScopePanel
              currentHeads={props.currentHeads}
              draft={props.draft}
              key={String(shared)}
              onLock={lock}
              onRestored={props.onRestored}
              shared={shared}
            />
          </>
        )}
      </section>
    </Card>
  );
}

function useHistoryScope(
  scope: HistoryScope,
  current: () => string | null,
  handlers: RestoreHandlers,
) {
  const [comparison, setComparison] = useState<Comparison | null>(null);
  const [unsaved, setUnsaved] = useState<boolean>(false);
  const { restore, state, setState } = usePostRestore({ scope, comparison, current, ...handlers });
  const history = useInfiniteQuery({
    queryKey: ["post-history", scope],
    initialPageParam: emptyCursor,
    queryFn: ({ pageParam, signal }) => readPostHistory(scope, pageParam, signal),
    getNextPageParam: (page) => {
      if (page.hasNextPage) {
        return page.endCursor;
      }
    },
    retry: false,
  });
  const snapshots = useQuery({
    queryKey: ["post-history-comparison", scope, comparison],
    enabled: comparison !== null,
    queryFn: ({ signal }) => {
      if (comparison === null) {
        throw new Error("No revision selected");
      }
      return Promise.all([
        readPostRevision({ scope, revisionId: comparison.head }, signal),
        readPostRevision({ scope, revisionId: comparison.source }, signal),
      ]);
    },
    retry: false,
  });

  const choose = useCallback(
    (event: ChangeEvent<HTMLSelectElement>) => {
      const source = event.currentTarget.value;
      const head = current();
      setState("idle");
      setUnsaved(head === null && source !== "");
      if (head === null || source === "" || head === source) {
        setComparison(null);
        return;
      }
      setComparison({ head, source });
    },
    [current, setState],
  );
  const more = useCallback(async () => history.fetchNextPage(), [history.fetchNextPage]);
  return { choose, comparison, history, more, restore, snapshots, state, unsaved };
}

function HistoryScopePanel(props: HistoryPanelProps & Readonly<{ shared: boolean }>) {
  const { currentHeads, draft, onLock, onRestored, shared } = props;
  const scope = { postId: draft.postId, locale: shared ? null : draft.locale };
  const current = useCallback(() => {
    const heads = currentHeads();
    if (heads.localized === null || heads.shared === null) {
      return null;
    }
    return shared ? heads.shared : heads.localized;
  }, [currentHeads, shared]);
  const { choose, comparison, history, more, restore, snapshots, state, unsaved } = useHistoryScope(
    scope,
    current,
    { onLock, onRestored },
  );
  const locked = state === "restoring" || state === "unavailable" || state === "refresh-failed";
  const source = history.data?.pages
    .flatMap((page) => page.entries)
    .find((entry) => entry.revisionId === comparison?.source);

  return (
    <div>
      {history.isPending === true && <output>Loading revisions…</output>}
      {history.isError === true && <output>Revision history unavailable.</output>}
      {history.data !== undefined && (
        <label>
          Revision to compare
          <select
            data-slot="post-history-picker"
            disabled={locked}
            onChange={choose}
            value={comparison?.source ?? ""}
          >
            <option value="">Select a revision</option>
            {history.data.pages
              .flatMap((page) => page.entries)
              .map((entry) => (
                <option key={entry.revisionId} value={entry.revisionId}>
                  {entry.sequence} · {entry.saveKind} · {entry.origin}
                  {entry.isCurrentDraft === true && " · Current draft"}
                  {entry.isCurrentPublished === true && " · Published"}
                  {" · "}
                  {entry.createdAt}
                </option>
              ))}
          </select>
        </label>
      )}
      {history.hasNextPage === true && (
        <button disabled={locked || history.isFetchingNextPage} onClick={more} type="button">
          Load older revisions
        </button>
      )}
      {unsaved === true && <output>Save both drafts before comparing revisions.</output>}
      {comparison !== null && snapshots.isPending && <output>Loading comparison…</output>}
      {snapshots.isError === true && <output>Revision comparison unavailable.</output>}
      {snapshots.data !== undefined && (
        <>
          <PostHistoryComparison current={snapshots.data[0]} historical={snapshots.data[1]} />
          <RevisionProvenance
            change={source?.sourceChangeId ?? null}
            revision={source?.sourceRevisionId ?? null}
          />
          <button
            disabled={state === "restoring" || state === "refresh-failed" || state === "stale"}
            onClick={restore}
            type="button"
          >
            {state === "unavailable" ? "Retry restore" : "Restore as new draft"}
          </button>
        </>
      )}
      <output>{messages[state]}</output>
    </div>
  );
}

export { PostHistoryPanel };

function RevisionProvenance({
  change,
  revision,
}: Readonly<{
  change: string | null;
  revision: string | null;
}>) {
  return (
    <>
      {revision !== null && <p>Source revision: {revision}</p>}
      {change !== null && <p>Source change: {change}</p>}
    </>
  );
}
