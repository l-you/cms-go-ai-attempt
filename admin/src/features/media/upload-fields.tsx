import { useId } from "react";
import type { LocaleRegistry } from "../links/locale-registry.ts";

const labels = {
  language: "Upload language",
  file: "Image file",
  alt: "Alternative text",
  description: "Description",
  caption: "Caption",
  legend: "Image and localized metadata",
};

function UploadFields(props: Readonly<{ registry: LocaleRegistry; locked: boolean }>) {
  const gifLimits = useId();
  return (
    <fieldset disabled={props.locked}>
      <legend>{labels.legend}</legend>
      <label>
        {labels.language}
        <select defaultValue={props.registry.defaultCode} name="locale">
          {props.registry.options.map(({ code, displayName }) => (
            <option key={code} value={code}>
              {displayName}
            </option>
          ))}
        </select>
      </label>
      <label>
        {labels.file}
        <input
          accept="image/png,image/jpeg,image/webp,image/gif"
          aria-describedby={gifLimits}
          name="file"
          required={true}
          type="file"
        />
      </label>
      <p id={gifLimits}>GIFs: up to 1024 frames and 16,777,216 pixels across all frames.</p>
      <label>
        {labels.alt}
        <input name="alt" required={true} />
      </label>
      <label>
        {labels.description}
        <textarea name="description" />
      </label>
      <label>
        {labels.caption}
        <textarea name="caption" />
      </label>
    </fieldset>
  );
}

export { UploadFields };
