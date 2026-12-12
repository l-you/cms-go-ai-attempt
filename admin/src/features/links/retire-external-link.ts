import type { RetireEditorialLinkMutationVariables } from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";
import { parseHead } from "./external-link-detail.ts";

const operation = /* GraphQL */ `
  mutation RetireEditorialLink($input: RetireExternalLinkInput!) {
    retireExternalLink(input: $input) {
      __typename
      ... on ExternalLinkWritten { linkId locale retired head { revisionId version } }
      ... on ExternalLinkWriteRejected { code }
    }
  }
`;

type RetirementInput = RetireEditorialLinkMutationVariables["input"];
type RetirementResult = "retired" | "stale" | "referenced" | "rejected" | "unknown";

function matchesRetirement(value: Record<string, unknown>, input: RetirementInput): boolean {
  const { linkId, locale, retired, head } = value;
  if (linkId !== input.target.linkId || locale !== null || retired !== true) {
    return false;
  }
  try {
    const { revisionId, version } = parseHead(head);
    return (
      revisionId !== input.target.expectedRevisionId &&
      BigInt(version) === BigInt(input.target.expectedVersion) + 1n
    );
  } catch {
    return false;
  }
}

function readLinkRetirement(value: unknown, input: RetirementInput): RetirementResult {
  if (!isObject(value)) {
    return "unknown";
  }
  const { __typename, code } = value;
  switch (__typename) {
    case "ExternalLinkWritten":
      if (matchesRetirement(value, input)) {
        return "retired";
      }
      return "unknown";
    case "ExternalLinkWriteStale":
    case "CommandConflict":
      return "stale";
    case "ExternalLinkWriteRejected":
      if (code === "REFERENCED") {
        return "referenced";
      }
      return "rejected";
    case "ExternalLinkWriteInvalidInput":
      return "rejected";
    default:
      return "unknown";
  }
}

async function retireExternalLink(input: RetirementInput): Promise<RetirementResult> {
  const variables: RetireEditorialLinkMutationVariables = { input };
  const options = requestOptions(undefined);
  options.headers.set("Content-Type", "application/json");
  try {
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
      const reply: unknown = await response.json();
      if (isObject(reply)) {
        const { data, errors } = reply;
        if (errors === undefined && isObject(data)) {
          const { retireExternalLink: result } = data;
          return readLinkRetirement(result, input);
        }
      }
    }
  } catch {
    return "unknown";
  }
  return "unknown";
}

export type { RetirementInput, RetirementResult };
export { readLinkRetirement, retireExternalLink };
