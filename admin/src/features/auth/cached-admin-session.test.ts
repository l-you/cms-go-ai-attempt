import { QueryClient } from "@tanstack/react-query";
import { expect, it, vi } from "vitest";
import { createCachedAdminSession } from "./cached-admin-session.ts";

const origin = "https://cms.example.test";
const principalId = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const key = ["metadata", "draft"];
const fixtureNonceLength = 32;
const nonce = `ory_lst_${"a".repeat(fixtureNonceLength)}`;
const logoutTokenKey = "logout_token";
const logoutUrlKey = "logout_url";

function viewer(role: "EDITOR" | "OWNER"): Response {
  return Response.json({ data: { viewer: { id: principalId, role } } });
}

it("clears the admin query cache when the role changes or logout is confirmed", async () => {
  const cache = new QueryClient();
  const request = vi
    .fn<typeof fetch>()
    .mockResolvedValueOnce(viewer("EDITOR"))
    .mockResolvedValueOnce(viewer("EDITOR"))
    .mockResolvedValueOnce(viewer("OWNER"))
    .mockResolvedValueOnce(
      Response.json({
        [logoutTokenKey]: nonce,
        [logoutUrlKey]: `${origin}/auth/self-service/logout?token=${nonce}`,
      }),
    )
    .mockResolvedValueOnce(new Response(null, { status: 204 }));
  const session = createCachedAdminSession(cache, origin, request);

  await session.refresh();
  cache.setQueryData(key, "editor draft");
  await session.refresh();
  expect(cache.getQueryData(key)).toBe("editor draft");

  await session.refresh();
  expect(cache.getQueryData(key)).toBeUndefined();

  cache.setQueryData(key, "owner draft");
  expect(await session.logout()).toEqual({ kind: "anonymous" });
  expect(cache.getQueryData(key)).toBeUndefined();
});
