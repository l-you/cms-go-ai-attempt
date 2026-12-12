import type { AdminPostFilter, Locale } from "../../generated/graphql.ts";

const keys = [
  "postsLocale",
  "postsSearch",
  "postsKind",
  "postsPublished",
  "postsAuthor",
  "postsTag",
  "postsAfter",
] as const;
const uuidV7 =
  /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-7[0-9a-fA-F]{3}-[89aAbB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$/u;

function readPostListURL(params: URLSearchParams, enabled: readonly Locale[], fallback: Locale) {
  const requested = params.get(keys[0]);
  const locale = enabled.find((code) => code === requested) ?? fallback;
  const search = params.get(keys[1])?.trim();
  const kind = params.get(keys[2]);
  const published = params.get(keys[3]);
  const authorId = params.get(keys[4])?.toLowerCase();
  const tagId = params.get(keys[5])?.toLowerCase();
  const filter: AdminPostFilter = {
    locale,
    ...(search && { search }),
    ...((kind === "SHORT" || kind === "LONG") && { kind }),
    ...((published === "true" || published === "false") && { published: published === "true" }),
    ...(authorId !== undefined && uuidV7.test(authorId) && { authorId }),
    ...(tagId !== undefined && uuidV7.test(tagId) && { tagId }),
  };
  const after = params.get(keys[6]) ?? undefined;
  return { filter, after: locale === requested ? after : undefined };
}

function writePostListURL(source: URLSearchParams, filter: AdminPostFilter, after?: string) {
  const result = new URLSearchParams(source);
  const values = [
    filter.locale,
    filter.search?.trim(),
    filter.kind,
    filter.published?.toString(),
    filter.authorId,
    filter.tagId,
    after,
  ];
  for (const [index, key] of keys.entries()) {
    const value = values[index];
    if (value === null || value === undefined || value === "") {
      result.delete(key);
    } else {
      result.set(key, value);
    }
  }
  return result;
}

export { readPostListURL, uuidV7, writePostListURL };
