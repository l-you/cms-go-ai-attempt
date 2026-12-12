import type { RestoreLinkRevisionMutationVariables } from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";
import { parseHead } from "./external-link-detail.ts";

const operation = /* GraphQL */ `
  mutation RestoreLinkRevision($input: RestoreExternalLinkInput!) {
    restoreExternalLink(input: $input) {
      __typename
      ... on ExternalLinkRestored { linkId locale retired head { revisionId version } }
      ... on ExternalLinkRestoreStale { current { revisionId version } }
    }
  }
`;

type RestoreInput = RestoreLinkRevisionMutationVariables["input"];
type RestoreResult = "restored" | "stale" | "rejected" | "unknown";
const invalidType = `ExternalLinkRestore${"InvalidInput"}`;

function parseReply(payload: unknown, input: RestoreInput): RestoreResult {
  if (!isObject(payload)) {
    return "unknown";
  }
  const { data, errors } = payload;
  if (errors !== undefined || !isObject(data)) {
    return "unknown";
  }
  const { restoreExternalLink: result } = data;
  if (!isObject(result)) {
    return "unknown";
  }
  const { __typename: type, head, linkId, locale, retired, current } = result;
  if (
    type === "ExternalLinkRestored" &&
    linkId === input.target.linkId &&
    locale === (input.target.locale ?? null) &&
    typeof retired === "boolean" &&
    BigInt(parseHead(head).version) === BigInt(input.target.expectedVersion) + 1n
  ) {
    return "restored";
  }
  if (type === "ExternalLinkRestoreStale") {
    parseHead(current);
    return "stale";
  }
  if (
    type === "ExternalLinkRestoreRejected" ||
    type === invalidType ||
    type === "CommandConflict"
  ) {
    return "rejected";
  }
  return "unknown";
}

async function restoreExternalLink(input: RestoreInput): Promise<RestoreResult> {
  const variables: RestoreLinkRevisionMutationVariables = { input };
  const options = requestOptions(undefined);
  options.headers.set("Content-Type", "application/json");
  try {
    const reply = await fetch("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query: operation, variables }),
    });
    const mime = jsonMediaType(reply);
    if (reply.ok && (mime === "application/json" || mime === "application/graphql-response+json")) {
      const payload: unknown = await reply.json();
      return parseReply(payload, input);
    }
  } catch {
    return "unknown";
  }
  return "unknown";
}

export type { RestoreInput, RestoreResult };
export { restoreExternalLink };
