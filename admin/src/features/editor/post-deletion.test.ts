import { describe, expect, it } from "vitest";
import { readDeletion, readDeletionToken } from "./post-deletion.ts";

const postId = "01900000-0000-7000-8000-000000000001";
const stateToken = "d".repeat(42) + "A";

describe("post deletion", () => {
  it("accepts only the requested post's canonical state token", () => {
    expect(readDeletionToken({ postId, stateToken }, postId)).toBe(stateToken);
    expect(readDeletionToken(null, postId)).toBeNull();
    expect(() => readDeletionToken({ postId: "unrelated", stateToken }, postId)).toThrow();
    expect(() => readDeletionToken({ postId, stateToken: stateToken + "=" }, postId)).toThrow();
  });

  it("requires a matching receipt and distinguishes reference and stale conflicts", () => {
    const receipt = { __typename: "PostDeleted", postId, deletedAt: "2026-11-18T01:00:00Z" };
    expect(readDeletion(receipt, postId)).toBe("deleted");
    expect(readDeletion({ ...receipt, postId: "unrelated" }, postId)).toBe("unavailable");
    expect(readDeletion({ ...receipt, deletedAt: "missing" }, postId)).toBe("unavailable");
    expect(readDeletion({ __typename: "CommandConflict" }, postId)).toBe("stale");
    expect(readDeletion({ __typename: "PostDeleteRejected", code: "STALE_REVISION" }, postId)).toBe(
      "stale",
    );
    expect(readDeletion({ __typename: "PostDeleteRejected", code: "REFERENCED" }, postId)).toBe(
      "referenced",
    );
  });
});
