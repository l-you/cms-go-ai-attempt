import type {
  EditorHistoryQuery,
  EditorHistoryQueryVariables,
  EditorSnapshotQuery,
  EditorSnapshotQueryVariables,
} from "../../../generated/graphql.ts";
import { isObject } from "../../auth/browser-wire.ts";
import { draftGraph } from "../post-draft.ts";
import { uuidV7 } from "../post-list-url.ts";

const historyQuery = /* GraphQL */ `
  query EditorHistory($scope: PostHistoryScope!, $after: String) {
    adminPostHistory(scope: $scope, after: $after) {
      endCursor hasNextPage
      entries {
        revisionId sequence createdAt origin saveKind sourceRevisionId sourceChangeId
        isCurrentDraft isCurrentPublished
      }
    }
  }
`;

const snapshotQuery = /* GraphQL */ `
  query EditorSnapshot($selector: PostHistoryRevisionSelector!) {
    adminPostRevision(selector: $selector) {
      revisionId sequence
      shared { authorIds tagIds attachmentId }
      localized { locale title markdown slug seoTitle seoDescription seoMediaId }
    }
  }
`;

type HistoryScope = EditorHistoryQueryVariables["scope"];
type SnapshotSelector = EditorSnapshotQueryVariables["selector"];
type HistoryPage = EditorHistoryQuery["adminPostHistory"];
type HistoryEntry = HistoryPage["entries"][number];
type Snapshot = NonNullable<EditorSnapshotQuery["adminPostRevision"]>;
type SharedSnapshot = NonNullable<Snapshot["shared"]>;
type LocalizedSnapshot = NonNullable<Snapshot["localized"]>;

const sequencePattern = /^[1-9][0-9]*$/u;

function revisionID(value: unknown): value is string {
  return typeof value === "string" && uuidV7.test(value);
}

function sequenceNumber(value: unknown): value is string {
  return typeof value === "string" && sequencePattern.test(value);
}

function nullableRevision(value: unknown): value is string | null {
  return value === null || revisionID(value);
}

function nullableText(value: unknown): value is string | null {
  return value === null || typeof value === "string";
}

function revisionList(value: unknown): value is string[] {
  return Array.isArray(value) && value.every(revisionID);
}

function isSharedSnapshot(value: unknown): value is SharedSnapshot {
  if (!isObject(value)) {
    return false;
  }
  const { authorIds, tagIds, attachmentId } = value;
  return revisionList(authorIds) && revisionList(tagIds) && nullableRevision(attachmentId);
}

function isLocalizedSnapshot(
  value: unknown,
  locale: HistoryScope["locale"],
): value is LocalizedSnapshot {
  if (!isObject(value) || locale === null || locale === undefined) {
    return false;
  }
  const { locale: code, title, markdown, slug, seoTitle, seoDescription, seoMediaId } = value;
  return (
    code === locale &&
    typeof title === "string" &&
    typeof markdown === "string" &&
    typeof slug === "string" &&
    nullableText(seoTitle) &&
    nullableText(seoDescription) &&
    nullableRevision(seoMediaId)
  );
}

function readPostSnapshot(data: unknown, selector: SnapshotSelector): Snapshot {
  if (!isObject(data)) {
    throw new Error("Invalid revision snapshot");
  }
  const { revisionId, sequence, localized, shared } = data;
  if (revisionId !== selector.revisionId || !sequenceNumber(sequence)) {
    throw new Error("Invalid revision snapshot");
  }
  const { locale } = selector.scope;
  if ((locale === undefined || locale === null) && localized === null && isSharedSnapshot(shared)) {
    return { revisionId, sequence, shared, localized };
  }
  if (shared === null && isLocalizedSnapshot(localized, locale)) {
    return { revisionId, sequence, shared, localized };
  }
  throw new Error("Invalid revision scope");
}

function isHistoryEntry(value: unknown): value is HistoryEntry {
  if (!isObject(value)) {
    return false;
  }
  const {
    revisionId,
    sequence,
    createdAt,
    origin,
    saveKind,
    sourceRevisionId,
    sourceChangeId,
    isCurrentDraft,
    isCurrentPublished,
  } = value;
  return (
    revisionID(revisionId) &&
    sequenceNumber(sequence) &&
    typeof createdAt === "string" &&
    Number.isFinite(Date.parse(createdAt)) &&
    (origin === "HUMAN" || origin === "AI" || origin === "IMPORT") &&
    (saveKind === "AUTOSAVE" ||
      saveKind === "MANUAL" ||
      saveKind === "RESTORE" ||
      saveKind === "PUBLISH") &&
    nullableRevision(sourceRevisionId) &&
    nullableRevision(sourceChangeId) &&
    typeof isCurrentDraft === "boolean" &&
    typeof isCurrentPublished === "boolean"
  );
}

async function readPostHistory(
  scope: HistoryScope,
  after: string | null,
  signal: AbortSignal,
): Promise<HistoryPage> {
  const variables: EditorHistoryQueryVariables = { scope, after };
  const { adminPostHistory: data } = await draftGraph(historyQuery, variables, signal);
  if (!isObject(data)) {
    throw new Error("Invalid history page");
  }
  const { entries, endCursor, hasNextPage } = data;
  if (
    !(Array.isArray(entries) && entries.every(isHistoryEntry)) ||
    typeof hasNextPage !== "boolean" ||
    !nullableText(endCursor) ||
    (hasNextPage && (endCursor === null || endCursor.length === 0 || endCursor === after))
  ) {
    throw new Error("Invalid history page");
  }
  return { entries, endCursor, hasNextPage };
}

async function readPostRevision(
  selector: SnapshotSelector,
  signal: AbortSignal,
): Promise<Snapshot> {
  const variables: EditorSnapshotQueryVariables = { selector };
  const { adminPostRevision: data } = await draftGraph(snapshotQuery, variables, signal);
  return readPostSnapshot(data, selector);
}

export type { HistoryScope, Snapshot };
export { readPostHistory, readPostRevision, readPostSnapshot, sequenceNumber };
