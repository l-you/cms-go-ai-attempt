import type { RestoreEditorPostMutationVariables } from "../../../generated/graphql.ts";
import { isObject } from "../../auth/browser-wire.ts";
import { draftGraph } from "../post-draft.ts";
import { uuidV7 } from "../post-list-url.ts";
import { type HistoryScope, sequenceNumber } from "./post-history.ts";

const restoreMutation = /* GraphQL */ `
  mutation RestoreEditorPost($input: RestorePostInput!) {
    restorePost(input: $input) {
      __typename
      ... on PostRestored { postId locale sourceRevisionId revisionId version }
      ... on PostRestoreRejected { code }
    }
  }
`;

type RestoreCommand = RestoreEditorPostMutationVariables["input"];
type Comparison = Readonly<{ head: string; source: string }>;
type RestoreResult =
  | { kind: "restored"; revisionId: string }
  | {
      kind: "stale" | "slug-taken" | "source-unavailable" | "rejected" | "unavailable";
    };

function restoreInput(
  scope: HistoryScope,
  current: string | null,
  comparison: Comparison,
  commandId: string,
): RestoreCommand | null {
  const { head: comparedHead, source: sourceRevisionId } = comparison;
  if (current !== comparedHead || sourceRevisionId === comparedHead) {
    return null;
  }
  return {
    postId: scope.postId,
    locale: scope.locale ?? null,
    expectedRevisionId: comparedHead,
    sourceRevisionId,
    commandId,
  };
}

function readRestoreReceipt(result: unknown, input: RestoreCommand): RestoreResult {
  if (!isObject(result)) {
    return { kind: "unavailable" };
  }
  const { __typename, postId, locale, sourceRevisionId, revisionId, version, code } = result;
  if (
    __typename === "PostRestored" &&
    postId === input.postId &&
    locale === (input.locale ?? null) &&
    sourceRevisionId === input.sourceRevisionId &&
    typeof revisionId === "string" &&
    uuidV7.test(revisionId) &&
    revisionId !== sourceRevisionId &&
    revisionId !== input.expectedRevisionId &&
    sequenceNumber(version)
  ) {
    return { kind: "restored", revisionId };
  }
  if (__typename === "CommandConflict" || code === "STALE_REVISION") {
    return { kind: "stale" };
  }
  if (__typename === "PostRestoreRejected") {
    if (code === "SLUG_TAKEN") {
      return { kind: "slug-taken" };
    }
    if (code === "SOURCE_UNAVAILABLE") {
      return { kind: "source-unavailable" };
    }
    return { kind: "rejected" };
  }
  return { kind: "unavailable" };
}

async function restorePost(input: RestoreCommand): Promise<RestoreResult> {
  try {
    const variables: RestoreEditorPostMutationVariables = { input };
    const { restorePost: result } = await draftGraph(restoreMutation, variables);
    return readRestoreReceipt(result, input);
  } catch {
    return { kind: "unavailable" };
  }
}

export type { Comparison, RestoreCommand, RestoreResult };
export { readRestoreReceipt, restoreInput, restorePost };
