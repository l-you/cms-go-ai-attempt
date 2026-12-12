"use client";

import { useQuery } from "@tanstack/react-query";
import { type ChangeEvent, useCallback, useId, useRef, useState } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { mediaPageKey, readMediaIndex } from "./media-index.ts";

type ChoiceProps = Readonly<{
  locale: Locale;
  onChoose: (id: string) => void;
  onCancel: () => void;
}>;

function useMediaChoices({ locale, onChoose }: ChoiceProps) {
  const [after, setAfter] = useState<string | null>(null);
  const [selected, setSelected] = useState("");
  const select = useRef<HTMLSelectElement | null>(null);
  const page = useQuery({
    queryKey: [...mediaPageKey, locale, after],
    queryFn: ({ signal }) => readMediaIndex({ locale, after }, signal),
    retry: false,
  });
  const choose = useCallback(() => {
    if (page.data?.entries.some(({ id }) => id === selected)) {
      onChoose(selected);
    }
  }, [onChoose, page.data, selected]);
  const change = useCallback((event: ChangeEvent<HTMLSelectElement>) => {
    setSelected(event.currentTarget.value);
  }, []);
  const next = useCallback(() => {
    if (page.data?.hasNextPage && page.data.endCursor !== null) {
      setSelected("");
      setAfter(page.data.endCursor);
      select.current?.focus();
    }
  }, [page.data]);
  const restart = useCallback(() => {
    setSelected("");
    setAfter(null);
    select.current?.focus();
  }, []);
  const retry = useCallback(async () => page.refetch(), [page]);
  return { after, selected, select, page, choose, change, next, restart, retry };
}

function MediaChoices(props: ChoiceProps) {
  const selectionID = useId();
  const state = useMediaChoices(props);
  const { page } = state;
  return (
    <div data-slot="media-choices">
      <label htmlFor={selectionID}>Choose media</label>
      <select id={selectionID} onChange={state.change} ref={state.select} value={state.selected}>
        <option value="">Select a file</option>
        {page.data?.entries.map(({ id, filename, alt }) => (
          <option key={id} value={id}>{`${filename} — ${alt ?? "No translation"}`}</option>
        ))}
      </select>
      <button
        disabled={page.isFetching || state.selected === ""}
        onClick={state.choose}
        type="button"
      >
        Use media
      </button>
      <button onClick={props.onCancel} type="button">
        Cancel media selection
      </button>
      {page.isPending === true && <output>Loading media choices…</output>}
      {page.isError === true && <p role="alert">Media choices are unavailable.</p>}
      {page.isError === true && (
        <button onClick={state.retry} type="button">
          Retry media choices
        </button>
      )}
      {page.data?.entries.length === 0 && <p>No media files.</p>}
      {state.after !== null && (
        <button disabled={page.isFetching} onClick={state.restart} type="button">
          First media choices
        </button>
      )}
      {page.data?.hasNextPage === true && (
        <button disabled={page.isFetching} onClick={state.next} type="button">
          Next media choices
        </button>
      )}
    </div>
  );
}

export { MediaChoices };
