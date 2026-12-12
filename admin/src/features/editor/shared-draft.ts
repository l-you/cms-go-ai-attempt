import type { SaveSharedDraftMutationVariables } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import type { SaveResult } from "./draft-autosave.ts";
import { draftGraph } from "./post-draft.ts";
import { uuidV7 } from "./post-list-url.ts";

const operation = /* GraphQL */ `
  mutation SaveSharedDraft($input: SavePostSharedDraftInput!) {
    savePostSharedDraft(input: $input) {
      __typename
      ... on PostSharedDraftSaved { postId revisionId }
      ... on PostDraftRejected { code }
    }
  }
`;

type SharedCommand = SaveSharedDraftMutationVariables["input"];
type SharedFields = Pick<SharedCommand, "authorIds" | "tagIds"> & {
  readonly attachmentId: string | null;
};

const relationSeparator = /\s*,\s*/u;

function relationIDs(value: string): string[] {
  return value
    .trim()
    .split(relationSeparator)
    .filter(Boolean)
    .map((id) => id.toLowerCase());
}

function validIDs(ids: readonly string[]): boolean {
  return ids.every((id) => uuidV7.test(id)) && new Set(ids).size === ids.length;
}

function readSharedFields(fields: FormData): SharedFields | null {
  const authorIds = relationIDs(String(fields.get("authors") ?? ""));
  const tagIds = relationIDs(String(fields.get("tags") ?? ""));
  const attachmentId =
    String(fields.get("attachment") ?? "")
      .trim()
      .toLowerCase() || null;
  if (authorIds.length === 0 || !validIDs(authorIds) || !validIDs(tagIds)) {
    return null;
  }
  if (attachmentId !== null && !uuidV7.test(attachmentId)) {
    return null;
  }
  return { authorIds, tagIds, attachmentId };
}

async function saveSharedDraft(input: SharedCommand): Promise<SaveResult> {
  const variables: SaveSharedDraftMutationVariables = { input };
  try {
    const { savePostSharedDraft: result } = await draftGraph(operation, variables);
    if (isObject(result)) {
      const { __typename, postId, revisionId, code } = result;
      if (
        __typename === "PostSharedDraftSaved" &&
        postId === input.postId &&
        typeof revisionId === "string" &&
        uuidV7.test(revisionId)
      ) {
        return { kind: "saved", revision: revisionId };
      }
      if (code === "STALE_REVISION" || __typename === "CommandConflict") {
        return { kind: "stale" };
      }
      if (__typename === "PostDraftRejected") {
        return { kind: "rejected" };
      }
    }
  } catch {
    return { kind: "unavailable" };
  }
  return { kind: "unavailable" };
}

export type { SharedCommand };
export { readSharedFields, saveSharedDraft };
