"use client";

import { type ChangeEvent, useCallback, useState } from "react";
import type { MediaTextDetail } from "./media-text.ts";

const labels = { alt: "Alternative text", legend: "Localized media text" };

function OptionalText(props: Readonly<{ name: string; label: string; value: string | null }>) {
  const { name, label, value } = props;
  const [included, setIncluded] = useState(value !== null);
  const change = useCallback((event: ChangeEvent<HTMLInputElement>) => {
    setIncluded(event.currentTarget.checked);
  }, []);
  return (
    <div>
      <label data-slot="media-optional-toggle">
        <input checked={included} name={name + "Present"} onChange={change} type="checkbox" />
        {`Include ${label.toLowerCase()}`}
      </label>
      <label>
        {label}
        <textarea defaultValue={value ?? ""} disabled={!included} name={name} />
      </label>
    </div>
  );
}

function MediaTextFields(props: Readonly<{ text: MediaTextDetail | null; locked: boolean }>) {
  return (
    <fieldset disabled={props.locked}>
      <legend>{labels.legend}</legend>
      <label>
        {labels.alt}
        <input defaultValue={props.text?.alt ?? ""} name="alt" required={true} />
      </label>
      <OptionalText
        name="description"
        label="Description"
        value={props.text?.description ?? null}
      />
      <OptionalText name="caption" label="Caption" value={props.text?.caption ?? null} />
    </fieldset>
  );
}

export { MediaTextFields };
