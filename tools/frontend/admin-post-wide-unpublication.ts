type Locator = import("playwright").Locator;
type Page = import("playwright").Page;
type Request = import("playwright").Request;

function isWideWithdrawal(request: Request): boolean {
  return request.postData()?.includes("mutation WithdrawAllPostLocales") === true;
}

async function retryWideWithdrawal(page: Page, publication: Locator): Promise<void> {
  let acceptedPayload: string | null = null;
  await page.route("**/graphql", async (route) => {
    if (!isWideWithdrawal(route.request())) {
      await route.continue();
      return;
    }
    acceptedPayload = route.request().postData();
    const response = await route.fetch();
    if (!(response.ok() && (await response.text()).includes("PostWideUnpublished"))) {
      throw new Error("Native GraphQL did not commit the whole-post withdrawal");
    }
    await route.abort();
  });
  try {
    await publication.getByRole("button", { name: "Confirm unpublish entire post" }).click();
    await publication
      .getByText("Whole-post withdrawal outcome unknown. Retry the same command.")
      .waitFor();
  } finally {
    await page.unroute("**/graphql");
  }

  const retried = page.waitForRequest(isWideWithdrawal);
  await publication.getByRole("button", { name: "Retry whole-post withdrawal" }).click();
  if (acceptedPayload === null || (await retried).postData() !== acceptedPayload) {
    throw new Error("Whole-post withdrawal retry changed its command");
  }
}

async function verifyPostWideUnpublication(page: Page, editor: Locator): Promise<void> {
  const publication = editor.getByRole("region", { name: "Publication" });
  const publish = publication.getByRole("button", { name: "Publish post", exact: true });
  const slug = await editor.getByLabel("Draft slug").inputValue();
  await publish.click();
  await publication.getByText("DE_DE · Published", { exact: true }).waitFor();
  await assertWideRouteState(page, slug, true);
  await publication.getByRole("button", { name: "Unpublish entire post" }).click();
  const confirm = publication.getByRole("group", { name: "Confirm whole-post withdrawal" });
  await confirm.getByText("DE_DE", { exact: true }).waitFor();
  if (!(await publish.isDisabled())) {
    throw new Error("Publication must pause while whole-post withdrawal is being confirmed");
  }
  await confirm.getByRole("button", { name: "Cancel", exact: true }).click();
  await publication.getByText("DE_DE · Published", { exact: true }).waitFor();
  await publication.getByRole("button", { name: "Unpublish entire post" }).click();
  await confirm.getByText("DE_DE", { exact: true }).waitFor();
  await retryWideWithdrawal(page, publication);
  await publication.getByText("Whole-post withdrawal accepted.", { exact: true }).waitFor();
  await publication.getByText("DE_DE · Unpublished", { exact: true }).waitFor();
  await assertWideRouteState(page, slug, false);
}

async function assertWideRouteState(page: Page, slug: string, published: boolean): Promise<void> {
  const body = await page.evaluate(async (target) => {
    const response = await fetch("/graphql", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        query: `{
          publicPostBySlug(slug: ${JSON.stringify(target)}, locale: DE_DE) { post { title } }
        }`,
      }),
    });
    return response.text();
  }, slug);
  if (body.includes('"publicPostBySlug":null') === published || !body.includes('"data"')) {
    throw new Error("Unexpected public route state during whole-post withdrawal");
  }
}

export { verifyPostWideUnpublication };
