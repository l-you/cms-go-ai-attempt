import type { CreatePostInput, CreatePostMutationVariables } from "../../generated/graphql.ts";
import { isObject, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  mutation CreatePost($input: CreatePostInput!) {
    createPost(input: $input) {
      __typename
      ... on PostCreated { postId globalRevisionId revisionId }
      ... on PostCreationRejected { code }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;

type CreatePostOutcome = "created" | "slug-taken" | "rejected" | "unavailable";

async function createPost(input: CreatePostInput): Promise<CreatePostOutcome> {
  const variables: CreatePostMutationVariables = { input };
  const options = requestOptions(undefined);
  options.headers.set("Content-Type", "application/json");
  try {
    const response = await fetch("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query: operation, variables }),
    });
    if (!response.ok) {
      return "unavailable";
    }

    const payload: unknown = await response.json();
    if (!isObject(payload)) {
      return "unavailable";
    }
    const { data, errors } = payload;
    if (errors !== undefined || !isObject(data)) {
      return "unavailable";
    }
    const { createPost: result } = data;
    if (!isObject(result)) {
      return "unavailable";
    }
    const { __typename, code, postId, globalRevisionId, revisionId } = result;
    switch (__typename) {
      case "PostCreated":
        if (
          typeof postId === "string" &&
          typeof globalRevisionId === "string" &&
          typeof revisionId === "string"
        ) {
          return "created";
        }
        return "unavailable";
      case "PostCreationRejected":
        if (code === "SLUG_TAKEN") {
          return "slug-taken";
        }
        return "rejected";
      case "CommandConflict":
        return "rejected";
      default:
        return "unavailable";
    }
  } catch {
    return "unavailable";
  }
}

export type { CreatePostOutcome };
export { createPost };
