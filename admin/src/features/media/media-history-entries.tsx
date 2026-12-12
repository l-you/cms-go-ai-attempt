import type { MouseEvent } from "react";
import type { MediaHistoryPage } from "./media-history.ts";

const actionLabels = {
  CREATE: "Created",
  UPDATE: "Edited",
  RESTORE: "Restored",
  DELETE: "Deleted",
};

function MediaHistoryEntries(
  props: Readonly<{
    entries: MediaHistoryPage["entries"];
    selected: string | null;
    locked: boolean;
    select: (event: MouseEvent<HTMLButtonElement>) => void;
  }>,
) {
  return (
    <ol>
      {props.entries.map(({ head, action, createdAt }) => (
        <li key={head.revisionId}>
          <button
            aria-pressed={props.selected === head.revisionId}
            disabled={props.locked}
            onClick={props.select}
            type="button"
            value={head.revisionId}
          >
            {`Version ${head.version} · ${actionLabels[action]}`}
          </button>{" "}
          <time dateTime={createdAt}>{createdAt}</time>
        </li>
      ))}
    </ol>
  );
}

export { MediaHistoryEntries };
