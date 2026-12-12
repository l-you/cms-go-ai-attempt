import { describe, expect, it } from "vitest";
import { readLinkRetirement } from "./retire-external-link.ts";

const linkId = "01900000-0000-7000-8000-000000000001";
const expectedRevisionId = "01900000-0000-7000-8000-000000000002";
const revisionId = "01900000-0000-7000-8000-000000000003";
const input = {
  commandId: "01900000-0000-7000-8000-000000000004",
  target: { linkId, expectedRevisionId, expectedVersion: "4" },
};

describe("readLinkRetirement", () => {
  it("recognizes only a matching committed retirement", () => {
    const reply = {
      __typename: "ExternalLinkWritten",
      head: { revisionId, version: "5" },
      linkId,
      locale: null,
      retired: true,
    };
    expect(readLinkRetirement(reply, input)).toBe("retired");
    expect(readLinkRetirement({ ...reply, retired: false }, input)).toBe("unknown");
    expect(readLinkRetirement({ ...reply, linkId: revisionId }, input)).toBe("unknown");
    expect(readLinkRetirement({ ...reply, locale: "UK_UA" }, input)).toBe("unknown");
    expect(readLinkRetirement({ ...reply, head: { revisionId, version: "4" } }, input)).toBe(
      "unknown",
    );
    expect(readLinkRetirement({ ...reply, head: {} }, input)).toBe("unknown");
  });

  it("distinguishes definite conflict from unknown outcome", () => {
    expect(
      readLinkRetirement({ __typename: "ExternalLinkWriteRejected", code: "REFERENCED" }, input),
    ).toBe("referenced");
    expect(readLinkRetirement({ __typename: "ExternalLinkWriteStale" }, input)).toBe("stale");
    expect(readLinkRetirement({ __typename: "CommandConflict" }, input)).toBe("stale");
    expect(
      readLinkRetirement({ __typename: "ExternalLinkWriteRejected", code: "FORBIDDEN" }, input),
    ).toBe("rejected");
    expect(readLinkRetirement(null, input)).toBe("unknown");
  });
});
