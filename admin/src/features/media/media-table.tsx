import type { MouseEvent } from "react";
import type { MediaEntry } from "./media-index.ts";

const labels = {
  filename: "File",
  alt: "Alternative text",
  details: "File details",
};

function MediaTable(
  props: Readonly<{
    entries: readonly MediaEntry[];
    locked: boolean;
    edit: (event: MouseEvent<HTMLButtonElement>) => void;
  }>,
) {
  return (
    <section data-slot="media-table-container" aria-label="Media files">
      <table aria-label="Media files" data-slot="media-index">
        <thead>
          <tr>
            <th scope="col">{labels.filename}</th>
            <th scope="col">{labels.alt}</th>
            <th scope="col">{labels.details}</th>
          </tr>
        </thead>
        <tbody>
          {props.entries.map((entry) => (
            <tr key={entry.id}>
              <th scope="row">
                <button
                  aria-label={`Edit ${entry.filename}`}
                  disabled={props.locked}
                  onClick={props.edit}
                  type="button"
                  value={entry.id}
                >
                  {entry.filename}
                </button>
              </th>
              <td>{entry.alt ?? "No translation"}</td>
              <td>
                <div data-slot="media-facts">
                  <span>{entry.contentType}</span>
                  <span>
                    {entry.width} × {entry.height} px
                  </span>
                  <span>{entry.byteLength} B</span>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

export { MediaTable };
