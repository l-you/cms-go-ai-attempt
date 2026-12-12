import { describe, expect, it } from "vitest";
import {
  readWidePublication,
  readWideWithdrawal,
  wideUnpublicationInput,
} from "./post-wide-unpublication.ts";

const postId = "01900000-0000-7000-8000-000000000001";
const sharedRevisionId = "01900000-0000-7000-8000-000000000002";
const german = "01900000-0000-7000-8000-000000000003";
const english = "01900000-0000-7000-8000-000000000004";
const commandId = "f14c5104-e331-4b87-aa80-a15c6f1f2800";
const locales = [
  { locale: "DE_DE", localeRevisionId: german, enabled: true },
  { locale: "EN_US", localeRevisionId: english, enabled: false },
] as const;
const snapshot = { postId, sharedRevisionId, locales };
const input = wideUnpublicationInput(snapshot, commandId);

describe("whole-post withdrawal", () => {
  it("binds the confirmation to every observed published head, including disabled locales", () => {
    expect(readWidePublication(snapshot, postId)).toEqual(snapshot);
    expect(input).toEqual({
      commandId,
      postId,
      expectedSharedRevisionId: sharedRevisionId,
      expectedLocales: [
        { locale: "DE_DE", localeRevisionId: german },
        { locale: "EN_US", localeRevisionId: english },
      ],
    });
  });

  it("rejects a wrong target, empty snapshot or duplicate locale", () => {
    expect(() => readWidePublication(snapshot, german)).toThrow();
    expect(() => readWidePublication({ ...snapshot, locales: [] }, postId)).toThrow();
    expect(() =>
      readWidePublication({ ...snapshot, locales: [locales[0], locales[0]] }, postId),
    ).toThrow();
  });

  it("requires an exact receipt and treats stale selection as definitive", () => {
    const receipt = {
      __typename: "PostWideUnpublished",
      postId,
      sharedRevisionId,
      firstPublishedAt: "2026-11-18T00:00:00Z",
      locales: input.expectedLocales.toReversed(),
    };
    expect(readWideWithdrawal(receipt, input)).toBe("unpublished");
    expect(readWideWithdrawal({ ...receipt, locales: locales.slice(0, 1) }, input)).toBe(
      "unavailable",
    );
    expect(readWideWithdrawal({ ...receipt, locales: [locales[0], locales[0]] }, input)).toBe(
      "unavailable",
    );
    expect(
      readWideWithdrawal({ __typename: "PostUnpublishRejected", code: "STALE_REVISION" }, input),
    ).toBe("stale");
  });
});
