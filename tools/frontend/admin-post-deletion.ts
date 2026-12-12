type Locator = import("playwright").Locator;
type Page = import("playwright").Page;
type Request = import("playwright").Request;

function isDeletion(request: Request): boolean {
  return request.postData()?.includes("mutation DeleteEditorialPost") === true;
}

async function retryDeletion(page: Page, editor: Locator): Promise<void> {
  let original: string | null = null;
  await page.route("**/graphql", async (route) => {
    if (!isDeletion(route.request())) {
      await route.continue();
      return;
    }
    original = route.request().postData();
    const response = await route.fetch();
    if (!(response.ok() && (await response.text()).includes('"__typename":"PostDeleted"'))) {
      throw new Error("Native GraphQL did not commit post deletion");
    }
    await route.abort();
  });
  try {
    await editor.getByRole("button", { name: "Confirm delete post", exact: true }).click();
    await editor.getByText("Deletion outcome unknown. Retry the same command.").waitFor();
  } finally {
    await page.unroute("**/graphql");
  }
  const retried = page.waitForRequest(isDeletion);
  await editor.getByRole("button", { name: "Retry post deletion" }).click();
  if (original === null || (await retried).postData() !== original) {
    throw new Error("The deletion retry changed its command");
  }
}

async function verifyPostDeletion(page: Page, editor: Locator): Promise<void> {
  const begin = editor.getByRole("button", { name: "Delete post", exact: true });
  await begin.click();
  const dialog = editor.getByRole("group", { name: "Confirm post deletion" });
  await dialog.getByRole("button", { name: "Cancel", exact: true }).click();
  await editor.getByLabel("Draft title").waitFor();
  await begin.click();
  await retryDeletion(page, editor);
  const notice = editor.getByText("Post deleted.", { exact: true });
  await notice.waitFor();
  if (!(await notice.evaluate((element) => element === document.activeElement))) {
    throw new Error("Deletion confirmation must receive focus after closing the editor");
  }
  await editor.getByLabel("Draft title").waitFor({ state: "detached" });
  await editor.getByRole("region", { name: "Posts", exact: true }).waitFor();
}

export { verifyPostDeletion };
