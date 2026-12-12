import type { QueryClient } from "@tanstack/react-query";
import { pageKey } from "./tag-index.ts";

async function invalidateTag(cache: QueryClient, id: string): Promise<void> {
  await Promise.all([
    cache.invalidateQueries({ queryKey: pageKey }),
    cache.invalidateQueries({ queryKey: ["tag", id] }),
    cache.invalidateQueries({ queryKey: ["tagHistory", { id }] }),
    cache.invalidateQueries({ queryKey: ["sharedRelationChoices", "tags"] }),
  ]);
}

export { invalidateTag };
