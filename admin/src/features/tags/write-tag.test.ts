import { expect, it, vi } from "vitest";
import { writeTag } from "./write-tag.ts";

const id = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const commandId = "017f22e2-79b0-4cc3-98c4-dc0c0c073990";
const target = {
  tagId: id,
  locale: "UK_UA",
  expectedRevisionId: id,
  expectedVersion: "1",
} as const;
const command = { kind: "title", input: { commandId, target, title: "New title" } } as const;
const head = { revisionId: id, version: "2" };
const receipt = {
  __typename: "TagWriteAccepted",
  tagId: id,
  locale: "UK_UA",
  retired: false,
  head,
};
function reply(result: unknown): Response {
  return Response.json({ data: { editTagTitle: result } });
}
it("sends optimistic heads and accepts only a scope-bound receipt", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(reply(receipt));
  expect(await writeTag(command, request)).toEqual(receipt);
  expect(JSON.parse(String(request.mock.calls[0]?.[1]?.body))).toMatchObject({
    variables: { input: command.input },
  });
});
it.each([
  { ...receipt, tagId: commandId },
  { ...receipt, locale: "DE_DE" },
  { ...receipt, head: { ...head, version: "0" } },
  { __typename: "TagWriteRejected", code: "UNKNOWN_CODE" },
])("keeps a malformed/mismatched outcome unknown", async (value) => {
  expect(
    await writeTag(command, vi.fn<typeof fetch>().mockResolvedValueOnce(reply(value))),
  ).toEqual({ __typename: "Unavailable" });
});
it.each([
  { __typename: "TagWriteStale", current: head, retired: true },
  { __typename: "TagWriteRejected", code: "TAG_RETIRED" },
  { __typename: "TagWriteInvalidInput", field: "TITLE" },
  { __typename: "CommandConflict", conflictCode: "COMMAND_CONFLICT" },
])("preserves a typed denial/conflict for UI review", async (value) => {
  expect(
    await writeTag(command, vi.fn<typeof fetch>().mockResolvedValueOnce(reply(value))),
  ).toEqual(value);
});
it("does not turn lost replies or partial GraphQL errors into success", async () => {
  const request = vi
    .fn<typeof fetch>()
    .mockRejectedValueOnce(new Error("Lost reply"))
    .mockResolvedValueOnce(
      Response.json({ data: { editTagTitle: receipt }, errors: [{ message: "Error" }] }),
    );
  expect(await writeTag(command, request)).toEqual({ __typename: "Unavailable" });
  expect(await writeTag(command, request)).toEqual({ __typename: "Unavailable" });
});
