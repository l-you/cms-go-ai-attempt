import type {
  AdminMediaIndexQuery,
  AdminMediaIndexQueryVariables,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  query AdminMediaIndex($locale: Locale!, $after: String) {
    adminMedia(locale: $locale, first: 20, after: $after) {
      entries { id filename alt contentType byteLength width height }
      endCursor
      hasNextPage
    }
  }
`;

type MediaPage = NonNullable<AdminMediaIndexQuery["adminMedia"]>;
type MediaEntry = MediaPage["entries"][number];

const positiveDecimal = /^[1-9]\d*$/u;
const mediaPageLimit = 20;

const mediaPageKey = ["mediaLibrary"] as const;

function parseMediaEntry(value: unknown): MediaEntry {
  if (isObject(value)) {
    const { id, filename, alt, contentType, byteLength, width, height } = value;
    if (
      typeof id === "string" &&
      typeof filename === "string" &&
      (alt === null || typeof alt === "string") &&
      typeof contentType === "string" &&
      typeof byteLength === "string" &&
      positiveDecimal.test(byteLength) &&
      typeof width === "number" &&
      Number.isSafeInteger(width) &&
      width > 0 &&
      typeof height === "number" &&
      Number.isSafeInteger(height) &&
      height > 0
    ) {
      return { id, filename, alt, contentType, byteLength, width, height };
    }
  }
  throw new Error("Invalid media entry");
}

function parseMediaPage(value: unknown): MediaPage {
  if (isObject(value)) {
    const { entries, endCursor, hasNextPage } = value;
    if (
      Array.isArray(entries) &&
      entries.length <= mediaPageLimit &&
      typeof hasNextPage === "boolean" &&
      (endCursor === null || typeof endCursor === "string") &&
      (!hasNextPage || (endCursor !== null && endCursor !== ""))
    ) {
      return { entries: entries.map(parseMediaEntry), endCursor, hasNextPage };
    }
  }
  throw new Error("Invalid media page");
}

async function readMediaIndex(
  variables: AdminMediaIndexQueryVariables,
  signal: AbortSignal,
  request: typeof fetch = fetch,
): Promise<MediaPage> {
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
        const { adminMedia } = data;
        return parseMediaPage(adminMedia);
      }
    }
  }
  throw new Error("Media library unavailable");
}

export type { MediaEntry };
export { mediaPageKey, parseMediaEntry, readMediaIndex };
