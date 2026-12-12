import type {
  AdminPostDraftQuery,
  AdminPostDraftQueryVariables,
  SavePostDraftMutationVariables,
} from "../../generated/graphql.ts";
import { isObject, requestOptions } from "../auth/browser-wire.ts";
import type { SaveResult } from "./draft-autosave.ts";

const read = /* GraphQL */ `
  query AdminPostDraft($selector: AdminPostDraftSelector!) {
    adminPostDraft(selector: $selector) {
      postId locale title markdown slug draftRevisionId draftVersion
      seoTitle seoDescription seoMediaId
      sharedDraftRevisionId sharedDraftVersion authorIds tagIds attachmentId
      publishedRevisionId sharedPublishedRevisionId
    }
  }
`;

const write = /* GraphQL */ `
  mutation SavePostDraft($input: SavePostTranslationDraftInput!) {
    savePostTranslationDraft(input: $input) {
      __typename
      ... on PostDraftSaved { revisionId postId locale }
      ... on PostDraftRejected { code }
    }
  }
`;

type Draft = NonNullable<AdminPostDraftQuery["adminPostDraft"]>;
type DraftFields = Pick<
  Draft,
  "title" | "markdown" | "slug" | "seoTitle" | "seoDescription" | "seoMediaId"
>;

function draftFields({
  title,
  markdown,
  slug,
  seoTitle,
  seoDescription,
  seoMediaId,
}: DraftFields): DraftFields {
  return { title, markdown, slug, seoTitle, seoDescription, seoMediaId };
}

function sameDraftFields(left: DraftFields, right: DraftFields): boolean {
  return (
    left.title === right.title &&
    left.markdown === right.markdown &&
    left.slug === right.slug &&
    left.seoTitle === right.seoTitle &&
    left.seoDescription === right.seoDescription &&
    left.seoMediaId === right.seoMediaId
  );
}

type DraftSelector = AdminPostDraftQueryVariables["selector"];

async function draftGraph(
  query: string,
  variables: object,
  signal?: AbortSignal,
): Promise<Record<string, unknown>> {
  const options = requestOptions(signal);
  options.headers.set("Content-Type", "application/json");
  const response = await fetch("/graphql", {
    ...options,
    method: "POST",
    body: JSON.stringify({ query, variables }),
  });
  const payload: unknown = await response.json();
  if (
    !(response.ok && isObject(payload)) ||
    payload["errors"] !== undefined ||
    !isObject(payload["data"])
  ) {
    throw new Error("Draft request unavailable");
  }
  return payload["data"];
}

function nullableText(value: unknown): value is string | null {
  return value === null || typeof value === "string";
}

function stringList(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((item: unknown) => typeof item === "string");
}

async function loadDraft(selector: DraftSelector): Promise<Draft | null> {
  const variables: AdminPostDraftQueryVariables = { selector };
  const { adminPostDraft: draft } = await draftGraph(read, variables);
  if (draft === null) {
    return null;
  }
  if (!isObject(draft)) {
    throw new Error("Invalid draft");
  }
  const { postId, locale, title, markdown, slug, draftRevisionId, draftVersion } = draft;
  const { seoTitle, seoDescription, seoMediaId } = draft;
  const { publishedRevisionId, sharedPublishedRevisionId } = draft;
  const { sharedDraftRevisionId, sharedDraftVersion, authorIds, tagIds, attachmentId } = draft;
  if (
    postId === selector.postId &&
    locale === selector.locale &&
    typeof title === "string" &&
    typeof markdown === "string" &&
    typeof slug === "string" &&
    typeof draftRevisionId === "string" &&
    typeof draftVersion === "string" &&
    nullableText(seoTitle) &&
    nullableText(seoDescription) &&
    nullableText(seoMediaId) &&
    nullableText(publishedRevisionId) &&
    nullableText(sharedPublishedRevisionId) &&
    nullableText(attachmentId) &&
    typeof sharedDraftRevisionId === "string" &&
    typeof sharedDraftVersion === "string" &&
    stringList(authorIds) &&
    stringList(tagIds)
  ) {
    return {
      postId,
      locale: selector.locale,
      title,
      markdown,
      slug,
      draftRevisionId,
      draftVersion,
      seoTitle,
      seoDescription,
      seoMediaId,
      publishedRevisionId,
      sharedPublishedRevisionId,
      sharedDraftRevisionId,
      sharedDraftVersion,
      authorIds,
      tagIds,
      attachmentId,
    };
  }
  throw new Error("Invalid draft");
}

async function saveDraft(
  draft: Draft,
  fields: DraftFields,
  expectedRevisionId: string,
  commandId: string,
): Promise<SaveResult> {
  const { postId, locale } = draft;
  const variables: SavePostDraftMutationVariables = {
    input: {
      postId,
      locale,
      ...fields,
      expectedRevisionId,
      commandId,
      saveKind: "AUTOSAVE",
    },
  };
  try {
    const { savePostTranslationDraft: result } = await draftGraph(write, variables);
    if (isObject(result)) {
      const { __typename, postId: savedPost, locale: savedLocale, revisionId, code } = result;
      if (
        __typename === "PostDraftSaved" &&
        savedPost === postId &&
        savedLocale === locale &&
        typeof revisionId === "string"
      ) {
        return { kind: "saved", revision: revisionId };
      }
      if (__typename === "PostDraftRejected") {
        return { kind: code === "STALE_REVISION" ? "stale" : "rejected" };
      }
      if (__typename === "CommandConflict") {
        return { kind: "stale" };
      }
    }
  } catch {
    return { kind: "unavailable" };
  }
  return { kind: "unavailable" };
}

export type { Draft, DraftFields, DraftSelector };
export { draftFields, draftGraph, loadDraft, sameDraftFields, saveDraft };
