type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyTagHistory(page: Page, origin: URL, identifier: string): Promise<void> {
  const list = page.getByRole("region", { name: "Tag list", exact: true });
  await list.getByLabel("Tag display language").selectOption("UK_UA");
  await list
    .getByRole("row")
    .filter({ hasText: identifier })
    .getByRole("button", { name: "Open tag details", exact: true })
    .click();
  const detail = list.getByRole("region", { name: "Tag details", exact: true });
  await detail.getByRole("button", { name: "Show tag history", exact: true }).click();
  const history = detail.getByRole("region", { name: "Tag history", exact: true });
  await history.getByLabel("Tag history scope").selectOption("translation");
  await history.getByRole("button", { name: "Version 1 · CREATE", exact: true }).click();
  await history.getByText("Назва тегу 🌍", { exact: true }).waitFor();
  await detail.getByLabel("Tag identifier value").fill("Unsubmitted_shared_draft");
  const endpoint = new URL("/graphql", origin).href;
  const requests: string[] = [];
  const replies: string[] = [];
  async function intercept(route: Parameters<Parameters<Page["route"]>[1]>[0]) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation RestoreTagTranslation(")) {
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
    await history.getByRole("button", { name: "Restore this tag revision", exact: true }).click();
    await history.getByRole("button", { name: "Confirm tag restore", exact: true }).click();
    await history.getByText("Restore outcome unknown. Retry the same command.").waitFor();
    await history.getByRole("button", { name: "Retry tag restore", exact: true }).click();
    await history.getByText("Tag restored.", { exact: true }).waitFor();
    await detail.getByText("Translation version 4", { exact: true }).waitFor();
    await detail.getByText("Shared version 2", { exact: true }).waitFor();
    if (
      (await detail.getByLabel("Tag translation title").inputValue()) !== "Назва тегу 🌍" ||
      (await detail.getByLabel("Tag identifier value").inputValue()) !== "Unsubmitted_shared_draft"
    ) {
      throw new Error("Restore must refresh only its own editor scope");
    }
    if (requests.length !== 2 || requests[0] !== requests[1] || replies[0] !== replies[1]) {
      throw new Error("Tag restore must replay its exact committed command and receipt");
    }
  } finally {
    await page.unroute(endpoint, intercept);
  }
  await detail.getByRole("button", { name: "Close tag details", exact: true }).click();
  await list.getByLabel("Tag display language").selectOption("DE_DE");
  await list
    .getByRole("row")
    .filter({ hasText: identifier })
    .getByRole("button", { name: "Open tag details", exact: true })
    .click();
  await list
    .getByRole("region", { name: "Tag details", exact: true })
    .getByText("Translation version 1", { exact: true })
    .waitFor();
}

export { verifyTagHistory };
