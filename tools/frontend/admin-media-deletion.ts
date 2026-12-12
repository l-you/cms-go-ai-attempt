type Page = import("playwright").Page;
const latestRevision = /^Version 21 ·/u;

async function verifyMediaDeletion(page: Page, origin: URL, mediaId: string) {
  const library = page.getByRole("region", { name: "Media library", exact: true });
  const editor = page.getByRole("region", { name: "Media metadata", exact: true });
  await editor.getByRole("button", { name: "Close media history", exact: true }).click();
  await editor.getByRole("button", { name: "Close media editor", exact: true }).click();
  await library.getByRole("button", { name: "Edit protected.png", exact: true }).click();
  await editor.getByRole("heading", { name: "Media metadata", exact: true }).waitFor();
  const remove = editor.getByRole("button", { name: "Remove media", exact: true });
  if ((await remove.count()) !== 1) {
    throw new Error("Media removal control is missing");
  }
  await remove.click();
  await editor.getByRole("button", { name: "Confirm media removal", exact: true }).click();
  await editor.getByText("This media is referenced by retained content or an author.").waitFor();
  await editor.getByRole("button", { name: "Close media editor", exact: true }).click();
  await library.getByRole("button", { name: "Edit browser-upload.png", exact: true }).click();
  await retryMediaDeletion(page, origin);
  if (
    (await library
      .getByRole("button", { name: "Edit browser-upload.png", exact: true })
      .count()) !== 0
  ) {
    throw new Error("Removed media must disappear from the live library");
  }
  await editor.getByRole("button", { name: "Show media history", exact: true }).click();
  const history = editor.getByRole("region", { name: "Media text history", exact: true });
  await history.getByRole("button", { name: latestRevision }).click();
  await history.getByText("Selected version 21", { exact: true }).waitFor();
  if (
    (await history.getByRole("button", { name: "Restore media revision", exact: true }).count()) !==
    0
  ) {
    throw new Error("Removed media history must be read-only");
  }
  const publicReply = await page.request.post(new URL("/graphql", origin).href, {
    headers: { origin: origin.origin },
    data: {
      query: `query BrowserRemovedMedia($id: UUID!) {
        publicMedia(input: { id: $id, locale: UK_UA }) { id }
      }`,
      variables: { id: mediaId },
    },
  });
  if (!(await publicReply.text()).includes('"publicMedia":null')) {
    throw new Error("Removed media must be unavailable through the public API");
  }
  await editor.getByRole("button", { name: "Close media history", exact: true }).click();
  await editor.getByRole("button", { name: "Close media editor", exact: true }).click();
  const results = library.getByRole("region", { name: "Media library results", exact: true });
  if (!(await results.evaluate((element) => element === document.activeElement))) {
    throw new Error("Closing removed media must focus the library results");
  }
}

async function retryMediaDeletion(page: Page, origin: URL) {
  const endpoint = new URL("/graphql", origin).href;
  const commands: string[] = [];
  const replies: string[] = [];
  async function intercept(route: import("playwright").Route) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation RemoveAdminMedia")) {
      await route.continue();
      return;
    }
    commands.push(body);
    const response = await route.fetch();
    replies.push(await response.text());
    if (commands.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }
  await page.route(endpoint, intercept);
  try {
    const editor = page.getByRole("region", { name: "Media metadata", exact: true });
    await editor.getByRole("button", { name: "Remove media", exact: true }).click();
    await verifyRemovalLayout(page);
    await editor.getByRole("button", { name: "Confirm media removal", exact: true }).click();
    await editor.getByText("Removal outcome unknown. Retry the same removal.").waitFor();
    await editor.getByRole("button", { name: "Retry media removal", exact: true }).click();
    await editor.getByText("Media removed from library.", { exact: true }).waitFor();
    if (commands.length !== 2 || commands[0] !== commands[1] || replies[0] !== replies[1]) {
      throw new Error("Media removal replay must preserve its command and committed receipt");
    }
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

async function verifyRemovalLayout(page: Page) {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  const fits = await page.evaluate(
    () => document.documentElement.scrollWidth <= document.documentElement.clientWidth,
  );
  if (!fits) {
    throw new Error("Media removal confirmation overflows the narrow viewport");
  }
  const { AxeBuilder } = await import("@axe-core/playwright");
  const { violations } = await new AxeBuilder({ page }).analyze();
  if (violations.some(({ impact }) => impact === "serious" || impact === "critical")) {
    throw new Error("Media removal confirmation has blocking accessibility violations");
  }
  await page.screenshot({ path: "/tmp/cms-go-media-removal.png", fullPage: true });
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.emulateMedia({ colorScheme: "light" });
}

export { verifyMediaDeletion };
