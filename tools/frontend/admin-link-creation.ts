import { verifyExternalLinkRetirement, verifyLostRestoreReply } from "./admin-link-lifecycle.ts";

type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyExternalLinkCreation(page: Page, origin: URL): Promise<void> {
  const endpoint = new URL("/graphql", origin).href;
  const requests: string[] = [];
  const replies: string[] = [];
  async function intercept(route: Parameters<Parameters<Page["route"]>[1]>[0]) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation CreateExternalLink")) {
      await route.continue();
      return;
    }

    requests.push(body);
    const response = await route.fetch();
    replies.push(await response.text());
    if (requests.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }

  await page.route(endpoint, intercept);
  try {
    const path = crypto.randomUUID();
    await page.getByLabel("HTTPS URL").fill(`https://bücher.example/${path}`);
    await page.getByLabel("Title", { exact: true }).fill("  Назва 🌍  ");
    const form = page.getByRole("region", { name: "External links", exact: true });
    const language = form.getByLabel("Language");
    if ((await language.inputValue()) !== "DE_DE") {
      throw new Error("Expected the registry default language");
    }
    if ((await language.getByRole("option", { name: "Deutsch (fixture)" }).count()) !== 1) {
      throw new Error("Expected the registry display name");
    }
    if ((await language.getByRole("option", { name: "Français" }).count()) !== 0) {
      throw new Error("Disabled languages must be absent from the form");
    }
    await language.selectOption("UK_UA");
    await page.getByRole("button", { name: "Create external link" }).click();
    await page.getByText("Creation outcome unknown. Retry the same command.").waitFor();
    await page.getByRole("button", { name: "Retry creation" }).click();
    await page.getByText("External link created.").waitFor();
    const index = page.getByRole("region", { name: "External link list" });
    const row = index.getByRole("row").filter({ hasText: `https://xn--bcher-kva.example/${path}` });
    await row.getByText("No translation").waitFor();
    await index.getByLabel("List language").selectOption("UK_UA");
    await row.getByText("Назва 🌍", { exact: true }).waitFor();
    await row.getByRole("button", { name: "Open link details" }).click();
    const detail = index.getByRole("region", { name: "External link details" });
    await detail.getByText(`https://xn--bcher-kva.example/${path}`, { exact: true }).waitFor();
    await detail.getByText("Назва 🌍", { exact: true }).waitFor();
    await detail.getByText("Shared version 1", { exact: true }).waitFor();
    await detail.getByText("Translation version 1", { exact: true }).waitFor();
    await verifyTitleConflict(page, origin, path);
    await verifyTargetAndLocale(page, path);

    const [first, retry] = requests;
    const [created, replay] = replies;
    if (
      requests.length !== 2 ||
      first === undefined ||
      first !== retry ||
      created === undefined ||
      created !== replay
    ) {
      throw new Error("Expected exactly one replay of the original request and committed receipt");
    }
    await verifyDuplicateCreation(form, path);
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

async function verifyDuplicateCreation(form: ReturnType<Page["getByRole"]>, path: string) {
  const url = form.getByLabel("HTTPS URL");
  const title = form.getByLabel("Title", { exact: true });
  const language = form.getByLabel("Language");
  const target = `https://xn--bcher-kva.example/${path}`;
  await url.fill(target);
  await title.fill("Duplicate target draft");
  await language.selectOption("UK_UA");
  await form.getByRole("button", { name: "Create external link" }).click();
  await form.getByText("This URL already exists.", { exact: true }).waitFor();

  if (
    (await url.inputValue()) !== target ||
    (await title.inputValue()) !== "Duplicate target draft" ||
    (await language.inputValue()) !== "UK_UA"
  ) {
    throw new Error("A rejected create must preserve the entered fields");
  }
}

async function verifyTitleConflict(page: Page, origin: URL, path: string): Promise<void> {
  const detail = page.getByRole("region", { name: "External link details" });
  const other = await page.context().newPage();
  try {
    await other.goto(new URL("/admin/", origin).href);
    await other.getByLabel("List language").selectOption("UK_UA");
    const row = other.getByRole("row").filter({ hasText: `https://xn--bcher-kva.example/${path}` });
    await row.getByRole("button", { name: "Open link details" }).click();
    const otherDetail = other.getByRole("region", { name: "External link details" });
    await otherDetail.getByLabel("Translation title").fill("Newer title");
    await otherDetail.getByRole("button", { name: "Save title" }).click();
    await otherDetail.getByText("Translation version 2", { exact: true }).waitFor();

    const draft = detail.getByLabel("Translation title");
    await draft.fill("Older editor draft");
    await detail.getByRole("button", { name: "Save title" }).click();
    await detail
      .getByText("The title changed elsewhere. Review the current title before saving.")
      .waitFor();
    if ((await draft.inputValue()) !== "Older editor draft") {
      throw new Error("A stale save must preserve the editor draft");
    }
    await detail.getByText("Newer title", { exact: true }).waitFor();
    await detail.getByRole("button", { name: "Use current version for next save" }).click();
    await detail.getByRole("button", { name: "Save title" }).click();
    await detail.getByText("Older editor draft", { exact: true }).waitFor();
    await detail.getByText("Translation version 3", { exact: true }).waitFor();
    await detail.getByText("Shared version 1", { exact: true }).waitFor();
  } finally {
    await other.close();
  }
}

async function verifyTargetAndLocale(page: Page, path: string): Promise<void> {
  const detail = page.getByRole("region", { name: "External link details" });
  const target = `https://example.org/${path}`;
  await detail.getByLabel("Target URL").fill(target);
  await detail.getByRole("button", { name: "Save URL" }).click();
  await detail.getByText(target, { exact: true }).waitFor();
  await detail.getByText("Shared version 2", { exact: true }).waitFor();
  await detail.getByText("Translation version 3", { exact: true }).waitFor();

  await page.getByLabel("List language").selectOption("DE_DE");
  const row = page.getByRole("row").filter({ hasText: target });
  await row.getByRole("button", { name: "Open link details" }).click();
  await detail.getByLabel("Translation title").fill("Neuer Titel");
  await detail.getByRole("button", { name: "Add translation" }).click();
  await detail.getByText("Neuer Titel", { exact: true }).waitFor();
  await detail.getByText("Translation version 1", { exact: true }).waitFor();
  await detail.getByText("Shared version 2", { exact: true }).waitFor();
  await detail.getByLabel("Translation title").fill("Geänderter Titel");
  await detail.getByRole("button", { name: "Save title" }).click();
  await detail.getByText("Translation version 2", { exact: true }).waitFor();
  await verifyLinkHistory(page, detail, path);
  await verifyExternalLinkRetirement(page, detail);
  await detail.getByRole("button", { name: "Close details" }).click();
}

async function verifyLinkHistory(
  page: Page,
  detail: ReturnType<Page["getByRole"]>,
  path: string,
): Promise<void> {
  await detail.getByRole("button", { name: "Show link history" }).click();
  const history = detail.getByRole("region", { name: "Link history" });
  await history.getByRole("button", { name: "Version 1 · CREATE" }).click();
  await history.getByText(`https://xn--bcher-kva.example/${path}`, { exact: true }).waitFor();
  await verifyStaleRestore(page, history, path);
  await detail.getByText("Shared version 3", { exact: true }).waitFor();
  await restoreSnapshot(history);
  await detail.getByText("Shared version 4", { exact: true }).waitFor();
  await detail.getByText("Translation version 2", { exact: true }).waitFor();
  await history.getByRole("button", { name: "Version 4 · RESTORE" }).click();
  await history.getByText("Restored from version 1", { exact: true }).waitFor();

  await history.getByLabel("History scope").selectOption("translation");
  await history.getByRole("button", { name: "Version 1 · UPDATE" }).click();
  await history.getByText("Neuer Titel", { exact: true }).waitFor();
  await verifyLostRestoreReply(page, history);
  await detail.getByText("Translation version 3", { exact: true }).waitFor();
  await detail.getByText("Shared version 4", { exact: true }).waitFor();
  await history.getByRole("button", { name: "Version 3 · RESTORE" }).click();
  await history.getByText("Restored from version 1", { exact: true }).waitFor();
}

async function restoreSnapshot(history: ReturnType<Page["getByRole"]>): Promise<void> {
  await history.getByRole("button", { name: "Restore this revision" }).click();
  await history.getByRole("button", { name: "Confirm restore" }).click();
  await history.getByText("Revision restored.", { exact: true }).waitFor();
}

async function verifyStaleRestore(
  page: Page,
  history: ReturnType<Page["getByRole"]>,
  path: string,
): Promise<void> {
  await history.getByRole("button", { name: "Restore this revision" }).click();
  const other = await page.context().newPage();
  const updated = `https://example.net/${path}`;
  try {
    await other.goto(page.url());
    const row = other.getByRole("row").filter({ hasText: `https://example.org/${path}` });
    await row.getByRole("button", { name: "Open link details" }).click();
    const detail = other.getByRole("region", { name: "External link details" });
    await detail.getByLabel("Target URL").fill(updated);
    await detail.getByRole("button", { name: "Save URL" }).click();
    await detail.getByText("Shared version 3", { exact: true }).waitFor();
  } finally {
    await other.close();
  }
  await history.getByRole("button", { name: "Confirm restore" }).click();
  await history
    .getByText("The current revision changed. Review it before restoring again.")
    .waitFor();
  await page
    .getByRole("region", { name: "External link details" })
    .getByText(updated, { exact: true })
    .waitFor();
}

export { verifyExternalLinkCreation };
