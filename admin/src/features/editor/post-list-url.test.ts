import { expect, it } from "vitest";
import { readPostListURL, writePostListURL } from "./post-list-url.ts";

it("round-trips post filters and discards a cursor when applying a new filter", () => {
  const author = "019f3850-0000-7000-8000-000000000015";
  const filter = {
    locale: "UK_UA",
    search: " draft ",
    kind: "SHORT",
    published: false,
    authorId: author,
  } as const;
  const source = new URLSearchParams("other=keep&postsAfter=old");
  const result = writePostListURL(source, filter);
  expect(result.get("other")).toBe("keep");
  expect(result.has("postsAfter")).toBe(false);
  expect(readPostListURL(result, ["EN_US", "UK_UA"], "EN_US")).toEqual({
    filter: { ...filter, search: "draft" },
    after: undefined,
  });
});
