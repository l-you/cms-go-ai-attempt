import type {
  AuthorChoicesQueryVariables,
  TagChoicesQueryVariables,
} from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { draftGraph } from "./post-draft.ts";

const authors = /* GraphQL */ `
  query AuthorChoices($locale: Locale!, $after: String) {
    adminAuthors(locale: $locale, after: $after) {
      entries { id name slug retired } endCursor hasNextPage
    }
  }
`;
const tags = /* GraphQL */ `
  query TagChoices($locale: Locale!, $after: String) {
    adminTags(locale: $locale, after: $after) {
      entries { id title identifier retired } endCursor hasNextPage
    }
  }
`;

type RelationKind = "authors" | "tags";
type Option = Readonly<{ id: string; label: string }>;

function relationOption(value: unknown): Option[] {
  if (isObject(value)) {
    const { id, retired, name, title, slug, identifier } = value;
    const label = name ?? title ?? slug ?? identifier;
    if (retired === false && typeof id === "string" && typeof label === "string") {
      return [{ id, label }];
    }
  }
  return [];
}

async function loadRelationOptions(
  kind: RelationKind,
  variables: AuthorChoicesQueryVariables & TagChoicesQueryVariables,
  signal: AbortSignal,
) {
  const operation = kind === "authors" ? authors : tags;
  const data = await draftGraph(operation, variables, signal);
  const page = kind === "authors" ? data["adminAuthors"] : data["adminTags"];
  if (isObject(page)) {
    const { entries, hasNextPage, endCursor } = page;
    if (
      Array.isArray(entries) &&
      typeof hasNextPage === "boolean" &&
      (!hasNextPage || typeof endCursor === "string")
    ) {
      return { options: entries.flatMap(relationOption), next: hasNextPage ? endCursor : null };
    }
  }
  throw new Error("Invalid relation choices");
}

export type { RelationKind };
export { loadRelationOptions };
