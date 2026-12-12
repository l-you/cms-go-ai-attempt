import { verifyAccessibility, verifyAdminTheme } from "./admin-appearance.ts";

type Page = import("playwright").Page;
type Route = import("playwright").Route;
const identifier = /"id":"([0-9a-f-]+)"/u;
const authorIdentifier = /"authorId":"([0-9a-f-]+)"/u;

async function createBrowserAuthor(page: Page): Promise<string> {
  const viewer = await page.request.post(new URL("/graphql", page.url()).href, {
    data: { query: "{ viewer { id } }" },
  });
  const userId = identifier.exec(await viewer.text())?.[1];
  if (userId === undefined) {
    throw new Error("Missing author-linked CMS user");
  }
  const form = page.getByRole("region", { name: "New author", exact: true });
  await form.getByLabel("Linked CMS user ID", { exact: true }).fill(userId);
  await form.getByLabel("Author slug", { exact: true }).fill("browser-post-author");
  await form.getByLabel("Author language").selectOption("EN_US");
  await form.getByLabel("Author name", { exact: true }).fill("Browser author");
  await form.getByLabel("Biography", { exact: true }).fill("Author from the browser");
  const avatar = form.getByRole("region", { name: "Author avatar", exact: true });
  await avatar.getByRole("button", { name: "Browse media" }).click();
  await avatar.getByRole("button", { name: "Next media choices" }).click();
  await avatar.getByLabel("Choose media", { exact: true }).selectOption({
    label: "browser-picker.png — No translation",
  });
  const mediaId = await avatar.getByLabel("Choose media", { exact: true }).inputValue();
  await avatar.getByRole("button", { name: "Use media", exact: true }).click();
  await avatar.getByText("browser-picker.png", { exact: true }).waitFor();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ colorScheme: "dark" });
  await verifyAdminTheme(page, "dark");
  await verifyAccessibility(page);
  await page.setViewportSize({ width: 1280, height: 900 });
  const receipt = await retryAuthorCreation(page);
  const authorId = authorIdentifier.exec(receipt)?.[1];
  if (authorId === undefined) {
    throw new Error("Author creation receipt must contain its stable ID");
  }
  const publicRead = await page.request.post(new URL("/graphql", page.url()).href, {
    data: {
      query: '{publicAuthorBySlug(slug:"browser-post-author",locale:EN_US){id name avatar{id}}}',
    },
  });
  const saved = await publicRead.text();
  if (
    !(saved.includes(`"avatar":{"id":"${mediaId}"}`) && saved.includes('"name":"Browser author"'))
  ) {
    throw new Error("The created author's public projection lost its selected avatar");
  }
  return authorId;
}

async function retryAuthorCreation(page: Page): Promise<string> {
  const endpoint = new URL("/graphql", page.url()).href;
  const commands: string[] = [];
  const receipts: string[] = [];
  async function intercept(route: Route) {
    const body = route.request().postData();
    if (body === null || !body.includes("mutation CreateAdminAuthor")) {
      await route.continue();
      return;
    }
    commands.push(body);
    const response = await route.fetch();
    receipts.push(await response.text());
    if (commands.length === 1) {
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  }
  await page.route(endpoint, intercept);
  try {
    const form = page.getByRole("region", { name: "New author", exact: true });
    await form.getByRole("button", { name: "Create author", exact: true }).click();
    await form.getByText("Creation outcome unknown. Retry the same author command.").waitFor();
    if (!(await form.getByLabel("Author slug", { exact: true }).isDisabled())) {
      throw new Error("An unknown creation outcome must retain and lock the original input");
    }
    await form.getByRole("button", { name: "Retry author creation", exact: true }).click();
    await form.getByText("Author created.", { exact: true }).waitFor();
    if (commands.length !== 2 || commands[0] !== commands[1] || receipts[0] !== receipts[1]) {
      throw new Error("Author creation retry must replay its exact command and committed receipt");
    }
    return receipts[1] ?? "";
  } finally {
    await page.unroute(endpoint, intercept);
  }
}

export { createBrowserAuthor };
