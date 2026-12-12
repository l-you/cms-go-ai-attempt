import type {
  LinkHistoryQuery,
  LinkHistoryQueryVariables,
  LinkRevisionQueryVariables,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";
import { parseHead } from "./external-link-detail.ts";

const historyQuery = /* GraphQL */ `
  query LinkHistory($scope: ExternalLinkHistoryScope!, $after: String) {
    adminExternalLinkHistory(scope: $scope, first: 20, after: $after) {
      entries { head { revisionId version } action createdAt }
      endCursor
      hasNextPage
    }
  }
`;

const revisionQuery = /* GraphQL */ `
  query LinkRevision($selector: ExternalLinkRevisionSelector!) {
    adminExternalLinkRevision(selector: $selector) {
      summary { head { revisionId version } action createdAt }
      restoredFrom { revisionId version }
      shared { targetUrl retired }
      translation { locale title }
    }
  }
`;

type HistoryPage = NonNullable<LinkHistoryQuery["adminExternalLinkHistory"]>;
type Scope = LinkHistoryQueryVariables["scope"];
type Snapshot = Readonly<{ text: string; retired: boolean; sourceVersion?: string }>;

async function readData(query: string, variables: object, signal: AbortSignal) {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  const reply = await fetch("/graphql", {
    ...options,
    method: "POST",
    body: JSON.stringify({ query, variables }),
  });
  const mime = jsonMediaType(reply);
  if (reply.ok && (mime === "application/json" || mime === "application/graphql-response+json")) {
    const payload: unknown = await reply.json();
    if (isObject(payload)) {
      const { data, errors } = payload;
      if (errors === undefined && isObject(data)) {
        return data;
      }
    }
  }
  throw new Error("Link history unavailable");
}

function parseEntry(value: unknown): HistoryPage["entries"][number] {
  if (isObject(value)) {
    const { action, head, createdAt } = value;
    if (
      (action === "CREATE" || action === "UPDATE" || action === "RESTORE" || action === "DELETE") &&
      typeof createdAt === "string" &&
      Number.isFinite(Date.parse(createdAt))
    ) {
      return { action, head: parseHead(head), createdAt };
    }
  }
  throw new Error("Invalid history entry");
}

async function readHistory(
  variables: LinkHistoryQueryVariables,
  signal: AbortSignal,
): Promise<HistoryPage> {
  const { adminExternalLinkHistory: page } = await readData(historyQuery, variables, signal);
  if (isObject(page)) {
    const { entries, endCursor, hasNextPage } = page;
    if (
      Array.isArray(entries) &&
      typeof hasNextPage === "boolean" &&
      (endCursor === null || typeof endCursor === "string") &&
      (!hasNextPage || (typeof endCursor === "string" && endCursor !== ""))
    ) {
      return { entries: entries.map(parseEntry), endCursor, hasNextPage };
    }
  }
  throw new Error("Invalid history page");
}

function parseSnapshot(value: unknown, selector: LinkRevisionQueryVariables["selector"]): Snapshot {
  if (!isObject(value)) {
    throw new Error("Invalid link snapshot");
  }
  const { summary, shared, translation, restoredFrom } = value;
  if (parseEntry(summary).head.revisionId !== selector.revisionId) {
    throw new Error("Unexpected link snapshot revision");
  }
  const snapshot = parseSnapshotFields(shared, translation, selector.scope.locale);
  if (restoredFrom === null) {
    return snapshot;
  }
  return { ...snapshot, sourceVersion: parseHead(restoredFrom).version };
}

function parseSnapshotFields(
  shared: unknown,
  translation: unknown,
  locale: Scope["locale"],
): Snapshot {
  if (locale && shared === null && isObject(translation)) {
    const { locale: actual, title } = translation;
    if (actual === locale && typeof title === "string") {
      return { text: title, retired: false };
    }
  }
  if (!locale && translation === null && isObject(shared)) {
    const { targetUrl, retired } = shared;
    if (typeof targetUrl === "string" && typeof retired === "boolean") {
      return { text: targetUrl, retired };
    }
  }
  throw new Error("Invalid link snapshot scope");
}

async function readRevision(
  variables: LinkRevisionQueryVariables,
  signal: AbortSignal,
): Promise<Snapshot> {
  const { adminExternalLinkRevision } = await readData(revisionQuery, variables, signal);
  return parseSnapshot(adminExternalLinkRevision, variables.selector);
}

export type { HistoryPage, Scope };
export { readHistory, readRevision };
