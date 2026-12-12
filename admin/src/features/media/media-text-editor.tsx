"use client";

import { useQuery } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import type { MediaTextScope } from "../../generated/graphql.ts";
import { MediaHistoryPanel } from "./media-history-panel.tsx";
import { MediaReference } from "./media-reference.tsx";
import { MediaRemovalControl } from "./media-removal-control.tsx";
import { mediaTextKey, readMediaText } from "./media-text.ts";
import { MediaTextForm } from "./media-text-form.tsx";

const labels = {
  heading: "Media metadata",
  close: "Close media editor",
  loading: "Loading media text…",
  unavailable: "Media text is unavailable.",
  history: "Show media history",
};
type EditorProps = Readonly<{
  scope: MediaTextScope;
  filename: string;
  close: () => void;
  lock: (value: boolean) => void;
}>;

function useMediaEditor(scope: MediaTextScope, lock: EditorProps["lock"]) {
  const [historyOpen, setHistoryOpen] = useState(false);
  const [writeLocked, setWriteLocked] = useState(false);
  const [deleteLocked, setDeleteLocked] = useState(false);
  const [removed, setRemoved] = useState(false);
  const [epoch, setEpoch] = useState(0);
  const heading = useRef<HTMLHeadingElement | null>(null);
  const locked = historyOpen || writeLocked || deleteLocked;
  useEffect(() => lock(locked), [lock, locked]);
  useEffect(() => () => lock(false), [lock]);
  const detail = useQuery({
    queryKey: [...mediaTextKey, scope],
    queryFn: ({ signal }) => readMediaText(scope, signal),
    retry: false,
  });
  const hideHistory = useCallback(() => {
    setHistoryOpen(false);
    heading.current?.focus();
  }, []);
  const showHistory = useCallback(async () => {
    setHistoryOpen(true);
    await detail.refetch();
  }, [detail]);
  const ready = detail.data !== undefined;
  useEffect(() => {
    if (ready) {
      heading.current?.focus();
    }
  }, [ready]);
  const reload = useCallback(async () => {
    const result = await detail.refetch();
    if (result.isSuccess) {
      setEpoch((current) => current + 1);
      heading.current?.focus();
    }
    return result.isSuccess;
  }, [detail]);
  const markRemoved = useCallback(() => setRemoved(true), []);
  return {
    historyOpen,
    writeLocked,
    deleteLocked,
    removed,
    epoch,
    heading,
    detail,
    ready,
    locked,
    hideHistory,
    showHistory,
    reload,
    setWriteLocked,
    setDeleteLocked,
    markRemoved,
  };
}

function MediaTextEditor(props: EditorProps) {
  const { scope, filename, close, lock } = props;
  const state = useMediaEditor(scope, lock);
  const { detail } = state;
  return (
    <section aria-label={labels.heading} data-slot="media-text-editor">
      <h2 ref={state.heading} tabIndex={-1}>
        {labels.heading}
      </h2>
      {state.removed ? <p>{filename}</p> : <MediaReference id={scope.id} locale={scope.locale} />}
      {detail.isError === true && <p role="alert">{labels.unavailable}</p>}
      {detail.data === undefined ? (
        <output>{labels.loading}</output>
      ) : (
        <>
          {!state.removed && (
            <MediaTextForm
              key={state.epoch}
              scope={scope}
              text={detail.data}
              reload={state.reload}
              blocked={state.historyOpen || state.deleteLocked}
              lock={state.setWriteLocked}
            />
          )}
          {state.historyOpen === true && (
            <MediaHistoryPanel
              scope={scope}
              current={state.removed ? null : detail.data}
              reload={state.reload}
              close={state.hideHistory}
              allowRestore={!(state.removed || detail.isError || detail.isFetching)}
            />
          )}
        </>
      )}
      {!state.historyOpen && (
        <button
          disabled={state.writeLocked || state.deleteLocked || !state.ready}
          onClick={state.showHistory}
          type="button"
        >
          {labels.history}
        </button>
      )}
      <MediaRemovalControl
        mediaId={scope.id}
        filename={filename}
        removed={state.removed}
        disabled={state.historyOpen || state.writeLocked || !state.ready || detail.isError}
        lock={state.setDeleteLocked}
        onRemoved={state.markRemoved}
      />
      <button disabled={state.locked} onClick={close} type="button">
        {labels.close}
      </button>
    </section>
  );
}

export { MediaTextEditor };
