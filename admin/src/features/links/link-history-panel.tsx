"use client";

import { useQuery } from "@tanstack/react-query";
import { type ChangeEvent, type MouseEvent, useCallback, useId, useState } from "react";
import type { LinkDetail, LinkSelector } from "./external-link-detail.ts";
import { readHistory, readRevision, type Scope } from "./link-history.ts";
import { LinkRestoreButton } from "./link-restore-button.tsx";

const labels = {
  heading: "Link history",
  scope: "History scope",
  shared: "Shared URL",
  translation: "Translation",
  next: "Next revisions",
  first: "First revisions",
  loading: "Loading history…",
  unavailable: "Link history is unavailable.",
  empty: "No revisions in this scope.",
};

type CurrentHead = LinkDetail["head"] | null;

function Revision(props: Readonly<{ scope: Scope; revisionId: string; head: CurrentHead }>) {
  const { scope, revisionId, head } = props;
  const revision = useQuery({
    queryKey: ["linkRevision", scope, revisionId],
    queryFn: ({ signal }) => readRevision({ selector: { scope, revisionId } }, signal),
    retry: false,
  });
  if (revision.isError) {
    return <output>{labels.unavailable}</output>;
  }
  if (revision.data === undefined) {
    return <output>{labels.loading}</output>;
  }
  const { text, retired, sourceVersion } = revision.data;
  const retiredLabel = "Retired";
  return (
    <div>
      <p>{text}</p>
      {retired === true && <p>{retiredLabel}</p>}
      {sourceVersion !== undefined && <p>{`Restored from version ${sourceVersion}`}</p>}
      {head !== null && <LinkRestoreButton head={head} revisionId={revisionId} scope={scope} />}
    </div>
  );
}

function HistoryPageView(props: Readonly<{ scope: Scope; head: CurrentHead }>) {
  const { scope, head } = props;
  const [after, setAfter] = useState<string | null>(null);
  const [revision, setRevision] = useState<string | null>(null);
  const history = useQuery({
    queryKey: ["linkHistory", scope, after],
    queryFn: ({ signal }) => readHistory({ scope, after }, signal),
    retry: false,
  });
  const select = useCallback((event: MouseEvent<HTMLButtonElement>) => {
    setRevision(event.currentTarget.value);
  }, []);
  const next = useCallback(() => {
    if (history.data?.endCursor) {
      setRevision(null);
      setAfter(history.data.endCursor);
    }
  }, [history.data]);
  const first = useCallback(() => {
    setRevision(null);
    setAfter(null);
  }, []);
  if (history.isError) {
    return <output>{labels.unavailable}</output>;
  }
  if (history.data === undefined) {
    return <output>{labels.loading}</output>;
  }
  if (history.data.entries.length === 0) {
    return <output>{labels.empty}</output>;
  }
  const entries = history.data.entries.map(({ head: revisionHead, action, createdAt }) => (
    <li key={revisionHead.revisionId}>
      <button type="button" onClick={select} value={revisionHead.revisionId}>
        {`Version ${revisionHead.version} · ${action}`}
      </button>{" "}
      <time dateTime={createdAt}>{createdAt}</time>
    </li>
  ));
  return (
    <>
      <ol>{entries}</ol>
      {after !== null && (
        <button onClick={first} type="button">
          {labels.first}
        </button>
      )}
      {history.data.hasNextPage === true && (
        <button onClick={next} type="button">
          {labels.next}
        </button>
      )}
      {revision !== null && (
        <Revision head={head} key={revision} revisionId={revision} scope={scope} />
      )}
    </>
  );
}

function LinkHistoryPanel(props: Readonly<{ selector: LinkSelector; link: LinkDetail }>) {
  const { selector, link } = props;
  const heading = useId();
  const [localized, setLocalized] = useState<boolean>(false);
  const changeScope = useCallback((event: ChangeEvent<HTMLSelectElement>) => {
    setLocalized(event.currentTarget.value === "translation");
  }, []);
  const scope: Scope = { id: selector.id, locale: null };
  let key = "shared";
  let selected = "shared";
  let activeScope = scope;
  let head: CurrentHead = link.head;
  if (localized) {
    key = selector.locale;
    selected = "translation";
    activeScope = { ...scope, locale: selector.locale };
    head = null;
    if (!link.retired) {
      head = link.translation?.head ?? null;
    }
  }
  return (
    <section aria-labelledby={heading}>
      <h4 id={heading}>{labels.heading}</h4>
      <label>
        {labels.scope}
        <select onChange={changeScope} value={selected}>
          <option value="shared">{labels.shared}</option>
          <option value="translation">{labels.translation}</option>
        </select>
      </label>
      <HistoryPageView head={head} key={key} scope={activeScope} />
    </section>
  );
}

export { LinkHistoryPanel };
