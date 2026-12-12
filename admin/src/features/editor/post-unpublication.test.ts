import { describe, expect, it } from "vitest";
import { readUnpublication, unpublicationInput } from "./post-unpublication.ts";

const shared = "01900000-0000-7000-8000-000000000001";
const localized = "01900000-0000-7000-8000-000000000002";
const post = "01900000-0000-7000-8000-000000000003";
const commandId = "f14c5104-e331-4b87-aa80-a15c6f1f2800";
const target = { postId: post, locale: "EN_US" } as const;
const input = {
  ...target,
  commandId,
  expectedSharedRevisionId: shared,
  expectedLocaleRevisionId: localized,
};

describe("post unpublication", () => {
  it("requires both observed published heads for the exact locale", () => {
    expect(unpublicationInput(target, { shared, localized }, commandId)).toEqual(input);
    expect(unpublicationInput(target, { shared, localized: null }, commandId)).toBeNull();
    expect(unpublicationInput(target, { shared: null, localized }, commandId)).toBeNull();
  });

  it("accepts only the exact committed receipt", () => {
    const receipt = {
      ...target,
      __typename: "PostUnpublished",
      sharedRevisionId: shared,
      localeRevisionId: localized,
      firstPublishedAt: "2026-11-18T00:00:00Z",
    };
    expect(readUnpublication(receipt, input)).toBe("unpublished");
    expect(readUnpublication({ ...receipt, sharedRevisionId: localized }, input)).toBe(
      "unavailable",
    );
    expect(readUnpublication({ ...receipt, locale: "DE_DE" }, input)).toBe("unavailable");
    expect(readUnpublication({ ...receipt, localeRevisionId: shared }, input)).toBe("unavailable");
    expect(
      readUnpublication({ __typename: "PostUnpublishRejected", code: "STALE_REVISION" }, input),
    ).toBe("stale");
    expect(readUnpublication({ __typename: "CommandConflict" }, input)).toBe("stale");
  });
});
