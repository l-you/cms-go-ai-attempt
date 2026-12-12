import { expect, it, vi } from "vitest";
import { readHistory, readRevision } from "./tag-history.ts";

const id = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const head = { revisionId: id, version: "1" };
const summary = { head, action: "CREATE", createdAt: "2026-11-19T00:00:00Z" };
const selector = { scope: { id, locale: "UK_UA" }, revisionId: id } as const;
const snapshot = {
  summary,
  restoredFrom: null,
  shared: null,
  translation: { locale: "UK_UA", title: "Original" },
};
function revisionReply(value: unknown): Response {
  return Response.json({ data: { adminTagRevision: value } });
}
it("reads only the selected immutable localized snapshot", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(revisionReply(snapshot));
  expect(await readRevision({ selector }, new AbortController().signal, request)).toEqual({
    text: "Original",
    retired: false,
  });
});
it.each([
  { ...snapshot, translation: { locale: "DE_DE", title: "Wrong locale" } },
  { ...snapshot, summary: { ...summary, head: { ...head, revisionId: "other" } } },
  { ...snapshot, shared: { identifier: "Other", retired: false } },
])("rejects wrong scope or revision rather than falling back", async (value) => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(revisionReply(value));
  await expect(readRevision({ selector }, new AbortController().signal, request)).rejects.toThrow();
});
it("preserves shared snapshot fields and restore provenance", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(
    revisionReply({
      ...snapshot,
      translation: null,
      shared: { identifier: "Exact_Case", retired: true },
      restoredFrom: { ...head, version: "2" },
    }),
  );
  const shared = { scope: { id }, revisionId: id };
  expect(await readRevision({ selector: shared }, new AbortController().signal, request)).toEqual({
    text: "Exact_Case",
    retired: true,
    sourceVersion: "2",
  });
});
it("rejects incomplete pagination metadata", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(
    Response.json({
      data: { adminTagHistory: { entries: [summary], hasNextPage: true, endCursor: null } },
    }),
  );
  await expect(
    readHistory({ scope: { id } }, new AbortController().signal, request),
  ).rejects.toThrow();
});
