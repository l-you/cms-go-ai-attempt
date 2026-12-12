import { verifyTagEditing } from "./admin-tag-editing.ts";

type Browser = Awaited<ReturnType<typeof import("playwright").chromium.launch>>;
type Page = Awaited<ReturnType<Browser["newPage"]>>;

async function verifyTagCreation(page: Page, origin: URL): Promise<void> {
  const endpoint = new URL("/graphql", origin).href;
  const requests: string[] = [];
  const replies: string[] = [];
  async function intercept(route: Parameters<Parameters<Page["route"]>[1]>[0]) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation CreateTag(")) {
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
    const identifier = `Tag_${crypto.randomUUID().replaceAll("-", "_")}`;
    const form = page.getByRole("region", { name: "Create tag", exact: true });
    await form.getByLabel("Tag identifier").fill(identifier);
    await form.getByLabel("Tag title").fill("Назва тегу 🌍");
    await form.getByLabel("Tag language").selectOption("UK_UA");
    await form.getByRole("button", { name: "Create tag", exact: true }).click();
    await form.getByText("Creation outcome unknown. Retry the same command.").waitFor();
    await form.getByRole("button", { name: "Retry creation" }).click();
    await form.getByText("Tag created.", { exact: true }).waitFor();
    const index = page.getByRole("region", { name: "Tag list", exact: true });
    const row = index.getByRole("row").filter({ hasText: identifier });
    await row.getByText("No translation", { exact: true }).waitFor();
    await index.getByLabel("Tag display language").selectOption("UK_UA");
    await row.getByText("Назва тегу 🌍", { exact: true }).waitFor();
    if (requests.length !== 2 || requests[0] !== requests[1] || replies[0] !== replies[1]) {
      throw new Error("Tag retry must replay the exact committed command and receipt");
    }
    await form.getByLabel("Tag identifier").fill(identifier);
    await form.getByLabel("Tag title").fill("Duplicate draft");
    await form.getByRole("button", { name: "Create tag", exact: true }).click();
    await form.getByText("This tag identifier already exists.", { exact: true }).waitFor();
    if ((await form.getByLabel("Tag title").inputValue()) !== "Duplicate draft") {
      throw new Error("Rejected tag creation must preserve the draft");
    }
    await verifyTagEditing(page, origin, identifier);
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

export { verifyTagCreation };
