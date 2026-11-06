import { describe, expect, it, vi } from "vitest";
import { createBrowserFlowClient } from "./browser-flow.ts";
import { parseFlowId } from "./flow-targets.ts";

const origin = "https://cms.example.test";
const id = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const action = `/auth/self-service/recovery?flow=${id}`;
const csrf = "fixture-csrf";
const csrfKey = "csrf_token";
const redirectKey = "redirect_browser_to";

function fixtureFlow(target = origin + action): unknown {
  return {
    id,
    type: "browser",
    ui: {
      action: target,
      method: "POST",
      nodes: [
        { type: "input", attributes: { name: "csrf_token", type: "hidden", value: csrf } },
        { type: "input", attributes: { name: "email", type: "email", required: true } },
        { type: "input", attributes: { name: "method", type: "submit", value: "code" } },
      ],
    },
  };
}

describe("Ory browser flow client", () => {
  it("loads a flow with same-origin cookies and submits to its validated action", async () => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json(fixtureFlow()))
      .mockResolvedValueOnce(
        Response.json({ [redirectKey]: `${origin}/admin/account?flow=${id}` }, { status: 422 }),
      );
    const client = createBrowserFlowClient(origin, request);
    const result = await client.start("recovery");
    expect(result.kind).toBe("form");
    if (result.kind !== "form") {
      throw new Error("expected recovery form");
    }

    expect(request).toHaveBeenNthCalledWith(
      1,
      "/auth/self-service/recovery/browser",
      expect.objectContaining({ cache: "no-store", credentials: "same-origin", redirect: "error" }),
    );
    const submitted = await client.submit(result.form, { kind: "recovery-email", email: "a@test" });
    expect(submitted).toEqual({ kind: "redirect", path: `/admin/account/?flow=${id}` });
    expect(request).toHaveBeenNthCalledWith(
      2,
      action,
      expect.objectContaining({
        body: JSON.stringify({ method: "code", email: "a@test", [csrfKey]: csrf }),
        credentials: "same-origin",
        method: "POST",
        redirect: "error",
      }),
    );
  });

  it("rejects a forged form action before any credential request", async () => {
    const request = vi.fn<typeof fetch>().mockResolvedValueOnce(Response.json(fixtureFlow()));
    const client = createBrowserFlowClient(origin, request);
    const result = await client.start("recovery");
    if (result.kind !== "form") {
      throw new Error("expected recovery form");
    }

    const form = { ...result.form, action: `https://external.example${action}` };
    expect(await client.submit(form, { kind: "recovery-email", email: "a@test" })).toEqual({
      kind: "error",
      code: "invalid-flow",
    });
    expect(request).toHaveBeenCalledTimes(1);
  });

  it("refuses unsafe provider destinations and unsupported nodes", async () => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json(fixtureFlow("https://external.example/auth")))
      .mockResolvedValueOnce(
        Response.json(
          { [redirectKey]: `${origin}/admin/account?flow=${id}&bad=%zz` },
          { status: 422 },
        ),
      )
      .mockResolvedValueOnce(
        Response.json({
          id,
          type: "browser",
          ui: {
            action: origin + action,
            method: "POST",
            nodes: [{ type: "script", attributes: { src: "https://external.example/code" } }],
          },
        }),
      );
    const client = createBrowserFlowClient(origin, request);
    const rejected = { kind: "error", code: "invalid-flow" };
    expect(await client.start("recovery")).toEqual(rejected);
    expect(await client.start("recovery")).toEqual(rejected);
    expect(await client.start("recovery")).toEqual(rejected);
  });
});

describe("Ory browser response projection", () => {
  it("keeps resend actions and drops provider-entered codes", async () => {
    const request = vi.fn<typeof fetch>().mockResolvedValueOnce(
      Response.json({
        id,
        type: "browser",
        ui: {
          action: origin + action,
          method: "POST",
          nodes: [
            { type: "input", attributes: { name: csrfKey, type: "hidden", value: csrf } },
            { type: "input", attributes: { name: "code", type: "text", value: "secret-code" } },
            { type: "input", attributes: { name: "method", type: "hidden", value: "code" } },
            { type: "input", attributes: { name: "email", type: "submit", value: "a@test" } },
          ],
        },
      }),
    );
    const client = createBrowserFlowClient(origin, request);
    const result = await client.read("recovery", id);
    if (result.kind !== "form") {
      throw new Error("expected code entry form");
    }
    expect(result.form.fields).toContainEqual({
      name: "email",
      type: "submit",
      required: false,
      disabled: false,
      submitValue: "a@test",
    });
    expect(JSON.stringify(result)).not.toContain("secret-code");
  });

  it("distinguishes upstream failure from unauthenticated", async () => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json({ error: "secret provider body" }, { status: 503 }))
      .mockResolvedValueOnce(Response.json({ error: "secret provider body" }, { status: 401 }))
      .mockRejectedValueOnce(new Error("secret network detail"));
    const client = createBrowserFlowClient(origin, request);
    expect(await client.start("settings")).toEqual({ kind: "error", code: "unavailable" });
    expect(await client.start("settings")).toEqual({ kind: "error", code: "unauthenticated" });
    expect(await client.start("settings")).toEqual({ kind: "error", code: "unavailable" });
  });
});

describe("Ory browser flow identity", () => {
  it("rejects a form for another flow on read and on submit", async () => {
    const other = "017f22e2-79b0-7cc3-98c4-dc0c0c073991";
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(Response.json(fixtureFlow()))
      .mockResolvedValueOnce(Response.json(fixtureFlow()))
      .mockResolvedValueOnce(Response.json(fixtureFlow()));
    const client = createBrowserFlowClient(origin, request);
    const rejected = { kind: "error", code: "invalid-flow" };
    expect(await client.read("recovery", other)).toEqual(rejected);

    const loaded = await client.start("recovery");
    if (loaded.kind !== "form") {
      throw new Error("expected recovery form");
    }
    const otherId = parseFlowId(other);
    if (otherId === undefined) {
      throw new Error("invalid fixture ID");
    }

    const form = {
      ...loaded.form,
      id: otherId,
      action: `/auth/self-service/recovery?flow=${other}`,
    };
    expect(await client.submit(form, { kind: "recovery-email", email: "a@test" })).toEqual(
      rejected,
    );
  });

  it("rejects a successful response with an unexpected content type", async () => {
    const request = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        Response.json(fixtureFlow(), { headers: new Headers([["Content-Type", "text/plain"]]) }),
      );
    const client = createBrowserFlowClient(origin, request);
    expect(await client.start("recovery")).toEqual({ kind: "error", code: "invalid-flow" });
  });
});
