import { expect, it, vi } from "vitest";
import { createTag } from "./create-tag.ts";

const input = {
  commandId: "017f22e2-79b0-4cc3-98c4-dc0c0c073990",
  identifier: "Tag_42",
  locale: "UK_UA",
  title: "  Назва  ",
} as const;
const id = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const receipt = { __typename: "TagCreated", tagId: id, globalRevisionId: id, localeRevisionId: id };
function response(value: unknown): Response {
  return Response.json({ data: { createTag: value } });
}
it("sends the exact case-sensitive tag command through the protected boundary", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(response(receipt));
  expect(await createTag(input, request)).toEqual(receipt);
  const options = request.mock.calls[0]?.[1];
  expect(request).toHaveBeenCalledWith(
    "/graphql",
    expect.objectContaining({
      method: "POST",
      credentials: "same-origin",
      cache: "no-store",
      redirect: "error",
    }),
  );
  expect(JSON.parse(String(options?.body))).toMatchObject({ variables: { input } });
});
it.each([
  { __typename: "TagCreationRejected", code: "IDENTIFIER_TAKEN" },
  { __typename: "TagCreationInvalidInput", field: "IDENTIFIER" },
  { __typename: "CommandConflict", conflictCode: "COMMAND_CONFLICT" },
])("preserves the typed result $.__typename", async (result) => {
  expect(
    await createTag(input, vi.fn<typeof fetch>().mockResolvedValueOnce(response(result))),
  ).toEqual(result);
});
it("keeps a lost or invalid receipt outcome unknown and distinguishes expiry", async () => {
  const request = vi
    .fn<typeof fetch>()
    .mockRejectedValueOnce(new Error("Lost reply"))
    .mockResolvedValueOnce(response({ ...receipt, globalRevisionId: input.commandId }))
    .mockResolvedValueOnce(new Response(null, { status: 401 }));
  expect(await createTag(input, request)).toEqual({ __typename: "Unavailable" });
  expect(await createTag(input, request)).toEqual({ __typename: "Unavailable" });
  expect(await createTag(input, request)).toEqual({
    __typename: "TagCreationRejected",
    code: "UNAUTHENTICATED",
  });
});
