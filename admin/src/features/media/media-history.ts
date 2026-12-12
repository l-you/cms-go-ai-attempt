import type {
  MediaTextHistoryQuery,
  MediaTextRevisionQuery,
  MediaTextScope,
} from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { mediaGraph } from "./media-graph.ts";
import { parseMediaHead } from "./media-text.ts";

const historyQuery = /* GraphQL */ `
  query MediaTextHistory($scope: MediaTextScope!, $after: String) {
    adminMediaHistory(scope: $scope, first: 20, after: $after) {
      entries { head { revisionId version } action createdAt }
      endCursor hasNextPage
    }
  }
`;
const revisionQuery = /* GraphQL */ `
  query MediaTextRevision($selector: MediaRevisionSelector!) {
    adminMediaRevision(selector: $selector) {
      summary { head { revisionId version } action createdAt }
      restoredFrom { revisionId version }
      alt description caption
    }
  }
`;

type MediaHistoryPage = NonNullable<MediaTextHistoryQuery["adminMediaHistory"]>;
type MediaSnapshot = NonNullable<MediaTextRevisionQuery["adminMediaRevision"]>;
const mediaHistoryKey = ["mediaHistory"] as const;
const maximumPageSize = 20;

function parseHistoryEntry(value: unknown): MediaHistoryPage["entries"][number] {
  if (isObject(value)) {
    const { head, action, createdAt } = value;
    if (
      (action === "CREATE" || action === "UPDATE" || action === "RESTORE" || action === "DELETE") &&
      typeof createdAt === "string" &&
      Number.isFinite(Date.parse(createdAt))
    ) {
      return { head: parseMediaHead(head), action, createdAt };
    }
  }
  throw new Error("Invalid media history entry");
}

async function readMediaHistory(
  scope: MediaTextScope,
  after: string | null,
  signal: AbortSignal,
): Promise<MediaHistoryPage> {
  const { adminMediaHistory: value } = await mediaGraph(historyQuery, { scope, after }, signal);
  if (isObject(value)) {
    const { entries, endCursor, hasNextPage } = value;
    if (
      Array.isArray(entries) &&
      entries.length <= maximumPageSize &&
      typeof hasNextPage === "boolean" &&
      (endCursor === null || typeof endCursor === "string") &&
      (!hasNextPage || (typeof endCursor === "string" && endCursor !== ""))
    ) {
      return { entries: entries.map(parseHistoryEntry), endCursor, hasNextPage };
    }
  }
  throw new Error("Invalid media history page");
}

async function readMediaRevision(
  scope: MediaTextScope,
  revisionId: string,
  signal: AbortSignal,
): Promise<MediaSnapshot> {
  const { adminMediaRevision: value } = await mediaGraph(
    revisionQuery,
    { selector: { scope, revisionId } },
    signal,
  );
  if (isObject(value)) {
    const { summary, restoredFrom, alt, description, caption } = value;
    const entry = parseHistoryEntry(summary);
    if (
      entry.head.revisionId === revisionId &&
      typeof alt === "string" &&
      (description === null || typeof description === "string") &&
      (caption === null || typeof caption === "string")
    ) {
      return {
        summary: entry,
        restoredFrom: restoredFrom === null ? null : parseMediaHead(restoredFrom),
        alt,
        description,
        caption,
      };
    }
  }
  throw new Error("Invalid media revision");
}

export type { MediaHistoryPage, MediaSnapshot };
export { mediaHistoryKey, readMediaHistory, readMediaRevision };
