import type {
  AdminExternalLinkIndexQuery,
  AdminExternalLinkIndexQueryVariables,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  query AdminExternalLinkIndex($locale: Locale!, $after: String) {
    adminExternalLinks(locale: $locale, first: 20, after: $after) {
      entries { id targetUrl title retired }
      endCursor
      hasNextPage
    }
  }
`;

type LinkIndexPage = AdminExternalLinkIndexQuery["adminExternalLinks"];
type LinkIndexEntry = LinkIndexPage["entries"][number];

const pageKey = ["externalLinks"] as const;

function parseEntry(value: unknown): LinkIndexEntry {
  if (isObject(value)) {
    const { id, targetUrl, title, retired } = value;
    if (
      typeof id === "string" &&
      typeof targetUrl === "string" &&
      (title === null || typeof title === "string") &&
      typeof retired === "boolean"
    ) {
      return { id, targetUrl, title, retired };
    }
  }
  throw new Error("Invalid external-link index entry");
}

function parsePage(value: unknown): LinkIndexPage {
  if (isObject(value)) {
    const { entries, endCursor, hasNextPage } = value;
    if (
      Array.isArray(entries) &&
      typeof hasNextPage === "boolean" &&
      (endCursor === null || typeof endCursor === "string") &&
      (!hasNextPage || (endCursor !== null && endCursor !== ""))
    ) {
      return { entries: entries.map(parseEntry), endCursor, hasNextPage };
    }
  }
  throw new Error("Invalid external-link index page");
}

async function readLinkIndex(
  variables: AdminExternalLinkIndexQueryVariables,
  signal: AbortSignal,
): Promise<LinkIndexPage> {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  const response = await fetch("/graphql", {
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
        const { adminExternalLinks } = data;
        return parsePage(adminExternalLinks);
      }
    }
  }
  throw new Error("External-link index unavailable");
}

export type { LinkIndexEntry };
export { pageKey, readLinkIndex };
