"use client";

import { useQuery } from "@tanstack/react-query";
import { type ChangeEvent, type MouseEvent, useCallback, useId, useState } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { ExternalLinkDetails } from "./external-link-details.tsx";
import { type LinkIndexEntry, pageKey, readLinkIndex } from "./external-link-index.ts";
import { type LocaleRegistry, useLocaleRegistry } from "./locale-registry.ts";

const labels = {
  heading: "External link list",
  locale: "List language",
  url: "URL",
  title: "Title",
  state: "Status",
  action: "Action",
  details: "Open link details",
  next: "Next page",
  restart: "First page",
  unavailable: "External links are unavailable.",
  loading: "Loading external links…",
  empty: "No external links.",
};

function LinkIndexRows(
  props: Readonly<{
    entries: readonly LinkIndexEntry[];
    open: (event: MouseEvent<HTMLButtonElement>) => void;
  }>,
) {
  const rows = props.entries.map(({ id, targetUrl, title, retired }) => {
    let state = "Active";
    if (retired) {
      state = "Retired";
    }
    return (
      <tr key={id}>
        <td>{targetUrl}</td>
        <td>{title ?? "No translation"}</td>
        <td>{state}</td>
        <td>
          <button onClick={props.open} type="button" value={id}>
            {labels.details}
          </button>
        </td>
      </tr>
    );
  });
  return <tbody>{rows}</tbody>;
}

function LinkIndexPage(props: Readonly<{ locale: Locale }>) {
  const { locale } = props;
  const [linkId, setLinkId] = useState<string | null>(null);
  const open = useCallback((event: MouseEvent<HTMLButtonElement>) => {
    setLinkId(event.currentTarget.value);
  }, []);
  const close = useCallback(() => setLinkId(null), []);
  const [after, setAfter] = useState<string | null>(null);
  const index = useQuery({
    queryKey: [...pageKey, locale, after],
    queryFn: ({ signal }) => readLinkIndex({ locale, after }, signal),
    retry: false,
  });
  const next = useCallback(() => {
    if (index.data?.endCursor) {
      setLinkId(null);
      setAfter(index.data.endCursor);
    }
  }, [index.data]);
  const restart = useCallback(() => {
    setLinkId(null);
    setAfter(null);
  }, []);
  if (index.isError) {
    return <output>{labels.unavailable}</output>;
  }
  if (index.data === undefined) {
    return <output>{labels.loading}</output>;
  }
  return (
    <>
      {index.data.entries.length === 0 && <output>{labels.empty}</output>}
      <table data-slot="external-link-index">
        <thead>
          <tr>
            <th scope="col">{labels.url}</th>
            <th scope="col">{labels.title}</th>
            <th scope="col">{labels.state}</th>
            <th scope="col">{labels.action}</th>
          </tr>
        </thead>
        <LinkIndexRows entries={index.data.entries} open={open} />
      </table>
      {linkId !== null && <ExternalLinkDetails close={close} selector={{ id: linkId, locale }} />}
      {after !== null && (
        <button onClick={restart} type="button">
          {labels.restart}
        </button>
      )}
      {index.data.hasNextPage === true && (
        <button onClick={next} type="button">
          {labels.next}
        </button>
      )}
    </>
  );
}

function LocalizedLinkIndex(props: Readonly<{ registry: LocaleRegistry }>) {
  const { registry } = props;
  const heading = useId();
  const [selection, setSelection] = useState<Locale>();
  const selected = registry.options.find(({ code }) => code === selection);
  const locale = selected?.code ?? registry.defaultCode;
  const options = registry.options.map(({ code, displayName }) => (
    <option key={code} value={code}>
      {displayName}
    </option>
  ));
  const select = useCallback(
    (event: ChangeEvent<HTMLSelectElement>) => {
      const { value } = event.currentTarget;
      const option = registry.options.find(({ code }) => code === value);
      setSelection(option?.code);
    },
    [registry],
  );
  return (
    <section aria-labelledby={heading}>
      <h2 id={heading}>{labels.heading}</h2>
      <label>
        {labels.locale}
        <select onChange={select} value={locale}>
          {options}
        </select>
      </label>
      <LinkIndexPage key={locale} locale={locale} />
    </section>
  );
}

function ExternalLinkList() {
  const registry = useLocaleRegistry();
  if (registry.data === undefined) {
    return null;
  }
  return <LocalizedLinkIndex registry={registry.data} />;
}

export { ExternalLinkList };
