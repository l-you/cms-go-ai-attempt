import type {
  AdminEditorialDeletionQueryVariables,
  DeleteEditorialPostMutationVariables,
} from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { draftGraph } from "./post-draft.ts";

const read = /* GraphQL */ `
  query AdminEditorialDeletion($selector: AdminPostDeletionSelector!) {
    adminPostDeletion(selector: $selector) { postId stateToken }
  }
`;

const remove = /* GraphQL */ `
  mutation DeleteEditorialPost($input: DeletePostInput!) {
    deletePost(input: $input) {
      __typename
      ... on PostDeleted { postId deletedAt }
      ... on PostDeleteRejected { code }
    }
  }
`;

type DeleteCommand = DeleteEditorialPostMutationVariables["input"];
type DeletionResult = "deleted" | "unavailable" | "stale" | "referenced" | "rejected";
const tokenShape = /^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$/u;

function readDeletionToken(value: unknown, postId: string): string | null {
  if (value === null) {
    return null;
  }
  if (!isObject(value) || value["postId"] !== postId) {
    throw new Error("Invalid post deletion target");
  }
  const { stateToken } = value;
  if (typeof stateToken !== "string" || !tokenShape.test(stateToken)) {
    throw new Error("Invalid post deletion token");
  }
  return stateToken;
}

function readDeletion(value: unknown, postId: string): DeletionResult {
  if (!isObject(value)) {
    return "unavailable";
  }
  const { __typename, code, deletedAt } = value;
  if (__typename === "CommandConflict") {
    return "stale";
  }
  if (__typename === "PostDeleteRejected") {
    switch (code) {
      case "STALE_REVISION":
        return "stale";
      case "REFERENCED":
        return "referenced";
      default:
        return "rejected";
    }
  }
  if (
    __typename === "PostDeleted" &&
    value["postId"] === postId &&
    typeof deletedAt === "string" &&
    Number.isFinite(Date.parse(deletedAt))
  ) {
    return "deleted";
  }
  return "unavailable";
}

async function loadDeletionToken(postId: string): Promise<string | null> {
  const variables: AdminEditorialDeletionQueryVariables = { selector: { postId } };
  const { adminPostDeletion } = await draftGraph(read, variables);
  return readDeletionToken(adminPostDeletion, postId);
}

async function deletePost(input: DeleteCommand): Promise<DeletionResult> {
  try {
    const variables: DeleteEditorialPostMutationVariables = { input };
    const { deletePost: result } = await draftGraph(remove, variables);
    return readDeletion(result, input.postId);
  } catch {
    return "unavailable";
  }
}

export type { DeleteCommand, DeletionResult };
export { deletePost, loadDeletionToken, readDeletion, readDeletionToken };
