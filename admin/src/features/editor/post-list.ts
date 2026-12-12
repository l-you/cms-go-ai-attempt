import type { AdminPostsQuery, AdminPostsQueryVariables } from "../../generated/graphql.ts";
import { isObject } from "../auth/browser-wire.ts";
import { draftGraph } from "./post-draft.ts";

const operation = /* GraphQL */ `
  query AdminPosts($filter: AdminPostFilter!, $first: Int!, $after: String) {
    adminPosts(filter: $filter, first: $first, after: $after) {
      endCursor hasNextPage entries { id title slug updatedAt kind published }
    }
  }
`;

const postListKey = ["adminPosts"] as const;

type PostPage = NonNullable<AdminPostsQuery["adminPosts"]>;

function readEntry(value: unknown): PostPage["entries"][number] {
  if (isObject(value)) {
    const { id, title, slug, updatedAt, kind, published } = value;
    if (
      typeof id === "string" &&
      typeof title === "string" &&
      typeof slug === "string" &&
      typeof updatedAt === "string" &&
      (kind === "SHORT" || kind === "LONG") &&
      typeof published === "boolean"
    ) {
      return { id, title, slug, updatedAt, kind, published };
    }
  }
  throw new Error("Invalid post list row");
}

async function readPostPage(
  variables: AdminPostsQueryVariables,
  signal: AbortSignal,
): Promise<PostPage> {
  const { adminPosts: page } = await draftGraph(operation, variables, signal);
  if (isObject(page)) {
    const { entries, endCursor, hasNextPage } = page;
    if (
      Array.isArray(entries) &&
      (endCursor === null || typeof endCursor === "string") &&
      typeof hasNextPage === "boolean" &&
      (!hasNextPage || typeof endCursor === "string")
    ) {
      return { entries: entries.map(readEntry), endCursor, hasNextPage };
    }
  }
  throw new Error("Invalid post page");
}

export type { PostPage };
export { postListKey, readPostPage };
