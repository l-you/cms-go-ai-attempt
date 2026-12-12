import { readFixtureMediaText, writeFixtureMediaText } from "./media-fixture-api.ts";

type Page = import("playwright").Page;
const initialVersion = /^Version 1 ·/u;
const editedVersion = /^Version 2 ·/u;
const restoredVersion = /^Version 5 ·/u;
const restoreConflict = "Змінено перед відновленням";

async function verifyMediaHistory(page: Page, origin: URL, mediaId: string) {
  const library = page.getByRole("region", { name: "Media library", exact: true });
  await library.getByLabel("Media language").selectOption("UK_UA");
  await library.getByRole("button", { name: "Next page", exact: true }).click();
  await library.getByRole("button", { name: "Edit browser-upload.png", exact: true }).click();
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  await editor.getByRole("heading", { name: "Media metadata", exact: true }).waitFor();
  const show = editor.getByRole("button", { name: "Show media history", exact: true });
  if ((await show.count()) !== 1) {
    throw new Error("Media history control is missing");
  }
  await show.click();
  const history = editor.getByRole("region", { name: "Media text history", exact: true });
  await history.getByRole("button", { name: editedVersion }).click();
  const compare = history.getByRole("table", { name: "Media text comparison" });
  const description = compare.getByRole("row").filter({ hasText: "Description" });
  await description.getByText("Not set", { exact: true }).waitFor();
  await description.getByText("Empty text", { exact: true }).waitFor();
  await history.getByRole("button", { name: initialVersion }).click();
  await compare.getByText("Кіт із браузера", { exact: true }).waitFor();
  await assertStaleRestore(page, origin, mediaId);
  await retryMediaRestore(page, origin);
  await editor.getByText("Translation version 5", { exact: true }).waitFor();
  await history.getByRole("button", { name: restoredVersion }).click();
  await history.getByText("Restored from version 1", { exact: true }).waitFor();
  const replayed = await readFixtureMediaText(page, origin, mediaId);
  if (replayed.head.version !== "5") {
    throw new Error("Retrying restore must not append another revision");
  }
  await history.getByRole("button", { name: initialVersion }).click();
  await history.getByRole("button", { name: "Restore media revision", exact: true }).click();
  await history.getByRole("button", { name: "Confirm media restore", exact: true }).click();
  await editor.getByText("Translation version 6", { exact: true }).waitFor();
  const restored = await readFixtureMediaText(page, origin, mediaId);
  if (
    restored.head.version !== "6" ||
    restored.text["alt"] !== "Кіт із браузера" ||
    restored.text["description"] !== null ||
    restored.text["caption"] !== null
  ) {
    throw new Error("Restore must replay the selected immutable text once");
  }
  await verifyMediaHistoryPages(page, origin, mediaId);
}

async function assertStaleRestore(page: Page, origin: URL, mediaId: string) {
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  const history = editor.getByRole("region", { name: "Media text history", exact: true });
  await history.getByRole("button", { name: "Restore media revision", exact: true }).click();
  if (!(await editor.getByRole("button", { name: "Save media text", exact: true }).isDisabled())) {
    throw new Error("Restore confirmation must lock media editing");
  }
  const current = await readFixtureMediaText(page, origin, mediaId);
  await writeFixtureMediaText(page, origin, mediaId, { head: current.head, alt: restoreConflict });
  await history.getByRole("button", { name: "Confirm media restore", exact: true }).click();
  await history.getByText("Current media text changed. Review it before restoring.").waitFor();
  await history.getByRole("button", { name: "Reload before media restore", exact: true }).click();
  await editor.getByText("Translation version 4", { exact: true }).waitFor();
}

async function retryMediaRestore(page: Page, origin: URL) {
  const endpoint = new URL("/graphql", origin).href;
  const commands: string[] = [];
  async function intercept(route: import("playwright").Route) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation RestoreAdminMediaText")) {
      await route.continue();
      return;
    }
    commands.push(body);
    const response = await route.fetch();
    if (commands.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }
  await page.route(endpoint, intercept);
  try {
    const history = page.getByRole("region", { name: "Media text history", exact: true });
    await history.getByRole("button", { name: "Restore media revision", exact: true }).click();
    await history.getByRole("button", { name: "Confirm media restore", exact: true }).click();
    await history.getByText("Restore outcome unknown. Retry the same revision.").waitFor();
    await history.getByRole("button", { name: "Retry media restore", exact: true }).click();
    await history.getByText("Media revision restored.", { exact: true }).waitFor();
    if (commands.length !== 2 || commands[0] !== commands[1]) {
      throw new Error("Restore retry must keep the command, source and target revision");
    }
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

const pageVersionCount = 20;
const remainingPageCount = 1;
const lastHistoryVersion = /^Version 21 ·/u;

async function verifyMediaHistoryPages(page: Page, origin: URL, mediaId: string) {
  const additionalVersions = 15;
  for (let index = 0; index < additionalVersions; index += 1) {
    const { head } = await readFixtureMediaText(page, origin, mediaId);
    await writeFixtureMediaText(page, origin, mediaId, {
      head,
      alt: `History page fixture ${index}`,
    });
  }
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  await editor.getByRole("button", { name: "Close media history", exact: true }).click();
  await editor.getByRole("button", { name: "Show media history", exact: true }).click();
  const history = editor.getByRole("region", { name: "Media text history", exact: true });
  await history.getByRole("button", { name: "Next media revisions", exact: true }).waitFor();
  if ((await history.getByRole("listitem").count()) !== pageVersionCount) {
    throw new Error("Media history must bound the first page to twenty revisions");
  }
  await history.getByRole("button", { name: "Next media revisions", exact: true }).click();
  await history.getByRole("button", { name: initialVersion }).waitFor();
  if ((await history.getByRole("listitem").count()) !== remainingPageCount) {
    throw new Error("Media history cursor must return the remaining revision");
  }
  await history.getByRole("button", { name: "First media revisions", exact: true }).click();
  await history.getByRole("button", { name: lastHistoryVersion }).waitFor();
  await history.getByRole("button", { name: lastHistoryVersion }).click();
  await history.getByText("Selected version 21", { exact: true }).waitFor();
  await history
    .getByRole("columnheader", { name: "Current text (version 21)", exact: true })
    .waitFor();
  await verifyHistoryLayout(page);
}

async function verifyHistoryLayout(page: Page) {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  const { AxeBuilder } = await import("@axe-core/playwright");
  const { violations } = await new AxeBuilder({ page }).analyze();
  if (violations.some(({ impact }) => impact === "serious" || impact === "critical")) {
    throw new Error("Media history has blocking accessibility violations");
  }
  const fits = await page.evaluate(
    () => document.documentElement.scrollWidth <= document.documentElement.clientWidth,
  );
  if (!fits) {
    throw new Error("Media history overflows the narrow viewport");
  }
  await page.screenshot({ path: "/tmp/cms-go-media-history.png", fullPage: true });
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.emulateMedia({ colorScheme: "light" });
}

export { verifyMediaHistory };
