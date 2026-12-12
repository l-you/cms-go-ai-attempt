import type { AdminTagDetailQuery, AdminTagDetailQueryVariables } from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  query AdminTagDetail($selector: AdminTagSelector!) {
    adminTag(selector: $selector) {
      id
      identifier
      retired
      head { revisionId version }
      translation { locale title head { revisionId version } }
    }
  }
`;

type TagDetail = NonNullable<AdminTagDetailQuery["adminTag"]>;
type TagHead = TagDetail["head"];
type TagSelector = AdminTagDetailQueryVariables["selector"];

const maximumVersion = 9223372036854775807n;
const versionPattern = /^[1-9][0-9]{0,18}$/u;
const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;

function parseHead(value: unknown): TagHead {
  if (isObject(value)) {
    const { revisionId, version } = value;
    if (
      typeof revisionId === "string" &&
      uuidPattern.test(revisionId) &&
      typeof version === "string" &&
      versionPattern.test(version) &&
      BigInt(version) <= maximumVersion
    ) {
      return { revisionId, version };
    }
  }
  throw new Error("Invalid tag revision head");
}

function parseTranslation(value: unknown, locale: TagSelector["locale"]): TagDetail["translation"] {
  if (value === null) {
    return null;
  }
  if (isObject(value)) {
    const { locale: actual, title, head } = value;
    if (actual === locale && typeof title === "string") {
      return { locale, title, head: parseHead(head) };
    }
  }
  throw new Error("Invalid tag translation");
}

function parseDetail(value: unknown, selector: TagSelector): TagDetail | null {
  if (value === null) {
    return null;
  }
  if (isObject(value)) {
    const { id, identifier, retired, head, translation } = value;
    if (id === selector.id && typeof identifier === "string" && typeof retired === "boolean") {
      return {
        id,
        identifier,
        retired,
        head: parseHead(head),
        translation: parseTranslation(translation, selector.locale),
      };
    }
  }
  throw new Error("Invalid tag details");
}

async function readTagDetail(
  selector: TagSelector,
  signal: AbortSignal,
  request: typeof fetch = fetch,
): Promise<TagDetail | null> {
  const variables: AdminTagDetailQueryVariables = { selector };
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
        const { adminTag } = data;
        return parseDetail(adminTag, selector);
      }
    }
  }
  throw new Error("External link details unavailable");
}

export type { TagDetail, TagSelector };
export { parseHead, readTagDetail };
