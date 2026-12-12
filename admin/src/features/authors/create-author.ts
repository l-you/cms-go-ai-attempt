import type {
  CreateAdminAuthorMutationVariables,
  CreateAuthorInput,
} from "../../generated/graphql.ts";
import { isObject, jsonMediaType, requestOptions } from "../auth/browser-wire.ts";

const operation = /* GraphQL */ `
  mutation CreateAdminAuthor($input: CreateAuthorInput!) {
    createAuthor(input: $input) {
      __typename
      ... on AuthorCreated { authorId globalRevisionId localeRevisionId }
      ... on AuthorCreationInvalidInput { field }
      ... on AuthorCreationRejected { code }
    }
  }
`;
type AuthorCreationResult =
  | Readonly<{ kind: "created"; authorId: string }>
  | Readonly<{ kind: "invalid" | "slug-taken" | "reference" | "denied" | "conflict" | "unknown" }>;
const revisionId = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;

function authorCreationResult(value: unknown): AuthorCreationResult {
  if (isObject(value)) {
    const { __typename, authorId, globalRevisionId, localeRevisionId, code } = value;
    if (
      __typename === "AuthorCreated" &&
      typeof authorId === "string" &&
      typeof globalRevisionId === "string" &&
      typeof localeRevisionId === "string" &&
      [authorId, globalRevisionId, localeRevisionId].every((id) => revisionId.test(id))
    ) {
      return { kind: "created", authorId };
    }
    if (__typename === "AuthorCreationInvalidInput") {
      return { kind: "invalid" };
    }
    if (__typename === "CommandConflict") {
      return { kind: "conflict" };
    }
    if (__typename === "AuthorCreationRejected") {
      if (code === "SLUG_TAKEN") {
        return { kind: "slug-taken" };
      }
      if (code === "REFERENCE_UNAVAILABLE") {
        return { kind: "reference" };
      }
      if (code === "UNAUTHENTICATED" || code === "FORBIDDEN") {
        return { kind: "denied" };
      }
    }
  }
  return { kind: "unknown" };
}

async function createAuthor(input: CreateAuthorInput): Promise<AuthorCreationResult> {
  const variables: CreateAdminAuthorMutationVariables = { input };
  const options = requestOptions(undefined);
  options.headers.set("Content-Type", "application/json");
  try {
    const reply = await fetch("/graphql", {
      ...options,
      method: "POST",
      body: JSON.stringify({ query: operation, variables }),
    });
    const mime = jsonMediaType(reply);
    if (reply.ok && (mime === "application/json" || mime === "application/graphql-response+json")) {
      const body: unknown = await reply.json();
      if (isObject(body) && body["errors"] === undefined && isObject(body["data"])) {
        return authorCreationResult(body["data"]["createAuthor"]);
      }
    }
  } catch {
    return { kind: "unknown" };
  }
  return { kind: "unknown" };
}

export type { AuthorCreationResult };
export { createAuthor };
