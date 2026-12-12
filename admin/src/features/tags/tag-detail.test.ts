import { expect, it, vi } from "vitest";
import { parseHead, readTagDetail } from "./tag-detail.ts";

const versionBits = 63n;
const id = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const head = { revisionId: id, version: "1" };
const selector = { id, locale: "UK_UA" } as const;
const tag = { id, identifier: "Case_42", retired: false, head, translation: null };
it("reads exact tag details without inventing an absent translation", async () => {
  const request = vi
    .fn<typeof fetch>()
    .mockResolvedValueOnce(Response.json({ data: { adminTag: tag } }));
  expect(await readTagDetail(selector, new AbortController().signal, request)).toEqual(tag);
});
it.each([
  { ...tag, id: "different" },
  { ...tag, translation: { locale: "DE_DE", title: "Fallback", head } },
  { ...tag, head: { ...head, version: (2n ** versionBits).toString() } },
])("rejects another entity/locale or an invalid database version", async (value) => {
  const request = vi
    .fn<typeof fetch>()
    .mockResolvedValueOnce(Response.json({ data: { adminTag: value } }));
  await expect(readTagDetail(selector, new AbortController().signal, request)).rejects.toThrow();
});
it.each(["0", "01", "-1", "9999999999999999999"])("rejects noncanonical version %s", (version) => {
  expect(() => parseHead({ ...head, version })).toThrow();
});
