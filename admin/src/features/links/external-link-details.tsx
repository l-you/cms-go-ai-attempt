"use client";

import { useQuery } from "@tanstack/react-query";
import { useCallback, useId, useState } from "react";
import {
  type LinkDetail,
  type LinkSelector,
  readExternalLinkDetail,
} from "./external-link-detail.ts";
import { LinkEditForm } from "./link-edit-form.tsx";
import { LinkHistoryPanel } from "./link-history-panel.tsx";
import { LinkRetirementControl } from "./link-retirement-control.tsx";

const labels = {
  heading: "External link details",
  close: "Close details",
  loading: "Loading link details…",
  unavailable: "Link details are unavailable.",
  missing: "This link was not found.",
  missingTitle: "No translation",
  retired: "Retired",
  active: "Active",
  history: "Show link history",
};

function LinkFields(props: Readonly<{ link: LinkDetail; selector: LinkSelector }>) {
  const { link, selector } = props;
  const { translation } = link;
  const [showHistory, setShowHistory] = useState<boolean>(false);
  const openHistory = useCallback(() => setShowHistory(true), []);
  let state = labels.active;
  if (link.retired) {
    state = labels.retired;
  }
  return (
    <div>
      <p>{link.targetUrl}</p>
      <p>{state}</p>
      <p>{`Shared version ${link.head.version}`}</p>
      <p>{translation?.title ?? labels.missingTitle}</p>
      {translation !== null && <p>{`Translation version ${translation.head.version}`}</p>}
      {!link.retired && (
        <>
          <LinkEditForm
            head={link.head}
            scope="target"
            selector={selector}
            value={link.targetUrl}
          />
          <LinkEditForm
            head={translation?.head ?? null}
            scope="translation"
            selector={selector}
            value={translation?.title ?? ""}
          />
        </>
      )}
      <button onClick={openHistory} type="button">
        {labels.history}
      </button>
      {showHistory === true && <LinkHistoryPanel link={link} selector={selector} />}
      <LinkRetirementControl link={link} />
    </div>
  );
}

function ExternalLinkDetails(props: Readonly<{ selector: LinkSelector; close: () => void }>) {
  const { selector, close } = props;
  const headingId = useId();
  const detail = useQuery({
    queryKey: ["externalLink", selector.id, selector.locale],
    queryFn: ({ signal }) => readExternalLinkDetail(selector, signal),
    retry: false,
  });
  let message = labels.loading;
  if (detail.isError) {
    message = labels.unavailable;
  } else if (detail.data === null) {
    message = labels.missing;
  }
  let content = <output>{message}</output>;
  if (detail.data !== undefined && detail.data !== null) {
    content = (
      <LinkFields key={selector.id + selector.locale} link={detail.data} selector={selector} />
    );
  }
  return (
    <section aria-labelledby={headingId}>
      <h3 id={headingId}>{labels.heading}</h3>
      {content}
      <button onClick={close} type="button">
        {labels.close}
      </button>
    </section>
  );
}

export { ExternalLinkDetails };
