import { expect, it, vi } from "vitest";
import { readTagIndex } from "./tag-index.ts";

const entry = {
  id: "017f22e2-79b0-7cc3-98c4-dc0c0c073990",
  identifier: "Tag_42",
  title: null,
  retired: false,
};
const page = { entries: [entry], endCursor: "opaque-cursor", hasNextPage: true };
function response(value: unknown): Response {
  return Response.json({ data: { adminTags: value } });
}
it("preserves missing exact-locale titles, retired tags, cursor and abort ownership", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(response(page));
  const { signal } = new AbortController();
  expect(await readTagIndex({ locale: "UK_UA", after: "previous" }, signal, request)).toEqual(page);
  expect(request).toHaveBeenCalledWith(
    "/graphql",
    expect.objectContaining({
      credentials: "same-origin",
      redirect: "error",
      cache: "no-store",
      signal,
    }),
  );
  expect(JSON.parse(String(request.mock.calls[0]?.[1]?.body))).toMatchObject({
    variables: { locale: "UK_UA", after: "previous" },
  });
});
it.each([
  null,
  { ...page, endCursor: null },
  { ...page, endCursor: "" },
  { ...page, entries: [{ ...entry, retired: "false" }] },
  { ...page, entries: [{ ...entry, title: 7 }] },
  { ...page, entries: Array.from({ length: 21 }, () => entry) },
])("rejects malformed or oversized tag pages", async (value) => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(response(value));
  await expect(
    readTagIndex({ locale: "UK_UA" }, new AbortController().signal, request),
  ).rejects.toThrow();
});
it("refuses partial GraphQL data and authentication errors", async () => {
  const request = vi
    .fn<typeof fetch>()
    .mockResolvedValueOnce(
      Response.json({
        data: { adminTags: page },
        errors: [{ message: "Denied" }],
      }),
    )
    .mockResolvedValueOnce(new Response(null, { status: 401 }));
  const { signal } = new AbortController();
  await expect(readTagIndex({ locale: "UK_UA" }, signal, request)).rejects.toThrow();
  await expect(readTagIndex({ locale: "UK_UA" }, signal, request)).rejects.toThrow();
});
