import { describe, expect, it, vi } from "vitest";
import { createAdminSession } from "./admin-session.ts";

const origin = "https://cms.example.test";
const firstId = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const secondId = "017f22e2-79b0-7cc3-98c4-dc0c0c073991";
const fixtureNonceLength = 32;
const nonce = `ory_lst_${"a".repeat(fixtureNonceLength)}`;
const action = `/auth/self-service/logout?token=${nonce}`;
const logoutUrlKey = "logout_url";
const logoutTokenKey = "logout_token";

function viewer(id: string, role: "OWNER" | "EDITOR"): Response {
  return Response.json({ data: { viewer: { id, role } } });
}

function logoutFlow(target = origin + action): Response {
  return Response.json({ [logoutUrlKey]: target, [logoutTokenKey]: nonce });
}

describe("admin session cache ownership", () => {
  it("clears the cache on principal and role changes, without clearing on an outage", async () => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(viewer(firstId, "OWNER"))
      .mockResolvedValueOnce(viewer(firstId, "OWNER"))
      .mockResolvedValueOnce(
        Response.json({ data: { viewer: null }, errors: [{ message: "secret" }] }),
      )
      .mockResolvedValueOnce(viewer(firstId, "EDITOR"))
      .mockResolvedValueOnce(viewer(secondId, "EDITOR"))
      .mockResolvedValueOnce(Response.json({ data: { viewer: null } }));
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);

    expect(await session.refresh()).toEqual({
      kind: "authenticated",
      principal: { id: firstId, role: "OWNER" },
    });
    expect(clear).toHaveBeenCalledTimes(1);
    await session.refresh();
    expect(await session.refresh()).toEqual({ kind: "unavailable" });
    expect(clear).toHaveBeenCalledTimes(1);
    await session.refresh();
    await session.refresh();
    expect(await session.refresh()).toEqual({ kind: "anonymous" });
    const expectedResets = 4;
    expect(clear).toHaveBeenCalledTimes(expectedResets);
  });

  it("does not reapply a viewer response that predates confirmed logout", async () => {
    const pending = Promise.withResolvers<Response>();
    const request = vi
      .fn<typeof fetch>()
      .mockReturnValueOnce(pending.promise)
      .mockResolvedValueOnce(logoutFlow())
      .mockResolvedValueOnce(new Response(null, { status: 204 }));
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);
    const refresh = session.refresh();

    expect(await session.logout()).toEqual({ kind: "anonymous" });
    pending.resolve(viewer(firstId, "OWNER"));
    expect(await refresh).toEqual({ kind: "superseded" });
    expect(clear).toHaveBeenCalledTimes(1);
    const submitRequest = 3;
    expect(request).toHaveBeenNthCalledWith(
      submitRequest,
      action,
      expect.objectContaining({ cache: "no-store", credentials: "same-origin", redirect: "error" }),
    );
  });
});

describe("Ory logout nonce", () => {
  it.each([
    `https://other.test${action}`,
    `${origin}${action}&token=${nonce}`,
    `${origin}${action}&return_to=https://other.test`,
    `${origin}/auth/self-service/logout?token=another`,
  ])("rejects forged provider target %s without clearing the cache", async (target) => {
    const request = vi.fn<typeof fetch>().mockResolvedValueOnce(logoutFlow(target));
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);

    expect(await session.logout()).toEqual({ kind: "unavailable" });
    expect(request).toHaveBeenCalledTimes(1);
    expect(clear).not.toHaveBeenCalled();
  });

  it("does not treat an unavailable logout as a confirmed session change", async () => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(logoutFlow())
      .mockResolvedValueOnce(Response.json({ message: "private detail" }, { status: 503 }));
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);

    expect(await session.logout()).toEqual({ kind: "unavailable" });
    expect(clear).not.toHaveBeenCalled();
  });
});

describe("concurrent viewer reads", () => {
  it("applies an authoritative null even if a newer refresh fails", async () => {
    const earlier = Promise.withResolvers<Response>();
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(viewer(firstId, "OWNER"))
      .mockReturnValueOnce(earlier.promise)
      .mockRejectedValueOnce(new Error("unavailable"));
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);

    await session.refresh();
    const pending = session.refresh();
    expect(await session.refresh()).toEqual({ kind: "unavailable" });
    earlier.resolve(Response.json({ data: { viewer: null } }));
    expect(await pending).toEqual({ kind: "anonymous" });
    expect(clear).toHaveBeenCalledTimes(2);
  });

  it("discards an older principal after a newer authoritative read", async () => {
    const earlier = Promise.withResolvers<Response>();
    const request = vi
      .fn<typeof fetch>()
      .mockReturnValueOnce(earlier.promise)
      .mockResolvedValueOnce(viewer(secondId, "EDITOR"));
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);

    const pending = session.refresh();
    await session.refresh();
    earlier.resolve(viewer(firstId, "OWNER"));
    expect(await pending).toEqual({ kind: "superseded" });
    expect(clear).toHaveBeenCalledTimes(1);
  });
});

describe("confirmed viewer absence", () => {
  it.each([
    new Response(null, { status: 401 }),
    Response.json({
      data: { viewer: null },
      errors: [{ extensions: { code: "UNAUTHENTICATED" } }],
    }),
  ])("clears cached data when the viewer protocol confirms absence", async (absent) => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(viewer(firstId, "OWNER"))
      .mockResolvedValueOnce(absent);
    const clear = vi.fn<() => void>();
    const session = createAdminSession(origin, clear, request);
    await session.refresh();
    expect(await session.refresh()).toEqual({ kind: "anonymous" });
    expect(clear).toHaveBeenCalledTimes(2);
  });
});
