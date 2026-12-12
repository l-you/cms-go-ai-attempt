import type { PublishPostDraftMutationVariables } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { type Draft, draftGraph } from "./post-draft.ts";
import { uuidV7 } from "./post-list-url.ts";

const operation = /* GraphQL */ `
  mutation PublishPostDraft($input: PublishPostInput!) {
    publishPost(input: $input) {
      __typename
      ... on PostPublished {
        postId locale sharedRevisionId localeRevisionId firstPublishedAt
      }
      ... on PostPublishRejected { code }
    }
  }
`;

type PublishCommand = PublishPostDraftMutationVariables["input"];
type PublicationTarget = Pick<Draft, "postId" | "locale" | "sharedPublishedRevisionId">;
type PublicationHeads = Readonly<{ localized: string | null; shared: string | null }>;
type Published = Readonly<{
  kind: "published";
  sharedRevisionId: string;
  localeRevisionId: string;
}>;
type PublicationResult =
  | Published
  | {
      kind: "stale" | "rejected" | "unavailable";
    };

function publicationInput(
  draft: PublicationTarget,
  heads: PublicationHeads,
  mode: PublishCommand["mode"],
  commandId: string,
): PublishCommand | null {
  const { shared, localized } = heads;
  if (
    shared === null ||
    localized === null ||
    (draft.sharedPublishedRevisionId === null && mode === "LOCALE_ONLY")
  ) {
    return null;
  }
  return {
    commandId,
    postId: draft.postId,
    locale: draft.locale,
    expectedSharedRevisionId: shared,
    expectedLocaleRevisionId: localized,
    mode,
  };
}

function readPublication(value: unknown, input: PublishCommand): PublicationResult {
  if (!isObject(value)) {
    return { kind: "unavailable" };
  }
  const { __typename, code, sharedRevisionId, localeRevisionId, firstPublishedAt } = value;
  if (__typename === "PostPublishRejected" || __typename === "CommandConflict") {
    return {
      kind: code === "STALE_REVISION" || __typename === "CommandConflict" ? "stale" : "rejected",
    };
  }
  if (
    __typename === "PostPublished" &&
    value["postId"] === input.postId &&
    value["locale"] === input.locale &&
    localeRevisionId === input.expectedLocaleRevisionId &&
    typeof sharedRevisionId === "string" &&
    uuidV7.test(sharedRevisionId) &&
    (input.mode === "LOCALE_ONLY" || sharedRevisionId === input.expectedSharedRevisionId) &&
    typeof firstPublishedAt === "string" &&
    Number.isFinite(Date.parse(firstPublishedAt))
  ) {
    return { kind: "published", sharedRevisionId, localeRevisionId };
  }
  return { kind: "unavailable" };
}

async function publishPost(input: PublishCommand): Promise<PublicationResult> {
  try {
    const variables: PublishPostDraftMutationVariables = { input };
    const { publishPost: result } = await draftGraph(operation, variables);
    return readPublication(result, input);
  } catch {
    return { kind: "unavailable" };
  }
}

export type { PublicationHeads, PublishCommand, Published };
export { publicationInput, publishPost, readPublication };
