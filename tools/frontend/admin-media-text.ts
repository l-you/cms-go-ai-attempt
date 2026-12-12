import { verifyMediaHistory } from "./admin-media-history.ts";
import { verifyMediaPreview } from "./admin-media-preview.ts";
import { readFixtureMediaText, writeFixtureMediaText } from "./media-fixture-api.ts";

type Page = import("playwright").Page;
const updatedAlt = "Оновлений кіт";
const foreignAlt = "Змінено іншим редактором";

async function verifyMediaText(page: Page, origin: URL, mediaId: string) {
  const library = page.getByRole("region", { name: "Media library", exact: true });
  await library.getByLabel("Media language").selectOption("UK_UA");
  await library.getByRole("button", { name: "Next page", exact: true }).click();
  await library.getByText("browser-upload.png", { exact: true }).waitFor();
  const edit = library.getByRole("button", { name: "Edit browser-upload.png", exact: true });
  if ((await edit.count()) !== 1) {
    throw new Error("Media metadata editor is missing");
  }
  await edit.click();
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  await editor.getByLabel("Alternative text", { exact: true }).fill(updatedAlt);
  await editor.getByLabel("Include description", { exact: true }).check();
  await editor.getByLabel("Description", { exact: true }).fill("");
  await verifyMediaPreview(page, editor);
  if ((await editor.getByLabel("Alternative text", { exact: true }).inputValue()) !== updatedAlt) {
    throw new Error("Preview retries must preserve unsaved localized media text");
  }
  await retryMediaTextReply(page, origin);
  await editor.getByText("Translation version 2", { exact: true }).waitFor();
  const [noop] = await Promise.all([
    page.waitForResponse(
      (reply) => reply.request().postData()?.includes("mutation EditAdminMediaText") === true,
    ),
    editor.getByRole("button", { name: "Save media text", exact: true }).click(),
  ]);
  if (!(await noop.text()).includes('"unchanged":true')) {
    throw new Error("Identical edit must keep its current revision");
  }
  await editor
    .getByRole("button", { name: "Save media text", exact: true })
    .waitFor({ state: "visible" });
  await assertStaleMediaText(page, origin, mediaId);
  await editor.getByRole("button", { name: "Close media editor", exact: true }).click();
  if (!(await edit.evaluate((element) => element === document.activeElement))) {
    throw new Error("Closing media editor must restore row focus");
  }
  await library.getByLabel("Media language").selectOption("DE_DE");
  await library.getByRole("button", { name: "Next page", exact: true }).click();
  await library.getByRole("button", { name: "Edit browser-upload.png", exact: true }).click();
  await editor.getByText("This language has no text.", { exact: true }).waitFor();
  await editor.getByLabel("Alternative text", { exact: true }).fill("Katze im Browser");
  await editor.getByRole("button", { name: "Add media translation", exact: true }).click();
  await editor.getByText("Media text saved.", { exact: true }).waitFor();
  await editor.getByText("Translation version 1", { exact: true }).waitFor();
  await verifyEditorLayout(page);
  await verifyMediaHistory(page, origin, mediaId);
}

async function retryMediaTextReply(page: Page, origin: URL) {
  const endpoint = new URL("/graphql", origin).href;
  const requests: string[] = [];
  async function intercept(route: import("playwright").Route) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation EditAdminMediaText")) {
      await route.continue();
      return;
    }
    requests.push(body);
    const response = await route.fetch();
    if (requests.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }
  await page.route(endpoint, intercept);
  try {
    const editor = page.getByRole("region", { name: "Media metadata", exact: true });
    await editor.getByRole("button", { name: "Save media text", exact: true }).click();
    await editor.getByText("Save outcome unknown. Retry the same text.").waitFor();
    await editor.getByRole("button", { name: "Retry media text save", exact: true }).click();
    await editor.getByText("Media text saved.", { exact: true }).waitFor();
    if (requests.length !== 2 || requests[0] !== requests[1]) {
      throw new Error("Unknown media edit must retry the same command, head and text");
    }
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

async function assertStaleMediaText(page: Page, origin: URL, mediaId: string) {
  const { head, text } = await readFixtureMediaText(page, origin, mediaId);
  if (text["description"] !== "" || text["caption"] !== null || text["alt"] !== updatedAlt) {
    throw new Error("Media edit must preserve explicit empty description and absent caption");
  }
  await writeFixtureMediaText(page, origin, mediaId, { head, alt: foreignAlt });
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  await editor.getByLabel("Alternative text", { exact: true }).fill("Мій незбережений текст");
  await editor.getByRole("button", { name: "Save media text", exact: true }).click();
  await editor
    .getByText("Media text changed elsewhere. Reload current text before saving.")
    .waitFor();
  if (
    (await editor.getByLabel("Alternative text", { exact: true }).inputValue()) !==
      "Мій незбережений текст" ||
    !(await editor.getByRole("button", { name: "Save media text", exact: true }).isDisabled())
  ) {
    throw new Error("A stale media edit must retain the draft and block another save");
  }
  await editor.getByRole("button", { name: "Reload current media text", exact: true }).click();
  await page.waitForFunction((expected) => {
    const input = document.querySelector('[data-slot="media-text-form"] input[name="alt"]');
    return input instanceof HTMLInputElement && input.value === expected;
  }, foreignAlt);
  await editor.getByText("Translation version 3", { exact: true }).waitFor();
}

async function verifyEditorLayout(page: Page) {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  const fits = await page.evaluate(
    () => document.documentElement.scrollWidth <= document.documentElement.clientWidth,
  );
  if (!fits) {
    throw new Error("Media editor overflows a narrow viewport");
  }
  const { AxeBuilder } = await import("@axe-core/playwright");
  const { violations } = await new AxeBuilder({ page }).analyze();
  if (violations.some(({ impact }) => impact === "serious" || impact === "critical")) {
    throw new Error("Media editor has blocking accessibility violations");
  }
  await page.screenshot({ path: "/tmp/cms-go-media-editor.png", fullPage: true });
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.emulateMedia({ colorScheme: "light" });
}

export { verifyMediaText };
