import type {
  AdminExternalLinkDetailQuery,
  AdminExternalLinkDetailQueryVariables,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  query AdminExternalLinkDetail($selector: AdminExternalLinkSelector!) {
    adminExternalLink(selector: $selector) {
      id
      targetUrl
      retired
      head { revisionId version }
      translation { locale title head { revisionId version } }
    }
  }
`;

type LinkDetail = NonNullable<AdminExternalLinkDetailQuery["adminExternalLink"]>;
type LinkHead = LinkDetail["head"];
type LinkSelector = AdminExternalLinkDetailQueryVariables["selector"];

const versionPattern = /^[1-9][0-9]{0,18}$/u;
const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;

function parseHead(value: unknown): LinkHead {
  if (isObject(value)) {
    const { revisionId, version } = value;
    if (
      typeof revisionId === "string" &&
      uuidPattern.test(revisionId) &&
      typeof version === "string" &&
      versionPattern.test(version)
    ) {
      return { revisionId, version };
    }
  }
  throw new Error("Invalid link revision head");
}

function parseTranslation(
  value: unknown,
  locale: LinkSelector["locale"],
): LinkDetail["translation"] {
  if (value === null) {
    return null;
  }
  if (isObject(value)) {
    const { locale: actual, title, head } = value;
    if (actual === locale && typeof title === "string") {
      return { locale, title, head: parseHead(head) };
    }
  }
  throw new Error("Invalid link translation");
}

function parseDetail(value: unknown, selector: LinkSelector): LinkDetail | null {
  if (value === null) {
    return null;
  }
  if (isObject(value)) {
    const { id, targetUrl, retired, head, translation } = value;
    if (id === selector.id && typeof targetUrl === "string" && typeof retired === "boolean") {
      return {
        id,
        targetUrl,
        retired,
        head: parseHead(head),
        translation: parseTranslation(translation, selector.locale),
      };
    }
  }
  throw new Error("Invalid external link details");
}

async function readExternalLinkDetail(
  selector: LinkSelector,
  signal: AbortSignal,
): Promise<LinkDetail | null> {
  const variables: AdminExternalLinkDetailQueryVariables = { selector };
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
        const { adminExternalLink } = data;
        return parseDetail(adminExternalLink, selector);
      }
    }
  }
  throw new Error("External link details unavailable");
}

export type { LinkDetail, LinkSelector };
export { parseHead, readExternalLinkDetail };
