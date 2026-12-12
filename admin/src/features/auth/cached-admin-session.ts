import type { QueryClient } from "@tanstack/react-query";
import { createAdminSession } from "./admin-session.ts";

function createCachedAdminSession(cache: QueryClient, origin: string, request = fetch) {
  return createAdminSession(origin, () => cache.clear(), request);
}

export { createCachedAdminSession };
