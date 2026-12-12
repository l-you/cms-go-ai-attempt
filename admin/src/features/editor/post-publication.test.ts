import { describe, expect, it } from "vitest";
import { publicationInput, readPublication } from "./post-publication.ts";

const shared = "01900000-0000-7000-8000-000000000001";
const localized = "01900000-0000-7000-8000-000000000002";
const post = "01900000-0000-7000-8000-000000000003";
const earlier = "01900000-0000-7000-8000-000000000004";
const command = "f14c5104-e331-4b87-aa80-a15c6f1f2800";

const draft = { postId: post, locale: "EN_US", sharedPublishedRevisionId: earlier } as const;

describe("post publication", () => {
  it("uses the confirmed local heads with both publication scopes", () => {
    expect(publicationInput(draft, { shared, localized }, "LOCALE_ONLY", command)).toEqual({
      postId: post,
      locale: "EN_US",
      mode: "LOCALE_ONLY",
      commandId: command,
      expectedSharedRevisionId: shared,
      expectedLocaleRevisionId: localized,
    });
    expect(publicationInput(draft, { shared, localized }, "LOCALE_AND_SHARED", command)?.mode).toBe(
      "LOCALE_AND_SHARED",
    );
  });

  it("requires the shared revision on first publication and both saved heads", () => {
    const fresh = { ...draft, sharedPublishedRevisionId: null };
    expect(publicationInput(fresh, { shared, localized }, "LOCALE_ONLY", command)).toBeNull();
    expect(
      publicationInput(fresh, { shared, localized: null }, "LOCALE_AND_SHARED", command),
    ).toBeNull();
    expect(
      publicationInput(fresh, { shared: null, localized }, "LOCALE_AND_SHARED", command),
    ).toBeNull();
  });

  it("accepts only a receipt for the requested locale and exact requested heads", () => {
    const input = publicationInput(draft, { shared, localized }, "LOCALE_AND_SHARED", command);
    if (input === null) {
      throw new Error("Missing publication input");
    }
    const receipt = {
      __typename: "PostPublished",
      postId: post,
      locale: "EN_US",
      sharedRevisionId: shared,
      localeRevisionId: localized,
      firstPublishedAt: "2026-11-18T00:00:00Z",
    };
    expect(readPublication(receipt, input)).toMatchObject({ kind: "published" });
    expect(readPublication({ ...receipt, locale: "DE_DE" }, input).kind).toBe("unavailable");
    expect(readPublication({ ...receipt, sharedRevisionId: earlier }, input).kind).toBe(
      "unavailable",
    );
    expect(
      readPublication({ __typename: "PostPublishRejected", code: "STALE_REVISION" }, input).kind,
    ).toBe("stale");
  });
});
