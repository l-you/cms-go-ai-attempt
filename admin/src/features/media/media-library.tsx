"use client";

import { useQuery } from "@tanstack/react-query";
import { type ChangeEvent, type MouseEvent, useCallback, useRef, useState } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { type LocaleRegistry, useLocaleRegistry } from "../links/locale-registry.ts";
import { type MediaEntry, mediaPageKey, readMediaIndex } from "./media-index.ts";
import { MediaTable } from "./media-table.tsx";
import { MediaTextEditor } from "./media-text-editor.tsx";
import { UploadForm } from "./upload-form.tsx";
import "./media.css";

const labels = {
  language: "Media language",
  next: "Next page",
  first: "First page",
  retry: "Retry",
  unavailable: "Media library is unavailable.",
  loading: "Loading media…",
  empty: "No media files.",
};

function focusMediaResults(trigger: HTMLButtonElement | null, results: HTMLElement | null) {
  if (trigger?.isConnected) {
    trigger.focus();
  } else {
    results?.focus();
  }
}

function MediaIndexPage(
  props: Readonly<{ locale: Locale; locked: boolean; lock: (value: boolean) => void }>,
) {
  const { locale, locked, lock } = props;
  const [after, setAfter] = useState<string | null>(null);
  const [selected, setSelected] = useState<MediaEntry | null>(null);
  const trigger = useRef<HTMLButtonElement | null>(null);
  const results = useRef<HTMLElement | null>(null);
  const index = useQuery({
    queryKey: [...mediaPageKey, locale, after],
    queryFn: ({ signal }) => readMediaIndex({ locale, after }, signal),
    retry: false,
  });
  const next = useCallback(() => {
    if (index.data?.endCursor) {
      setSelected(null);
      setAfter(index.data.endCursor);
    }
  }, [index.data]);
  const restart = useCallback(() => {
    setSelected(null);
    setAfter(null);
  }, []);
  const edit = useCallback(
    (event: MouseEvent<HTMLButtonElement>) => {
      trigger.current = event.currentTarget;
      setSelected(index.data?.entries.find(({ id }) => id === event.currentTarget.value) ?? null);
    },
    [index.data],
  );
  const close = useCallback(() => {
    setSelected(null);
    focusMediaResults(trigger.current, results.current);
  }, []);
  const retry = useCallback(() => index.refetch(), [index]);
  if (index.isError && index.data === undefined) {
    return (
      <div>
        <p role="alert">{labels.unavailable}</p>
        <button onClick={retry} type="button">
          {labels.retry}
        </button>
      </div>
    );
  }
  if (index.data === undefined) {
    return <output>{labels.loading}</output>;
  }
  return (
    <section aria-label="Media library results" ref={results} tabIndex={-1}>
      {index.data.entries.length === 0 && <output>{labels.empty}</output>}
      {index.data.entries.length > 0 && (
        <MediaTable entries={index.data.entries} edit={edit} locked={locked} />
      )}
      <div data-slot="media-pagination">
        {after !== null && (
          <button disabled={locked} onClick={restart} type="button">
            {labels.first}
          </button>
        )}
        {index.data.hasNextPage === true && (
          <button disabled={locked} onClick={next} type="button">
            {labels.next}
          </button>
        )}
      </div>
      {selected !== null && (
        <MediaTextEditor
          key={selected.id}
          filename={selected.filename}
          scope={{ id: selected.id, locale }}
          close={close}
          lock={lock}
        />
      )}
    </section>
  );
}

function LocalizedMediaLibrary(props: Readonly<{ registry: LocaleRegistry }>) {
  const { registry } = props;
  const [selection, setSelection] = useState<Locale>();
  const [locked, setLocked] = useState(false);
  const locale =
    registry.options.find(({ code }) => code === selection)?.code ?? registry.defaultCode;
  const select = useCallback(
    (event: ChangeEvent<HTMLSelectElement>) => {
      const option = registry.options.find(({ code }) => code === event.currentTarget.value);
      setSelection(option?.code);
    },
    [registry],
  );
  return (
    <section aria-label="Media library">
      <label>
        {labels.language}
        <select disabled={locked} onChange={select} value={locale}>
          {registry.options.map(({ code, displayName }) => (
            <option key={code} value={code}>
              {displayName}
            </option>
          ))}
        </select>
      </label>
      <MediaIndexPage key={locale} locale={locale} locked={locked} lock={setLocked} />
    </section>
  );
}

function MediaLibrary() {
  const registry = useLocaleRegistry();
  if (registry.isError) {
    return <p role="alert">Languages are unavailable.</p>;
  }
  if (registry.data === undefined) {
    return <output>Loading languages…</output>;
  }
  return (
    <>
      <UploadForm registry={registry.data} />
      <LocalizedMediaLibrary registry={registry.data} />
    </>
  );
}

export { MediaLibrary };
