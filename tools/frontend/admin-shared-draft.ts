type Page = import("playwright").Page;
const tagReceipt = /"tagId":"([0-9a-f-]+)"/u;

async function fixtureTag(page: Page): Promise<string> {
  const reply = await page.evaluate(async () => {
    const query = `mutation ($input: CreateTagInput!) {
      createTag(input: $input) { ... on TagCreated { tagId } }
    }`;
    const input = {
      commandId: crypto.randomUUID(),
      identifier: "browser_shared",
      locale: "DE_DE",
      title: "Shared tag",
    };
    const response = await fetch("/graphql", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ query, variables: { input } }),
    });
    return response.text();
  });
  const id = tagReceipt.exec(reply)?.[1];
  if (id === undefined) {
    throw new Error("Shared draft fixture tag was not created");
  }
  return id;
}

async function verifySharedDraft(first: Page, second: Page): Promise<void> {
  const tag = await fixtureTag(first);
  const local = first.getByRole("form", { name: "Shared draft", exact: true });
  const remote = second.getByRole("form", { name: "Shared draft", exact: true });
  const localTags = local.getByLabel("Tag IDs", { exact: false });
  await remote.getByRole("button", { name: "Browse authors" }).click();
  await remote.getByLabel("Choose author").selectOption({ label: "browser-post-author" });
  await remote.getByRole("button", { name: "Add author" }).click();
  const authorIDs = await remote.getByLabel("Author IDs", { exact: false }).inputValue();
  if (authorIDs.includes(",")) {
    throw new Error("Selecting an existing author must not duplicate it");
  }
  await remote.getByRole("button", { name: "Browse tags" }).click();
  await remote.getByLabel("Choose tag").selectOption({ label: "Shared tag" });
  await remote.getByRole("button", { name: "Add tag" }).click();
  await remote.getByRole("button", { name: "Save shared draft", exact: true }).click();
  await remote.getByText("Shared draft saved.", { exact: true }).waitFor();

  await local.getByRole("button", { name: "Save shared draft", exact: true }).click();
  await local.getByText("Shared draft changed elsewhere. Compare before saving again.").waitFor();
  await local.getByRole("button", { name: "Compare shared draft" }).click();
  await local.getByText(tag, { exact: true }).waitFor();
  if ((await localTags.inputValue()) !== "") {
    throw new Error("A stale shared save must preserve local tag selection");
  }

  await local.getByRole("button", { name: "Use server revision for next shared save" }).click();
  await local.getByRole("button", { name: "Save shared draft", exact: true }).click();
  await local.getByText("Shared draft saved.", { exact: true }).waitFor();
}

export { verifySharedDraft };
