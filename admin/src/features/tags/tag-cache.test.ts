import { QueryClient } from "@tanstack/react-query";
import { expect, it } from "vitest";
import { invalidateTag } from "./tag-cache.ts";

it("refreshes tag caches and preserves unrelated entities", async () => {
  const cache = new QueryClient();
  const affected = [
    ["tags", "UK_UA"],
    ["tags", "DE_DE"],
    ["tag", "tag-id", "UK_UA"],
    ["tagHistory", { id: "tag-id", locale: "UK_UA" }],
    ["sharedRelationChoices", "tags", "UK_UA"],
  ];
  const untouched = [
    ["tag", "other-id", "UK_UA"],
    ["sharedRelationChoices", "authors", "UK_UA"],
  ];
  for (const key of [...affected, ...untouched]) {
    cache.setQueryData(key, "cached");
  }
  await invalidateTag(cache, "tag-id");
  for (const key of affected) {
    expect(cache.getQueryState(key)?.isInvalidated).toBe(true);
  }
  for (const key of untouched) {
    expect(cache.getQueryState(key)?.isInvalidated).toBe(false);
  }
  cache.clear();
});
