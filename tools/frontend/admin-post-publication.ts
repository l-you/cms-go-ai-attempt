type Locator = import("playwright").Locator;
type Page = import("playwright").Page;

async function verifyPostPublication(page: Page, editor: Locator): Promise<void> {
  const publication = editor.getByRole("region", { name: "Publication" });
  const scope = publication.getByLabel("Publish scope");
  const publish = publication.getByRole("button", { name: "Publish post" });
  await publication.getByText("DE_DE · Unpublished", { exact: true }).waitFor();
  if (!(await scope.locator('option[value="LOCALE_ONLY"]').isDisabled())) {
    throw new Error("First publication requires shared details");
  }
  await publish.click();
  await publication.getByText("Post published.", { exact: true }).waitFor();
  await publication.getByText("DE_DE · Published", { exact: true }).waitFor();

  const title = editor.getByLabel("Draft title");
  await title.fill("Locale-only publication");
  if (!(await publish.isDisabled())) {
    throw new Error("Publication must wait until the edited revision is saved");
  }
  await editor.getByText("Draft saved.", { exact: true }).waitFor();
  await scope.selectOption("LOCALE_ONLY");
  const submitted = page.waitForRequest(
    (request) => request.postData()?.includes("mutation PublishPostDraft") === true,
  );
  await publish.click();
  const payload = (await submitted).postData();
  if (payload?.includes('"mode":"LOCALE_ONLY"') !== true) {
    throw new Error("Locale-only publication sent the wrong scope");
  }
  await publication.getByText("Post published.", { exact: true }).waitFor();
  const published = await page.evaluate(async () => {
    const response = await fetch("/graphql", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        query: `{ publicPostBySlug(slug: "local-revision", locale: DE_DE) { post { title } } }`,
      }),
    });
    return response.text();
  });
  if (!published.includes('"title":"Locale-only publication"')) {
    throw new Error("The public route did not render the published localized revision");
  }
}

export { verifyPostPublication };
