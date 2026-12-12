import type { WithdrawPostLocaleMutationVariables } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { type Draft, draftGraph } from "./post-draft.ts";
import type { PublicationHeads } from "./post-publication.ts";

const operation = /* GraphQL */ `
  mutation WithdrawPostLocale($input: UnpublishPostInput!) {
    unpublishPost(input: $input) {
      __typename
      ... on PostUnpublished {
        postId locale sharedRevisionId localeRevisionId firstPublishedAt
      }
      ... on PostUnpublishRejected { code }
    }
  }
`;

type UnpublishCommand = WithdrawPostLocaleMutationVariables["input"];
type UnpublicationResult = "unpublished" | "stale" | "rejected" | "unavailable";

function unpublicationInput(
  target: Pick<Draft, "postId" | "locale">,
  heads: PublicationHeads,
  commandId: string,
): UnpublishCommand | null {
  const { shared, localized } = heads;
  if (shared === null || localized === null) {
    return null;
  }
  return {
    postId: target.postId,
    locale: target.locale,
    commandId,
    expectedSharedRevisionId: shared,
    expectedLocaleRevisionId: localized,
  };
}

function readUnpublication(value: unknown, input: UnpublishCommand): UnpublicationResult {
  if (!isObject(value)) {
    return "unavailable";
  }
  const { __typename, code, sharedRevisionId, localeRevisionId, firstPublishedAt } = value;
  if (__typename === "CommandConflict" || code === "STALE_REVISION") {
    return "stale";
  }
  if (__typename === "PostUnpublishRejected") {
    return "rejected";
  }
  if (
    __typename === "PostUnpublished" &&
    value["postId"] === input.postId &&
    value["locale"] === input.locale &&
    sharedRevisionId === input.expectedSharedRevisionId &&
    localeRevisionId === input.expectedLocaleRevisionId &&
    typeof firstPublishedAt === "string" &&
    Number.isFinite(Date.parse(firstPublishedAt))
  ) {
    return "unpublished";
  }
  return "unavailable";
}

async function unpublishPost(input: UnpublishCommand): Promise<UnpublicationResult> {
  try {
    const variables: WithdrawPostLocaleMutationVariables = { input };
    const { unpublishPost: result } = await draftGraph(operation, variables);
    return readUnpublication(result, input);
  } catch {
    return "unavailable";
  }
}

export type { UnpublicationResult, UnpublishCommand };
export { readUnpublication, unpublicationInput, unpublishPost };
