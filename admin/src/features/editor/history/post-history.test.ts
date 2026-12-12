import { describe, expect, it } from "vitest";
import { readPostSnapshot } from "./post-history.ts";
import { readRestoreReceipt, restoreInput } from "./post-restore.ts";

const postId = "01900000-0000-7000-8000-000000000010";
const head = "01900000-0000-7000-8000-000000000011";
const source = "01900000-0000-7000-8000-000000000012";
const restored = "01900000-0000-7000-8000-000000000013";
const command = "f14c5104-e331-4b87-aa80-a15c6f1f2800";
const scope = { postId, locale: "DE_DE" } as const;

describe("post history", () => {
  it("requires exactly the requested snapshot revision and locale", () => {
    const snapshot = {
      revisionId: source,
      sequence: "5",
      shared: null,
      localized: {
        locale: "DE_DE",
        title: "Historical title",
        markdown: "**Historical draft**",
        slug: "historical",
        seoTitle: null,
        seoDescription: null,
        seoMediaId: null,
      },
    };
    expect(readPostSnapshot(snapshot, { scope, revisionId: source })).toEqual(snapshot);
    expect(() => readPostSnapshot(snapshot, { scope, revisionId: head })).toThrow();
    expect(() =>
      readPostSnapshot(snapshot, {
        scope: { postId, locale: "UK_UA" },
        revisionId: source,
      }),
    ).toThrow();
  });

  it("only restores the compared head and accepts the exact receipt", () => {
    expect(restoreInput(scope, null, { head, source }, command)).toBeNull();
    expect(restoreInput(scope, head, { head: source, source: restored }, command)).toBeNull();
    expect(restoreInput(scope, head, { head, source: head }, command)).toBeNull();
    const input = restoreInput(scope, head, { head, source }, command);
    if (input === null) {
      throw new Error("Expected a valid restore");
    }
    expect(input).toEqual({
      ...scope,
      expectedRevisionId: head,
      sourceRevisionId: source,
      commandId: command,
    });
    const receipt = {
      __typename: "PostRestored",
      ...scope,
      sourceRevisionId: source,
      revisionId: restored,
      version: "6",
    };
    expect(readRestoreReceipt(receipt, input)).toEqual({ kind: "restored", revisionId: restored });
    expect(readRestoreReceipt({ ...receipt, sourceRevisionId: head }, input).kind).toBe(
      "unavailable",
    );
    expect(readRestoreReceipt({ ...receipt, revisionId: head }, input).kind).toBe("unavailable");
    expect(
      readRestoreReceipt({ __typename: "PostRestoreRejected", code: "SLUG_TAKEN" }, input),
    ).toEqual({ kind: "slug-taken" });
  });
});
