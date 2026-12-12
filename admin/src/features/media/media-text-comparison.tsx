import type { MediaSnapshot } from "./media-history.ts";
import type { MediaTextDetail } from "./media-text.ts";

const labels = {
  field: "Field",
  current: "Current text",
  selected: "Selected revision",
  alt: "Alternative text",
  description: "Description",
  caption: "Caption",
  absent: "Not set",
  empty: "Empty text",
};
const fields = ["alt", "description", "caption"] as const;

function formattedText(value: string | null): string {
  if (value === null) {
    return labels.absent;
  }
  return value === "" ? labels.empty : value;
}

function MediaTextComparison(
  props: Readonly<{
    current: MediaTextDetail | null;
    snapshot: MediaSnapshot;
  }>,
) {
  return (
    <table aria-label="Media text comparison" data-slot="media-text-comparison">
      <thead>
        <tr>
          <th scope="col">{labels.field}</th>
          <th scope="col">
            {props.current === null
              ? labels.current
              : `${labels.current} (version ${props.current.head.version})`}
          </th>
          <th scope="col">{labels.selected}</th>
        </tr>
      </thead>
      <tbody>
        {fields.map((field) => (
          <tr key={field}>
            <th scope="row">{labels[field]}</th>
            <td>
              <pre>{formattedText(props.current?.[field] ?? null)}</pre>
            </td>
            <td>
              <pre>{formattedText(props.snapshot[field])}</pre>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

export { MediaTextComparison };
