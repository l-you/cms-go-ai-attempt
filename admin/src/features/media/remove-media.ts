import type { DeleteMediaInput } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { mediaGraph } from "./media-graph.ts";

const operation = /* GraphQL */ `
  mutation RemoveAdminMedia($input: DeleteMediaInput!) {
    deleteMedia(input: $input) {
      __typename
      ... on MediaDeleted { mediaId deletedAt }
      ... on MediaDeleteRejected { code }
      ... on CommandConflict { conflictCode: code }
    }
  }
`;
type RemovalResult =
  | Readonly<{ kind: "removed"; deletedAt: string }>
  | Readonly<{ kind: "referenced" | "denied" | "missing" | "invalid" | "conflict" | "unknown" }>;

function parseRemoval(value: unknown, input: DeleteMediaInput): RemovalResult {
  if (isObject(value)) {
    const { __typename, mediaId, deletedAt, code, conflictCode } = value;
    if (
      __typename === "MediaDeleted" &&
      mediaId === input.mediaId &&
      typeof deletedAt === "string" &&
      Number.isFinite(Date.parse(deletedAt))
    ) {
      return { kind: "removed", deletedAt };
    }
    if (__typename === "CommandConflict" && conflictCode === "COMMAND_CONFLICT") {
      return { kind: "conflict" };
    }
    if (__typename === "MediaDeleteRejected") {
      switch (code) {
        case "MEDIA_REFERENCED":
          return { kind: "referenced" };
        case "MEDIA_NOT_FOUND":
          return { kind: "missing" };
        case "UNAUTHENTICATED":
        case "FORBIDDEN":
          return { kind: "denied" };
        case "INVALID_INPUT":
          return { kind: "invalid" };
        default:
          break;
      }
    }
  }
  return { kind: "unknown" };
}

async function removeMedia(input: DeleteMediaInput, signal: AbortSignal): Promise<RemovalResult> {
  try {
    const { deleteMedia } = await mediaGraph(operation, { input }, signal);
    return parseRemoval(deleteMedia, input);
  } catch {
    return { kind: "unknown" };
  }
}

export type { RemovalResult };
export { removeMedia };
