type Locator = import("playwright").Locator;
type Page = import("playwright").Page;

async function selectRevision(history: Locator, sequence: number): Promise<void> {
  const picker = history.getByLabel("Revision to compare");
  const entry = picker.locator("option").filter({ hasText: new RegExp(`^${sequence} ·`, "u") });
  await entry.waitFor({ state: "attached" });
  const revisionId = await entry.getAttribute("value");
  if (revisionId === null) {
    throw new Error("Historical revision ID unavailable");
  }
  await picker.selectOption(revisionId);
}

async function verifyPostHistory(page: Page, editor: Locator): Promise<void> {
  const history = editor.getByRole("region", { name: "Revision history" });
  const show = history.getByRole("button", { name: "Show revision history" });
  await show.click();
  await selectRevision(history, 1);
  const current = history.getByRole("region", { name: "Current draft snapshot" });
  const historical = history.getByRole("region", { name: "Historical snapshot" });
  await current.getByText("Locale-only publication", { exact: true }).waitFor();
  await historical.getByText("browser-lexical-post", { exact: true }).waitFor();
  const restore = history.getByRole("button", { name: "Restore as new draft" });
  await restore.click();
  const notice = editor.getByText("Revision restored as a new draft.", { exact: true });
  await notice.waitFor();
  await page.waitForFunction(
    () => document.activeElement?.textContent === "Revision restored as a new draft.",
  );
  if ((await editor.getByLabel("Draft slug").inputValue()) !== "browser-lexical-post") {
    throw new Error("The restored historical slug was not loaded into the editor");
  }

  await show.click();
  await history.getByLabel("History scope").selectOption("shared");
  await selectRevision(history, 2);
  await historical.getByText("Tag IDs", { exact: true }).waitFor();
  await restore.click();
  await show.waitFor();
  const shared = editor.getByRole("form", { name: "Shared draft" });
  const tags = await shared.getByLabel("Tag IDs", { exact: false }).inputValue();
  if (tags === "") {
    throw new Error("Shared restore did not load the historical tag into the editor");
  }

  const published = await page.evaluate(async () => {
    const response = await fetch("/graphql", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        query: '{ publicPostBySlug(slug: "local-revision", locale: DE_DE) { post { title } } }',
      }),
    });
    return response.text();
  });
  if (!published.includes('"title":"Locale-only publication"')) {
    throw new Error("Restoring drafts changed the live revision");
  }
}

export { verifyPostHistory };
