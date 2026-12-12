"use client";

import { useQuery } from "@tanstack/react-query";
import { type ChangeEvent, useCallback, useState } from "react";
import type { Locale } from "../../generated/graphql.ts";
import { loadRelationOptions, type RelationKind } from "./relation-options.ts";

const labels = {
  authors: { browse: "Browse authors", choose: "Choose author", append: "Add author" },
  tags: { browse: "Browse tags", choose: "Choose tag", append: "Add tag" },
};

type Props = Readonly<{
  kind: RelationKind;
  locale: Locale;
  value: string;
  onChange: (value: string) => void;
  mode?: "append" | "replace";
}>;

function RelationPicker({ kind, locale, value, onChange, mode = "append" }: Props) {
  const [visible, setVisible] = useState<boolean>(false);
  const [after, setAfter] = useState<string | null>(null);
  const [selected, setSelected] = useState("");
  const page = useQuery({
    queryKey: ["sharedRelationChoices", kind, locale, after],
    queryFn: ({ signal }) => loadRelationOptions(kind, { locale, after }, signal),
    enabled: visible,
    retry: false,
  });
  const show = useCallback(() => setVisible(true), []);
  const select = useCallback((event: ChangeEvent<HTMLSelectElement>) => {
    setSelected(event.currentTarget.value);
  }, []);
  const next = useCallback(() => {
    const cursor = page.data?.next;
    if (typeof cursor === "string") {
      setSelected("");
      setAfter(cursor);
    }
  }, [page.data]);
  const restart = useCallback(() => {
    setSelected("");
    setAfter(null);
  }, []);
  const append = useCallback(() => {
    if (mode === "replace" && selected !== "") {
      onChange(selected);
      setSelected("");
      return;
    }
    const existing = relationIDs(value);
    if (selected !== "" && !existing.some((id) => id.toLowerCase() === selected)) {
      onChange([...existing, selected].join(", "));
    }
    setSelected("");
  }, [mode, onChange, selected, value]);

  const text = labels[kind];
  const action = mode === "replace" ? "Use as filter" : text.append;
  if (!visible) {
    return (
      <button onClick={show} type="button">
        {text.browse}
      </button>
    );
  }
  return (
    <div>
      <label>
        {text.choose}
        <select onChange={select} value={selected}>
          <option value="">Select a record</option>
          {page.data?.options.map(({ id, label }) => (
            <option key={id} value={id}>
              {label}
            </option>
          ))}
        </select>
      </label>
      <button disabled={selected === ""} onClick={append} type="button">
        {action}
      </button>
      {page.isPending === true && <output>Loading choices…</output>}
      {page.isError === true && <output>Choices unavailable.</output>}
      {after !== null && (
        <button onClick={restart} type="button">
          First choice page
        </button>
      )}
      {typeof page.data?.next === "string" && (
        <button onClick={next} type="button">
          Next choice page
        </button>
      )}
    </div>
  );
}

function relationIDs(value: string): string[] {
  return value
    .split(",")
    .map((part) => part.trim())
    .filter(Boolean);
}

export { RelationPicker };
