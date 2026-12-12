import type { AdminTagIndexQuery, AdminTagIndexQueryVariables } from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  query AdminTagIndex($locale: Locale!, $after: String) {
    adminTags(locale: $locale, first: 20, after: $after) {
      entries { id identifier title retired }
      endCursor
      hasNextPage
    }
  }
`;

type TagIndexPage = NonNullable<AdminTagIndexQuery["adminTags"]>;
type TagIndexEntry = TagIndexPage["entries"][number];

const pageKey = ["tags"] as const;
const maximumEntries = 20;

function parseEntry(value: unknown): TagIndexEntry {
  if (isObject(value)) {
    const { id, identifier, title, retired } = value;
    if (
      typeof id === "string" &&
      typeof identifier === "string" &&
      (title === null || typeof title === "string") &&
      typeof retired === "boolean"
    ) {
      return { id, identifier, title, retired };
    }
  }
  throw new Error("Invalid tag index entry");
}

function parsePage(value: unknown): TagIndexPage {
  if (isObject(value)) {
    const { entries, endCursor, hasNextPage } = value;
    if (
      Array.isArray(entries) &&
      entries.length <= maximumEntries &&
      typeof hasNextPage === "boolean" &&
      (endCursor === null || typeof endCursor === "string") &&
      (!hasNextPage || (endCursor !== null && endCursor !== ""))
    ) {
      return { entries: entries.map(parseEntry), endCursor, hasNextPage };
    }
  }
  throw new Error("Invalid tag index page");
}

async function readTagIndex(
  variables: AdminTagIndexQueryVariables,
  signal: AbortSignal,
  request: typeof fetch = fetch,
): Promise<TagIndexPage> {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  const response = await request("/graphql", {
    ...options,
    method: "POST",
    body: JSON.stringify({ query: operation, variables }),
  });
  const mime = jsonMediaType(response);
  if (
    response.ok &&
    (mime === "application/json" || mime === "application/graphql-response+json")
  ) {
    const payload: unknown = await response.json();
    if (isObject(payload)) {
      const { data, errors } = payload;
      if (errors === undefined && isObject(data)) {
        const { adminTags } = data;
        return parsePage(adminTags);
      }
    }
  }
  throw new Error("External-link index unavailable");
}

export type { TagIndexEntry };
export { pageKey, readTagIndex };
