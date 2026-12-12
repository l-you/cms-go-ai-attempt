"use client";

import { useQuery } from "@tanstack/react-query";
import { type MouseEvent, useCallback, useEffect, useRef, useState } from "react";
import type { MediaTextScope } from "../../generated/graphql.ts";
import { mediaHistoryKey, readMediaHistory, readMediaRevision } from "./media-history.ts";
import { MediaHistoryEntries } from "./media-history-entries.tsx";
import { MediaRestoreControl } from "./media-restore-control.tsx";
import type { MediaTextDetail } from "./media-text.ts";
import { MediaTextComparison } from "./media-text-comparison.tsx";

const labels = {
  heading: "Media text history",
  help: "Close history to continue editing.",
  loading: "Loading media history…",
  unavailable: "Media history is unavailable.",
  empty: "No media revisions.",
  next: "Next media revisions",
  first: "First media revisions",
  close: "Close media history",
};
type HistoryProps = Readonly<{
  scope: MediaTextScope;
  current: MediaTextDetail | null;
  reload: () => Promise<boolean>;
  close: () => void;
  allowRestore: boolean;
}>;

function SelectedMediaRevision(
  props: Readonly<{
    scope: MediaTextScope;
    revisionId: string;
    current: MediaTextDetail | null;
    reload: () => Promise<boolean>;
    lock: (value: boolean) => void;
    allowRestore: boolean;
  }>,
) {
  const { scope, revisionId, current, reload, lock, allowRestore } = props;
  const revision = useQuery({
    queryKey: ["mediaRevision", scope, revisionId],
    queryFn: ({ signal }) => readMediaRevision(scope, revisionId, signal),
    retry: false,
  });
  if (revision.data === undefined) {
    return <output>{revision.isError ? labels.unavailable : labels.loading}</output>;
  }
  const snapshot = revision.data;
  return (
    <div>
      <h4>{`Selected version ${snapshot.summary.head.version}`}</h4>
      <MediaTextComparison current={current} snapshot={snapshot} />
      {snapshot.restoredFrom !== null && (
        <p>{`Restored from version ${snapshot.restoredFrom.version}`}</p>
      )}
      {current !== null && (
        <MediaRestoreControl
          scope={scope}
          head={current.head}
          revisionId={revisionId}
          disabled={revision.isError || !allowRestore}
          reload={reload}
          lock={lock}
        />
      )}
    </div>
  );
}

function MediaHistoryPanel(props: HistoryProps) {
  const { scope, current, reload, close, allowRestore } = props;
  const heading = useRef<HTMLHeadingElement | null>(null);
  useEffect(() => heading.current?.focus(), []);
  const [after, setAfter] = useState<string | null>(null);
  const [selected, setSelected] = useState<string | null>(null);
  const [locked, setLocked] = useState(false);
  const history = useQuery({
    queryKey: [...mediaHistoryKey, scope, after],
    queryFn: ({ signal }) => readMediaHistory(scope, after, signal),
    retry: false,
  });
  const select = useCallback(
    (event: MouseEvent<HTMLButtonElement>) => {
      if (!locked) {
        setSelected(event.currentTarget.value);
      }
    },
    [locked],
  );
  const next = useCallback(() => {
    if (!locked && history.data?.endCursor) {
      setSelected(null);
      setAfter(history.data.endCursor);
    }
  }, [history.data, locked]);
  const first = useCallback(() => {
    if (!locked) {
      setSelected(null);
      setAfter(null);
    }
  }, [locked]);
  return (
    <section aria-label={labels.heading} data-slot="media-history">
      <h3 ref={heading} tabIndex={-1}>
        {labels.heading}
      </h3>
      <p>{labels.help}</p>
      {history.isError === true && <p role="alert">{labels.unavailable}</p>}
      {history.data === undefined ? (
        <output>{labels.loading}</output>
      ) : (
        <>
          {history.data.entries.length === 0 && <output>{labels.empty}</output>}
          <MediaHistoryEntries
            entries={history.data.entries}
            selected={selected}
            locked={locked}
            select={select}
          />
          {after !== null && (
            <button disabled={locked} onClick={first} type="button">
              {labels.first}
            </button>
          )}
          {history.data.hasNextPage === true && (
            <button disabled={locked} onClick={next} type="button">
              {labels.next}
            </button>
          )}
        </>
      )}
      {selected !== null && (
        <SelectedMediaRevision
          key={selected}
          scope={scope}
          revisionId={selected}
          current={current}
          reload={reload}
          lock={setLocked}
          allowRestore={allowRestore}
        />
      )}
      <button disabled={locked} onClick={close} type="button">
        {labels.close}
      </button>
    </section>
  );
}

export { MediaHistoryPanel };
