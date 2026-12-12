import { expect, it, vi } from "vitest";
import type { CreateExternalLinkInput } from "../../generated/graphql.ts";
import { createExternalLink } from "./create-external-link.ts";

const input = {
  commandId: "017f22e2-79b0-4cc3-98c4-dc0c0c073990",
  targetUrl: "https://bücher.example/",
  locale: "UK_UA",
  title: "  Назва  ",
} satisfies CreateExternalLinkInput;

const id = "017f22e2-79b0-7cc3-98c4-dc0c0c073990";
const receipt = {
  __typename: "ExternalLinkCreated",
  externalLinkId: id,
  globalRevisionId: id,
  localeRevisionId: id,
};

function response(value: unknown): Response {
  return Response.json({ data: { createExternalLink: value } });
}

it("sends the exact command to the same-origin API and returns a validated receipt", async () => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(response(receipt));
  expect(await createExternalLink(input, request)).toEqual(receipt);
  expect(request).toHaveBeenCalledWith(
    "/graphql",
    expect.objectContaining({
      method: "POST",
      credentials: "same-origin",
      redirect: "error",
      cache: "no-store",
    }),
  );
  const body = request.mock.calls[0]?.[1]?.body;
  expect(typeof body).toBe("string");
  expect(JSON.parse(String(body))).toMatchObject({ variables: { input } });
});

it.each([
  { __typename: `ExternalLinkCreation${"InvalidInput"}`, field: "TITLE" },
  { __typename: "ExternalLinkCreationRejected", code: "TARGET_URL_TAKEN" },
  { __typename: "CommandConflict", conflictCode: "COMMAND_CONFLICT" },
])("preserves the supported typed result $.__typename", async (result) => {
  const request = vi.fn<typeof fetch>().mockResolvedValueOnce(response(result));
  expect(await createExternalLink(input, request)).toEqual(result);
});

it("reports an unknown outcome for a lost or malformed response", async () => {
  const request = vi
    .fn<typeof fetch>()
    .mockRejectedValueOnce(new Error("Connection lost"))
    .mockResolvedValueOnce(response({ ...receipt, globalRevisionId: input.commandId }));
  expect(await createExternalLink(input, request)).toEqual({ __typename: "Unavailable" });
  expect(await createExternalLink(input, request)).toEqual({ __typename: "Unavailable" });
});
