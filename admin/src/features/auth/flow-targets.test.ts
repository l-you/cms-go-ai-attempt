import { describe, expect, it } from "vitest";
import { browserFlowAction, browserFlowRedirect, parseFlowId } from "./flow-targets.ts";

const origin = "https://cms.example.test";
const flow = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const recoveryAction = `/auth/self-service/recovery?flow=${flow}`;

describe("Ory browser targets", () => {
  it("accepts the exact provider action and strips the already verified origin", () => {
    const id = parseFlowId(flow);
    expect(id).toBe(flow);
    if (id === undefined) {
      throw new Error("invalid fixture ID");
    }
    expect(browserFlowAction(origin, "recovery", id, origin + recoveryAction)).toBe(recoveryAction);
  });

  it.each([
    `https://other.example.test${recoveryAction}`,
    `https://cms.example.test.evil.test${recoveryAction}`,
    `https://username@cms.example.test${recoveryAction}`,
    `http://cms.example.test${recoveryAction}`,
    `//cms.example.test${recoveryAction}`,
    `${origin}${recoveryAction}&bad=%zz`,
    `${origin}${recoveryAction}&flow=${flow}`,
    `${origin}${recoveryAction}#fragment`,
    `${origin}/auth/self-service/%72ecovery?flow=${flow}`,
    `${origin}/auth/self-service/login?flow=${flow}`,
  ])("rejects alternate or untrusted action %s", (target) => {
    const id = parseFlowId(flow);
    if (id === undefined) {
      throw new Error("invalid fixture ID");
    }
    expect(browserFlowAction(origin, "recovery", id, target)).toBeUndefined();
  });

  it("normalizes only the trailing slash of known Next export destinations", () => {
    expect(browserFlowRedirect(origin, `${origin}/admin/account?flow=${flow}`)).toBe(
      `/admin/account/?flow=${flow}`,
    );
    expect(browserFlowRedirect(origin, `${origin}/admin/`)).toBe("/admin/");
    expect(browserFlowRedirect(origin, `${origin}/admin/recovery/?flow=${flow}`)).toBe(
      `/admin/recovery/?flow=${flow}`,
    );
    expect(browserFlowRedirect(origin, `${origin}/admin/auth-error?id=${flow}`)).toBe(
      `/admin/auth-error/?id=${flow}`,
    );
  });

  it.each([
    `${origin}/admin/account?flow=${flow}&bad=%zz`,
    `${origin}/admin/account?flow=${flow}&flow=${flow}`,
    `${origin}/admin/%61ccount?flow=${flow}`,
    `${origin}/admin/../admin/account?flow=${flow}`,
    `${origin}/admin/account?flow=invalid`,
    `${origin}/admin/account?flow=${flow}#fragment`,
    `${origin}/admin/not-exported/?flow=${flow}`,
    `${origin}/graphql`,
    `https://other.example.test/admin/account?flow=${flow}`,
  ])("rejects an unsafe redirect %s", (target) => {
    expect(browserFlowRedirect(origin, target)).toBeUndefined();
  });
});
