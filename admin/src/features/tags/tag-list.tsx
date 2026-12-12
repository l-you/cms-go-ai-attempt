"use client";

import { useQuery } from "@tanstack/react-query";
import { type ChangeEvent, type MouseEvent, useCallback, useId, useState } from "react";
import { Card, CardContent } from "../../components/ui/card.tsx";
import type { Locale } from "../../generated/graphql.ts";
import { type LocaleRegistry, useLocaleRegistry } from "../links/locale-registry.ts";
import { TagDetails } from "./tag-details.tsx";
import { pageKey, readTagIndex } from "./tag-index.ts";

const labels = {
  unavailable: "Tags are unavailable. Reload the page to try again.",
  loading: "Loading tags\u2026",
  empty: "No tags.",
  identifier: "Identifier",
  title: "Title",
  action: "Actions",
  open: "Open tag details",
  state: "State",
  first: "First tag page",
  next: "Next tag page",
  heading: "Tag list",
  locale: "Tag display language",
};

function tagState(retired: boolean): string {
  if (retired) {
    return "Retired";
  }
  return "Active";
}

function TagPage(props: Readonly<{ locale: Locale }>) {
  const { locale } = props;
  const [tagId, setTagId] = useState<string | null>(null);
  const open = useCallback((event: MouseEvent<HTMLButtonElement>) => {
    setTagId(event.currentTarget.value);
  }, []);
  const close = useCallback(() => setTagId(null), []);
  const [after, setAfter] = useState<string | null>(null);
  const index = useQuery({
    queryKey: [...pageKey, locale, after],
    queryFn: ({ signal }) => readTagIndex({ locale, after }, signal),
    retry: false,
  });
  const next = useCallback(() => {
    if (index.data?.endCursor) {
      setTagId(null);
      setAfter(index.data.endCursor);
    }
  }, [index.data]);
  const restart = useCallback(() => {
    setTagId(null);
    setAfter(null);
  }, []);
  if (index.isError) {
    return <output>{labels.unavailable}</output>;
  }
  if (index.data === undefined) {
    return <output>{labels.loading}</output>;
  }
  const rows = index.data.entries.map(({ id, identifier, title, retired }) => (
    <tr key={id}>
      <th scope="row">{identifier}</th>
      <td>{title ?? "No translation"}</td>
      <td>{tagState(retired)}</td>
      <td>
        <button onClick={open} value={id} type="button">
          {labels.open}
        </button>
      </td>
    </tr>
  ));
  return (
    <>
      {rows.length === 0 && <output>{labels.empty}</output>}
      <table data-slot="tag-index">
        <thead>
          <tr>
            <th scope="col">{labels.identifier}</th>
            <th scope="col">{labels.title}</th>
            <th scope="col">{labels.state}</th>
            <th scope="col">{labels.action}</th>
          </tr>
        </thead>
        <tbody>{rows}</tbody>
      </table>
      {tagId !== null && <TagDetails close={close} selector={{ id: tagId, locale }} />}
      {after !== null && (
        <button onClick={restart} type="button">
          {labels.first}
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

function LocalizedTagList(props: Readonly<{ registry: LocaleRegistry }>) {
  const { registry } = props;
  const heading = useId();
  const [selection, setSelection] = useState<Locale>();
  const locale =
    registry.options.find(({ code }) => code === selection)?.code ?? registry.defaultCode;
  const options = registry.options.map(({ code, displayName }) => (
    <option key={code} value={code}>
      {displayName}
    </option>
  ));
  const select = useCallback(
    (event: ChangeEvent<HTMLSelectElement>) => {
      const { value } = event.currentTarget;
      setSelection(registry.options.find(({ code }) => code === value)?.code);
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
      <TagPage key={locale} locale={locale} />
    </section>
  );
}

function TagList() {
  const registry = useLocaleRegistry();
  if (registry.data === undefined) {
    return null;
  }
  return (
    <Card>
      <CardContent>
        <LocalizedTagList registry={registry.data} />
      </CardContent>
    </Card>
  );
}

export { TagList };
